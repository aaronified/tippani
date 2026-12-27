package httpapi

// The Grimmory integration (ADR-0954, ADR-0955): the server signs in to a reader's own Grimmory, makes a work of every book
// in the libraries the reader chose, records which file types each is held in, fills in covers and blanks, and keeps what
// Grimmory holds as the rating and read status to inherit.
//
// This file is the connection, the mirror and the fill. grimmory_handlers.go is the routes. internal/grimmory is the
// client; nothing there knows Tippani's library. It copies the shape of abs_sync.go on purpose, so the two read the same.
//
// PART 1 (ADR-0955) ONLY READ. Part 2 (ADR-0956, ADR-0957, grimmory_state.go and ratings.go) takes Grimmory's read status onto
// the shelf, shows Grimmory's rating as inherited where the reader has none of their own, and, only when the reader has
// switched pushing on, sends their reading state and book rating back. Nothing is written to Grimmory while that is off.
//
// One run is one job of kind grimmory.sync, so it is in Settings > Jobs with a log, runs one at a time, and honours
// TIPPANI_OFFLINE at the gate like every other outward call. It runs when the reader presses Sync; there is no timer yet.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"tippani/internal/abs"
	"tippani/internal/grimmory"
	"tippani/internal/jobs"
	"tippani/internal/metadata"
)

const (
	grimSyncKind = "grimmory.sync"
	// grimPageSize is the books asked for at a time.
	grimPageSize = 100
	// grimFillPerRun bounds the requests (a cover, or a book's own details) made to fill in books in one run, so a first
	// sync of a large library does not hold the queue, which runs one job at a time for the whole server, for an hour. The
	// rest are filled by the next press. Details the list already carried cost nothing and are not counted.
	grimFillPerRun = 100
)

// grimConn is a reader's connection to a Grimmory.
type grimConn struct {
	UserID      int64
	Address     string
	Username    string
	Access      string
	Refresh     string
	Libraries   []string
	NeedsLogin  bool
	LastRunAt   string
	LastOutcome string
	LastMessage string
	// RatingScale is how many stars Grimmory's own rating counts to (5 or 10), 0 until the reader says. Push is the reader's
	// switch for sending Tippani's rating and reading state to Grimmory; off until they turn it on (ADR-0957).
	RatingScale int
	Push        bool
	// PushMetadata is the reader's separate switch for sending a book's details (title, series, year, ...), off until they
	// turn it on (ADR-0978).
	PushMetadata bool
	// The read-only database login Tippani made for itself (migration 0105, ADR-0964). DBState is "" (not set up), "ready" or
	// "failed"; DBWords is why the last setup failed. The administrator login that made the user is never here.
	DBState, DBWords, DBHost, DBName, DBUser, DBUserHost, DBPassword string
	DBPort                                                           int
}

// grimmoryRatingScale is how many points Grimmory's own rating counts to (ADR-0966).
const grimmoryRatingScale = 10

// grimConnOf reads a reader's connection, or nil when they have none.
func (s *Server) grimConnOf(uid int64) (*grimConn, error) {
	c := &grimConn{UserID: uid}
	var libs string
	var needs, push, pushMeta int
	err := s.Store.DB.QueryRow(`SELECT address, username, access_token, refresh_token, libraries, needs_login,
		last_run_at, last_outcome, last_message, rating_scale, push, push_metadata,
		db_state, db_words, db_host, db_port, db_name, db_user, db_user_host, db_password FROM grimmory_connections WHERE user_id = ?`, uid).
		Scan(&c.Address, &c.Username, &c.Access, &c.Refresh, &libs, &needs, &c.LastRunAt, &c.LastOutcome, &c.LastMessage, &c.RatingScale, &push, &pushMeta,
			&c.DBState, &c.DBWords, &c.DBHost, &c.DBPort, &c.DBName, &c.DBUser, &c.DBUserHost, &c.DBPassword)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	c.RatingScale = grimmoryRatingScale // whatever an old backup says: Grimmory counts out of 10 (ADR-0966)
	if err != nil {
		return nil, err
	}
	c.NeedsLogin, c.Push, c.PushMetadata = needs != 0, push != 0, pushMeta != 0
	if json.Unmarshal([]byte(libs), &c.Libraries) != nil {
		c.Libraries = nil
	}
	return c, nil
}

// grimSaveTokens keeps a token pair as it rotates. The client calls it before the call that needed the new pair goes on.
// It writes only over the pair the client last held (`was`): a reader who signed in again while a run was going has stored
// a newer pair, and the old client's refresh must not put its own over it.
func (s *Server) grimSaveTokens(uid int64, was string, t grimmory.Tokens) error {
	res, err := s.Store.DB.Exec(`UPDATE grimmory_connections SET access_token = ?, refresh_token = ?, needs_login = 0
		WHERE user_id = ? AND refresh_token = ?`, t.Access, t.Refresh, uid, was)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("the sign-in was replaced while this ran")
	}
	return nil
}

