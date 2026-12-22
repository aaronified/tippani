package httpapi

import (
	"fmt"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

// The owner's words, 10 December 2026: "I have the whole arsene lupin collection, but here I see only two marked as such. When
// i opened another one's details page, that got added there as well. I think the issue is the sync." The series a list row
// carries used to be put on a book only as one of the hundred cover and detail requests a run (grimFillPerRun) allowed, so
// in a library of five hundred books a collection filled over many runs (ADR-0967).

// lupin adds the Arsène Lupin collection AFTER enough other books to use up a run's requests, with the series name on five
// of the eight books, as a Grimmory whose metadata knows it for only some of them.
func (w *grimWorld) lupin(fillers int) {
	for i := 0; i < fillers; i++ {
		w.fk.Add(grimmoryfake.Book{ID: 1000 + i, Title: fmt.Sprintf("Filler %03d", i), Authors: []string{"Some Author"},
			Primary: &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: "f.epub"}})
	}
	titles := []struct {
		title  string
		series string
		number float64
	}{
		{"Arsène Lupin, gentleman-cambrioleur", "Arsène Lupin", 1},
		{"Arsène Lupin contre Herlock Sholmès", "Arsène Lupin", 2},
		{"L'Aiguille creuse", "Arsène Lupin", 3},
		{"813", "Arsène Lupin", 4},
		{"Le Bouchon de cristal", "Arsène Lupin", 5},
		{"Les Huit Coups de l'horloge", "", 0},
		{"La Comtesse de Cagliostro", "", 0},
		{"Le Triangle d'or", "", 0},
	}
	for i, t := range titles {
		w.fk.Add(grimmoryfake.Book{ID: 2000 + i, Title: t.title, Authors: []string{"Maurice Leblanc"}, SeriesName: t.series, SeriesNumber: t.number,
			Primary: &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: "l.epub"}})
	}
}

type seriesRow struct {
	Series string
	Index  float64
}

func (w *grimWorld) seriesOf() map[string]seriesRow {
	w.t.Helper()
	rows, err := w.srv.Store.DB.Query(`SELECT title, COALESCE(series, ''), COALESCE(series_index, 0) FROM books`)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]seriesRow{}
	for rows.Next() {
		var title string
		var r seriesRow
		if err := rows.Scan(&title, &r.Series, &r.Index); err != nil {
			w.t.Fatal(err)
		}
		out[title] = r
	}
	return out
}

func TestEveryBookGetsItsSeriesInOneSyncNotOnlyAsManyAsTheCoverRequestsAllow(t *testing.T) {
	w := newGrimWorld(t)
	w.lupin(grimFillPerRun + 20) // more books before them than a run's requests reach
	w.connect()
	job := w.sync()

	got := w.seriesOf()
	for _, title := range []string{"Arsène Lupin, gentleman-cambrioleur", "Arsène Lupin contre Herlock Sholmès", "L'Aiguille creuse", "813", "Le Bouchon de cristal"} {
		if got[title].Series != "Arsène Lupin" {
			t.Fatalf("%q has series %q after one sync: %+v", title, got[title].Series, got[title])
		}
	}
	if got["813"].Index != 4 || got["L'Aiguille creuse"].Index != 3 {
		t.Fatalf("the series numbers: %+v", got)
	}
	// Grimmory does not know the series of the other three: they stay without one (the Checks suggestion is for these).
	for _, title := range []string{"Les Huit Coups de l'horloge", "La Comtesse de Cagliostro", "Le Triangle d'or"} {
		if got[title].Series != "" {
			t.Fatalf("%q was given a series nobody named: %+v", title, got[title])
		}
	}
	if job.Counts["series_set"] != 5.0 || !strings.Contains(w.status().LastMessage, "series set on 5") {
		t.Fatalf("counts %v, words %q", job.Counts, w.status().LastMessage)
	}

	// A second sync changes nothing and says nothing about series.
	job = w.sync()
	if job.Counts["series_set"] != 0.0 || strings.Contains(w.status().LastMessage, "series set on") {
		t.Fatalf("a second sync set series again: %v, %q", job.Counts, w.status().LastMessage)
	}
}

func TestASeriesTheReaderTypedIsNeverReplacedAndALaterSeriesFillsABlankOne(t *testing.T) {
	w := newGrimWorld(t)
	w.lupin(3)
	w.connect()
	w.sync()
	// The reader renames one book's series; Grimmory still says "Arsène Lupin" for it.
	if _, err := w.srv.Store.DB.Exec(`UPDATE books SET series = 'Aventures', series_index = 9 WHERE title = '813'`); err != nil {
		t.Fatal(err)
	}
	// Grimmory learns the series of a book that had none.
	w.fk.Set(2005, func(b *grimmoryfake.Book) { b.SeriesName, b.SeriesNumber = "Arsène Lupin", 6 })
	job := w.sync()
	got := w.seriesOf()
	if got["813"].Series != "Aventures" || got["813"].Index != 9 {
		t.Fatalf("a series the reader typed was replaced: %+v", got["813"])
	}
	if got["Les Huit Coups de l'horloge"].Series != "Arsène Lupin" || got["Les Huit Coups de l'horloge"].Index != 6 {
		t.Fatalf("a series Grimmory learned later did not fill the blank one: %+v", got["Les Huit Coups de l'horloge"])
	}
	if job.Counts["series_set"] != 1.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
}

func TestASeriesFromASyncReachesThePhoneOnTheChangeFeed(t *testing.T) {
	w := newGrimWorld(t)
	w.lupin(0)
	w.connect()
	cursor := fetchSyncPage(t, w.c, "", 0).Next
	w.sync()
	page := fetchSyncPage(t, w.c, cursor, 0)
	heard := 0
	for _, raw := range page.Rows["books"] {
		var row struct {
			Title       string  `json:"title"`
			Series      string  `json:"series"`
			SeriesIndex float64 `json:"series_index"`
		}
		mustUnmarshal(t, raw, &row)
		if row.Title == "813" && row.Series == "Arsène Lupin" && row.SeriesIndex == 4 {
			heard++
		}
	}
	if heard != 1 {
		t.Fatalf("the series of 813 did not reach the change feed with its number: %+v", page.Rows["books"])
	}
}
