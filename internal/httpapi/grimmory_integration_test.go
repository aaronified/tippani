package httpapi

// THE GRIMMORY INTEGRATION, as a reader uses it through the API (ADR-0954, ADR-0955): connect, choose a library, sync, and see
// books with covers, details and the file types they are held in; a removed book marked missing, a disconnect that keeps the
// books, and offline mode that refuses. It copies abs_integration_test.go's shape on purpose.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the addresses under /integrations/grimmory and the JSON
// fields they answer, the book routes and the sync feed it checks the result through, and grimmoryfake, a Grimmory in memory on
// a real loopback port (so the client's real transport runs). Exceptions, each because no request can show the thing: the
// tokens kept in grimmory_connections.refresh_token (the API never returns them, on purpose), the bytes of the database files
// (to ask "was the password kept"), and grimmory_editions' read_status and ratings (the ratings reach the API only as inherited
// values, which grimmory_ratings_test.go checks; that they are KEPT as read is the point of this case).
//
// NOTHING HERE PROVES GRIMMORY DOES WHAT THE FAKE DOES. The fake was written from the published API reference and a guess at
// the sign-in shape (ADR-0955), so these cases prove what this code does with those shapes.

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"tippani/internal/grimmory/grimmoryfake"
)

const grimPassword = "correct horse battery staple"

type grimWorld struct {
	t   *testing.T
	srv *Server
	fk  *grimmoryfake.Server
	c   *testClient
}

func newGrimWorld(t *testing.T) *grimWorld {
	t.Helper()
	srv := newTestServer(t)
	fk := grimmoryfake.New()
	t.Cleanup(fk.Close)
	fk.Password = grimPassword
	return &grimWorld{t: t, srv: srv, fk: fk, c: signupAdmin(t, srv.Handler())}
}

type grimStatusOut struct {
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

type grimFormatOut struct {
	Format    string `json:"format"`
	Extension string `json:"extension"`
	Source    string `json:"source"`
}

type grimBookOut struct {
	ID            int64           `json:"id"`
	Title         string          `json:"title"`
	Author        string          `json:"author"`
	Description   string          `json:"description"`
	Publisher     string          `json:"publisher"`
	ISBN          string          `json:"isbn"`
	Series        string          `json:"series"`
	SeriesIndex   float64         `json:"series_index"`
	CoverPath     string          `json:"cover_path"`
	Genres        []string        `json:"genres"`
	Language      string          `json:"language"`
	PublishedYear int             `json:"published_year"`
	Pages         int             `json:"pages"`
	Status        string          `json:"status"`
	Formats       []grimFormatOut `json:"formats"`
}

func (w *grimWorld) connectAs(c *testClient) *testClient {
	w.t.Helper()
	c.mustDo("PUT", "/integrations/grimmory", map[string]any{"address": w.fk.URL, "username": "test", "password": grimPassword}, http.StatusOK)
	return c
}

// connect signs in and chooses the one library of books.
func (w *grimWorld) connect() {
	w.t.Helper()
	w.connectAs(w.c)
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1"}}, http.StatusOK)
}

func (w *grimWorld) status() grimStatusOut {
	w.t.Helper()
	return decode[grimStatusOut](w.t, w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK))
}

// books is every book the reader has, in full, by title.
func (w *grimWorld) books() map[string]grimBookOut {
	w.t.Helper()
	list := decode[struct {
		Books []struct {
			ID int64 `json:"id"`
		} `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	out := map[string]grimBookOut{}
	for _, b := range list.Books {
		d := decode[grimBookOut](w.t, w.c.mustDo("GET", "/books/"+itoa(b.ID), nil, http.StatusOK))
		out[d.Title] = d
	}
	return out
}

func (w *grimWorld) sync() wireJob { return w.syncAs(w.c) }

func (w *grimWorld) syncAs(c *testClient) wireJob {
	w.t.Helper()
	out := decode[struct {
		JobID int64 `json:"job_id"`
	}](w.t, c.mustDo("POST", "/integrations/grimmory/sync", nil, http.StatusAccepted))
	j := c.jobEnded(out.JobID)
	if j.State != "succeeded" {
		w.t.Fatalf("the sync ended %s: %s (log %v)", j.State, j.Error, logOf(w.t, c, j.ID))
	}
	return j
}

func (w *grimWorld) bookCount() int {
	w.t.Helper()
	return len(decode[struct {
		Books []struct{} `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK)).Books)
}