// grimClientFor is the client for a reader's connection. One client per connection, kept between calls: a refresh token
// may work once, so two clients of one connection (a sync and a library listing at once) would spend the same one twice
// and sign the reader out. The kept one is dropped when the stored pair is not the one it holds, which is after a restore
// or a reconnect.
func (s *Server) grimClientFor(c *grimConn) *grimmory.Client {
	s.grimMu.Lock()
	defer s.grimMu.Unlock()
	if have, ok := s.grimClients[c.UserID]; ok {
		if t := have.Tokens(); t != nil && t.Refresh == c.Refresh && have.Base() == c.Address {
			return have
		}
	}
	cl := grimmory.New(c.Address, s.grimHTTP, &grimmory.Tokens{Access: c.Access, Refresh: c.Refresh, Username: c.Username})
	uid := c.UserID
	var heldMu sync.Mutex
	held := c.Refresh
	cl.OnTokens = func(t grimmory.Tokens) error {
		heldMu.Lock()
		defer heldMu.Unlock()
		if err := s.grimSaveTokens(uid, held, t); err != nil {
			return err
		}
		held = t.Refresh
		return nil
	}
	if s.grimClients == nil {
		s.grimClients = map[int64]*grimmory.Client{}
	}
	s.grimClients[uid] = cl
	return cl
}

func (s *Server) grimForget(uid int64) {
	s.grimMu.Lock()
	defer s.grimMu.Unlock()
	delete(s.grimClients, uid)
}

// grimNeedsLogin marks a connection whose pair Grimmory refused: nothing more is tried until the reader connects again.
func (s *Server) grimNeedsLogin(uid int64) {
	_, _ = s.Store.DB.Exec(`UPDATE grimmory_connections SET needs_login = 1 WHERE user_id = ?`, uid)
}

// grimBegin claims the reader's sync. A second claim while one is running fails, which is how a press and a queued run
// never overlap even when the queue's own duplicate check did not see both.
func (s *Server) grimBegin(uid int64) bool {
	s.grimMu.Lock()
	defer s.grimMu.Unlock()
	if s.grimRunning == nil {
		s.grimRunning = map[int64]bool{}
	}
	if s.grimRunning[uid] {
		return false
	}
	s.grimRunning[uid] = true
	return true
}

func (s *Server) grimEnd(uid int64) {
	s.grimMu.Lock()
	defer s.grimMu.Unlock()
	delete(s.grimRunning, uid)
}

// grimResult is what one sync did.
type grimResult struct {
	Created         int `json:"created"`
	Linked          int `json:"linked"`
	Already         int `json:"already"`
	Missing         int `json:"missing"`
	Covers          int `json:"covers"`
	Details         int `json:"details"`
	Formats         int `json:"formats"`
	ProviderRatings int `json:"provider_ratings"`
	// SeriesSet is how many books were given a series this run, from what the list row carried (ADR-0967).
	SeriesSet       int `json:"series_set"`
	Skipped         int `json:"skipped"`
	Failed          int `json:"failed"`
	StateToShelf    int `json:"state_to_shelf"`
	StateToGrimmory int `json:"state_to_grimmory"`
	RatingsSent     int `json:"ratings_sent"`
	// AudioLeftToABS counts audio-only Grimmory editions whose audiobook status and position were left to Audiobookshelf,
	// because it holds the same book (ADR-0961).
	AudioLeftToABS int `json:"audio_left_to_abs"`
	// Annotations (0103, ADR-0958): staged into the import queue, left out (a place marked with nothing written, or an edit to
	// a quote already accepted or discarded), a waiting quote changed by an edit, and books whose annotations could not be read.
	AnnotationsStaged  int `json:"annotations_staged"`
	AnnotationsSkipped int `json:"annotations_skipped"`
	AnnotationsUpdated int `json:"annotations_updated"`
	AnnotationsFailed  int `json:"annotations_failed"`
	// Source is where the run read books and annotations from: "database" (Grimmory's own MariaDB, ADR-0964) or "api". When it
	// is "api" although a database is set up, SourceNote says why the database was not used.
	Source     string `json:"source"`
	SourceNote string `json:"source_note,omitempty"`
	// MetaSent is how many fields of books were sent to Grimmory, MetaLimited how many of those it holds only in a nearest form,
	// and MetaTaken how many it had changed that came onto the book (ADR-0978).
	MetaSent           int      `json:"meta_sent"`
	MetaLimited        int      `json:"meta_limited"`
	MetaTaken          int      `json:"meta_taken"`
	PushStopped        string   `json:"push_stopped,omitempty"`
	Stopped            bool     `json:"stopped"`
	PossibleDuplicates []string `json:"possible_duplicates"`
}

