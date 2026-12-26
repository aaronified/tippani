package httpapi

// The date sweep, as a reader meets it: they have works with a year and nothing more, press one button, and read what
// happened to each (ADR-0993). Suppliers are fakes that count what they were asked; everything else goes through the API.

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"tippani/internal/abs/absfake"
	"tippani/internal/grimmory/grimmoryfake"
	"tippani/internal/metadata"
	"tippani/internal/outbound"
)

type sweptRow struct {
	Type       string   `json:"type"`
	ID         int64    `json:"id"`
	Outcome    string   `json:"outcome"`
	Year       int      `json:"year"`
	MD         string   `json:"md"`
	Source     string   `json:"source"`
	SourceYear int      `json:"source_year"`
	SourceMD   string   `json:"source_md"`
	Asked      []string `json:"asked"`
	Cannot     []string `json:"cannot"`
	Problems   []struct {
		Source string `json:"source"`
		Why    string `json:"why"`
	} `json:"problems"`
}

type swept struct {
	Filled   int        `json:"filled"`
	None     int        `json:"none"`
	Disagree int        `json:"disagree"`
	Unlinked int        `json:"unlinked"`
	Failed   int        `json:"failed"`
	Kept     int        `json:"kept"`
	Works    []sweptRow `json:"works"`
}

func (s swept) of(t *testing.T, kind string, id int64) sweptRow {
	t.Helper()
	for _, r := range s.Works {
		if r.Type == kind && r.ID == id {
			return r
		}
	}
	t.Fatalf("no line for %s %d in %+v", kind, id, s.Works)
	return sweptRow{}
}

// sweep presses the button and waits for the job's end, then reads its result.
func (c *testClient) sweep() swept {
	c.t.Helper()
	job := c.mustStart("dates", map[string]any{})
	c.waitJob(job.ID, "succeeded")
	return decode[struct {
		Result swept `json:"result"`
	}](c.t, c.mustDo("GET", "/jobs/"+itoa(job.ID)+"/result", nil, http.StatusOK)).Result
}

// suppliers is what the fakes answer with, and how often they were asked.
type suppliers struct {
	mu      sync.Mutex
	films   map[string]string                 // TMDB id -> release date; "500" answers with that status
	volumes map[string]metadata.BookCandidate // Google volume id
	isbns   map[string]metadata.BookCandidate
	isbnErr error
	asked   []string
}

func (f *suppliers) note(what string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, what)
}

func (f *suppliers) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.asked)
}

func sweepWorld(t *testing.T) (*Server, *suppliers, *testClient) {
	t.Helper()
	srv := newTestServer(t)
	srv.datePause = 0
	f := &suppliers{films: map[string]string{}, volumes: map[string]metadata.BookCandidate{}, isbns: map[string]metadata.BookCandidate{}}
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/movie/")
		f.note("tmdb " + id)
		date, ok := f.films[id]
		if code, err := strconv.Atoi(date); err == nil && code >= 400 && len(date) == 3 {
			w.WriteHeader(code)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `{"id":%s,"title":"A film","release_date":"%s"}`, id, date)
	}))
	t.Cleanup(tmdb.Close)
	srv.TMDB.Key, srv.TMDB.BaseURL = "secretkey", tmdb.URL
	srv.googleVolume = func(_ context.Context, id, _ string) (*metadata.BookCandidate, error) {
		f.note("google " + id)
		if c, ok := f.volumes[id]; ok {
			return &c, nil
		}
		return nil, fmt.Errorf("google books: volume %q not found", id)
	}
	srv.googleISBN = func(_ context.Context, isbn, _ string) ([]metadata.BookCandidate, error) {
		f.note("isbn " + isbn)
		if f.isbnErr != nil {
			return nil, f.isbnErr
		}
		if c, ok := f.isbns[isbn]; ok {
			return []metadata.BookCandidate{c}, nil
		}
		return nil, nil
	}
	return srv, f, signupAdmin(t, srv.Handler())
}

// yearOnlyFilm is a film typed by hand and then pinned to a TMDB record, so nothing has been looked up for it yet.
func (c *testClient) yearOnlyFilm(title string, year int, tmdb int64) int64 {
	c.t.Helper()
	id := c.makeWork("/movies", map[string]any{"title": title, "media_type": "movie", "release_year": year}).ID
	c.mustDo("PUT", "/movies/"+itoa(id), map[string]any{"title": title, "release_year": year, "tmdb_id": tmdb}, http.StatusOK)
	return id
}

