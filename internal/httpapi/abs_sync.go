package httpapi

// The Audiobookshelf integration (ADR-0937): the server signs in to a reader's own ABS, makes a book of every item in
// the libraries the reader chose, fills in covers and details, and keeps listening progress the same both ways.
//
// This file is the connection, the mirror and the cover and detail fill. abs_progress.go is the progress sync,
// abs_handlers.go the routes and abs_schedule.go the 15-minute run. internal/abs is the client; nothing there knows
// Tippani's library.
//
// One run is one job of kind abs.sync, so it is in Settings > Jobs with a log, runs one at a time, and honours
// TIPPANI_OFFLINE at the gate like every other outward call.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"tippani/internal/abs"
	"tippani/internal/jobs"
	"tippani/internal/metadata"
	"tippani/internal/store"
)

const (
	absSyncKind = "abs.sync"
	// absPageSize is the items asked for at a time. The list is minified, so a page is small.
	absPageSize = 100
	// absFillPerRun bounds the covers and details fetched in one run, so a first sync of a large library does not hold
	// the queue (one job at a time for the whole server) for an hour. The rest are filled by the next runs.
	absFillPerRun = 100
)

// absConn is a reader's connection to an Audiobookshelf.
type absConn struct {
	UserID      int64
	Address     string
	Username    string
	ABSUserID   string
	Access      string
	Refresh     string
	Libraries   []string
	NeedsLogin  bool
	LastRunAt   string
	LastOutcome string
	LastMessage string
}

// absConnOf reads a reader's connection, or nil when they have none.
func (s *Server) absConnOf(uid int64) (*absConn, error) {
	c := &absConn{UserID: uid}
	var libs string
	var needs int
	err := s.Store.DB.QueryRow(`SELECT address, username, abs_user_id, access_token, refresh_token, libraries, needs_login,
		last_run_at, last_outcome, last_message FROM abs_connections WHERE user_id = ?`, uid).
		Scan(&c.Address, &c.Username, &c.ABSUserID, &c.Access, &c.Refresh, &libs, &needs, &c.LastRunAt, &c.LastOutcome, &c.LastMessage)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.NeedsLogin = needs != 0
	if json.Unmarshal([]byte(libs), &c.Libraries) != nil {
		c.Libraries = nil
	}
	return c, nil
}

// absSaveTokens keeps a token pair as it rotates. The client calls it before the call that needed the new pair goes on.
//
// It writes only over the pair the client last held (`was`): a reader who signed in again while a run was going has
// stored a newer pair, and the old client's refresh must not put its own over it.
func (s *Server) absSaveTokens(uid int64, was string, t abs.Tokens) error {
	res, err := s.Store.DB.Exec(`UPDATE abs_connections SET access_token = ?, refresh_token = ?, needs_login = 0,
		abs_user_id = CASE WHEN ? <> '' THEN ? ELSE abs_user_id END WHERE user_id = ? AND refresh_token = ?`,
		t.Access, t.Refresh, t.UserID, t.UserID, uid, was)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("the sign-in was replaced while this ran")
	}
	return nil
}

// absClientFor is the client for a reader's connection. One client per connection, kept between calls: ABS refresh
// tokens rotate, so two clients of one connection (a sync and a library listing at once) would spend the same refresh
// token twice and sign the reader out. The kept one is dropped when the stored pair is not the one it holds, which is
// after a restore or a reconnect.
func (s *Server) absClientFor(c *absConn) *abs.Client {
	s.absMu.Lock()
	defer s.absMu.Unlock()
	if have, ok := s.absClients[c.UserID]; ok {
		if t := have.Tokens(); t != nil && t.Refresh == c.Refresh && have.Base() == c.Address {
			return have
		}
	}
	cl := abs.New(c.Address, s.absHTTP, &abs.Tokens{Access: c.Access, Refresh: c.Refresh, UserID: c.ABSUserID, Username: c.Username})
	uid := c.UserID
	var heldMu sync.Mutex
	held := c.Refresh
	cl.OnTokens = func(t abs.Tokens) error {
		heldMu.Lock()
		defer heldMu.Unlock()
		if err := s.absSaveTokens(uid, held, t); err != nil {
			return err
		}
		held = t.Refresh
		return nil
	}
	if s.absClients == nil {
		s.absClients = map[int64]*abs.Client{}
	}
	s.absClients[uid] = cl
	return cl
}