func (r grimResult) summary() string {
	parts := []string{fmt.Sprintf("%d books made, %d joined to books you had, %d missing from Grimmory", r.Created, r.Linked, r.Missing)}
	switch {
	case r.Source == "database" && r.SourceNote != "":
		parts = append(parts, "read from Grimmory's database until it stopped answering ("+r.SourceNote+"), then through its API")
	case r.Source == "database":
		parts = append(parts, "read from Grimmory's database")
	case r.SourceNote != "":
		parts = append(parts, "read through Grimmory's API ("+r.SourceNote+")")
	}
	parts = append(parts, fmt.Sprintf("%d covers and %d sets of details filled in, file types set on %d", r.Covers, r.Details, r.Formats))
	if r.SeriesSet > 0 {
		parts = append(parts, fmt.Sprintf("series set on %d", r.SeriesSet))
	}
	if r.ProviderRatings > 0 {
		parts = append(parts, fmt.Sprintf("provider ratings set on %d", r.ProviderRatings))
	}
	if r.Skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped because they carry no library", r.Skipped))
	}
	if r.StateToShelf > 0 || r.StateToGrimmory > 0 || r.RatingsSent > 0 {
		parts = append(parts, fmt.Sprintf("reading state: %d taken from Grimmory, %d sent to it; %d ratings sent", r.StateToShelf, r.StateToGrimmory, r.RatingsSent))
	}
	if r.MetaSent > 0 || r.MetaTaken > 0 {
		line := fmt.Sprintf("details: %d fields sent to Grimmory", r.MetaSent)
		if r.MetaLimited > 0 {
			line += fmt.Sprintf(", %d of them held there in a nearest form", r.MetaLimited)
		}
		if r.MetaTaken > 0 {
			line += fmt.Sprintf(", %d taken from Grimmory after an edit there", r.MetaTaken)
		}
		parts = append(parts, line)
	}
	if r.AudioLeftToABS > 0 {
		parts = append(parts, fmt.Sprintf("%s left to Audiobookshelf, which holds them too", countOf(r.AudioLeftToABS, "audiobook", "audiobooks")))
	}
	if r.AnnotationsStaged > 0 || r.AnnotationsUpdated > 0 || r.AnnotationsSkipped > 0 {
		line := fmt.Sprintf("%s waiting in the import queue", countOf(r.AnnotationsStaged, "annotation", "annotations"))
		if r.AnnotationsUpdated > 0 {
			line += fmt.Sprintf(", %d changed there after an edit in Grimmory", r.AnnotationsUpdated)
		}
		if r.AnnotationsSkipped > 0 {
			line += fmt.Sprintf(", %d left out", r.AnnotationsSkipped)
		}
		parts = append(parts, line)
	}
	if r.AnnotationsFailed > 0 {
		parts = append(parts, fmt.Sprintf("annotations of %d books could not be read", r.AnnotationsFailed))
	}
	if r.PushStopped != "" {
		parts = append(parts, r.PushStopped)
	}
	if r.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%d could not be done", r.Failed))
	}
	return strings.Join(parts, "; ")
}

// grimRun is what one run needs besides the server: where to log, how to know it was told to stop, and how to report
// progress. A job supplies all three.
type grimRun struct {
	s        *Server
	uid      int64
	cl       *grimmory.Client
	reads    *grimReads
	logf     func(level, format string, args ...any)
	stopping func() bool
	progress func(done, total int)
	res      grimResult
	// listed is what this run read of each chosen book, so the fill does not ask again for what the list already said.
	listed map[string]grimmory.Book
	// push is the reader's switch for sending to Grimmory, scale how many stars its own rating counts to (0 until said),
	// pushStopped why sending stopped in this run ("" while it has not), unknownStatus the read statuses already warned of.
	push          bool
	scale         int
	pushStopped   string
	unknownStatus map[string]bool
	// pushMeta is the switch for sending a book's details, metaStopped why that stopped in this run (ADR-0978).
	pushMeta    bool
	metaStopped string
}

