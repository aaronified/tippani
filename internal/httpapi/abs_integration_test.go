package httpapi

// THE AUDIOBOOKSHELF INTEGRATION, as a reader uses it through the API (ADR-0937): connect, choose a library, sync, and
// see books with covers and details, progress that meets in the middle, a removed item marked missing, a disconnect that
// keeps the books, and offline mode that refuses.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the addresses under /integrations/abs and the
// JSON fields they answer, the book routes it checks the result through, and absfake, an Audiobookshelf in memory on a
// real loopback port (so the client's real transport runs). Two exceptions, both because no request can show the thing:
// the tokens kept in abs_connections.refresh_token (the API never returns them, on purpose, so the only way to ask
// "was the rotated pair kept" is the row), and the bytes of the database files (to ask "was the password kept").
// Every case is a sentence a reader would say, and every decisive one was mutation-checked, which the commit names.

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"tippani/internal/abs/absfake"
)

const absPassword = "correct horse battery staple"

type absWorld struct {
	t   *testing.T
	srv *Server
	fk  *absfake.Server
	c   *testClient
}

func newABSWorld(t *testing.T) *absWorld {
	t.Helper()
	srv := newTestServer(t)
	fk := absfake.New()
	t.Cleanup(fk.Close)
	fk.Password = absPassword
	return &absWorld{t: t, srv: srv, fk: fk, c: signupAdmin(t, srv.Handler())}
}

type absStatusOut struct {
	Connected   bool     `json:"connected"`
	Offline     bool     `json:"offline"`
	Address     string   `json:"address"`
	Username    string   `json:"username"`
	NeedsLogin  bool     `json:"needs_login"`
	Libraries   []string `json:"libraries"`
	LastOutcome string   `json:"last_outcome"`
	LastMessage string   `json:"last_message"`
	Linked      int      `json:"linked"`
	Missing     int      `json:"missing"`
	Syncing     bool     `json:"syncing"`
}

func (w *absWorld) connectAs(c *testClient) *testClient {
	w.t.Helper()
	c.mustDo("PUT", "/integrations/abs", map[string]any{"address": w.fk.URL, "username": "test", "password": absPassword}, http.StatusOK)
	return c
}

// connect signs in and chooses the one library of books.
func (w *absWorld) connect() {
	w.t.Helper()
	w.connectAs(w.c)
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-1"}}, http.StatusOK)
}

func (w *absWorld) status() absStatusOut {
	w.t.Helper()
	return decode[absStatusOut](w.t, w.c.mustDo("GET", "/integrations/abs", nil, http.StatusOK))
}

type absReadOut struct {
	Format     string `json:"format"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	Outcome    string `json:"outcome"`
}

type absBookOut struct {
	ID            int64        `json:"id"`
	Title         string       `json:"title"`
	Author        string       `json:"author"`
	Description   string       `json:"description"`
	Publisher     string       `json:"publisher"`
	ISBN          string       `json:"isbn"`
	Series        string       `json:"series"`
	SeriesIndex   float64      `json:"series_index"`
	CoverPath     string       `json:"cover_path"`
	Genres        []string     `json:"genres"`
	Language      string       `json:"language"`
	PublishedYear int          `json:"published_year"`
	AudioStatus   string       `json:"audio_status"`
	AudioProgress int          `json:"audio_progress"`
	Reads         []absReadOut `json:"reads"`
}

// books is every book the reader has, in full, by title.
func (w *absWorld) books() map[string]absBookOut {
	w.t.Helper()
	list := decode[struct {
		Books []struct {
			ID int64 `json:"id"`
		} `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	out := map[string]absBookOut{}
	for _, b := range list.Books {
		d := decode[absBookOut](w.t, w.c.mustDo("GET", "/books/"+itoa(b.ID), nil, http.StatusOK))
		out[d.Title] = d
	}
	return out
}

// sync presses Sync now and waits for the job, which must succeed.
func (w *absWorld) sync() wireJob { return w.syncAs(w.c) }