func (s *Server) absForget(uid int64) {
	s.absMu.Lock()
	defer s.absMu.Unlock()
	delete(s.absClients, uid)
}

// absNeedsLogin marks a connection whose pair ABS refused: nothing more is tried until the reader connects again.
func (s *Server) absNeedsLogin(uid int64) {
	_, _ = s.Store.DB.Exec(`UPDATE abs_connections SET needs_login = 1 WHERE user_id = ?`, uid)
}

// absBegin claims the reader's sync. A second claim while one is running fails, which is how a manual run and the
// scheduled one never overlap even when the queue's own duplicate check did not see both.
func (s *Server) absBegin(uid int64) bool {
	s.absMu.Lock()
	defer s.absMu.Unlock()
	if s.absRunning == nil {
		s.absRunning = map[int64]bool{}
	}
	if s.absRunning[uid] {
		return false
	}
	s.absRunning[uid] = true
	return true
}

func (s *Server) absEnd(uid int64) {
	s.absMu.Lock()
	defer s.absMu.Unlock()
	delete(s.absRunning, uid)
}

// absResult is what one sync did.
type absResult struct {
	Created            int      `json:"created"`
	Linked             int      `json:"linked"`
	Already            int      `json:"already"`
	Missing            int      `json:"missing"`
	Covers             int      `json:"covers"`
	Details            int      `json:"details"`
	ToShelf            int      `json:"to_shelf"`
	ToABS              int      `json:"to_abs"`
	Failed             int      `json:"failed"`
	Stopped            bool     `json:"stopped"`
	PossibleDuplicates []string `json:"possible_duplicates"`
}

func (r absResult) summary() string {
	parts := []string{fmt.Sprintf("%d books made, %d joined to books you had, %d missing from Audiobookshelf", r.Created, r.Linked, r.Missing)}
	parts = append(parts, fmt.Sprintf("%d covers and %d sets of details filled in", r.Covers, r.Details))
	parts = append(parts, fmt.Sprintf("progress: %d to your shelf, %d to Audiobookshelf", r.ToShelf, r.ToABS))
	if r.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%d could not be done", r.Failed))
	}
	return strings.Join(parts, "; ")
}

// absRun is what one run needs besides the server: where to log, how to know it was told to stop, and how to report
// progress. A job supplies all three; the tests of the pieces supply their own.
type absRun struct {
	s        *Server
	uid      int64
	cl       *abs.Client
	logf     func(level, format string, args ...any)
	stopping func() bool
	progress func(done, total int)
	res      absResult
}