// grimFatal says a failure stops the whole run: every later call would fail the same way.
func grimFatal(err error) bool {
	switch grimmory.KindOf(err) {
	case grimmory.Unauthorised, grimmory.Offline, grimmory.Network, grimmory.Timeout, grimmory.RateLimited:
		return true
	}
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// grimWords is err for a reader: Grimmory's own failures in plain words, anything else as it reads.
func grimWords(err error) string {
	if grimmory.KindOf(err) != 0 {
		return grimmory.Words(err)
	}
	return err.Error()
}

// runGrimmorySync is the grimmory.sync job.
func runGrimmorySync(s *Server, ctx context.Context, j *jobs.Job) error {
	uid := j.Owner().UserID
	if !s.grimBegin(uid) {
		return errors.New("a sync of Grimmory is already running for this account")
	}
	defer s.grimEnd(uid)
	j.Subject("Grimmory")
	r := &grimRun{s: s, uid: uid, logf: j.Log, stopping: func() bool { s.Store.GiveWay(); return j.Stopping() }, progress: j.Progress, listed: map[string]grimmory.Book{}}
	err := r.run(ctx)
	if serr := j.SetResult(r.res); serr != nil {
		j.Log(jobs.LevelWarn, "the result could not be kept: %v", serr)
	}
	return err
}

// run does one sync: mirror, then fill. A failure of the list stops everything before any book is marked missing, because
// a list that could not be read says nothing about what is gone.
func (r *grimRun) run(ctx context.Context) (err error) {
	s := r.s
	conn, err := s.grimConnOf(r.uid)
	switch {
	case err != nil:
		return fmt.Errorf("the connection could not be read: %w", err)
	case conn == nil:
		return errors.New("Grimmory is not connected")
	case conn.NeedsLogin:
		return errors.New(grimmory.Words(&grimmory.Error{Kind: grimmory.Unauthorised}))
	case len(conn.Libraries) == 0:
		return errors.New("no Grimmory library is chosen yet")
	}
	r.cl = s.grimClientFor(conn)
	r.push, r.scale, r.pushMeta = conn.Push, conn.RatingScale, conn.PushMetadata
	r.reads = r.openReads(ctx, conn)
	defer r.reads.release()

	defer func() {
		r.res.Source, r.res.SourceNote = r.reads.source()
		outcome, msg := "ok", r.res.summary()
		if r.res.Stopped {
			msg = "Stopped. " + msg
		}
		if err != nil {
			outcome, msg = "failed", grimWords(err)
			if grimmory.KindOf(err) == grimmory.Unauthorised {
				s.grimNeedsLogin(r.uid)
			}
		}
		_, _ = s.Store.DB.Exec(`UPDATE grimmory_connections SET last_run_at = ?, last_outcome = ?, last_message = ? WHERE user_id = ?`,
			time.Now().UTC().Format(time.RFC3339), outcome, msg, r.uid)
		if err == nil {
			r.logf(jobs.LevelInfo, "%s", msg)
		}
	}()

	r.logf(jobs.LevelInfo, "syncing %d librar%s of %s as %s", len(conn.Libraries), map[bool]string{true: "y", false: "ies"}[len(conn.Libraries) == 1], hostOf(conn.Address), conn.Username)
	if err = r.mirror(ctx, conn.Libraries); err != nil {
		return err
	}
	if r.stopping() {
		r.res.Stopped = true
		return nil
	}
	// Reading state and ratings, before the fill: they use what the list already said, and cost no request of their own
	// unless the reader has switched pushing on.
	if err = r.syncState(ctx); err != nil {
		return err
	}
	if r.stopping() {
		r.res.Stopped = true
		return nil
	}
	// A book's details, both ways, when the reader has switched that on (ADR-0978). After the fill-only step above has given a
	// book what it lacked, so the compare starts from the same page.
	if err = r.syncMetadata(ctx); err != nil {
		return err
	}
	if r.stopping() || r.res.Stopped {
		r.res.Stopped = true
		return nil
	}
	// Annotations: a bounded number of books a run, into the import queue.
	if err = r.syncAnnotations(ctx); err != nil {
		return err
	}
	if r.stopping() || r.res.Stopped {
		r.res.Stopped = true
		return nil
	}
	return r.fill(ctx)
}

// grimEdition is a Grimmory book linked to a Tippani book.
type grimEdition struct {
	ID        int64
	ItemID    string
	LibraryID string
	BookID    int64
	State     string
}

func (s *Server) grimEditions(uid int64) ([]grimEdition, error) {
	rows, err := s.Store.DB.Query(`SELECT id, item_id, library_id, book_id, state FROM grimmory_editions WHERE user_id = ? ORDER BY id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []grimEdition
	for rows.Next() {
		var e grimEdition
		if err := rows.Scan(&e.ID, &e.ItemID, &e.LibraryID, &e.BookID, &e.State); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type grimShelfBook struct {
	ID                  int64
	Title, Author, ISBN string
}

// grimISBN is a Grimmory ISBN as the library keeps it (an ISBN-13), or "" when it is not a valid one.
func grimISBN(raw string) string {
	if raw = strings.TrimSpace(raw); raw == "" || metadata.ISBNProblem(raw) != "" {
		return ""
	}
	return metadata.NormalizeISBN(raw)
}

// mirror makes a book of every Grimmory book in the chosen libraries that has none, joins a Grimmory book to a book that is
// the same book, records the file types each is held in, and marks what Grimmory no longer lists as missing. The book and
// its quotes stay: a missing edition is the file gone from Grimmory, not the book gone from the shelf.
func (r *grimRun) mirror(ctx context.Context, libraryIDs []string) error {
	s := r.s
	known := map[string]grimEdition{}
	taken := map[int64]bool{}
	editions, err := s.grimEditions(r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for _, e := range editions {
		known[e.ItemID] = e
		// Only a live link holds its book: a missing edition (another server, or ids Grimmory issued again) must not keep
		// its book from being joined to the book that took its place.
		if e.State == "linked" {
			taken[e.BookID] = true
		}
	}

	byTitle := map[string][]grimShelfBook{}
	byISBN := map[string]grimShelfBook{}
	rows, err := s.Store.DB.Query(`SELECT id, title, COALESCE(author, ''), COALESCE(isbn, '') FROM books WHERE user_id = ?`, r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for rows.Next() {
		var b grimShelfBook
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN); err != nil {
			rows.Close()
			return fmt.Errorf("the library could not be read: %w", err)
		}
		byTitle[abs.Normalise(b.Title)] = append(byTitle[abs.Normalise(b.Title)], b)
		if b.ISBN != "" {
			byISBN[b.ISBN] = b
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}

	chosen := map[string]bool{}
	for _, id := range libraryIDs {
		chosen[id] = true
	}
	seen := map[string]bool{}   // every book read, so a book listed twice in one run is one book
	listed := map[string]bool{} // the ones in a chosen library
	for page := 0; ; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		p, err := r.reads.Books(ctx, page, grimPageSize)
		if err != nil {
			return err
		}
		fresh := 0
		for _, it := range p.Books {
			if seen[it.ID] {
				continue
			}
			seen[it.ID] = true
			fresh++
			if it.LibraryID == "" {
				r.res.Skipped++
				continue
			}
			if !chosen[it.LibraryID] {
				continue
			}
			listed[it.ID] = true
			r.listed[it.ID] = it
			r.s.Store.GiveWay()
			if err := r.mirrorItem(ctx, it, known, taken, byTitle, byISBN); err != nil {
				if grimFatal(err) {
					return err
				}
				r.res.Failed++
				r.logf(jobs.LevelWarn, "%q was not mirrored: %s", it.Title, grimWords(err))
			}
		}
		r.progress(len(seen), p.Total)
		// A page with nothing new in it ends the walk: a server that ignores the page number sends the first page again.
		if p.Last || len(p.Books) == 0 || fresh == 0 || (p.Total > 0 && (page+1)*grimPageSize >= p.Total) {
			break
		}
	}
	if r.res.Skipped > 0 {
		r.logf(jobs.LevelWarn, "%d book(s) carried no library id, so Grimmory's answer cannot say whether they are in a library you chose", r.res.Skipped)
	}

	for _, e := range known {
		if listed[e.ItemID] || e.State != "linked" {
			continue
		}
		if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET state = 'missing' WHERE id = ?`, e.ID); err != nil {
			return fmt.Errorf("a book could not be marked missing: %w", err)
		}
		// A book Grimmory no longer holds is held in no format by it, and no provider's rating comes through it.
		if _, err := s.Store.DB.Exec(`DELETE FROM grimmory_formats WHERE edition_id = ?`, e.ID); err != nil {
			return fmt.Errorf("a book's file types could not be cleared: %w", err)
		}
		if _, err := s.Store.DB.Exec(`DELETE FROM provider_ratings WHERE edition_id = ?`, e.ID); err != nil {
			return fmt.Errorf("a book's provider ratings could not be cleared: %w", err)
		}
		// What was sent to a book Grimmory no longer holds, and the marks of what it held in a nearest form, go with it.
		if _, err := s.Store.DB.Exec(`DELETE FROM grimmory_pushed WHERE edition_id = ?`, e.ID); err != nil {
			return fmt.Errorf("what was sent for a book could not be cleared: %w", err)
		}
		r.res.Missing++
	}
	if r.res.Missing > 0 {
		r.logf(jobs.LevelInfo, "%d book(s) are no longer on Grimmory; their works and quotes stay", r.res.Missing)
	}
	return nil
}