func grimEpub(name string) *grimmoryfake.File {
	return &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: name + ".epub", SizeKB: 900}
}

func (w *grimWorld) addDune() *grimmoryfake.Book {
	return w.fk.Add(grimmoryfake.Book{ID: 11, Title: "Dune", Authors: []string{"Frank Herbert"}, PublishedDate: "1965-08-01", ISBN13: "9780441013593",
		Language: "en", Publisher: "Chilton", Description: "A desert planet.", Categories: []string{"Science fiction"}, PageCount: 412,
		SeriesName: "Dune", SeriesNumber: 1, Narrator: "Scott Brick", ReadStatus: "READING", PersonalRating: grimmoryfake.Rating(8), Rating: 4.3,
		Primary:      grimEpub("dune"),
		Alternatives: []grimmoryfake.File{{BookType: "AUDIOBOOK", Extension: "m4b", FileName: "dune.m4b"}}})
}

func (w *grimWorld) addSapiens() *grimmoryfake.Book {
	return w.fk.Add(grimmoryfake.Book{ID: 12, Title: "Sapiens", Authors: []string{"Yuval Noah Harari"}, PublishedDate: "2015-01-01", ISBN13: "9780062316097",
		Primary: &grimmoryfake.File{BookType: "PDF", Extension: "pdf", FileName: "sapiens.pdf"}})
}

func TestGrimmoryIConnectWithMyPasswordAndTheServerNeverKeepsIt(t *testing.T) {
	w := newGrimWorld(t)

	// A wrong password is told plainly, is not a Tippani sign-out, and is one attempt on Grimmory.
	rec := w.c.do("PUT", "/integrations/grimmory", map[string]any{"address": w.fk.URL, "username": "test", "password": "nope"})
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
	if st := w.status(); !st.Connected || st.Username != "test" || st.Address != w.fk.URL || len(st.Libraries) != 0 {
		t.Fatalf("status after connecting: %+v", st)
	}
	for _, f := range mustGlob(t, filepath.Join(w.srv.DataDir, "test.db*")) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), grimPassword) {
			t.Fatalf("the password was written to %s", filepath.Base(f))
		}
	}
}

func TestGrimmoryAnAddressThatIsNotASafeServerIsRefusedBeforeAPasswordIsSent(t *testing.T) {
	w := newGrimWorld(t)
	for _, addr := range []string{"", "ftp://example.org", "http://example.org"} {
		rec := w.c.do("PUT", "/integrations/grimmory", map[string]any{"address": addr, "username": "test", "password": grimPassword})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: %d %s", addr, rec.Code, rec.Body)
		}
	}
	if w.fk.Logins != 0 || len(w.fk.Calls) != 0 {
		t.Fatalf("something reached the server: %v", w.fk.Calls)
	}
	// Some other program is said so, not signed in to.
	w.fk.IsGrimmory = false
	rec := w.c.do("PUT", "/integrations/grimmory", map[string]any{"address": w.fk.URL, "username": "test", "password": grimPassword})
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "did not answer the way Grimmory does") || w.fk.Logins != 0 {
		t.Fatalf("not a Grimmory: %d %s, %d logins", rec.Code, rec.Body, w.fk.Logins)
	}
}

func TestGrimmoryIChooseALibraryFromTheOnesGrimmoryHas(t *testing.T) {
	w := newGrimWorld(t)
	w.fk.Libraries = append(w.fk.Libraries, grimmoryfake.Library{ID: 2, Name: "Comics"})
	w.connectAs(w.c)
	libs := decode[struct {
		Libraries []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Chosen bool   `json:"chosen"`
		} `json:"libraries"`
	}](t, w.c.mustDo("GET", "/integrations/grimmory/libraries", nil, http.StatusOK))
	if len(libs.Libraries) != 2 || libs.Libraries[0].ID != "1" || libs.Libraries[0].Name != "Books" || libs.Libraries[0].Chosen {
		t.Fatalf("libraries offered: %+v", libs.Libraries)
	}
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"nonsense"}}, http.StatusBadRequest)
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1", "1"}}, http.StatusOK)
	if st := w.status(); len(st.Libraries) != 1 || st.Libraries[0] != "1" {
		t.Fatalf("chosen: %+v", st)
	}
	// Nothing to sync before a library is chosen.
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{}}, http.StatusOK)
	rec := w.c.do("POST", "/integrations/grimmory/sync", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Choose at least one") {
		t.Fatalf("sync with no library: %d %s", rec.Code, rec.Body)
	}
}

