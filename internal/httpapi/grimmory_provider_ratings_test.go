package httpapi

import (
	"net/http"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

// The ratings of the sites Grimmory looks a book up on are provider ratings (ADR-0963): kept per book, replaced as a set by
// each sync, carried on the list row, the detail and the sync feed, and never the reader's own rating nor a stand-in for it.

type providerOut struct {
	Provider string  `json:"provider"`
	Value    float64 `json:"value"`
	Scale    int     `json:"scale"`
	Count    int     `json:"count"`
	Source   string  `json:"source"`
}

type providerRow struct {
	ID              int64         `json:"id"`
	Title           string        `json:"title"`
	Ratings         ratingsOut    `json:"ratings"`
	ProviderRatings []providerOut `json:"provider_ratings"`
}

func (w *grimWorld) providerRows() map[string]providerRow {
	w.t.Helper()
	out := map[string]providerRow{}
	list := decode[struct {
		Books []providerRow `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	for _, r := range list.Books {
		out[r.Title] = r
	}
	return out
}

func wantProviders(t *testing.T, what string, got []providerOut, want ...providerOut) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %+v, want %+v", what, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s [%d]: got %+v, want %+v", what, i, got[i], want[i])
		}
	}
}

func TestProviderRatingsComeFromTheMetadataAndAreReplacedAsASetAndNeverTheReadersOwn(t *testing.T) {
	w := newGrimWorld(t)
	dune := w.addDune() // personal 8; a top-level rating 4.3 that a real Grimmory never sends
	w.addSapiens()      // nothing rated
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) {
		b.ProviderRatings = map[string]float64{"goodreads": 4.41, "hardcover": 4.2, "amazon": 4.5, "douban": 8.9}
		b.ProviderCounts = map[string]int{"goodreads": 1234, "hardcover": 87}
	})
	w.connect()
	w.patch(map[string]any{"rating_scale": 0}) // before the scale is said
	job := w.sync()
	if job.Counts["provider_ratings"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}

	rows := w.providerRows()
	wantProviders(t, "Dune on the list row", rows["Dune"].ProviderRatings,
		providerOut{"goodreads", 4.41, 5, 1234, "grimmory"}, providerOut{"hardcover", 4.2, 5, 87, "grimmory"},
		providerOut{"amazon", 4.5, 5, 0, "grimmory"}, providerOut{"douban", 8.9, 10, 0, "grimmory"})
	// A book with none says an empty array, not null.
	if rows["Sapiens"].ProviderRatings == nil || len(rows["Sapiens"].ProviderRatings) != 0 {
		t.Fatalf("Sapiens: %+v", rows["Sapiens"].ProviderRatings)
	}
	if body := w.c.mustDo("GET", "/books", nil, http.StatusOK).Body.String(); !strings.Contains(body, `"provider_ratings":[]`) {
		t.Fatal("a book with no provider ratings did not say an empty array")
	}
	// The detail says what the list row says.
	detail := decode[providerRow](t, w.c.mustDo("GET", "/books/"+itoa(rows["Dune"].ID), nil, http.StatusOK))
	wantProviders(t, "Dune detail", detail.ProviderRatings, rows["Dune"].ProviderRatings...)

	// They are not the reader's rating: nothing is inherited before the scale is said, and when it is, only the reader's own
	// Grimmory rating (8 of 10), never the provider ones; the stored own rating stays none.
	wantSide(t, "Dune before the scale", rows["Dune"].Ratings.Book, nil, 0)
	w.patch(map[string]any{"rating_scale": 10})
	wantSide(t, "Dune after the scale", w.providerRows()["Dune"].Ratings.Book, nil, 8)
	var stored int
	if err := w.srv.Store.DB.QueryRow(`SELECT rating_book FROM books WHERE id = ?`, rows["Dune"].ID).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("a provider rating was written as the reader's own: %d %v", stored, err)
	}

	// Replaced as a set: one Grimmory stops carrying goes away, and one that changed changes. The book reaches the phone's feed.
	cursor := fetchSyncPage(t, w.c, "", 0).Next
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) {
		b.ProviderRatings = map[string]float64{"goodreads": 4.5, "audible": 4.7}
		b.ProviderCounts = map[string]int{"goodreads": 1300, "audible": 21}
	})
	job = w.sync()
	if job.Counts["provider_ratings"] != 1.0 {
		t.Fatalf("counts after a change: %v", job.Counts)
	}
	wantProviders(t, "Dune after a change", w.providerRows()["Dune"].ProviderRatings,
		providerOut{"goodreads", 4.5, 5, 1300, "grimmory"}, providerOut{"audible", 4.7, 5, 21, "grimmory"})
	heard := false
	for _, raw := range fetchSyncPage(t, w.c, cursor, 0).Rows["books"] {
		var r providerRow
		mustUnmarshal(t, raw, &r)
		if r.ID == rows["Dune"].ID {
			heard = true
			wantProviders(t, "Dune in the feed", r.ProviderRatings, providerOut{"goodreads", 4.5, 5, 1300, "grimmory"}, providerOut{"audible", 4.7, 5, 21, "grimmory"})
		}
	}
	if !heard {
		t.Fatal("a change to a book's provider ratings did not reach the feed")
	}
	// Nothing changed: a second sync says so and writes nothing.
	if job = w.sync(); job.Counts["provider_ratings"] != 0.0 {
		t.Fatalf("an unchanged sync counted: %v", job.Counts)
	}
	// Grimmory carries none any more: they all go.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ProviderRatings, b.ProviderCounts = nil, nil })
	w.sync()
	wantProviders(t, "Dune with none", w.providerRows()["Dune"].ProviderRatings)

	// A deleted book keeps none.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ProviderRatings = map[string]float64{"goodreads": 4.4} })
	w.sync()
	wantProviders(t, "Dune back", w.providerRows()["Dune"].ProviderRatings, providerOut{"goodreads", 4.4, 5, 0, "grimmory"})
	w.c.mustDo("DELETE", "/books/"+itoa(rows["Dune"].ID), nil, http.StatusOK)
	var n int
	if err := w.srv.Store.DB.QueryRow(`SELECT count(*) FROM provider_ratings`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a deleted book left %d provider ratings (%v)", n, err)
	}
}

func TestAProviderRatingAboveItsScaleIsNotKept(t *testing.T) {
	w := newGrimWorld(t)
	dune := w.addDune()
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ProviderRatings = map[string]float64{"goodreads": 7.5, "hardcover": 4.0} })
	w.connect()
	w.sync()
	wantProviders(t, "only the plausible one", w.providerRows()["Dune"].ProviderRatings, providerOut{"hardcover", 4.0, 5, 0, "grimmory"})
}