func (r *grimRun) mirrorItem(ctx context.Context, it grimmory.Book, known map[string]grimEdition, taken map[int64]bool,
	byTitle map[string][]grimShelfBook, byISBN map[string]grimShelfBook) error {
	s := r.s
	if e, ok := known[it.ID]; ok {
		r.res.Already++
		switch e.State {
		case "missing":
			if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET state = 'linked', library_id = ? WHERE id = ?`, it.LibraryID, e.ID); err != nil {
				return err
			}
		case "dismissed":
			// The book was deleted. It stays deleted unless it has been brought back from the bin.
			var one int
			if s.Store.DB.QueryRow(`SELECT 1 FROM books WHERE id = ? AND user_id = ?`, e.BookID, r.uid).Scan(&one) != nil {
				return nil
			}
			if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET state = 'linked' WHERE id = ?`, e.ID); err != nil {
				return err
			}
		default:
			if e.LibraryID != it.LibraryID {
				if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET library_id = ? WHERE id = ?`, it.LibraryID, e.ID); err != nil {
					return err
				}
			}
		}
		return r.record(e.ID, e.BookID, it)
	}

	// A book is the same book when its ISBN is the same, or its title and first author are. The ISBN only ever adds a
	// match: two different ISBNs do not make two books (one work has editions), and the library holds one book per ISBN, so
	// an ISBN that is already taken is never given a second book.
	var strong, weak *grimShelfBook
	if isbn := grimISBN(it.ISBN); isbn != "" {
		if b, ok := byISBN[isbn]; ok && !taken[b.ID] {
			strong = &b
		}
	}
	cands := byTitle[abs.Normalise(it.Title)]
	for i := range cands {
		c := &cands[i]
		switch abs.Match(it.Title, it.Author(), c.Title, c.Author) {
		case abs.Strong:
			// A book that already has a Grimmory book linked is not joined a second time: two would fight over its file types.
			if strong == nil && !taken[c.ID] {
				strong = c
			}
		case abs.Weak:
			if weak == nil {
				weak = c
			}
		}
	}
	add := func(bookID int64, how string) (int64, error) {
		res, err := s.Store.DB.Exec(`INSERT INTO grimmory_editions (user_id, item_id, library_id, book_id, matched_by) VALUES (?, ?, ?, ?, ?)`,
			r.uid, it.ID, it.LibraryID, bookID, how)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	if strong != nil {
		id, err := add(strong.ID, "strong")
		if err != nil {
			return err
		}
		taken[strong.ID] = true
		r.res.Linked++
		return r.record(id, strong.ID, it)
	}

	lang, _ := trimCap(it.Language, 100)
	req := bookReq{Title: it.Title, Author: it.Author(), Language: lang, PublishedYear: it.Year}
	if req.validate() != "" {
		req.PublishedYear = 0
		if msg := req.validate(); msg != "" {
			return fmt.Errorf("%s", msg)
		}
	}
	bookID, err := s.insertBook(ctx, r.uid, &req, nil)
	if err != nil {
		return err
	}
	how := "created"
	if weak != nil {
		how = "weak"
		r.res.PossibleDuplicates = append(r.res.PossibleDuplicates, it.Title)
		r.logf(jobs.LevelWarn, "%q was made as a new book, but you have a book of that title with no author to compare, so it may be a duplicate", it.Title)
	}
	id, err := add(bookID, how)
	if err != nil {
		return err
	}
	taken[bookID] = true
	byTitle[abs.Normalise(it.Title)] = append(byTitle[abs.Normalise(it.Title)], grimShelfBook{ID: bookID, Title: it.Title, Author: it.Author()})
	r.res.Created++
	return r.record(id, bookID, it)
}

// record keeps what Grimmory says of one book on its edition: its read status and its two ratings, as read and applied to
// nothing (they are what Tippani inherits where the reader has no rating of their own), and the file types it is held in.
func (r *grimRun) record(editionID, bookID int64, it grimmory.Book) error {
	s := r.s
	var rating any
	if it.HasPersonalRating {
		rating = it.PersonalRating
	}
	if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET read_status = ?, personal_rating = ?, rating = ?
		WHERE id = ? AND (read_status IS NOT ? OR personal_rating IS NOT ? OR rating IS NOT ?)`,
		it.ReadStatus, rating, it.Rating, editionID, it.ReadStatus, rating, it.Rating); err != nil {
		return err
	}
	changed, err := s.grimSetFormats(r.uid, editionID, bookID, it.Files)
	if err != nil {
		return err
	}
	if changed {
		r.res.Formats++
	}
	if it.HasMeta {
		changed, err = s.grimSetProviderRatings(r.uid, editionID, bookID, it.ProviderRatings)
		if err != nil {
			return err
		}
		if changed {
			r.res.ProviderRatings++
		}
		// What the list row carries costs no request, so it is put on the book on EVERY run, for every listed book, and not
		// only as the cover requests allow (ADR-0967): the owner's whole Arsène Lupin series showed on two books because the
		// details were filled in a hundred requests a run and the series waited behind the covers.
		set, err := s.grimFreeFill(r.uid, bookID, it)
		if err != nil {
			return err
		}
		if set {
			r.res.SeriesSet++
		}
	}
	return nil
}

// grimBookFill is what Grimmory knows of a book, as the fill takes it.
func grimBookFill(it grimmory.Book) bookFill {
	return bookFill{Author: it.Author(), Description: it.Description, Publisher: it.Publisher,
		Subtitle: it.Subtitle, Series: it.Series, SeriesIndex: it.SeriesIndex, ISBN: it.ISBN, Language: it.Language,
		Narrator: it.Narrator, Year: it.Year, Pages: it.Pages, Genres: it.Genres,
		DateYear: dateYear(it.PublishedDate), MD: grimMonthDay(it.PublishedDate)}
}

// grimFreeFill puts the details a list row carries on a book, each only where the book has none (what is there is the
// reader's or another source's), and says whether it gave the book a series it had none of. It reads nothing from Grimmory.
func (s *Server) grimFreeFill(uid, bookID int64, it grimmory.Book) (seriesSet bool, err error) {
	var before string
	if it.Series != "" {
		if err := s.Store.DB.QueryRow(`SELECT COALESCE(series, '') FROM books WHERE id = ? AND user_id = ?`, bookID, uid).Scan(&before); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return false, nil
			}
			return false, err
		}
	}
	if err := s.fillBook(uid, bookID, grimBookFill(it)); err != nil {
		return false, err
	}
	return it.Series != "" && before == "", nil
}