func TestGrimmorySyncMakesBooksWithCoversDetailsAndFileTypesAndRunningItAgainChangesNothing(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.fk.Add(grimmoryfake.Book{ID: 13, Title: "No Cover Here", Authors: []string{"A. Writer"}, NoCover: true, Primary: grimEpub("nocover")})
	// A book in a library I did not choose is not made.
	w.fk.Libraries = append(w.fk.Libraries, grimmoryfake.Library{ID: 2, Name: "Comics"})
	w.fk.Add(grimmoryfake.Book{ID: 14, LibraryID: 2, Title: "Watchmen", Authors: []string{"Alan Moore"}, Primary: &grimmoryfake.File{BookType: "CBX", Extension: "cbz"}})
	w.connect()

	job := w.sync()
	if job.Counts["created"] != 3.0 || job.Counts["formats"] != 3.0 {
		t.Fatalf("job counts: %v", job.Counts)
	}
	books := w.books()
	if len(books) != 3 {
		t.Fatalf("books after the first sync: %d (the one in the other library must not be here)", len(books))
	}
	d := books["Dune"]
	if d.Author != "Frank Herbert" || d.PublishedYear != 1965 || d.Language != "en" || d.Pages != 412 {
		t.Fatalf("Dune: %+v", d)
	}
	if d.Description != "A desert planet." || d.Publisher != "Chilton" || d.ISBN != "9780441013593" || d.Series != "Dune" || d.SeriesIndex != 1 || len(d.Genres) != 1 {
		t.Fatalf("Dune details: %+v", d)
	}
	if d.CoverPath == "" {
		t.Fatal("Dune has no cover")
	}
	if _, err := os.Stat(filepath.Join(w.srv.coversDir(), d.CoverPath)); err != nil {
		t.Fatalf("the cover file is not kept: %v", err)
	}
	if books["No Cover Here"].CoverPath != "" {
		t.Fatal("a cover appeared for a book with none")
	}
	if len(d.Formats) != 2 || d.Formats[0] != (grimFormatOut{"audiobook", "m4b", "grimmory"}) || d.Formats[1] != (grimFormatOut{"epub", "epub", "grimmory"}) {
		t.Fatalf("Dune's file types: %+v", d.Formats)
	}
	if f := books["Sapiens"].Formats; len(f) != 1 || f[0].Format != "pdf" {
		t.Fatalf("Sapiens' file types: %+v", f)
	}
	cast := decode[struct {
		Cast []struct {
			Character string `json:"character"`
		} `json:"cast"`
	}](t, w.c.mustDo("GET", "/books/"+itoa(d.ID)+"/cast", nil, http.StatusOK))
	if len(cast.Cast) != 1 || cast.Cast[0].Character != "Narrator: Scott Brick" {
		t.Fatalf("the narrator: %+v", cast.Cast)
	}
	// The list row the phone reads carries the same file types.
	list := decode[struct {
		Books []grimBookOut `json:"books"`
	}](t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	for _, b := range list.Books {
		if b.Title == "Dune" && len(b.Formats) != 2 {
			t.Fatalf("the list row's file types: %+v", b.Formats)
		}
	}

	log := strings.Join(logOf(t, w.c, job.ID), "\n")
	if !strings.Contains(log, "3 books made") {
		t.Fatalf("the job's log: %s", log)
	}
	if st := w.status(); st.LastOutcome != "ok" || st.Linked != 3 || !strings.Contains(st.LastMessage, "3 books made") {
		t.Fatalf("status after a sync: %+v", st)
	}

	// Again: nothing made, nothing re-fetched, no second book, no file type touched.
	coversAsked := w.fk.CallsTo("GET /api/v1/media/book/")
	again := w.sync()
	if again.Counts["created"] != 0.0 || again.Counts["linked"] != 0.0 || again.Counts["missing"] != 0.0 || again.Counts["formats"] != 0.0 {
		t.Fatalf("second sync counts: %v", again.Counts)
	}
	if n := w.bookCount(); n != 3 {
		t.Fatalf("books after the second sync: %d", n)
	}
	if got := w.fk.CallsTo("GET /api/v1/media/book/"); got != coversAsked {
		t.Fatalf("covers were asked for again: %d, was %d", got, coversAsked)
	}
}

func TestGrimmoryABookJoinsOneIAlreadyHaveByTitleOrByIsbnAndNeverOverwritesWhatItHas(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	// Same title and author in another word order: joined silently, and its own description stays.
	mine := decode[grimBookOut](t, w.c.mustDo("POST", "/books", map[string]any{"title": "sapiens",
		"author": "Harari Yuval Noah", "description": "My own words."}, http.StatusCreated))
	// A different title and the same ISBN: the same book, joined.
	byISBN := decode[grimBookOut](t, w.c.mustDo("POST", "/books", map[string]any{"title": "Frank Herbert's Masterpiece",
		"isbn": "9780441013593"}, http.StatusCreated))
	w.fk.Add(grimmoryfake.Book{ID: 15, Title: "Emma", Authors: []string{"Jane Austen"}, Primary: grimEpub("emma")})
	// Same title, no author to compare: not joined, made new, and named as a possible duplicate.
	w.c.mustDo("POST", "/books", map[string]any{"title": "Emma"}, http.StatusCreated)
	w.connect()

	job := w.sync()
	if job.Counts["linked"] != 2.0 || job.Counts["created"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	if n := w.bookCount(); n != 4 {
		t.Fatalf("books: %d, want mine (2), the old Emma kept and a new Emma made", n)
	}
	books := w.books()
	got := books["sapiens"]
	if got.ID != mine.ID || got.Description != "My own words." {
		t.Fatalf("my Sapiens was changed: %+v", got)
	}
	if len(got.Formats) != 1 || got.Formats[0].Format != "pdf" {
		t.Fatalf("the joined book was not given its file types: %+v", got.Formats)
	}
	if b := books["Frank Herbert's Masterpiece"]; b.ID != byISBN.ID || len(b.Formats) != 2 || b.Description != "A desert planet." {
		t.Fatalf("the book joined by ISBN: %+v", b)
	}
	if !strings.Contains(strings.Join(logOf(t, w.c, job.ID), "\n"), "may be a duplicate") {
		t.Fatal("the possible duplicate was not named in the log")
	}
}

func TestGrimmoryWhatGrimmoryHoldsIsKeptItsReadStatusIsTakenOntoTheShelfAndNothingIsWrittenToIt(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()

	// Kept on the edition, as read. A book with no rating of its own is NULL, which is not a rating of 0.
	rows, err := w.srv.Store.DB.Query(`SELECT item_id, read_status, personal_rating, rating FROM grimmory_editions ORDER BY item_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type held struct {
		status string
		mine   *int64
		rating float64
	}
	got := map[string]held{}
	for rows.Next() {
		var id, st string
		var mine *int64
		var r float64
		if err := rows.Scan(&id, &st, &mine, &r); err != nil {
			t.Fatal(err)
		}
		got[id] = held{st, mine, r}
	}
	if d := got["11"]; d.status != "READING" || d.mine == nil || *d.mine != 8 || d.rating != 4.3 {
		t.Fatalf("Dune's inherited values: %+v", d)
	}
	if s := got["12"]; s.mine != nil || s.status != "" {
		t.Fatalf("Sapiens has no rating and no status: %+v", s)
	}
	// Grimmory's READING is taken onto the shelf (ADR-0957), and the rating it holds is NOT copied into the book's own.
	if st := w.books()["Dune"].Status; st != "reading" {
		t.Fatalf("Grimmory's read status was not applied to the book: %q", st)
	}
	// And, with pushing off, nothing was sent to Grimmory but the sign-in.
	if n := w.fk.WriteCount(); n != 0 {
		t.Fatalf("%d writes reached Grimmory with pushing off", n)
	}
	for _, c := range w.fk.Calls {
		if !strings.HasPrefix(c, "GET ") && !strings.HasPrefix(c, "POST /api/v1/auth/") {
			t.Fatalf("something other than a read reached Grimmory: %s (all: %v)", c, w.fk.Calls)
		}
	}
}

func TestGrimmoryAChangedFileTypeReachesThePhoneAndAListThatLeavesFilesOutClearsNothing(t *testing.T) {
	w := newGrimWorld(t)
	dune := w.addDune()
	w.connect()
	w.sync()
	id := w.books()["Dune"].ID
	cursor := fetchSyncPage(t, w.c, "", 0).Next

	// The audiobook is taken away and a PDF added.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) {
		b.Alternatives = []grimmoryfake.File{{BookType: "PDF", Extension: "pdf", FileName: "dune.pdf"}}
	})
	job := w.sync()
	if job.Counts["formats"] != 1.0 || job.Counts["created"] != 0.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	f := w.books()["Dune"].Formats
	if len(f) != 2 || f[0].Format != "epub" || f[1].Format != "pdf" {
		t.Fatalf("file types after the change: %+v", f)
	}
	// The change is in the feed, so a phone that syncs hears of it with the book's whole row.
	page := fetchSyncPage(t, w.c, cursor, 0)
	var seen bool
	for _, raw := range page.Rows["books"] {
		if rowID(t, raw) == id {
			seen = true
			var row struct {
				Formats []grimFormatOut `json:"formats"`
			}
			mustUnmarshal(t, raw, &row)
			if len(row.Formats) != 2 {
				t.Fatalf("the feed's row of the book: %s", raw)
			}
		}
	}
	if !seen {
		t.Fatalf("a change of file types did not reach the sync feed: %+v", page.Rows)
	}

	// A book that now lists no file at all is not read as "no file": what was known stays until Grimmory says otherwise.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.Primary, b.Alternatives = nil, nil })
	if again := w.sync(); again.Counts["formats"] != 0.0 {
		t.Fatalf("counts: %v", again.Counts)
	}
	if f := w.books()["Dune"].Formats; len(f) != 2 {
		t.Fatalf("file types were cleared by an answer that listed none: %+v", f)
	}
}

func TestGrimmoryABookWithNoFileAnywhereHasNoFileTypes(t *testing.T) {
	w := newGrimWorld(t)
	w.fk.Add(grimmoryfake.Book{ID: 20, Title: "Physical Only", Authors: []string{"P. Hysical"}})
	w.connect()
	w.sync()
	b := w.books()["Physical Only"]
	if b.Formats == nil || len(b.Formats) != 0 {
		t.Fatalf("formats = %#v, want an empty list (never null) for a book with no file", b.Formats)
	}
}

func TestGrimmoryAListThatSendsNoMetadataIsAskedForEachBookAndNoMoreThanThat(t *testing.T) {
	w := newGrimWorld(t)
	w.fk.MinimalList = true
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()
	books := w.books()
	d := books["Dune"]
	if d.Author != "Frank Herbert" || d.Description != "A desert planet." || d.PublishedYear != 1965 || len(d.Formats) != 2 {
		t.Fatalf("Dune from a minimal list: %+v", d)
	}
	if w.fk.CallsTo("GET /api/v1/books/11") != 1 || w.fk.CallsTo("GET /api/v1/books/12") != 1 {
		t.Fatalf("each book should be asked for once: %v", w.fk.Calls)
	}
	w.sync()
	if w.fk.CallsTo("GET /api/v1/books/11") != 1 {
		t.Fatal("a book already filled in was asked for again")
	}
}

func TestGrimmoryAFirstSyncOfManyBooksFillsCoversInPartsAndTheNextPressFinishesIt(t *testing.T) {
	w := newGrimWorld(t)
	for i := 0; i < grimFillPerRun+5; i++ {
		w.fk.Add(grimmoryfake.Book{ID: 1000 + i, Title: "Volume " + strconv.Itoa(i), Authors: []string{"A. Series"}, Primary: grimEpub("v" + strconv.Itoa(i))})
	}
	w.connect()
	w.sync()
	covered := func() int {
		n := 0
		for _, b := range w.books() {
			if b.CoverPath != "" {
				n++
			}
		}
		return n
	}
	if n := covered(); n != grimFillPerRun {
		t.Fatalf("covers after the first run: %d, want exactly %d (the run's budget)", n, grimFillPerRun)
	}
	w.sync()
	if n := covered(); n != grimFillPerRun+5 {
		t.Fatalf("covers after the second run: %d, want all %d", n, grimFillPerRun+5)
	}
}

func TestGrimmoryABookTakenOffGrimmoryIsMissingItsFileTypesGoAndItsWorkAndQuotesStay(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.books()["Sapiens"].ID
	w.c.mustDo("POST", "/annotations", map[string]any{"book_id": id, "quote": "Fiction has enabled us to cooperate."}, http.StatusCreated)

	w.fk.Remove(12)
	job := w.sync()
	if job.Counts["missing"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	if st := w.status(); st.Missing != 1 || st.Linked != 1 {
		t.Fatalf("status: %+v", st)
	}
	s, ok := w.books()["Sapiens"]
	if !ok {
		t.Fatal("the book went with the file")
	}
	if len(s.Formats) != 0 {
		t.Fatalf("a book Grimmory no longer holds still has file types: %+v", s.Formats)
	}
	quotes := decode[struct {
		Annotations []struct {
			Quote string `json:"quote"`
		} `json:"annotations"`
	}](t, w.c.mustDo("GET", "/annotations?book_id="+itoa(id), nil, http.StatusOK))
	if len(quotes.Annotations) != 1 {
		t.Fatalf("quotes after the book went: %d", len(quotes.Annotations))
	}

	// And it comes back linked, with its file types and no second book, when it does.
	w.addSapiens()
	w.sync()
	if st := w.status(); st.Missing != 0 || st.Linked != 2 {
		t.Fatalf("status after it came back: %+v", st)
	}
	if n := w.bookCount(); n != 2 {
		t.Fatalf("books after it came back: %d", n)
	}
	if f := w.books()["Sapiens"].Formats; len(f) != 1 {
		t.Fatalf("file types after it came back: %+v", f)
	}
}

func TestGrimmoryABookIDeleteStaysDeletedAndTakesItsFileTypesWithIt(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	w.c.mustDo("DELETE", "/books/"+itoa(w.books()["Sapiens"].ID), nil, http.StatusOK)
	var n int
	if err := w.srv.Store.DB.QueryRow(`SELECT count(*) FROM grimmory_formats`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("file type rows left for a deleted book: %d, %v", n, err)
	}
	w.sync()
	if n := len(w.books()); n != 0 {
		t.Fatalf("a deleted book was made again: %d books", n)
	}
}

func TestGrimmoryDisconnectingKeepsMyBooksAndReconnectingMakesNoSecondCopy(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	// Renamed since, so the title no longer matches: only what the sync remembers can tell it this is the same book.
	id := w.books()["Sapiens"].ID
	w.c.mustDo("PUT", "/books/"+itoa(id), map[string]any{"title": "Sapiens, my copy", "author": "Yuval Noah Harari"}, http.StatusOK)

	w.c.mustDo("DELETE", "/integrations/grimmory", nil, http.StatusOK)
	if w.status().Connected {
		t.Fatal("still connected")
	}
	if n := len(w.books()); n != 1 {
		t.Fatalf("books after disconnecting: %d", n)
	}
	if f := w.books()["Sapiens, my copy"].Formats; len(f) != 1 {
		t.Fatalf("a disconnect took the file types: %+v", f)
	}
	if rec := w.c.do("POST", "/integrations/grimmory/sync", nil); rec.Code != http.StatusConflict {
		t.Fatalf("sync while disconnected: %d %s", rec.Code, rec.Body)
	}

	w.connect()
	job := w.sync()
	if job.Counts["created"] != 0.0 || len(w.books()) != 1 {
		t.Fatalf("reconnecting made a second copy: %v, %d books", job.Counts, len(w.books()))
	}
}

func TestGrimmoryConnectingToAnotherGrimmoryJoinsMyBooksAndTheOldOnesFileTypesGo(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()

	other := grimmoryfake.New()
	t.Cleanup(other.Close)
	other.Password = grimPassword
	other.Add(grimmoryfake.Book{ID: 900, Title: "Sapiens", Authors: []string{"Yuval Noah Harari"}, Primary: grimEpub("elsewhere")})
	w.c.mustDo("PUT", "/integrations/grimmory", map[string]any{"address": other.URL, "username": "test", "password": grimPassword}, http.StatusOK)
	if f := w.books()["Sapiens"].Formats; len(f) != 0 {
		t.Fatalf("the old server's file types outlived the connection to it: %+v", f)
	}
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1"}}, http.StatusOK)
	job := w.sync()
	if n := w.bookCount(); n != 1 {
		t.Fatalf("connecting to another server copied my books: %d books, %v", n, job.Counts)
	}
	if f := w.books()["Sapiens"].Formats; len(f) != 1 || f[0].Format != "epub" {
		t.Fatalf("file types from the new server: %+v", f)
	}
}

func TestGrimmoryAnExpiredSignInIsRefreshedMidSyncAndTheNewPairIsKept(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.ExpireAccess = true
	w.sync()
	if w.fk.Refreshes != 1 {
		t.Fatalf("refreshes: %d", w.fk.Refreshes)
	}
	var stored string
	if err := w.srv.Store.DB.QueryRow(`SELECT refresh_token FROM grimmory_connections`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	// Sign-in minted the first pair, the refresh the second.
	if stored != "refresh-2" {
		t.Fatalf("the rotated refresh token was not kept: stored %q, Grimmory's is %q", stored, "refresh-2")
	}
	w.sync()
	if w.fk.Refreshes != 1 {
		t.Fatalf("refreshed again: %d", w.fk.Refreshes)
	}
}

func TestGrimmoryASignInGrimmoryNoLongerAcceptsAsksMeToConnectAgain(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	// Another device signs in, which rotates the pair this server holds out from under it.
	req, _ := http.NewRequest("POST", w.fk.URL+"/api/v1/auth/login", strings.NewReader(`{"username":"test","password":"`+grimPassword+`"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	out := decode[struct {
		JobID int64 `json:"job_id"`
	}](t, w.c.mustDo("POST", "/integrations/grimmory/sync", nil, http.StatusAccepted))
	j := w.c.jobEnded(out.JobID)
	if j.State != "failed" || !strings.Contains(j.Error, "Connect again with your Grimmory password") {
		t.Fatalf("the sync: %s %q", j.State, j.Error)
	}
	if st := w.status(); !st.NeedsLogin || st.LastOutcome != "failed" {
		t.Fatalf("status: %+v", st)
	}
	logins := w.fk.Logins
	rec := w.c.do("POST", "/integrations/grimmory/sync", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Connect again") {
		t.Fatalf("sync after the sign-in died: %d %s", rec.Code, rec.Body)
	}
	if w.fk.Logins != logins {
		t.Fatal("the server tried to sign in again by itself")
	}
	w.connect()
	w.sync()
}

func TestGrimmoryAServerThatSpellsItsSignInAnswerAnotherWayIsStillSignedInTo(t *testing.T) {
	for name, set := range map[string]func(*grimmoryfake.Server){
		"wrapped": func(f *grimmoryfake.Server) { f.Wrap = true },
		"snake":   func(f *grimmoryfake.Server) { f.Snake = true },
	} {
		t.Run(name, func(t *testing.T) {
			w := newGrimWorld(t)
			set(w.fk)
			w.addSapiens()
			w.connect()
			w.sync()
			if n := w.bookCount(); n != 1 {
				t.Fatalf("books: %d", n)
			}
		})
	}
}

func TestGrimmoryAServerWithNoPagedRouteIsStillSynced(t *testing.T) {
	w := newGrimWorld(t)
	w.fk.NoPaging = true
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()
	if n := w.bookCount(); n != 2 {
		t.Fatalf("books: %d", n)
	}
}

func TestGrimmoryAServerThatIgnoresThePageNumberDoesNotMakeTheSyncLoop(t *testing.T) {
	w := newGrimWorld(t)
	w.fk.PageIgnored = true
	for i := 0; i < grimPageSize+10; i++ {
		w.fk.Add(grimmoryfake.Book{ID: 2000 + i, Title: "Vol " + strconv.Itoa(i), Authors: []string{"A. B."}})
	}
	w.connect()
	done := make(chan struct{})
	go func() { w.sync(); close(done) }()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the sync kept asking for pages a server that ignores the page number sends again")
	}
	if n := w.bookCount(); n != grimPageSize {
		t.Fatalf("books: %d, want the %d the one page held", n, grimPageSize)
	}
}

func TestGrimmoryOfflineModeRefusesEverythingThatWouldReachGrimmory(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	calls := len(w.fk.Calls)

	t.Setenv("TIPPANI_OFFLINE", "1")
	for _, c := range []struct{ method, path string }{{"POST", "/integrations/grimmory/sync"}, {"GET", "/integrations/grimmory/libraries"}} {
		rec := w.c.do(c.method, c.path, nil)
		if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "offline mode") {
			t.Errorf("%s %s offline: %d %s", c.method, c.path, rec.Code, rec.Body)
		}
	}
	rec := w.c.do("PUT", "/integrations/grimmory", map[string]any{"address": w.fk.URL, "username": "test", "password": grimPassword})
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("connect offline: %d %s", rec.Code, rec.Body)
	}
	if !w.status().Offline {
		t.Error("status does not say the server is offline")
	}
	if len(w.fk.Calls) != calls {
		t.Fatalf("something reached Grimmory while offline: %v", w.fk.Calls[calls:])
	}
}

func TestGrimmoryAPressWhileASyncIsRunningIsAnsweredWithThatSyncAndMakesNoSecond(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.Gate = make(chan struct{})

	first := decode[struct {
		JobID   int64 `json:"job_id"`
		Running bool  `json:"running"`
	}](t, w.c.mustDo("POST", "/integrations/grimmory/sync", nil, http.StatusAccepted))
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
	}](t, w.c.mustDo("POST", "/integrations/grimmory/sync", nil, http.StatusOK))
	if second.JobID != first.JobID || !second.Running {
		t.Fatalf("a second press: %+v, the first was %d", second, first.JobID)
	}
	close(w.fk.Gate)
	if j := w.c.jobEnded(first.JobID); j.State != "succeeded" {
		t.Fatalf("the sync: %s %s", j.State, j.Error)
	}
	if n := w.bookCount(); n != 1 {
		t.Fatalf("books: %d", n)
	}
}