func (c *testClient) yearOnlyBook(title string, year int, extra map[string]any) int64 {
	c.t.Helper()
	body := map[string]any{"title": title, "author": "Somebody", "published_year": year}
	for k, v := range extra {
		body[k] = v
	}
	return c.makeWork("/books", body).ID
}

func TestTheSweepFillsEachWorkFromWhatItIsLinkedTo(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.films["603"] = "1999-03-31"
	f.volumes["vol1"] = metadata.BookCandidate{PublishedYear: 1938, PublishedMD: "04-01"}
	f.isbns["9780811201889"] = metadata.BookCandidate{PublishedYear: 1942, PublishedMD: "05"}
	film := c.yearOnlyFilm("The Matrix", 1999, 603)
	byID := c.yearOnlyBook("Nausea", 1938, map[string]any{"google_id": "vol1"})
	byISBN := c.yearOnlyBook("The Stranger", 1942, map[string]any{"isbn": "9780811201889"})

	got := c.sweep()
	if got.Filled != 3 || got.None+got.Disagree+got.Unlinked+got.Failed+got.Kept != 0 {
		t.Fatalf("%+v", got)
	}
	wantFilm(c, film, 1999, "03-31", "TMDB's day")
	wantBook(c, byID, 1938, "04-01", "Google's volume")
	wantBook(c, byISBN, 1942, "05", "the ISBN, to the month it gives and no further")
	if r := got.of(t, "book", byID); r.Source != "google" || r.MD != "04-01" {
		t.Errorf("the line does not say who gave it: %+v", r)
	}

	// Pressed again: what was filled is not asked about.
	before := f.count()
	if again := c.sweep(); len(again.Works) != 0 || f.count() != before {
		t.Errorf("a second press walked %d works and made %d requests", len(again.Works), f.count()-before)
	}
}

func TestTheSweepShowsBothYearsAndChangesNothingWhereTheyDisagree(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.films["603"] = "2000-05-04"
	f.volumes["vol1"] = metadata.BookCandidate{PublishedYear: 1987} // a reprint's year, and no more
	film := c.yearOnlyFilm("The Matrix", 1999, 603)
	book := c.yearOnlyBook("Nausea", 1938, map[string]any{"google_id": "vol1"})

	got := c.sweep()
	if got.Disagree != 2 || got.Filled != 0 {
		t.Fatalf("%+v", got)
	}
	if r := got.of(t, "movie", film); r.Year != 1999 || r.SourceYear != 2000 || r.SourceMD != "05-04" || r.Source != "tmdb" {
		t.Errorf("the film's line: %+v", r)
	}
	if r := got.of(t, "book", book); r.Year != 1938 || r.SourceYear != 1987 {
		t.Errorf("the book's line: %+v", r)
	}
	wantFilm(c, film, 1999, "", "another year's day")
	wantBook(c, book, 1938, "", "another year")
}

func TestTheSweepLeavesWhatIClearedAlone(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.films["603"] = "1999-03-31"
	film := c.makeWork("/movies", map[string]any{"title": "The Matrix", "media_type": "movie", "release_year": 1999,
		"release_md": "06-11"}).ID
	c.mustDo("PUT", "/movies/"+itoa(film), map[string]any{"title": "The Matrix", "release_year": 1999, "release_md": "", "tmdb_id": 603}, http.StatusOK)

	got := c.sweep()
	if got.Kept != 1 || len(got.Works) != 0 || f.count() != 0 {
		t.Fatalf("a cleared day was asked about: %+v, %d requests", got, f.count())
	}
	wantFilm(c, film, 1999, "", "the day I cleared")
}