// grimSetProviderRatings makes the provider ratings recorded for an edition the ones Grimmory's metadata carries now, as a
// set: one it stopped carrying goes away, and it says whether anything changed. An answer that has no metadata object at
// all changes nothing (the caller does not ask), because it cannot be told from a book with no rating, and wrongly clearing
// what a reader sees is worse than keeping it until the next time. They are the provider's opinion (ADR-0963): nothing
// here reads or writes the reader's own rating.
func (s *Server) grimSetProviderRatings(uid, editionID, bookID int64, ratings []grimmory.ProviderRating) (bool, error) {
	type row struct {
		value        float64
		scale, count int
	}
	want := map[string]row{}
	for _, p := range ratings {
		want[p.Provider] = row{p.Value, p.Scale, p.Count}
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT provider, value, scale, rating_count FROM provider_ratings WHERE edition_id = ? AND source = 'grimmory'`, editionID)
	if err != nil {
		return false, err
	}
	have := map[string]row{}
	for rows.Next() {
		var p string
		var r row
		if err := rows.Scan(&p, &r.value, &r.scale, &r.count); err != nil {
			rows.Close()
			return false, err
		}
		have[p] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	changed := false
	for p := range have {
		if _, keep := want[p]; !keep {
			if _, err := tx.Exec(`DELETE FROM provider_ratings WHERE edition_id = ? AND provider = ? AND source = 'grimmory'`, editionID, p); err != nil {
				return false, err
			}
			changed = true
		}
	}
	for p, w := range want {
		if h, ok := have[p]; ok && h == w {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO provider_ratings (user_id, edition_id, book_id, provider, value, scale, rating_count, source)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'grimmory')
			ON CONFLICT(book_id, provider, source) DO UPDATE SET user_id = excluded.user_id, edition_id = excluded.edition_id,
			  value = excluded.value, scale = excluded.scale, rating_count = excluded.rating_count`,
			uid, editionID, bookID, p, w.value, w.scale, w.count); err != nil {
			return false, err
		}
		changed = true
	}
	return changed, tx.Commit()
}