func TestGrimmoryAnotherReaderNeverSeesMyGrimmoryOrMyFileTypes(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	if st := decode[grimStatusOut](t, bob.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK)); st.Connected {
		t.Fatal("bob sees alice's connection")
	}
	bob.mustDo("POST", "/integrations/grimmory/sync", nil, http.StatusConflict)
	bob.mustDo("POST", "/books", map[string]any{"title": "Sapiens", "author": "Yuval Noah Harari"}, http.StatusCreated)
	list := decode[struct {
		Books []grimBookOut `json:"books"`
	}](t, bob.mustDo("GET", "/books", nil, http.StatusOK))
	if len(list.Books) != 1 || len(list.Books[0].Formats) != 0 {
		t.Fatalf("bob's book wears alice's file types: %+v", list.Books)
	}
}

func TestGrimmoryTheServerSaysItHandlesGrimmoryItself(t *testing.T) {
	srv := newTestServer(t)
	caps := decode[struct {
		Revision int      `json:"api_revision"`
		Features []string `json:"features"`
	}](t, signupAdmin(t, srv.Handler()).do("GET", "/capabilities", nil))
	found := false
	for _, f := range caps.Features {
		found = found || f == "grimmory-sync"
	}
	if !found || caps.Revision < 21 {
		t.Fatalf("capabilities: %+v", caps)
	}
}