func (w *absWorld) syncAs(c *testClient) wireJob {
	w.t.Helper()
	out := decode[struct {
		JobID int64 `json:"job_id"`
	}](w.t, c.mustDo("POST", "/integrations/abs/sync", nil, http.StatusAccepted))
	j := c.jobEnded(out.JobID)
	if j.State != "succeeded" {
		w.t.Fatalf("the sync ended %s: %s (log %v)", j.State, j.Error, logOf(w.t, c, j.ID))
	}
	return j
}

func (w *absWorld) bookCount() int {
	w.t.Helper()
	return len(decode[struct {
		Books []struct{} `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK)).Books)
}

func (w *absWorld) setShelf(id int64, body map[string]any) {
	w.t.Helper()
	body["format"] = "audio"
	w.c.mustDo("PUT", "/books/"+itoa(id)+"/status", body, http.StatusOK)
}

func (w *absWorld) addSapiens() {
	w.fk.Add(absfake.Item{ID: "li-1", Title: "Sapiens", Author: "Yuval Noah Harari", Narrator: "Derek Perkins", Year: "2015",
		ISBN: "9780062316097", Description: "A brief history of humankind.", Publisher: "Harper", Genres: []string{"history", "science"},
		Series: "Human Cycle #1"})
}

func (w *absWorld) addDune() {
	w.fk.Add(absfake.Item{ID: "li-2", Title: "Dune", Author: "Frank Herbert", Year: "1965", Duration: 7200})
}

func TestIConnectWithMyPasswordAndTheServerNeverKeepsIt(t *testing.T) {
	w := newABSWorld(t)

	// A wrong password is told plainly, is not a Tippani sign-out, and is one attempt on Audiobookshelf.
	rec := w.c.do("PUT", "/integrations/abs", map[string]any{"address": w.fk.URL, "username": "test", "password": "nope"})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "did not accept the sign-in") {
		t.Fatalf("wrong password: %d %s", rec.Code, rec.Body)
	}
	if w.fk.Logins != 1 {
		t.Fatalf("a wrong password made %d login attempts, want exactly one", w.fk.Logins)
	}
	if w.status().Connected {
		t.Fatal("a failed sign-in left a connection")
	}

	w.connectAs(w.c)
	st := w.status()
	if !st.Connected || st.Username != "test" || st.Address != w.fk.URL || len(st.Libraries) != 0 {
		t.Fatalf("status after connecting: %+v", st)
	}

	for _, f := range mustGlob(t, filepath.Join(w.srv.DataDir, "test.db*")) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), absPassword) {
			t.Fatalf("the password was written to %s", filepath.Base(f))
		}
	}
}

func mustGlob(t *testing.T, pattern string) []string {
	t.Helper()
	m, err := filepath.Glob(pattern)
	if err != nil || len(m) == 0 {
		t.Fatalf("no files match %s: %v", pattern, err)
	}
	return m
}

func TestAnAddressThatIsNotASafeServerIsRefusedBeforeAPasswordIsSent(t *testing.T) {
	w := newABSWorld(t)
	for _, addr := range []string{"", "ftp://example.org", "http://example.org"} {
		rec := w.c.do("PUT", "/integrations/abs", map[string]any{"address": addr, "username": "test", "password": absPassword})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: %d %s", addr, rec.Code, rec.Body)
		}
	}
	if w.fk.Logins != 0 || len(w.fk.Calls) != 0 {
		t.Fatalf("something reached the server: %v", w.fk.Calls)
	}
	// A server that is not Audiobookshelf is said so, not signed in to.
	w.fk.IsABS = false
	rec := w.c.do("PUT", "/integrations/abs", map[string]any{"address": w.fk.URL, "username": "test", "password": absPassword})
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "did not answer the way Audiobookshelf does") || w.fk.Logins != 0 {
		t.Fatalf("not an Audiobookshelf: %d %s, %d logins", rec.Code, rec.Body, w.fk.Logins)
	}
}

func TestIChooseALibraryFromTheOnesAudiobookshelfHas(t *testing.T) {
	w := newABSWorld(t)
	w.connectAs(w.c)
	libs := decode[struct {
		Libraries []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Chosen bool   `json:"chosen"`
		} `json:"libraries"`
	}](t, w.c.mustDo("GET", "/integrations/abs/libraries", nil, http.StatusOK))
	if len(libs.Libraries) != 1 || libs.Libraries[0].ID != "lib-1" || libs.Libraries[0].Name != "My Books" || libs.Libraries[0].Chosen {
		t.Fatalf("libraries offered (the podcast library is not one): %+v", libs.Libraries)
	}
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-2"}}, http.StatusBadRequest)
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"nonsense"}}, http.StatusBadRequest)
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-1", "lib-1"}}, http.StatusOK)
	if st := w.status(); len(st.Libraries) != 1 || st.Libraries[0] != "lib-1" {
		t.Fatalf("chosen: %+v", st)
	}
	// Nothing to sync before a library is chosen.
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{}}, http.StatusOK)
	rec := w.c.do("POST", "/integrations/abs/sync", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Choose at least one") {
		t.Fatalf("sync with no library: %d %s", rec.Code, rec.Body)
	}
}

func TestSyncMakesBooksWithCoversAndDetailsAndRunningItAgainChangesNothing(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.addDune()
	w.fk.Add(absfake.Item{ID: "li-3", Title: "No Cover Here", Author: "A. Writer", NoCover: true})
	w.connect()

	job := w.sync()
	if job.Counts["created"] != 3.0 {
		t.Fatalf("job counts: %v", job.Counts)
	}
	books := w.books()
	if len(books) != 3 {
		t.Fatalf("books after the first sync: %d", len(books))
	}
	s := books["Sapiens"]
	if s.Author != "Yuval Noah Harari" || s.PublishedYear != 2015 || s.Language != "English" {
		t.Fatalf("Sapiens: %+v", s)
	}
	if s.CoverPath == "" {
		t.Fatal("Sapiens has no cover")
	}
	if _, err := os.Stat(filepath.Join(w.srv.coversDir(), s.CoverPath)); err != nil {
		t.Fatalf("the cover file is not kept: %v", err)
	}
	if s.Description != "A brief history of humankind." || s.Publisher != "Harper" || s.ISBN != "9780062316097" ||
		s.Series != "Human Cycle" || s.SeriesIndex != 1 || len(s.Genres) != 2 {
		t.Fatalf("Sapiens details: %+v", s)
	}
	if books["No Cover Here"].CoverPath != "" {
		t.Fatal("a cover appeared for an item with none")
	}
	cast := decode[struct {
		Cast []struct {
			Character string `json:"character"`
		} `json:"cast"`
	}](t, w.c.mustDo("GET", "/books/"+itoa(s.ID)+"/cast", nil, http.StatusOK))
	if len(cast.Cast) != 1 || cast.Cast[0].Character != "Narrator: Derek Perkins" {
		t.Fatalf("the narrator: %+v", cast.Cast)
	}

	// The sync is a job with a log, and says what it did.
	log := strings.Join(logOf(t, w.c, job.ID), "\n")
	if !strings.Contains(log, "3 books made") {
		t.Fatalf("the job's log: %s", log)
	}
	if st := w.status(); st.LastOutcome != "ok" || st.Linked != 3 || !strings.Contains(st.LastMessage, "3 books made") {
		t.Fatalf("status after a sync: %+v", st)
	}

	// Again: nothing made, nothing re-fetched, no second book.
	coversAsked := w.fk.CallsTo("GET /api/items/li-3/cover") + w.fk.CallsTo("GET /api/items/li-1/cover")
	again := w.sync()
	if again.Counts["created"] != 0.0 || again.Counts["linked"] != 0.0 || again.Counts["missing"] != 0.0 {
		t.Fatalf("second sync counts: %v", again.Counts)
	}
	if n := w.bookCount(); n != 3 {
		t.Fatalf("books after the second sync: %d", n)
	}
	if got := w.fk.CallsTo("GET /api/items/li-3/cover") + w.fk.CallsTo("GET /api/items/li-1/cover"); got != coversAsked {
		t.Fatalf("covers were asked for again: %d, was %d", got, coversAsked)
	}
}

func TestAnItemJoinsABookIAlreadyHaveAndNeverOverwritesWhatItHas(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.addDune()
	// Same title and author, in another word order: joined silently, and its own description stays.
	mine := decode[absBookOut](t, w.c.mustDo("POST", "/books", map[string]any{"title": "sapiens",
		"author": "Harari Yuval Noah", "description": "My own words."}, http.StatusCreated))
	// Same title, no author to compare: not joined, made new, and named as a possible duplicate.
	w.c.mustDo("POST", "/books", map[string]any{"title": "Dune"}, http.StatusCreated)
	w.connect()

	job := w.sync()
	if job.Counts["linked"] != 1.0 || job.Counts["created"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	if n := w.bookCount(); n != 3 {
		t.Fatalf("books: %d, want Sapiens joined, the old Dune kept and a new Dune made", n)
	}
	got := w.books()["sapiens"]
	if got.ID != mine.ID || got.Description != "My own words." {
		t.Fatalf("my Sapiens was changed: %+v", got)
	}
	if got.CoverPath == "" || got.Publisher != "Harper" {
		t.Fatalf("what my Sapiens lacked was not filled: %+v", got)
	}
	if !strings.Contains(strings.Join(logOf(t, w.c, job.ID), "\n"), "may be a duplicate") {
		t.Fatalf("the possible duplicate was not named in the log: %v", logOf(t, w.c, job.ID))
	}
}

func TestAFinishedItemOnAudiobookshelfLandsAsCompletedWithItsDateAndAPartwayOneAsReading(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.addDune()
	started := time.Date(2026, 3, 1, 12, 0, 0, 0, time.Local).UnixMilli()
	finished := time.Date(2026, 3, 9, 12, 0, 0, 0, time.Local).UnixMilli()
	w.fk.SetProgress("li-1", 0, true, started, finished)
	w.fk.SetProgress("li-2", 3600, false, started, 0) // half of two hours
	w.connect()
	w.sync()

	books := w.books()
	s, d := books["Sapiens"], books["Dune"]
	if s.AudioStatus != "completed" || s.AudioProgress != 100 {
		t.Fatalf("finished item: %q %d", s.AudioStatus, s.AudioProgress)
	}
	if len(s.Reads) != 1 || s.Reads[0].Format != "audio" || s.Reads[0].Outcome != "finished" ||
		s.Reads[0].FinishedAt != "2026-03-09" || s.Reads[0].StartedAt != "2026-03-01" {
		t.Fatalf("the finish was not dated from Audiobookshelf: %+v", s.Reads)
	}
	if d.AudioStatus != "reading" || d.AudioProgress != 50 {
		t.Fatalf("partway item: %q %d", d.AudioStatus, d.AudioProgress)
	}
	// The text form of the book is not touched by listening.
	text := decode[struct {
		Status string `json:"status"`
	}](t, w.c.mustDo("GET", "/books/"+itoa(s.ID), nil, http.StatusOK))
	if text.Status != "" {
		t.Fatalf("listening changed the text status to %q", text.Status)
	}
}

func TestAChangeOnMyShelfGoesBackToAudiobookshelf(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync() // agrees on "not started" on both sides
	id := w.books()["Sapiens"].ID

	// Listening, 30% in, set on the shelf.
	w.setShelf(id, map[string]any{"status": "reading", "progress": 30, "started_at": "2026-04-01"})
	w.sync()
	p := w.fk.ProgressOf("li-1")
	if p == nil || p.Finished || p.CurrentTime < 1079 || p.CurrentTime > 1081 {
		t.Fatalf("Audiobookshelf after a 30%% change on the shelf: %+v", p)
	}
	if got := w.books()["Sapiens"]; got.AudioStatus != "reading" || got.AudioProgress != 30 {
		t.Fatalf("the shelf moved by itself: %q %d", got.AudioStatus, got.AudioProgress)
	}

	// Finished on the shelf.
	w.setShelf(id, map[string]any{"status": "completed", "started_at": "2026-04-01", "finished_at": "2026-04-20"})
	w.sync()
	if p := w.fk.ProgressOf("li-1"); p == nil || !p.Finished {
		t.Fatalf("Audiobookshelf after Finished on the shelf: %+v", p)
	}

	// Cleared on the shelf: the progress record goes, so the item is unstarted there.
	w.setShelf(id, map[string]any{"status": ""})
	w.sync()
	if p := w.fk.ProgressOf("li-1"); p != nil {
		t.Fatalf("Audiobookshelf kept the progress after the shelf was cleared: %+v", p)
	}
}

func TestWhenBothChangeAudiobookshelfWinsAndPausedStaysOnTheShelf(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.SetProgress("li-1", 1800, false, time.Now().UnixMilli(), 0)
	w.sync()
	id := w.books()["Sapiens"].ID
	if got := w.books()["Sapiens"]; got.AudioStatus != "reading" || got.AudioProgress != 50 {
		t.Fatalf("after the first sync: %q %d", got.AudioStatus, got.AudioProgress)
	}

	// The shelf says finished while Audiobookshelf says 70%.
	w.setShelf(id, map[string]any{"status": "completed", "finished_at": "2026-05-01"})
	w.fk.SetProgress("li-1", 2520, false, time.Now().UnixMilli(), 0)
	patches := len(w.fk.Patches)
	w.sync()
	got := w.books()["Sapiens"]
	if got.AudioStatus != "reading" || got.AudioProgress != 70 {
		t.Fatalf("both changed and Audiobookshelf did not win: %q %d", got.AudioStatus, got.AudioProgress)
	}
	if len(w.fk.Patches) != patches {
		t.Fatal("the shelf's change was sent to Audiobookshelf over its own")
	}

	// Paused has no Audiobookshelf equivalent: it stays on the shelf and nothing is sent.
	w.setShelf(id, map[string]any{"status": "paused"})
	w.sync()
	w.sync()
	if got := w.books()["Sapiens"]; got.AudioStatus != "paused" {
		t.Fatalf("paused was undone: %q", got.AudioStatus)
	}
	if len(w.fk.Patches) != patches {
		t.Fatal("paused was sent to Audiobookshelf")
	}
}

func TestAnItemTakenOffAudiobookshelfIsMissingAndItsBookAndQuotesStay(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.addDune()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID
	w.c.mustDo("POST", "/annotations", map[string]any{"book_id": id, "quote": "Fiction has enabled us to cooperate."}, http.StatusCreated)

	w.fk.Remove("li-1")
	job := w.sync()
	if job.Counts["missing"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	if st := w.status(); st.Missing != 1 || st.Linked != 1 {
		t.Fatalf("status: %+v", st)
	}
	if _, ok := w.books()["Sapiens"]; !ok {
		t.Fatal("the book went with the item")
	}
	quotes := decode[struct {
		Annotations []struct {
			Quote string `json:"quote"`
		} `json:"annotations"`
	}](t, w.c.mustDo("GET", "/annotations?book_id="+itoa(id), nil, http.StatusOK))
	if len(quotes.Annotations) != 1 {
		t.Fatalf("quotes after the item went: %d", len(quotes.Annotations))
	}

	// And it comes back linked, with no second book, when the item does.
	w.addSapiens()
	w.sync()
	if st := w.status(); st.Missing != 0 || st.Linked != 2 {
		t.Fatalf("status after it came back: %+v", st)
	}
	if n := len(w.books()); n != 2 {
		t.Fatalf("books after it came back: %d", n)
	}
}

func TestABookIDeleteStaysDeleted(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	w.c.mustDo("DELETE", "/books/"+itoa(w.books()["Sapiens"].ID), nil, http.StatusOK)
	w.sync()
	if n := len(w.books()); n != 0 {
		t.Fatalf("a deleted book was made again: %d books", n)
	}
}

func TestDisconnectingKeepsMyBooksAndReconnectingMakesNoSecondCopy(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	// Renamed since, so the title no longer matches: only what the sync remembers can tell it this is the same book.
	id := w.books()["Sapiens"].ID
	w.c.mustDo("PUT", "/books/"+itoa(id), map[string]any{"title": "Sapiens, my copy", "author": "Yuval Noah Harari"}, http.StatusOK)

	w.c.mustDo("DELETE", "/integrations/abs", nil, http.StatusOK)
	if w.status().Connected {
		t.Fatal("still connected")
	}
	if n := len(w.books()); n != 1 {
		t.Fatalf("books after disconnecting: %d", n)
	}
	rec := w.c.do("POST", "/integrations/abs/sync", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("sync while disconnected: %d %s", rec.Code, rec.Body)
	}

	w.connect()
	job := w.sync()
	if job.Counts["created"] != 0.0 || len(w.books()) != 1 {
		t.Fatalf("reconnecting made a second copy: %v, %d books", job.Counts, len(w.books()))
	}
}

func TestAnExpiredSignInIsRefreshedMidSyncAndTheNewPairIsKept(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.ExpireAccess = true
	w.sync()
	if w.fk.Refreshes != 1 {
		t.Fatalf("refreshes: %d", w.fk.Refreshes)
	}
	var stored string
	if err := w.srv.Store.DB.QueryRow(`SELECT refresh_token FROM abs_connections`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	// Sign-in minted the first pair, the refresh the second.
	if current := "refresh-2"; stored != current {
		t.Fatalf("the rotated refresh token was not kept: stored %q, Audiobookshelf's is %q", stored, current)
	}
	// And the next sync works on it.
	w.sync()
	if w.fk.Refreshes != 1 {
		t.Fatalf("refreshed again: %d", w.fk.Refreshes)
	}
}

func TestASignInAudiobookshelfNoLongerAcceptsAsksMeToConnectAgain(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	// Another device signs in, which rotates the pair this server holds out from under it.
	absfakeLogin(t, w.fk)
	out := decode[struct {
		JobID int64 `json:"job_id"`
	}](t, w.c.mustDo("POST", "/integrations/abs/sync", nil, http.StatusAccepted))
	j := w.c.jobEnded(out.JobID)
	if j.State != "failed" || !strings.Contains(j.Error, "Connect again with your Audiobookshelf password") {
		t.Fatalf("the sync: %s %q", j.State, j.Error)
	}
	st := w.status()
	if !st.NeedsLogin || st.LastOutcome != "failed" {
		t.Fatalf("status: %+v", st)
	}
	loginsBefore := w.fk.Logins
	rec := w.c.do("POST", "/integrations/abs/sync", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Connect again") {
		t.Fatalf("sync after the sign-in died: %d %s", rec.Code, rec.Body)
	}
	if w.fk.Logins != loginsBefore {
		t.Fatal("the server tried to sign in again by itself")
	}
	// Connecting again clears it.
	w.connect()
	w.sync()
}

func absfakeLogin(t *testing.T, fk *absfake.Server) {
	t.Helper()
	req, _ := http.NewRequest("POST", fk.URL+"/login", strings.NewReader(`{"username":"test","password":"`+absPassword+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestOfflineModeRefusesEverythingThatWouldReachAudiobookshelf(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	calls := len(w.fk.Calls)

	t.Setenv("TIPPANI_OFFLINE", "1")
	for _, c := range []struct{ method, path string }{{"POST", "/integrations/abs/sync"}, {"GET", "/integrations/abs/libraries"}} {
		rec := w.c.do(c.method, c.path, nil)
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "offline mode") {
			t.Errorf("%s %s offline: %d %s", c.method, c.path, rec.Code, rec.Body)
		}
	}
	rec := w.c.do("PUT", "/integrations/abs", map[string]any{"address": w.fk.URL, "username": "test", "password": absPassword})
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("connect offline: %d %s", rec.Code, rec.Body)
	}
	if !w.status().Offline {
		t.Error("status does not say the server is offline")
	}
	w.srv.absTick()
	time.Sleep(50 * time.Millisecond)
	if n := len(w.c.jobs("view=past&kind=abs.sync").Jobs); n != 1 {
		t.Errorf("the scheduled run queued a job while offline: %d sync jobs", n)
	}
	if len(w.fk.Calls) != calls {
		t.Fatalf("something reached Audiobookshelf while offline: %v", w.fk.Calls[calls:])
	}
}

func TestEveryConnectedReaderGetsASyncOnTheTimerAndNeverTwoAtOnce(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	if st := decode[absStatusOut](t, bob.mustDo("GET", "/integrations/abs", nil, http.StatusOK)); st.Connected {
		t.Fatal("bob sees alice's connection")
	}
	bob.mustDo("POST", "/integrations/abs/sync", nil, http.StatusConflict)

	stop := w.srv.StartSchedule(20 * time.Millisecond)
	deadline := time.Now().Add(20 * time.Second)
	for len(w.books()) == 0 {
		if time.Now().After(deadline) {
			stop()
			t.Fatal("the timer never synced")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	// Stopped means stopped: let what is queued finish, then nothing more arrives.
	time.Sleep(200 * time.Millisecond)
	n := len(w.c.jobs("view=past&kind=abs.sync&limit=100").Jobs)
	time.Sleep(150 * time.Millisecond)
	if after := len(w.c.jobs("view=past&kind=abs.sync&limit=100").Jobs); after != n {
		t.Fatalf("the timer kept queueing after it was stopped: %d then %d", n, after)
	}
	for _, j := range w.c.jobs("view=past&kind=abs.sync&limit=100").Jobs {
		if j.State != "succeeded" {
			t.Fatalf("a scheduled sync ended %s: %s", j.State, j.Error)
		}
	}
	if len(w.books()) != 1 {
		t.Fatalf("books: %d", len(w.books()))
	}
	// Bob never had one queued for him.
	if n := len(bob.jobs("view=past&kind=abs.sync").Jobs); n != 0 {
		t.Fatalf("bob has %d syncs", n)
	}
}

func TestAPressOrATimerWhileASyncIsRunningIsAnsweredWithThatSyncAndMakesNoSecond(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.Gate = make(chan struct{})

	first := decode[struct {
		JobID   int64 `json:"job_id"`
		Running bool  `json:"running"`
	}](t, w.c.mustDo("POST", "/integrations/abs/sync", nil, http.StatusAccepted))
	deadline := time.Now().Add(20 * time.Second)
	for w.c.job(first.JobID).State != "running" {
		if time.Now().After(deadline) {
			t.Fatal("the sync never started")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if st := w.status(); !st.Syncing {
		t.Fatalf("status does not say a sync is running: %+v", st)
	}
	second := decode[struct {
		JobID   int64 `json:"job_id"`
		Running bool  `json:"running"`
	}](t, w.c.mustDo("POST", "/integrations/abs/sync", nil, http.StatusOK))
	if second.JobID != first.JobID || !second.Running {
		t.Fatalf("a second press: %+v, the first was %d", second, first.JobID)
	}
	w.srv.absTick()
	if n := len(w.c.jobs("view=current&kind=abs.sync").Jobs); n != 1 {
		t.Fatalf("the timer queued a second sync beside the running one: %d live", n)
	}
	close(w.fk.Gate)
	if j := w.c.jobEnded(first.JobID); j.State != "succeeded" {
		t.Fatalf("the sync: %s %s", j.State, j.Error)
	}
	if n := w.bookCount(); n != 1 {
		t.Fatalf("books: %d", n)
	}
}

func TestTheServerSaysItHandlesAudiobookshelfItself(t *testing.T) {
	srv := newTestServer(t)
	rec := signupAdmin(t, srv.Handler()).do("GET", "/capabilities", nil)
	var caps struct {
		Revision int      `json:"api_revision"`
		Features []string `json:"features"`
	}
	caps = decode[struct {
		Revision int      `json:"api_revision"`
		Features []string `json:"features"`
	}](t, rec)
	found := false
	for _, f := range caps.Features {
		found = found || f == "abs-integration"
	}
	if !found || caps.Revision < 14 {
		t.Fatalf("capabilities: %+v", caps)
	}
}

func TestARestoredBackupKeepsMyConnectionMyChosenLibrariesAndMyLinkedBooks(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	backupNow(w.c)

	w.c.mustDo("DELETE", "/integrations/abs", nil, http.StatusOK)
	safetyBackup(t, w.c)
	w.c.mustDo("POST", "/admin/restore", map[string]any{"password": testPw}, http.StatusOK)

	fresh := &testClient{t: t, h: w.srv.Handler()}
	rec := fresh.do("POST", "/auth/login", map[string]string{"username": "alice", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("login after restore: %d %s", rec.Code, rec.Body)
	}
	fresh.cookie = cookieOf(t, rec)
	w.c = fresh

	st := w.status()
	if !st.Connected || len(st.Libraries) != 1 || st.Linked != 1 {
		t.Fatalf("status after the restore: %+v", st)
	}
	if job := w.sync(); job.Counts["created"] != 0.0 || w.bookCount() != 1 {
		t.Fatalf("a sync after the restore: %v, %d books", job.Counts, w.bookCount())
	}
}

func TestADeletedAccountComesBackWithItsLinkedBooksButNotItsSignIn(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	w.connectAs(bob)
	bob.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-1"}}, http.StatusOK)
	w.syncAs(bob)
	id := decode[struct {
		Books []struct {
			ID int64 `json:"id"`
		} `json:"books"`
	}](t, bob.mustDo("GET", "/books", nil, http.StatusOK)).Books[0].ID
	// Renamed, so only the remembered link can tell the sync it is the same book.
	bob.mustDo("PUT", "/books/"+itoa(id), map[string]any{"title": "Sapiens, my copy", "author": "Yuval Noah Harari"}, http.StatusOK)

	var bobID int64
	if err := w.srv.Store.DB.QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&bobID); err != nil {
		t.Fatal(err)
	}
	w.c.mustDo("DELETE", "/admin/users/"+itoa(bobID), nil, http.StatusOK)
	restore(t, w.c, binOf(t, w.c).Trash[0].ID, http.StatusOK)

	again := &testClient{t: t, h: w.srv.Handler()}
	rec := again.do("POST", "/auth/login", map[string]string{"username": "bob", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("bob cannot log in after the restore: %d %s", rec.Code, rec.Body)
	}
	again.cookie = cookieOf(t, rec)
	if st := decode[absStatusOut](t, again.mustDo("GET", "/integrations/abs", nil, http.StatusOK)); st.Connected {
		t.Fatal("a restored account came back signed in to Audiobookshelf")
	}
	w.connectAs(again)
	again.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-1"}}, http.StatusOK)
	job := w.syncAs(again)
	n := len(decode[struct {
		Books []struct{} `json:"books"`
	}](t, again.mustDo("GET", "/books", nil, http.StatusOK)).Books)
	if job.Counts["created"] != 0.0 || n != 1 {
		t.Fatalf("after reconnecting: %v, %d books (the link should have come back with the account)", job.Counts, n)
	}
}

func TestABookStartedOnTheShelfAtZeroIsStillStartedAfterManySyncs(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID
	w.setShelf(id, map[string]any{"status": "reading", "progress": 0})
	for i := 0; i < 4; i++ {
		w.sync()
	}
	if got := w.books()["Sapiens"]; got.AudioStatus != "reading" {
		t.Fatalf("a book started at 0%% was cleared by a later sync: %q %d", got.AudioStatus, got.AudioProgress)
	}
}

func TestConnectingToAnotherServerJoinsMyBooksInsteadOfCopyingThem(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	if n := w.bookCount(); n != 1 {
		t.Fatalf("books before: %d", n)
	}

	// A second server with the same book under another id.
	other := absfake.New()
	t.Cleanup(other.Close)
	other.Password = absPassword
	other.Add(absfake.Item{ID: "elsewhere-9", Title: "Sapiens", Author: "Yuval Noah Harari"})
	w.c.mustDo("PUT", "/integrations/abs", map[string]any{"address": other.URL, "username": "test", "password": absPassword}, http.StatusOK)
	w.c.mustDo("PUT", "/integrations/abs/libraries", map[string]any{"libraries": []string{"lib-1"}}, http.StatusOK)
	job := w.sync()
	if n := w.bookCount(); n != 1 {
		t.Fatalf("connecting to another server copied my books: %d books, %v", n, job.Counts)
	}
}