// grimSetFormats makes the formats recorded for an edition the ones Grimmory lists now, and says whether anything
// changed. A book that lists no file at all changes nothing: an answer that leaves its files out cannot be told from a book
// with none, and wrongly clearing what a reader sees as a file type is worse than keeping it until the next time.
func (s *Server) grimSetFormats(uid, editionID, bookID int64, files []grimmory.File) (bool, error) {
	if len(files) == 0 {
		return false, nil
	}
	type key struct{ format, ext string }
	want := map[key]grimmory.File{}
	for _, f := range files {
		want[key{f.Format, f.Extension}] = f
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id, format, extension FROM grimmory_formats WHERE edition_id = ?`, editionID)
	if err != nil {
		return false, err
	}
	have := map[key]int64{}
	for rows.Next() {
		var id int64
		var k key
		if err := rows.Scan(&id, &k.format, &k.ext); err != nil {
			rows.Close()
			return false, err
		}
		have[k] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	changed := false
	for k, id := range have {
		if _, keep := want[k]; !keep {
			if _, err := tx.Exec(`DELETE FROM grimmory_formats WHERE id = ?`, id); err != nil {
				return false, err
			}
			changed = true
		}
	}
	for k, f := range want {
		if _, ok := have[k]; ok {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO grimmory_formats (user_id, edition_id, book_id, format, extension, size_kb, source)
			VALUES (?, ?, ?, ?, ?, ?, 'grimmory')`, uid, editionID, bookID, k.format, k.ext, f.SizeKB); err != nil {
			return false, err
		}
		changed = true
	}
	return changed, tx.Commit()
}

