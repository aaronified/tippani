package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// THE RULE THAT DECIDES WHETHER AN UNATTENDED FILL MAY WRITE an article's words into a work is a pure function of two titles, a
// medium and a year, so it is tested on its own: the rows are the look-alikes a real search ranks above the work.
func TestAnArticleIsAcceptedAsAWorkOnlyWhenItIsThatWork(t *testing.T) {
	for _, tc := range []struct {
		article, work, medium string
		year                  int
		want                  bool
	}{
		{"The Matrix (1999 film)", "The Matrix", "movie", 1999, true},
		{"The Matrix", "The Matrix", "movie", 1999, true},              // the notable one carries the plain name
		{"The Matrix (franchise)", "The Matrix", "movie", 1999, false}, // not this kind of work
		{"The Matrix Reloaded", "The Matrix", "movie", 1999, false},    // a longer title
		{"The Matrix (1960 film)", "The Matrix", "movie", 1999, false}, // another year
		{"Matrix (film)", "The Matrix", "movie", 0, false},             // another title
		{"Tetris (video game)", "Tetris", "game", 1984, true},
		{"Tetris (video game)", "Tetris", "movie", 1984, false}, // a game is not a film
		{"Dune (2021 film)", "Dune", "movie", 0, true},          // no year to compare: the medium is the evidence
		{"Dune (novel)", "Dune", "movie", 0, false},
		{"Fargo (TV series)", "Fargo", "show", 2014, true},
		{"", "Fargo", "show", 2014, false},
	} {
		if got := wikipediaWorkFits(tc.article, tc.work, tc.medium, tc.year); got != tc.want {
			t.Errorf("%q for %q (%s %d) = %v, want %v", tc.article, tc.work, tc.medium, tc.year, got, tc.want)
		}
	}
}

func TestALanguageCodeIsAShapeNotAHost(t *testing.T) {
	for lang, want := range map[string]bool{"en": true, "bn": true, "zh-min-nan": true, "simple": true,
		"": false, "en.evil.com": false, "EN": false, "en/x": false, "e": false, "en@evil": false} {
		if got := ValidWikiLang(lang); got != want {
			t.Errorf("ValidWikiLang(%q) = %v, want %v", lang, got, want)
		}
	}
}

// A FANDOM WIKI SLUG BECOMES A HOST NAME, so one that is not a plain label is refused before anything is sent.
func TestAStoredWikiThatIsNotALabelIsNeverAsked(t *testing.T) {
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asked++ }))
	defer srv.Close()
	SetFandomAndScrapeBasesForTest(t, srv.URL+"/%s", "")
	for _, wiki := range []string{"a.evil.com", "x/../y", "", "a b", "-x"} {
		if p, err := FandomLookup(context.Background(), wiki, "Geralt"); p != nil || err != nil {
			t.Errorf("FandomLookup(%q) = %+v, %v", wiki, p, err)
		}
	}
	if asked != 0 {
		t.Errorf("%d requests went out for slugs that are not wikis", asked)
	}
}

func TestAnExtractIsCutOnACharacterBoundary(t *testing.T) {
	long := strings.Repeat("é", 2500)
	got := capExtract("  " + long + "  ")
	if r := []rune(got); len(r) != MaxWikiExtract || r[len(r)-1] != '…' {
		t.Errorf("cut to %d characters ending %q", len(r), string(r[len(r)-1]))
	}
	if short := capExtract(" short "); short != "short" {
		t.Errorf("a short extract was changed: %q", short)
	}
}
