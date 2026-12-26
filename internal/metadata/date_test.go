package metadata

// What month and day each source gives a work, to the precision it gives them (ADR-0993). Every source is asked through its
// own client against a server answering as the source does.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestASupplierDateGivesOnlyWhatItSays(t *testing.T) {
	for _, c := range []struct {
		date string
		year int
		want string
	}{
		{"1938-11-10", 1938, "11-10"},
		{"1938-11", 1938, "11"},
		{"1938", 1938, ""},
		{"1938-11-10T00:00:00+00:00", 1938, "11-10"},
		{"1939-11-10", 1938, ""}, // another year's month and day
		{"1938-13-01", 1938, ""},
		{"1938-02-30", 1938, "02"},
		{"1938-00-00", 1938, ""},
		{"November 1938", 1938, ""},
		{"", 1938, ""},
		{"1938-11-10", 0, ""},
	} {
		if got := MonthDay(c.date, c.year); got != c.want {
			t.Errorf("MonthDay(%q, %d) = %q, want %q", c.date, c.year, got, c.want)
		}
	}
}

func dateServer(t *testing.T, answers map[string]string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The longest path that fits, so "/volumes" never answers for "/volumes/{id}".
		best := ""
		for path := range answers {
			if strings.HasPrefix(r.URL.Path, path) && len(path) > len(best) {
				best = path
			}
		}
		if best == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(answers[best]))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestGoogleBooksGivesTheDayItPublishes(t *testing.T) {
	vol := func(id, date string) string {
		return `{"id":"` + id + `","volumeInfo":{"title":"Nausea ` + id + `","authors":["Jean-Paul Sartre"],"publishedDate":"` + date + `"}}`
	}
	google := dateServer(t, map[string]string{
		"/books/v1/volumes/full": vol("full", "1938-04-01"),
		"/books/v1/volumes":      `{"items":[` + vol("full", "1938-04-01") + `,` + vol("month", "1964-05") + `,` + vol("year", "1964") + `]}`,
	})
	setBases(t, google, dateServer(t, map[string]string{"/": `{"docs":[]}`}))

	got, err := SearchBooks(context.Background(), "", "Nausea", "Sartre", "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"full": "04-01", "month": "05", "year": ""}
	if len(got) != 3 {
		t.Fatalf("got %d candidates: %+v", len(got), got)
	}
	for _, c := range got {
		// Three editions of different titles keep their own years and dates.
		if c.PublishedMD != want[c.GoogleID] {
			t.Errorf("%s: month and day %q, want %q", c.GoogleID, c.PublishedMD, want[c.GoogleID])
		}
	}

	one, err := FetchGoogleVolume(context.Background(), "full", "")
	if err != nil || one == nil || one.PublishedMD != "04-01" {
		t.Fatalf("by volume id: %v %+v", err, one)
	}
}

// Open Library's first_publish_year wins the year, so a Google edition's month and day go with the year that was dropped.
func TestAMonthAndDayNeverMoveToAnotherYear(t *testing.T) {
	setBases(t,
		dateServer(t, map[string]string{"/": `{"items":[{"id":"g","volumeInfo":{"title":"Meditations","authors":["Marcus Aurelius"],"publishedDate":"2006-10-05"}}]}`}),
		dateServer(t, map[string]string{"/": `{"docs":[{"key":"/works/OL1W","title":"Meditations","author_name":["Marcus Aurelius"],"first_publish_year":1558}]}`}))
	got, err := SearchBooks(context.Background(), "", "Meditations", "Marcus Aurelius", "")
	if err != nil || len(got) == 0 {
		t.Fatalf("%v %+v", err, got)
	}
	for _, c := range got {
		if c.PublishedYear != 1558 || c.PublishedMD != "" {
			t.Errorf("%s: %d %q, want 1558 and no month", c.Source, c.PublishedYear, c.PublishedMD)
		}
	}
}

// The same year from both keeps the fuller date.
func TestTwoEditionsOfOneYearKeepTheFullerDate(t *testing.T) {
	merged := mergeSameBook([]BookCandidate{
		{Source: "openlibrary", Title: "Nausea", PublishedYear: 1938},
		{Source: "google", Title: "Nausea", PublishedYear: 1938, PublishedMD: "04-01"},
	})
	if len(merged) == 0 || merged[0].PublishedMD != "04-01" {
		t.Fatalf("merged: %+v", merged)
	}
}

func TestTMDBGivesTheReleaseDay(t *testing.T) {
	base := dateServer(t, map[string]string{
		"/search/movie": `{"results":[{"id":1,"title":"Dated","release_date":"1999-03-31"},{"id":2,"title":"Bare","release_date":""}]}`,
		"/movie/1":      `{"id":1,"title":"Dated","release_date":"1999-03-31"}`,
		"/search/tv":    `{"results":[{"id":3,"name":"Show","first_air_date":"2011-04-17"}]}`,
		"/tv/3":         `{"id":3,"name":"Show","first_air_date":"2011-04-17"}`,
	})
	tm := &TMDB{Key: "k", BaseURL: base}
	ctx := context.Background()
	movies, err := tm.Search(ctx, "x", 0)
	if err != nil || len(movies) != 2 || movies[0].ReleaseMD != "03-31" || movies[1].ReleaseMD != "" {
		t.Fatalf("film search: %v %+v", err, movies)
	}
	film, err := tm.Details(ctx, 1)
	if err != nil || film.ReleaseMD != "03-31" || film.Candidate().ReleaseMD != "03-31" {
		t.Fatalf("film: %v %+v", err, film)
	}
	shows, err := tm.SearchTV(ctx, "x", 0)
	if err != nil || len(shows) != 1 || shows[0].ReleaseMD != "04-17" {
		t.Fatalf("show search: %v %+v", err, shows)
	}
	show, err := tm.DetailsTV(ctx, 3)
	if err != nil || show.ReleaseMD != "04-17" {
		t.Fatalf("show: %v %+v", err, show)
	}
}

func TestTheTVDBGivesTheFirstAiringInTheYearItNames(t *testing.T) {
	base := dateServer(t, map[string]string{
		"/login":             `{"status":"success","data":{"token":"t"}}`,
		"/series/1/extended": `{"data":{"id":1,"name":"Dated","year":"2011","firstAired":"2011-04-17"}}`,
		"/series/2/extended": `{"data":{"id":2,"name":"Pilot","year":"2012","firstAired":"2011-12-30"}}`,
	})
	tv := &TVDB{Key: "k", BaseURL: base}
	ctx := context.Background()
	dated, err := tv.SeriesDetails(ctx, "1")
	if err != nil || dated.ReleaseMD != "04-17" {
		t.Fatalf("dated: %v %+v", err, dated)
	}
	pilot, err := tv.SeriesDetails(ctx, "2")
	if err != nil || pilot.ReleaseYear != 2012 || pilot.ReleaseMD != "" {
		t.Fatalf("aired the year before the year named: %v %+v", err, pilot)
	}
}

// IGDB sends a whole timestamp whatever it knows; only the release date's format says how much of it is meant.
func TestIGDBGivesAsMuchAsItsDateFormatSays(t *testing.T) {
	const at = 1645747200 // 25 February 2022, UTC
	for _, c := range []struct {
		name, releases, want string
	}{
		{"a day", `[{"date":1645747200,"date_format":{"format":"YYYYMMMMDD"}}]`, "02-25"},
		{"a month", `[{"date":1645747200,"date_format":{"format":"YYYYMMMM"}}]`, "02"},
		{"a year", `[{"date":1645747200,"date_format":{"format":"YYYY"}}]`, ""},
		{"a quarter", `[{"date":1645747200,"date_format":{"format":"YYYYQ1"}}]`, ""},
		{"no format", `[{"date":1645747200}]`, ""},
		{"a later release's day", `[{"date":1676000000,"date_format":{"format":"YYYYMMMMDD"}}]`, ""},
		{"nothing", `[]`, ""},
	} {
		s := newIGDBStub(t, 200, 200, okToken, `[{"id":1,"name":"Elden Ring","first_release_date":1645747200,"release_dates":`+c.releases+`}]`)
		d, err := s.client().Details(context.Background(), "1")
		if err != nil || d.ReleaseYear != 2022 || d.ReleaseMD != c.want {
			t.Errorf("%s (%d): %v year %d month and day %q, want %q", c.name, at, err, d.ReleaseYear, d.ReleaseMD, c.want)
		}
	}
	if !strings.Contains(igdbDetailFields, "release_dates.date_format.format") {
		t.Error("the game lookup does not ask how precise a date is")
	}
}

func TestWikidataGivesAsMuchAsItsPrecisionSays(t *testing.T) {
	st := func(time string, precision string) string {
		return `{"mainsnak":{"datavalue":{"value":{"time":"` + time + `","precision":` + precision + `}}}}`
	}
	for _, c := range []struct {
		name, p577, want string
		year             int
	}{
		{"a day", st("+2011-11-11T00:00:00Z", "11"), "11-11", 2011},
		{"a month", st("+2011-11-00T00:00:00Z", "10"), "11", 2011},
		{"a year", st("+2011-00-00T00:00:00Z", "9"), "", 2011},
		{"a year-precision date spelled as 1 January", st("+2011-01-01T00:00:00Z", "9"), "", 2011},
		{"the day in the month over the month alone", st("+2011-11-00T00:00:00Z", "10") + "," + st("+2011-11-11T00:00:00Z", "11"), "11-11", 2011},
		{"the earliest release in the year", st("+2011-12-01T00:00:00Z", "11") + "," + st("+2011-11-11T00:00:00Z", "11"), "11-11", 2011},
		{"not a later year's", st("+2011-00-00T00:00:00Z", "9") + "," + st("+2021-06-01T00:00:00Z", "11"), "", 2011},
	} {
		newWDGameStub(t, &wdGameStub{
			hits:   []string{"Q1"},
			claims: map[string]string{"Q1": `{"P31":[{"mainsnak":{"datavalue":{"value":{"id":"Q7889"}}}}],"P577":[` + c.p577 + `]}`},
			labels: map[string]string{"Q1": "Skyrim"},
		})
		got, err := SearchGamesWikidata(context.Background(), "Skyrim", 0)
		if err != nil || len(got) != 1 || got[0].ReleaseYear != c.year || got[0].ReleaseMD != c.want {
			t.Errorf("%s: %v %+v, want %d %q", c.name, err, got, c.year, c.want)
		}
	}
}

func TestLetterboxdGivesTheReleaseDay(t *testing.T) {
	SetLetterboxdBaseForTest(t, dateServer(t, map[string]string{"/film/v-for-vendetta/": lbPage}))
	d, err := LetterboxdDetails(context.Background(), "V for Vendetta")
	if err != nil || d == nil || d.ReleaseMD != "12-11" {
		t.Fatalf("%v %+v", err, d)
	}
}