// fill puts Grimmory's cover and details on the books that lack them, never over what a book has. A field that is there
// already is the reader's or another source's, and stays. What the list carried costs nothing; a cover, or the details of a
// book whose list row had none, is a request, and at most grimFillPerRun of those are made a run. Each book is looked at
// once, so one Grimmory has no cover for is not asked again at every press.
func (r *grimRun) fill(ctx context.Context) error {
	s := r.s
	rows, err := s.Store.DB.Query(`SELECT e.id, e.item_id, e.book_id FROM grimmory_editions e
		JOIN books b ON b.id = e.book_id AND b.user_id = e.user_id
		WHERE e.user_id = ? AND e.state = 'linked' AND e.filled = 0 ORDER BY e.id`, r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	type todo struct {
		edition, book int64
		item          string
	}
	var work []todo
	for rows.Next() {
		var t todo
		if err := rows.Scan(&t.edition, &t.item, &t.book); err != nil {
			rows.Close()
			return err
		}
		work = append(work, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	budget := grimFillPerRun
	for i, t := range work {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		it, ok := r.listed[t.item]
		if !ok {
			continue // not listed this run (another library): left for a run that lists it
		}
		done, err := r.fillOne(ctx, t.edition, t.book, it, &budget)
		switch {
		case err != nil && grimFatal(err):
			return err
		case err != nil:
			r.res.Failed++
			r.logf(jobs.LevelWarn, "details for %q could not be filled in: %s", it.Title, grimWords(err))
			continue
		case done:
			if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET filled = 1 WHERE id = ?`, t.edition); err != nil {
				return err
			}
		}
		r.progress(i+1, len(work))
		if budget <= 0 {
			r.logf(jobs.LevelInfo, "the cover and detail requests for this run are used up; press Sync again for the rest")
			return nil
		}
	}
	return nil
}

// fillOne returns false, with no error, when the book was deleted while the run was going or the run's request budget ran
// out before its turn.
func (r *grimRun) fillOne(ctx context.Context, editionID, bookID int64, it grimmory.Book, budget *int) (bool, error) {
	s := r.s
	var cover string
	err := s.Store.DB.QueryRow(`SELECT COALESCE(cover_path, '') FROM books WHERE id = ? AND user_id = ?`, bookID, r.uid).Scan(&cover)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	needsDetail := !it.HasMeta
	needs := 0
	if needsDetail {
		needs++
	}
	if cover == "" {
		needs++
	}
	if needs > *budget {
		return false, nil
	}
	if needsDetail {
		*budget--
		d, err := r.cl.Book(ctx, it.ID)
		if err != nil {
			return false, err
		}
		d.LibraryID = it.LibraryID
		it = d
		if err := r.record(editionID, bookID, it); err != nil {
			return false, err
		}
	}
	if err := s.fillBook(r.uid, bookID, grimBookFill(it)); err != nil {
		return false, err
	}
	r.res.Details++
	if cover == "" {
		*budget--
		data, err := r.cl.Cover(ctx, it)
		if err != nil {
			return false, err
		}
		if len(data) > 0 {
			name, serr := metadata.StoreImage(data, s.coversDir())
			if serr != nil {
				// Not a picture the library accepts (too small, not an image): the book has no usable cover.
				r.logf(jobs.LevelWarn, "the cover of %q was not kept: %v", it.Title, serr)
			} else {
				res, err := s.Store.DB.Exec(`UPDATE books SET cover_path = ?, updated_at = datetime('now')
					WHERE id = ? AND user_id = ? AND (cover_path IS NULL OR cover_path = '')`, name, bookID, r.uid)
				if err != nil {
					s.removeCoverFile(name)
					return false, err
				}
				if n, _ := res.RowsAffected(); n == 0 {
					s.removeCoverFile(name) // the book got one while this was fetched
				} else {
					r.res.Covers++
				}
			}
		}
	}
	return true, nil
}

// grimHas says whether libs holds id; a small helper the handlers share.
func grimHas(libs []string, id string) bool { return slices.Contains(libs, id) }
