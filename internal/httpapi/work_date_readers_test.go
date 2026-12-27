package httpapi

// A month and day the reader set or cleared stays as they left it, whatever a source says afterwards.

import (
	"context"
	"net/http"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
	"tippani/internal/metadata"
)

// readersBook is a reader with one book a source dates 1938-04-01, and the ways a person can ask a source about it.
type readersBook struct {
	c    *testClient
	id   int64
	path string
	year *int
}

func newReadersBook(t *testing.T, body map[string]any) readersBook {
	t.Helper()
	srv := newTestServer(t)
	year, md := 1938, "04-01"
	srv.searchBooks = func(_ context.Context, _, _, _, _ string) ([]metadata.BookCandidate, error) {
		return []metadata.BookCandidate{{Source: "google", GoogleID: "g1", Title: "Nausea", Author: "Jean-Paul Sartre",
			ISBN13: "9780811201889", PublishedYear: year, PublishedMD: md}}, nil
	}
	c := signupAdmin(t, srv.Handler())
	body["title"], body["isbn"] = "Nausea", "9780811201889"
	b := c.makeWork("/books", body)
	return readersBook{c: c, id: b.ID, path: "/books/" + itoa(b.ID), year: &year}
}

// save is the reader saving the book with this year and month and day.
func (r readersBook) save(year int, md string) {
	r.c.t.Helper()
	r.c.mustDo("PUT", r.path, map[string]any{"title": "Nausea", "isbn": "9780811201889", "published_year": year, "published_md": md}, http.StatusOK)
}

// fromAMatch is a book added from a supplier's match, so its date is nobody's own until the reader changes it.
func fromAMatch(year int, md string) map[string]any {
	return map[string]any{"published_year": year, "published_md": md, "source": "google"}
}

// askEverything is every way the app fills a date without the reader choosing it.
func (r readersBook) askEverything(wantYear int, wantMD, when string) {
	r.c.t.Helper()
	r.c.fillBooks(r.id)
	wantBook(r.c, r.id, wantYear, wantMD, when+", after filling gaps")
	r.c.mustDo("POST", "/covers/refetch", map[string]any{"missing_only": true}, http.StatusOK)
	wantBook(r.c, r.id, wantYear, wantMD, when+", after refetching covers")
	check := r.c.mustStart("reverify", map[string]any{"book_ids": []int64{r.id}, "fills_only": true})
	r.c.waitJob(check.ID, "succeeded")
	res := decode[struct {
		Result []struct {
			Diffs []struct {
				Field string `json:"field"`
				Fresh any    `json:"fresh"`
			} `json:"diffs"`
		} `json:"result"`
	}](r.c.t, r.c.mustDo("GET", "/jobs/"+itoa(check.ID)+"/result", nil, http.StatusOK)).Result
	if len(res) != 1 {
		r.c.t.Fatalf("%s: the check holds %d items", when, len(res))
	}
	for _, d := range res[0].Diffs {
		if d.Field == "published_md" {
			r.c.t.Errorf("%s: a check that fills what is empty offers %v", when, d.Fresh)
		}
	}
}

func TestADayIClearedIsNeverFilledAgain(t *testing.T) {
	r := newReadersBook(t, fromAMatch(1938, "11-10"))
	r.save(1938, "")
	r.askEverything(1938, "", "cleared")
}

func TestADayITookOutWithANewYearIsNeverFilledAgain(t *testing.T) {
	r := newReadersBook(t, fromAMatch(1949, "11-10"))
	r.save(1938, "")
	r.askEverything(1938, "", "a year typed over a full date")
}

func TestADayIRemovedWithABulkYearChangeIsNeverFilledAgain(t *testing.T) {
	r := newReadersBook(t, fromAMatch(1949, "11-10"))
	r.c.mustDo("POST", "/books/bulk", map[string]any{"ids": []int64{r.id}, "published_year": 1938}, http.StatusOK)
	r.askEverything(1938, "", "a bulk year change")
}

func TestADayOfferedByAMatchAndRemovedBeforeAddingIsNeverFilled(t *testing.T) {
	r := newReadersBook(t, map[string]any{"published_year": 1938, "published_md": "", "source": "google",
		"sources": map[string]string{"published_md": "manual"}})
	r.askEverything(1938, "", "removed from the match")
}

func TestAYearITypedWithNoDayIsStillFilled(t *testing.T) {
	r := newReadersBook(t, map[string]any{"published_year": 1949})
	r.save(1938, "")
	r.c.fillBooks(r.id)
	wantBook(r.c, r.id, 1938, "04-01", "no day was ever set")
}

func TestAReverifyShowsADayIClearedUntickedAndWritesItWhenIChooseIt(t *testing.T) {
	r := newReadersBook(t, map[string]any{"published_year": 1938, "published_md": "11-10"})
	r.save(1938, "")
	res := decode[struct {
		Items []struct {
			Diffs []struct {
				Field string `json:"field"`
				Fresh any    `json:"fresh"`
				Yours bool   `json:"yours"`
			} `json:"diffs"`
		} `json:"items"`
	}](t, r.c.mustDo("POST", "/metadata/reverify", map[string]any{"book_ids": []int64{r.id}}, http.StatusOK))
	offered := false
	for _, d := range res.Items[0].Diffs {
		if d.Field == "published_md" {
			offered = d.Fresh == "1938-04-01" && d.Yours
		}
	}
	if !offered {
		t.Fatalf("the screen does not offer the day, marked as mine: %+v", res.Items[0].Diffs)
	}
	applied := decode[reverifyApplyResp](t, r.c.mustDo("POST", "/metadata/reverify/apply", map[string]any{
		"items": []map[string]any{{"type": "book", "id": r.id, "set": map[string]any{"published_md": "1938-04-01"}, "source": "google"}},
	}, http.StatusOK))
	if !applied.Results[0].OK || applied.Results[0].Note != "" {
		t.Fatalf("apply: %+v", applied.Results[0])
	}
	wantBook(r.c, r.id, 1938, "04-01", "the day I chose")
}

func TestAGrimmorySyncLeavesADayIClearedEmptyUntilGrimmorysYearChanges(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune() // 1965-08-01
	w.connect()
	w.sync()
	id := w.idOf("Dune")
	wantBook(w.c, id, 1965, "08-01", "as Grimmory dated it")
	w.editBook(id, func(m map[string]any) { m["published_md"] = "" })
	w.sync()
	wantBook(w.c, id, 1965, "", "cleared, after a sync")
	w.fk.Set(11, func(b *grimmoryfake.Book) { b.PublishedDate = "1965-09-09" })
	w.sync()
	wantBook(w.c, id, 1965, "", "cleared, after another day of the same year there")
}

func TestAFilmNobodyDatedByHandTakesEachPrecisionAndYearOfARefetch(t *testing.T) {
	srv := newTestServer(t)
	date := "1999"
	datedTMDB(t, srv, &date)
	c := signupAdmin(t, srv.Handler())
	m := c.makeWork("/movies", map[string]any{"source": "tmdb", "source_id": "603"})
	path := "/movies/" + itoa(m.ID)
	refetch := map[string]any{"source": "tmdb", "source_id": "603"}
	date = "1999-03"
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 1999, "03", "a source that gives the month")
	date = "2000-05-04"
	c.mustDo("PUT", path, refetch, http.StatusOK)
	wantFilm(c, m.ID, 2000, "05-04", "a refetch that changes the year")
}