func TestTheSweepSaysWhyAWorkGotNoDate(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.films["1"] = "1999"
	f.films["2"] = "500"
	yearOnly := c.yearOnlyFilm("Year only", 1999, 1)
	broken := c.yearOnlyFilm("Broken", 1999, 2)
	typed := c.yearOnlyBook("Typed by hand", 1950, nil)
	olOnly := c.yearOnlyBook("From Open Library", 1951, map[string]any{"openlibrary_id": "OL1W"})
	undated := c.yearOnlyBook("No year", 0, map[string]any{"google_id": "vol1"})

	got := c.sweep()
	if got.None != 1 || got.Failed != 1 || got.Unlinked != 2 || len(got.Works) != 4 {
		t.Fatalf("%+v", got)
	}
	if r := got.of(t, "movie", yearOnly); r.Outcome != "none" || strings.Join(r.Asked, ",") != "tmdb" {
		t.Errorf("a source with only the year: %+v", r)
	}
	r := got.of(t, "movie", broken)
	if r.Outcome != "failed" || len(r.Problems) != 1 || r.Problems[0].Source != "tmdb" || !strings.Contains(r.Problems[0].Why, "500") {
		t.Fatalf("a source that failed: %+v", r)
	}
	if strings.Contains(fmt.Sprintf("%+v", got), "secretkey") {
		t.Error("the result carries the server's key")
	}
	if r := got.of(t, "book", typed); r.Outcome != "unlinked" || len(r.Cannot) != 0 {
		t.Errorf("a book linked to nothing: %+v", r)
	}
	if r := got.of(t, "book", olOnly); r.Outcome != "unlinked" || strings.Join(r.Cannot, ",") != "openlibrary" {
		t.Errorf("a book linked only to Open Library: %+v", r)
	}
	for _, r := range got.Works {
		if r.Type == "book" && r.ID == undated {
			t.Errorf("a work with no year was walked: %+v", r)
		}
	}
}

func TestTheSweepTakesADayFromALaterSourceOverAnEarlierMonth(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.volumes["vol1"] = metadata.BookCandidate{PublishedYear: 1938, PublishedMD: "04"}
	f.isbns["9780811201889"] = metadata.BookCandidate{PublishedYear: 1938, PublishedMD: "04-01"}
	book := c.yearOnlyBook("Nausea", 1938, map[string]any{"google_id": "vol1", "isbn": "9780811201889"})

	got := c.sweep()
	wantBook(c, book, 1938, "04-01", "the fuller of the two")
	if r := got.of(t, "book", book); r.Source != "isbn" {
		t.Errorf("%+v", r)
	}
}

func TestTheSweepReadsTheAttachedEPUBWithNoNetwork(t *testing.T) {
	t.Setenv(outbound.EnvVar, "1")
	_, f, c := sweepWorld(t)
	book := c.yearOnlyBook("Dust of Dreams", 2009, nil)
	c.putSource(sourceFields("book", book), "dust.epub", epubWithMeta(t, dustMeta))
	online := c.yearOnlyBook("Nausea", 1938, map[string]any{"google_id": "vol1"})

	got := c.sweep()
	wantBook(c, book, 2009, "09-22", "the file's own date")
	r := got.of(t, "book", online)
	if r.Outcome != "failed" || len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Why, "switched off") {
		t.Errorf("offline: %+v", r)
	}
	if f.count() != 0 {
		t.Errorf("offline, and %d requests went out: %v", f.count(), f.asked)
	}
}

// mobiDated is the smallest MOBI that says when it was published: a header record holding that date, and one of text.
func mobiDated(date string) []byte {
	be := binary.BigEndian
	text := []byte("<html><body><p>A paragraph of the book.</p></body></html>")
	rec0 := make([]byte, 16+264)
	be.PutUint16(rec0[0:], 1) // not compressed
	be.PutUint32(rec0[4:], uint32(len(text)))
	be.PutUint16(rec0[8:], 1) // one record of text
	be.PutUint16(rec0[10:], 4096)
	copy(rec0[16:], "MOBI")
	be.PutUint32(rec0[20:], 264)
	be.PutUint32(rec0[28:], 65001)
	be.PutUint32(rec0[36:], 6)
	be.PutUint32(rec0[0x80:], 0x40) // it has an EXTH block
	be.PutUint32(rec0[0xC0:], 0xFFFFFFFF)
	exth := append([]byte("EXTH"), make([]byte, 16)...)
	be.PutUint32(exth[4:], uint32(20+len(date)))
	be.PutUint32(exth[8:], 1)
	be.PutUint32(exth[12:], 106) // publishing date
	be.PutUint32(exth[16:], uint32(8+len(date)))
	rec0 = append(append(rec0, exth...), date...)
	be.PutUint32(rec0[0x54:], uint32(len(rec0)))

	out := make([]byte, 78+8*2+2)
	copy(out[60:], "BOOKMOBI")
	be.PutUint16(out[76:], 2)
	be.PutUint32(out[78:], uint32(len(out)))
	be.PutUint32(out[86:], uint32(len(out)+len(rec0)))
	return append(append(out, rec0...), text...)
}

