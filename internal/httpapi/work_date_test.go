package httpapi

// A work's month and day beside its year (ADR-0993), through the API only.
//
// WHAT THIS KNOWS: the addresses a reader's client uses for books and films and their bulk edits, the fill, re-verify and
// cover-refetch routes, the two sync routes and their fakes, the EPUB upload, the Markdown export and import, and the JSON
// fields published_md and release_md, which are the contract a client is told.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tippani/internal/abs/absfake"
	"tippani/internal/grimmory/grimmoryfake"
	"tippani/internal/metadata"
)

type datedWork struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  int    `json:"published_year"`
	MD    string `json:"published_md"`
	Film  int    `json:"release_year"`
	FilmM string `json:"release_md"`
}

func (c *testClient) work(path string, id int64) datedWork {
	c.t.Helper()
	return decode[datedWork](c.t, c.mustDo("GET", path+"/"+itoa(id), nil, http.StatusOK))
}

func (c *testClient) makeWork(path string, body map[string]any) datedWork {
	c.t.Helper()
	return decode[datedWork](c.t, c.mustDo("POST", path, body, http.StatusCreated))
}

// wantBook and wantFilm read the work back, so what is asserted is what is kept.
func wantBook(c *testClient, id int64, year int, md, when string) {
	c.t.Helper()
	if got := c.work("/books", id); got.Year != year || got.MD != md {
		c.t.Fatalf("%s: the book is %d %q, want %d %q", when, got.Year, got.MD, year, md)
	}
}

func wantFilm(c *testClient, id int64, year int, md, when string) {
	c.t.Helper()
	if got := c.work("/movies", id); got.Film != year || got.FilmM != md {
		c.t.Fatalf("%s: the film is %d %q, want %d %q", when, got.Film, got.FilmM, year, md)
	}
}