func TestGrimmoryARestoredBackupKeepsMyConnectionMyChosenLibrariesMyLinkedBooksAndTheirFileTypes(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	backupNow(w.c)

	w.c.mustDo("DELETE", "/integrations/grimmory", nil, http.StatusOK)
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
	if f := w.books()["Sapiens"].Formats; len(f) != 1 {
		t.Fatalf("file types after the restore: %+v", f)
	}
	if job := w.sync(); job.Counts["created"] != 0.0 || w.bookCount() != 1 {
		t.Fatalf("a sync after the restore: %v, %d books", job.Counts, w.bookCount())
	}
}

func TestGrimmoryADeletedAccountComesBackWithItsLinkedBooksAndFileTypesButNotItsSignIn(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	w.connectAs(bob)
	bob.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1"}}, http.StatusOK)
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
	if st := decode[grimStatusOut](t, again.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK)); st.Connected {
		t.Fatal("a restored account came back signed in to Grimmory")
	}
	restored := decode[struct {
		Books []grimBookOut `json:"books"`
	}](t, again.mustDo("GET", "/books", nil, http.StatusOK))
	if len(restored.Books) != 1 || len(restored.Books[0].Formats) != 1 {
		t.Fatalf("the restored book's file types: %+v", restored.Books)
	}
	w.connectAs(again)
	again.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1"}}, http.StatusOK)
	job := w.syncAs(again)
	if job.Counts["created"] != 0.0 {
		t.Fatalf("after reconnecting: %v (the link should have come back with the account)", job.Counts)
	}
}