func TestTheSweepReadsAnAttachedMOBI(t *testing.T) {
	_, _, c := sweepWorld(t)
	book := c.yearOnlyBook("The Fellowship of the Ring", 1954, nil)
	if rec := c.putSource(sourceFields("book", book), "ring.mobi", mobiDated("1954-07-29")); rec.Code != http.StatusCreated {
		t.Fatalf("attach: %d %s", rec.Code, rec.Body)
	}
	got := c.sweep()
	wantBook(c, book, 1954, "07-29", "the file's own date")
	if r := got.of(t, "book", book); r.Source != "mobi" {
		t.Errorf("%+v", r)
	}
}

func TestTheSweepStopsAskingASupplierThatHasRunOut(t *testing.T) {
	_, f, c := sweepWorld(t)
	f.isbnErr = fmt.Errorf("google books: %w", metadata.ErrQuota)
	first := c.yearOnlyBook("Nausea", 1938, map[string]any{"isbn": "9780811201889"})
	second := c.yearOnlyBook("Dune", 1965, map[string]any{"isbn": "9780441013593"})

	got := c.sweep()
	if f.count() != 1 {
		t.Errorf("asked %d times after the quota ran out: %v", f.count(), f.asked)
	}
	for id, why := range map[int64]string{first: "quota", second: "kept failing"} {
		if r := got.of(t, "book", id); r.Outcome != "failed" || len(r.Problems) != 1 || !strings.Contains(r.Problems[0].Why, why) {
			t.Errorf("%+v, want %q", r, why)
		}
	}
}

func TestTheSweepWalksOnlyMyOwnWorks(t *testing.T) {
	srv, f, c := sweepWorld(t)
	f.films["603"] = "1999-03-31"
	other := addUser(t, srv.Handler(), c, "second")
	theirs := other.yearOnlyFilm("The Matrix", 1999, 603)
	mine := c.yearOnlyFilm("The Matrix", 1999, 603)

	job := c.mustStart("dates", map[string]any{})
	c.waitJob(job.ID, "succeeded")
	wantFilm(c, mine, 1999, "03-31", "mine")
	wantFilm(other, theirs, 1999, "", "somebody else's")
	if rec := other.do("GET", "/jobs/"+itoa(job.ID)+"/result", nil); rec.Code != http.StatusNotFound {
		t.Errorf("somebody else reads my sweep: %d %s", rec.Code, rec.Body)
	}
}

func TestTheSweepAsksTheGrimmoryEditionABookIsLinkedTo(t *testing.T) {
	w := newGrimWorld(t)
	w.srv.datePause = 0
	w.addSapiens() // 2015-01-01: how Grimmory keeps a year alone
	w.connect()
	w.sync()
	id := w.idOf("Sapiens")
	wantBook(w.c, id, 2015, "", "before")
	w.fk.Set(12, func(b *grimmoryfake.Book) { b.PublishedDate = "2015-02-10" })
	w.srv.googleISBN = func(context.Context, string, string) ([]metadata.BookCandidate, error) { return nil, nil }

	got := w.c.sweep()
	wantBook(w.c, id, 2015, "02-10", "Grimmory's day")
	if r := got.of(t, "book", id); r.Source != "grimmory" {
		t.Errorf("%+v", r)
	}
}

func TestTheSweepAsksTheAudiobookshelfEditionABookIsLinkedTo(t *testing.T) {
	w := newABSWorld(t)
	w.srv.datePause = 0
	item := w.fk.Add(absfake.Item{ID: "a", Title: "Nausea", Author: "Jean-Paul Sartre", Year: "1938"})
	w.connect()
	w.sync()
	w.fk.Mu.Lock()
	item.PublishedDate = "1938-04-01"
	w.fk.Mu.Unlock()

	got := w.c.sweep()
	if got.Filled != 1 {
		t.Fatalf("%+v", got)
	}
	wantBook(w.c, got.Works[0].ID, 1938, "04-01", "Audiobookshelf's day")
}