func TestABookKeepsItsPublicationDayUntilTheYearChanges(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	c := signupAdmin(t, h)
	b := c.makeWork("/books", map[string]any{"title": "Nausea", "published_year": 1938, "published_md": "04-01"})
	wantBook(c, b.ID, 1938, "04-01", "created")

	list := decode[struct {
		Books []datedWork `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, http.StatusOK))
	if len(list.Books) != 1 || list.Books[0].MD != "04-01" {
		t.Fatalf("the list row: %+v", list.Books)
	}

	path := "/books/" + itoa(b.ID)
	// A client that has never heard of the field saves the book.
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1938, "subtitle": "a novel"}, http.StatusOK)
	wantBook(c, b.ID, 1938, "04-01", "a save that said nothing of it")
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1938, "published_md": "05"}, http.StatusOK)
	wantBook(c, b.ID, 1938, "05", "a month alone")
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1938, "published_md": ""}, http.StatusOK)
	wantBook(c, b.ID, 1938, "", "cleared")
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1938, "published_md": "04-01"}, http.StatusOK)
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1939}, http.StatusOK)
	wantBook(c, b.ID, 1939, "", "another year, and no date said with it")
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 1938, "published_md": "04-01"}, http.StatusOK)
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": 0}, http.StatusOK)
	wantBook(c, b.ID, 0, "", "the year taken away")

	for _, bad := range []map[string]any{
		{"published_year": 0, "published_md": "04-01"},
		{"published_year": 1938, "published_md": "13"},
		{"published_year": 1938, "published_md": "00"},
		{"published_year": 1938, "published_md": "02-30"},
		{"published_year": 1938, "published_md": "02-29"},
		{"published_year": 1938, "published_md": "4-1"},
		{"published_year": 1938, "published_md": "04-01-1938"},
	} {
		bad["title"] = "Nausea"
		c.mustDo("PUT", path, bad, http.StatusBadRequest)
		c.mustDo("POST", "/books", bad, http.StatusBadRequest)
	}
	// A leap day, before the common era and after it.
	c.mustDo("PUT", path, map[string]any{"title": "Nausea", "published_year": -44, "published_md": "02-29"}, http.StatusOK)
	wantBook(c, b.ID, -44, "02-29", "a BCE leap day")

	other := addUser(t, h, c, "second")
	other.mustDo("PUT", path, map[string]any{"title": "Mine", "published_year": 1938, "published_md": "01-02"}, http.StatusNotFound)
	other.mustDo("GET", path, nil, http.StatusNotFound)
	wantBook(c, b.ID, -44, "02-29", "after another reader's save")
}

func TestAFilmKeepsItsReleaseDayUntilTheYearChanges(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	c := signupAdmin(t, h)
	m := c.makeWork("/movies", map[string]any{"title": "Metropolis", "release_year": 1927, "release_md": "01-10"})
	wantFilm(c, m.ID, 1927, "01-10", "created")
	list := decode[struct {
		Movies []datedWork `json:"movies"`
	}](t, c.mustDo("GET", "/movies", nil, http.StatusOK))
	if len(list.Movies) != 1 || list.Movies[0].FilmM != "01-10" {
		t.Fatalf("the list row: %+v", list.Movies)
	}
	path := "/movies/" + itoa(m.ID)
	c.mustDo("PUT", path, map[string]any{"title": "Metropolis", "release_year": 1927}, http.StatusOK)
	wantFilm(c, m.ID, 1927, "01-10", "a save that said nothing of it")
	c.mustDo("PUT", path, map[string]any{"title": "Metropolis", "release_year": 1926}, http.StatusOK)
	wantFilm(c, m.ID, 1926, "", "another year")
	c.mustDo("PUT", path, map[string]any{"title": "Metropolis", "release_year": 1927, "release_md": "02-30"}, http.StatusBadRequest)
	other := addUser(t, h, c, "second")
	other.mustDo("PUT", path, map[string]any{"title": "Mine", "release_year": 1927, "release_md": "01-10"}, http.StatusNotFound)
	wantFilm(c, m.ID, 1926, "", "after another reader's save")
}

func TestABulkEditOfTheYearDropsTheDayOnlyWhereTheYearChanges(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	same := c.makeWork("/books", map[string]any{"title": "A", "published_year": 1938, "published_md": "04-01"})
	moved := c.makeWork("/books", map[string]any{"title": "B", "published_year": 1937, "published_md": "06-02"})
	c.mustDo("POST", "/books/bulk", map[string]any{"ids": []int64{same.ID, moved.ID}, "published_year": 1938}, http.StatusOK)
	wantBook(c, same.ID, 1938, "04-01", "bulk, same year")
	wantBook(c, moved.ID, 1938, "", "bulk, new year")

	fs := c.makeWork("/movies", map[string]any{"title": "C", "release_year": 1927, "release_md": "01-10"})
	fm := c.makeWork("/movies", map[string]any{"title": "D", "release_year": 1926, "release_md": "02-03"})
	c.mustDo("POST", "/movies/bulk", map[string]any{"ids": []int64{fs.ID, fm.ID}, "release_year": 1927}, http.StatusOK)
	wantFilm(c, fs.ID, 1927, "01-10", "bulk, same year")
	wantFilm(c, fm.ID, 1927, "", "bulk, new year")
}

// datedTMDB answers for one film, whose date the test can change.
func datedTMDB(t *testing.T, srv *Server, date *string) {
	t.Helper()
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/movie/603") {
			_, _ = w.Write([]byte(`{"id":603,"title":"The Matrix","overview":"Neo.","release_date":"` + *date + `"}`))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(fake.Close)
	srv.TMDB.Key = "testkey"
	srv.TMDB.BaseURL = fake.URL
}

func TestAFilmAddedOrRefetchedTakesTheSourcesDayAndNeverReplacesMine(t *testing.T) {
	srv := newTestServer(t)
	date := "1999-03-31"
	datedTMDB(t, srv, &date)
	c := signupAdmin(t, srv.Handler())
	m := c.makeWork("/movies", map[string]any{"source": "tmdb", "source_id": "603"})
	wantFilm(c, m.ID, 1999, "03-31", "added from TMDB")
	path := "/movies/" + itoa(m.ID)
	refetch := map[string]any{"source": "tmdb", "source_id": "603"}

	c.mustDo("PUT", path, map[string]any{"title": "The Matrix", "release_year": 1999, "release_md": "06-11", "tmdb_id": 603}, http.StatusOK)
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 1999, "06-11", "a refetch over the day I typed")

	c.mustDo("PUT", path, map[string]any{"title": "The Matrix", "release_year": 1999, "release_md": "", "tmdb_id": 603}, http.StatusOK)
	date = "1999"
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 1999, "", "a source that gives only the year")

	date = "1999-03"
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 1999, "", "a source that gives the month, after I cleared it")

	// The source now says another year: the year is replaced, as a refetch does, and takes its own day.
	date = "2000-05-04"
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 2000, "", "a refetch that changes the year, after I cleared it")
}

func booksAnswering(srv *Server, year *int, md *string) {
	srv.searchBooks = func(context.Context, string, string, string, string) ([]metadata.BookCandidate, error) {
		return []metadata.BookCandidate{{Source: "google", GoogleID: "g1", Title: "Nausea", Author: "Jean-Paul Sartre",
			ISBN13: "9780811201889", PublishedYear: *year, PublishedMD: *md}}, nil
	}
}

func (c *testClient) fillBooks(ids ...int64) []string {
	c.t.Helper()
	res := decode[struct {
		Results []struct {
			Status string   `json:"status"`
			Error  string   `json:"error"`
			Filled []string `json:"filled"`
		} `json:"results"`
	}](c.t, c.mustDo("POST", "/metadata/fill", map[string]any{"book_ids": ids}, http.StatusOK))
	var filled []string
	for _, r := range res.Results {
		if r.Status != "ok" {
			c.t.Fatalf("fill: %+v", r)
		}
		filled = append(filled, r.Filled...)
	}
	return filled
}

func TestFillGapsFillsTheDayOnlyInTheYearTheBookKeeps(t *testing.T) {
	srv := newTestServer(t)
	year, md := 1938, "04-01"
	booksAnswering(srv, &year, &md)
	c := signupAdmin(t, srv.Handler())
	body := func(extra map[string]any) map[string]any {
		extra["title"], extra["isbn"] = "Nausea", "9780811201889"
		return extra
	}
	// Each on a reader of their own, because a library holds an ISBN once.
	one := func(name string, extra map[string]any) (*testClient, int64) {
		u := addUser(t, srv.Handler(), c, name)
		return u, u.makeWork("/books", body(extra)).ID
	}
	bare, bareID := one("bare", map[string]any{})
	agrees, agreesID := one("agrees", map[string]any{"published_year": 1938})
	differs, differsID := one("differs", map[string]any{"published_year": 1949})
	typed, typedID := one("typed", map[string]any{"published_year": 1938, "published_md": "11-10"})

	bare.fillBooks(bareID)
	wantBook(bare, bareID, 1938, "04-01", "no year: the year and its day are filled")
	if filled := agrees.fillBooks(agreesID); !strings.Contains(strings.Join(filled, ","), "published_md") {
		t.Errorf("the fill does not say it filled the day: %v", filled)
	}
	wantBook(agrees, agreesID, 1938, "04-01", "the same year: the day is filled")
	differs.fillBooks(differsID)
	wantBook(differs, differsID, 1949, "", "another year kept: no day from 1938")
	typed.fillBooks(typedID)
	wantBook(typed, typedID, 1938, "11-10", "a day I typed")
}

type datedReverify struct {
	Items []struct {
		Diffs []struct {
			Field  string `json:"field"`
			Stored any    `json:"stored"`
			Fresh  any    `json:"fresh"`
		} `json:"diffs"`
	} `json:"items"`
}

func (c *testClient) offeredDate(id int64) (stored, fresh any, offered bool) {
	c.t.Helper()
	res := decode[datedReverify](c.t, c.mustDo("POST", "/metadata/reverify", map[string]any{"book_ids": []int64{id}}, http.StatusOK))
	for _, d := range res.Items[0].Diffs {
		if d.Field == "published_md" {
			return d.Stored, d.Fresh, true
		}
	}
	return nil, nil, false
}

func TestAReverifyOffersTheDayWithItsYearAndWritesItOnlyThere(t *testing.T) {
	srv := newTestServer(t)
	year, md := 1938, "04-01"
	booksAnswering(srv, &year, &md)
	c := signupAdmin(t, srv.Handler())
	b := c.makeWork("/books", map[string]any{"title": "Nausea", "isbn": "9780811201889", "published_year": 1949})

	if _, fresh, ok := c.offeredDate(b.ID); !ok || fresh != "1938-04-01" {
		t.Fatalf("offered %v %v", ok, fresh)
	}
	apply := func(set map[string]any) string {
		t.Helper()
		res := decode[reverifyApplyResp](t, c.mustDo("POST", "/metadata/reverify/apply", map[string]any{
			"items": []map[string]any{{"type": "book", "id": b.ID, "set": set, "source": "google"}},
		}, http.StatusOK))
		if !res.Results[0].OK {
			t.Fatalf("apply: %+v", res.Results[0])
		}
		return res.Results[0].Note
	}
	if note := apply(map[string]any{"published_md": "1938-04-01"}); !strings.Contains(note, "month and day left") {
		t.Errorf("the day without its year: note %q", note)
	}
	wantBook(c, b.ID, 1949, "", "the day taken and the year not")
	apply(map[string]any{"published_year": 1938, "published_md": "1938-04-01"})
	wantBook(c, b.ID, 1938, "04-01", "both taken")
	if _, _, ok := c.offeredDate(b.ID); ok {
		t.Error("a day is offered over the one the book has")
	}
	md = "05-05"
	if _, _, ok := c.offeredDate(b.ID); ok {
		t.Error("a supplier's other day in the same year is offered over mine")
	}
	for _, bad := range []any{"1938", "1938-13-01", "04-01"} {
		res := decode[reverifyApplyResp](t, c.mustDo("POST", "/metadata/reverify/apply", map[string]any{
			"items": []map[string]any{{"type": "book", "id": b.ID, "set": map[string]any{"published_md": bad}}},
		}, http.StatusOK))
		if res.Results[0].OK {
			t.Errorf("%v was accepted", bad)
		}
	}
}

func TestACoversRefetchThatFillsTheYearFillsItsDay(t *testing.T) {
	srv := newTestServer(t)
	year, md := 1938, "04-01"
	booksAnswering(srv, &year, &md)
	c := signupAdmin(t, srv.Handler())
	b := c.makeWork("/books", map[string]any{"title": "Nausea", "isbn": "9780811201889"})
	c.mustDo("POST", "/covers/refetch", map[string]any{"missing_only": true}, http.StatusOK)
	wantBook(c, b.ID, 1938, "04-01", "after the refetch")
}

func TestAnEPUBsOwnDayIsTakenOnlyWhenItIsOne(t *testing.T) {
	for _, tc := range []struct{ date, md string }{
		{"2009-09-22", "09-22"},
		{"2009-09-22T00:00:00+00:00", "09-22"},
		{"2009-09", "09"},
		{"2009", ""},
		{"2009-01-01", ""},                // what writes this file puts for a year alone
		{"2009-09-21T18:30:00+00:00", ""}, // a local midnight written in another zone
	} {
		c := signupAdmin(t, newTestServer(t).Handler())
		book := c.newBook("Dust of Dreams")
		meta := strings.Replace(dustMeta, "<dc:date>2009-09-22</dc:date>", "<dc:date>"+tc.date+"</dc:date>", 1)
		c.putSource(sourceFields("book", book), "dust.epub", epubWithMeta(t, meta))
		c.fillBooks(book)
		wantBook(c, book, 2009, tc.md, "from a file dated "+tc.date)
	}
}

func TestGrimmorysDayComesWithTheBookAndTheFirstOfJanuaryDoesNot(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()    // 1965-08-01
	w.addSapiens() // 2015-01-01, which is how a year alone is kept there
	w.connect()
	w.sync()
	dune, sapiens := w.idOf("Dune"), w.idOf("Sapiens")
	wantBook(w.c, dune, 1965, "08-01", "a book Grimmory dated")
	wantBook(w.c, sapiens, 2015, "", "a year alone")

	// My own day stays through later syncs.
	w.editBook(dune, func(m map[string]any) { m["published_md"] = "06-01" })
	w.sync()
	wantBook(w.c, dune, 1965, "06-01", "after another sync")
}

func TestADateChangedInGrimmoryComesBackWithItsDay(t *testing.T) {
	w := newGrimWorld(t)
	w.republic()
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.editBook(id, func(m map[string]any) { m["published_year"] = 1850; m["published_md"] = "02-02" })
	w.patch(map[string]any{"push_metadata": true})
	w.sync()
	wantBook(w.c, id, 1850, "02-02", "after sending")

	w.fk.Set(40, func(b *grimmoryfake.Book) { b.PublishedDate = "1851-03-04" })
	w.sync()
	wantBook(w.c, id, 1851, "03-04", "Grimmory's edit")
}

func TestAudiobookshelfsDayComesWhereItsYearAgrees(t *testing.T) {
	w := newABSWorld(t)
	w.fk.Add(absfake.Item{ID: "a", Title: "Nausea", Author: "Jean-Paul Sartre", Year: "1938", PublishedDate: "1938-04-01"})
	w.fk.Add(absfake.Item{ID: "b", Title: "The Wall", Author: "Jean-Paul Sartre", Year: "1939", PublishedDate: "1948-05-06"})
	w.connect()
	w.sync()
	got := map[string]datedWork{}
	list := decode[struct {
		Books []datedWork `json:"books"`
	}](t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	for _, b := range list.Books {
		got[b.Title] = b
	}
	if b := got["Nausea"]; b.Year != 1938 || b.MD != "04-01" {
		t.Errorf("Nausea: %d %q", b.Year, b.MD)
	}
	if b := got["The Wall"]; b.Year != 1939 || b.MD != "" {
		t.Errorf("The Wall, whose date is another year's: %d %q", b.Year, b.MD)
	}
}

func TestAWorksDaySurvivesTheExportAndImport(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	b := c.makeWork("/books", map[string]any{"title": "Nausea", "author": "Jean-Paul Sartre", "published_year": 1938, "published_md": "04-01"})
	c.mustDo("POST", "/annotations", map[string]any{"book_id": b.ID, "quote": "Things are bad."}, http.StatusCreated)
	m := c.makeWork("/movies", map[string]any{"title": "Metropolis", "media_type": "movie", "release_year": 1927, "release_md": "01"})
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": m.ID, "quote": "Moloch!"}, http.StatusCreated)

	bookFile := c.mustDo("GET", "/books/"+itoa(b.ID)+"/export?format=md", nil, http.StatusOK).Body.String()
	filmFile := c.mustDo("GET", "/movies/"+itoa(m.ID)+"/export", nil, http.StatusOK).Body.String()
	for file, line := range map[string]string{bookFile: "\nmonth_day: 04-01\n", filmFile: "\nmonth_day: 01\n"} {
		if !strings.Contains(file, line) {
			t.Fatalf("the export is missing %q:\n%s", line, file)
		}
	}
	other := addUser(t, h, c, "second")
	for name, file := range map[string]string{"nausea.md": bookFile, "metropolis.md": filmFile} {
		if rec := other.importApprove("/import/markdown", name, []byte(file)); rec.Code != http.StatusOK {
			t.Fatalf("import %s: %d %s", name, rec.Code, rec.Body)
		}
	}
	books := decode[struct {
		Books []datedWork `json:"books"`
	}](t, other.mustDo("GET", "/books", nil, http.StatusOK))
	films := decode[struct {
		Movies []datedWork `json:"movies"`
	}](t, other.mustDo("GET", "/movies", nil, http.StatusOK))
	if len(books.Books) != 1 || books.Books[0].MD != "04-01" {
		t.Errorf("the book came back as %+v", books.Books)
	}
	if len(films.Movies) != 1 || films.Movies[0].FilmM != "01" {
		t.Errorf("the film came back as %+v", films.Movies)
	}

	// Importing over a work that has its own day keeps it.
	other.mustDo("PUT", "/books/"+itoa(books.Books[0].ID), map[string]any{"title": "Nausea", "author": "Jean-Paul Sartre", "published_year": 1938, "published_md": "11-10"}, http.StatusOK)
	if rec := other.importApprove("/import/markdown", "nausea.md", []byte(bookFile)); rec.Code != http.StatusOK {
		t.Fatalf("second import: %d %s", rec.Code, rec.Body)
	}
	wantBook(other, books.Books[0].ID, 1938, "11-10", "a second import")

	// A date the calendar does not have is left out, and the import goes on.
	bad := strings.Replace(bookFile, "month_day: 04-01", "month_day: 02-30", 1)
	third := addUser(t, h, c, "third")
	if rec := third.importApprove("/import/markdown", "bad.md", []byte(bad)); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	got := onlyDated(t, third)
	if got.Year != 1938 || got.MD != "" {
		t.Errorf("an impossible day: %d %q", got.Year, got.MD)
	}
}

func onlyDated(t *testing.T, c *testClient) datedWork {
	t.Helper()
	list := decode[struct {
		Books []datedWork `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, http.StatusOK))
	if len(list.Books) != 1 {
		t.Fatalf("books: %+v", list.Books)
	}
	return list.Books[0]
}