// fatal says a failure stops the whole run: every later call would fail the same way.
func fatal(err error) bool {
	switch abs.KindOf(err) {
	case abs.Unauthorised, abs.Offline, abs.Network, abs.Timeout, abs.RateLimited:
		return true
	}
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// runABSSync is the abs.sync job.
func runABSSync(s *Server, ctx context.Context, j *jobs.Job) error {
	uid := j.Owner().UserID
	if !s.absBegin(uid) {
		return errors.New("a sync of Audiobookshelf is already running for this account")
	}
	defer s.absEnd(uid)
	j.Subject("Audiobookshelf")
	r := &absRun{s: s, uid: uid, logf: j.Log, stopping: func() bool { s.Store.GiveWay(); return j.Stopping() }, progress: j.Progress}
	err := r.run(ctx)
	if serr := j.SetResult(r.res); serr != nil {
		j.Log(jobs.LevelWarn, "the result could not be kept: %v", serr)
	}
	return err
}

// run does one sync: mirror, fill, progress. A failure of the list stops everything before any item is marked missing,
// because a list that could not be read says nothing about what is gone.
func (r *absRun) run(ctx context.Context) (err error) {
	s := r.s
	conn, err := s.absConnOf(r.uid)
	switch {
	case err != nil:
		return fmt.Errorf("the connection could not be read: %w", err)
	case conn == nil:
		return errors.New("Audiobookshelf is not connected")
	case conn.NeedsLogin:
		return errors.New(abs.Words(&abs.Error{Kind: abs.Unauthorised}))
	case len(conn.Libraries) == 0:
		return errors.New("no Audiobookshelf library is chosen yet")
	}
	r.cl = s.absClientFor(conn)

	defer func() {
		outcome, msg := "ok", r.res.summary()
		if r.res.Stopped {
			msg = "Stopped. " + msg
		}
		if err != nil {
			outcome, msg = "failed", absWords(err)
			if abs.KindOf(err) == abs.Unauthorised {
				s.absNeedsLogin(r.uid)
			}
		}
		_, _ = s.Store.DB.Exec(`UPDATE abs_connections SET last_run_at = ?, last_outcome = ?, last_message = ? WHERE user_id = ?`,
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
	if err = r.fill(ctx); err != nil {
		return err
	}
	if r.stopping() {
		r.res.Stopped = true
		return nil
	}
	return r.syncProgress(ctx)
}

// absWords is err for a reader: Audiobookshelf's own failures in plain words, anything else as it reads.
func absWords(err error) string {
	if abs.KindOf(err) != 0 {
		return abs.Words(err)
	}
	return err.Error()
}

func hostOf(address string) string {
	a := strings.TrimPrefix(strings.TrimPrefix(address, "https://"), "http://")
	return strings.TrimRight(a, "/")
}

// absEdition is an ABS item linked to a book.
type absEdition struct {
	ID         int64
	ItemID     string
	LibraryID  string
	BookID     int64
	MatchedBy  string
	State      string
	HasBase    bool
	BaseStatus string
	BaseProg   int
	Filled     bool
}

func (s *Server) absEditions(uid int64) ([]absEdition, error) {
	rows, err := s.Store.DB.Query(`SELECT id, item_id, library_id, book_id, matched_by, state, has_base, base_status, base_progress, filled
		FROM abs_editions WHERE user_id = ? ORDER BY id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []absEdition
	for rows.Next() {
		var e absEdition
		var hb, f int
		if err := rows.Scan(&e.ID, &e.ItemID, &e.LibraryID, &e.BookID, &e.MatchedBy, &e.State, &hb, &e.BaseStatus, &e.BaseProg, &f); err != nil {
			return nil, err
		}
		e.HasBase, e.Filled = hb != 0, f != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

type absShelfBook struct {
	ID            int64
	Title, Author string
}

// mirror makes a book of every item in the chosen libraries that has none, joins an item to a book that is the same
// book, and marks what ABS no longer lists as missing. The book and its quotes stay: a missing item is the audiobook
// gone from ABS, not the book gone from the shelf.
func (r *absRun) mirror(ctx context.Context, libraryIDs []string) error {
	s := r.s
	known := map[string]absEdition{}
	taken := map[int64]bool{}
	editions, err := s.absEditions(r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for _, e := range editions {
		known[e.ItemID] = e
		// Only a live link holds its book: a missing edition (another server, or ids ABS issued again) must not
		// keep its book from being joined to the item that took its place.
		if e.State == "linked" {
			taken[e.BookID] = true
		}
	}

	byTitle := map[string][]absShelfBook{}
	rows, err := s.Store.DB.Query(`SELECT id, title, COALESCE(author, '') FROM books WHERE user_id = ?`, r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	for rows.Next() {
		var b absShelfBook
		if err := rows.Scan(&b.ID, &b.Title, &b.Author); err != nil {
			rows.Close()
			return fmt.Errorf("the library could not be read: %w", err)
		}
		byTitle[abs.Normalise(b.Title)] = append(byTitle[abs.Normalise(b.Title)], b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}

	seen := map[string]bool{}
	seenCount := 0
	for _, lib := range libraryIDs {
		for page := 0; ; page++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			if r.stopping() {
				r.res.Stopped = true
				return nil
			}
			p, err := r.cl.Items(ctx, lib, page, absPageSize)
			if abs.KindOf(err) == abs.NotFound {
				// A library deleted in ABS lists nothing; its items become missing below.
				r.logf(jobs.LevelWarn, "library %s is no longer on Audiobookshelf, so it was skipped", lib)
				break
			}
			if err != nil {
				return err
			}
			for _, it := range p.Books {
				// An item listed twice in one run (a library changing under it) is one item.
				if seen[it.ID] {
					continue
				}
				seen[it.ID] = true
				seenCount++
				r.s.Store.GiveWay()
				if err := r.mirrorItem(ctx, it, known, taken, byTitle); err != nil {
					if fatal(err) {
						return err
					}
					r.res.Failed++
					r.logf(jobs.LevelWarn, "%q was not mirrored: %s", it.Title, absWords(err))
				}
			}
			r.progress(seenCount, 0)
			if len(p.Books) == 0 || (page+1)*absPageSize >= p.Total {
				break
			}
		}
	}

	for _, e := range known {
		if seen[e.ItemID] || e.State != "linked" {
			continue
		}
		if _, err := s.Store.DB.Exec(`UPDATE abs_editions SET state = 'missing' WHERE id = ?`, e.ID); err != nil {
			return fmt.Errorf("an item could not be marked missing: %w", err)
		}
		r.res.Missing++
	}
	if r.res.Missing > 0 {
		r.logf(jobs.LevelInfo, "%d item(s) are no longer on Audiobookshelf; their books and quotes stay", r.res.Missing)
	}
	return nil
}

func (r *absRun) mirrorItem(ctx context.Context, it abs.Book, known map[string]absEdition, taken map[int64]bool, byTitle map[string][]absShelfBook) error {
	s := r.s
	if e, ok := known[it.ID]; ok {
		r.res.Already++
		switch e.State {
		case "missing":
			_, err := s.Store.DB.Exec(`UPDATE abs_editions SET state = 'linked', library_id = ? WHERE id = ?`, it.LibraryID, e.ID)
			return err
		case "dismissed":
			// The book was deleted. It stays deleted unless it has been brought back from the bin.
			var one int
			if s.Store.DB.QueryRow(`SELECT 1 FROM books WHERE id = ? AND user_id = ?`, e.BookID, r.uid).Scan(&one) == nil {
				_, err := s.Store.DB.Exec(`UPDATE abs_editions SET state = 'linked' WHERE id = ?`, e.ID)
				return err
			}
		default:
			if e.LibraryID != it.LibraryID {
				_, err := s.Store.DB.Exec(`UPDATE abs_editions SET library_id = ? WHERE id = ?`, it.LibraryID, e.ID)
				return err
			}
		}
		return nil
	}

	var strong, weak *absShelfBook
	cands := byTitle[abs.Normalise(it.Title)]
	for i := range cands {
		c := &cands[i]
		switch abs.Match(it.Title, it.Author, c.Title, c.Author) {
		case abs.Strong:
			// A book that already has an audiobook linked is not joined a second time: two items on one book would
			// fight over its audiobook state.
			if strong == nil && !taken[c.ID] {
				strong = c
			}
		case abs.Weak:
			if weak == nil {
				weak = c
			}
		}
	}
	add := func(bookID int64, how string) error {
		_, err := s.Store.DB.Exec(`INSERT INTO abs_editions (user_id, item_id, library_id, book_id, matched_by) VALUES (?, ?, ?, ?, ?)`,
			r.uid, it.ID, it.LibraryID, bookID, how)
		return err
	}
	if strong != nil {
		if err := add(strong.ID, "strong"); err != nil {
			return err
		}
		taken[strong.ID] = true
		r.res.Linked++
		return nil
	}

	req := bookReq{Title: it.Title, Author: it.Author, Language: it.Language, PublishedYear: it.Year}
	if req.validate() != "" {
		req.PublishedYear = 0
		if msg := req.validate(); msg != "" {
			return fmt.Errorf("%s", msg)
		}
	}
	id, err := s.insertBook(ctx, r.uid, &req, nil)
	if err != nil {
		return err
	}
	how := "created"
	if weak != nil {
		how = "weak"
		r.res.PossibleDuplicates = append(r.res.PossibleDuplicates, it.Title)
		r.logf(jobs.LevelWarn, "%q was made as a new book, but you have a book of that title with no author to compare, so it may be a duplicate", it.Title)
	}
	if err := add(id, how); err != nil {
		return err
	}
	taken[id] = true
	byTitle[abs.Normalise(it.Title)] = append(byTitle[abs.Normalise(it.Title)], absShelfBook{ID: id, Title: it.Title, Author: it.Author})
	r.res.Created++
	return nil
}

// fill puts ABS's cover and details on the books that lack them, never over what a book has. A cover or a field that is
// there already is the reader's or another source's, and stays. At most absFillPerRun books a run; each book is looked at
// once, so one ABS has no cover for is not asked again every fifteen minutes.
func (r *absRun) fill(ctx context.Context) error {
	s := r.s
	rows, err := s.Store.DB.Query(`SELECT e.id, e.item_id, e.book_id FROM abs_editions e
		JOIN books b ON b.id = e.book_id AND b.user_id = e.user_id
		WHERE e.user_id = ? AND e.state = 'linked' AND e.filled = 0 ORDER BY e.id LIMIT ?`, r.uid, absFillPerRun)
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
	for i, t := range work {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		ok, err := r.fillOne(ctx, t.item, t.book)
		switch {
		case err != nil && fatal(err):
			return err
		case err != nil:
			r.res.Failed++
			r.logf(jobs.LevelWarn, "details for item %s could not be filled in: %s", t.item, absWords(err))
			continue
		case ok:
			if _, err := s.Store.DB.Exec(`UPDATE abs_editions SET filled = 1 WHERE id = ?`, t.edition); err != nil {
				return err
			}
		}
		r.progress(i+1, len(work))
	}
	return nil
}

// fillOne returns false, with no error, for a book that was deleted while the run was going.
func (r *absRun) fillOne(ctx context.Context, item string, bookID int64) (bool, error) {
	s := r.s
	var cover, desc, publisher, subtitle, isbn, series string
	var genres, narrators int
	err := s.Store.DB.QueryRow(`SELECT COALESCE(cover_path, ''), COALESCE(description, ''), publisher, subtitle, COALESCE(isbn, ''),
		COALESCE(series, ''), (SELECT count(*) FROM book_genres WHERE book_id = b.id),
		(SELECT count(*) FROM work_cast WHERE user_id = b.user_id AND kind = 'book' AND work_id = b.id
		   AND origin <> 'removed' AND lower(character) LIKE 'narrator%')
		FROM books b WHERE id = ? AND user_id = ?`, bookID, r.uid).
		Scan(&cover, &desc, &publisher, &subtitle, &isbn, &series, &genres, &narrators)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if desc == "" || publisher == "" || subtitle == "" || isbn == "" || series == "" || genres == 0 || narrators == 0 {
		d, err := r.cl.Item(ctx, item)
		if err != nil {
			return false, err
		}
		if err := s.absApplyDetails(r.uid, bookID, d); err != nil {
			return false, err
		}
		r.res.Details++
	}
	if cover == "" {
		data, err := r.cl.Cover(ctx, item)
		if err != nil {
			return false, err
		}
		if len(data) > 0 {
			name, serr := metadata.StoreImage(data, s.coversDir())
			if serr != nil {
				// Not a picture the library accepts (too small, not an image): the item has no usable cover.
				r.logf(jobs.LevelWarn, "the cover of item %s was not kept: %v", item, serr)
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

// absApplyDetails writes ABS's details onto a book, each only where the book has none (fillBook).
func (s *Server) absApplyDetails(uid, bookID int64, d abs.Detail) error {
	return s.fillBook(uid, bookID, bookFill{Description: d.Description, Publisher: d.Publisher, Subtitle: d.Subtitle,
		Series: d.Series, SeriesIndex: d.SeriesIndex, ISBN: d.ISBN, Genres: d.Genres, Narrator: d.Narrator,
		// ABS's publishedDate, only where it agrees with its own publishedYear.
		DateYear: d.Year, MD: metadata.MonthDay(d.PublishedDate, d.Year)})
}

// bookFill is what a source (Audiobookshelf, Grimmory) knows about a book, to be put on it wherever the book has
// nothing. A field a source does not know is left zero and changes nothing.
type bookFill struct {
	Author, Description, Publisher, Subtitle, Series string
	SeriesIndex                                      float64
	ISBN, Language, Narrator                         string
	Year, Pages                                      int
	Genres                                           []string
	// The source's month and day ("MM" | "MM-DD") and the year they belong to,
	// written only where the book keeps that year (fillWorkDate).
	DateYear int
	MD       string
}

// fillBook writes a source's details onto a book, each only where the book has none: what is there is the reader's or
// another source's, and stays. ISBN is the one with a rule of its own: it is kept only if it is a valid ISBN and no
// other book of the reader's has it, because the library holds one book per ISBN.
func (s *Server) fillBook(uid, bookID int64, d bookFill) error {
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if d.Description != "" {
		if _, err := tx.Exec(`UPDATE books SET description = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND (description IS NULL OR description = '')`, d.Description, bookID, uid); err != nil {
			return err
		}
	}
	if pub, ok := trimCap(d.Publisher, 200); ok && pub != "" {
		if _, err := tx.Exec(`UPDATE books SET publisher = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND publisher = ''`, pub, bookID, uid); err != nil {
			return err
		}
	}
	if sub, ok := trimCap(d.Subtitle, 500); ok && sub != "" {
		if _, err := tx.Exec(`UPDATE books SET subtitle = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND subtitle = ''`, sub, bookID, uid); err != nil {
			return err
		}
	}
	if d.Series != "" {
		if _, err := tx.Exec(`UPDATE books SET series = ?, series_index = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND (series IS NULL OR series = '')`, d.Series, nullableFloat(d.SeriesIndex), bookID, uid); err != nil {
			return err
		}
	}
	if d.ISBN != "" && metadata.ISBNProblem(d.ISBN) == "" {
		isbn := metadata.NormalizeISBN(d.ISBN)
		if _, err := tx.Exec(`UPDATE books SET isbn = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND isbn IS NULL
			  AND NOT EXISTS (SELECT 1 FROM books o WHERE o.user_id = ? AND o.isbn = ?)`, isbn, bookID, uid, uid, isbn); err != nil {
			return err
		}
	}
	var have int
	if err := tx.QueryRow(`SELECT count(*) FROM book_genres WHERE book_id = ?`, bookID).Scan(&have); err != nil {
		return err
	}
	if have == 0 && len(d.Genres) > 0 {
		if err := setGenres(tx, "book", uid, bookID, d.Genres); err != nil {
			return err
		}
	}
	if d.Narrator != "" {
		name, ok := trimCap("Narrator: "+d.Narrator, maxCastName)
		var narrators int
		if err := tx.QueryRow(`SELECT count(*) FROM work_cast WHERE user_id = ? AND kind = 'book' AND work_id = ?
			AND origin <> ? AND lower(character) LIKE 'narrator%'`, uid, bookID, castRemoved).Scan(&narrators); err != nil {
			return err
		}
		if ok && narrators == 0 {
			var billing int
			if err := tx.QueryRow(`SELECT COALESCE(MAX(billing), -1) + 1 FROM work_cast WHERE kind = 'book' AND work_id = ?`, bookID).Scan(&billing); err != nil {
				return err
			}
			// OR IGNORE: a removed row of the same name is the reader's deletion and is not brought back.
			res, err := tx.Exec(`INSERT OR IGNORE INTO work_cast (user_id, kind, work_id, character, character_key, actor, actor_key, billing, origin)
				VALUES (?, 'book', ?, ?, ?, '', '', ?, ?)`, uid, bookID, name, store.CastKey(name), billing, castReader)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				id, _ := res.LastInsertId()
				if err := store.LinkCastRow(tx, uid, id); err != nil {
					return err
				}
			}
		}
	}
	// The fields only some sources know (Audiobookshelf gives none of them here), each only where the book has nothing.
	if a, ok := trimCap(d.Author, 500); ok && a != "" {
		if _, err := tx.Exec(`UPDATE books SET author = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND (author IS NULL OR author = '')`, a, bookID, uid); err != nil {
			return err
		}
	}
	if lang, ok := trimCap(d.Language, 100); ok && lang != "" {
		if _, err := tx.Exec(`UPDATE books SET language = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND language = ''`, lang, bookID, uid); err != nil {
			return err
		}
	}
	if d.Year > 0 && validYear(d.Year) {
		if _, err := tx.Exec(`UPDATE books SET published_year = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND (published_year IS NULL OR published_year = 0)`, d.Year, bookID, uid); err != nil {
			return err
		}
	}
	if _, err := fillWorkDate(tx, uid, "book", bookID, d.DateYear, d.MD); err != nil {
		return err
	}
	if d.Pages > 0 {
		if _, err := tx.Exec(`UPDATE books SET pages = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ? AND pages = 0`, d.Pages, bookID, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}
