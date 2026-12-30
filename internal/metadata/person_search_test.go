package metadata

import "testing"

// Two spellings of one name are one name; two names are two (ADR-0995).
func TestFoldNameFoldsCaseAccentsPunctuationAndSpacing(t *testing.T) {
	same := [][2]string{
		{"Ursula K. Le Guin", "ursula k le guin"},
		{"Gabriel García Márquez", "Gabriel Garcia  Marquez"},
		{"J.R.R. Tolkien", "J. R. R. Tolkien"},
		{"Søren Kierkegaard", "Soren Kierkegaard"},
		{"Jean-Paul Sartre", "Jean Paul Sartre"},
	}
	for _, p := range same {
		if FoldName(p[0]) != FoldName(p[1]) {
			t.Errorf("%q and %q read as two names", p[0], p[1])
		}
	}
	different := [][2]string{
		{"Bhagat Singh", "Bhagat Singh Thind"},
		{"Bhagat Singh", "Bhagat Sing"},
		{"ভগৎ সিং", "ভগৎ সেন"},
	}
	for _, p := range different {
		if FoldName(p[0]) == FoldName(p[1]) {
			t.Errorf("%q and %q read as one name", p[0], p[1])
		}
	}
}

// The addresses a reader copies from a browser, and the ones that name no person.
func TestParsePersonLinkReadsAPersonsPage(t *testing.T) {
	for link, want := range map[string]PersonRef{
		"https://openlibrary.org/authors/OL4769985A/Bhagat_Singh": {"openlibrary", "OL4769985A"},
		"openlibrary.org/authors/OL4769985A":                      {"openlibrary", "OL4769985A"},
		"https://www.wikidata.org/wiki/Q377808":                   {"wikidata", "Q377808"},
		"https://www.themoviedb.org/person/13565-steve-mcqueen":   {"tmdb", "13565"},
		"https://en.wikipedia.org/wiki/Bhagat_Singh":              {"wikipedia", "en:Bhagat_Singh"},
		"https://bn.m.wikipedia.org/wiki/Bhagat_Singh":            {"wikipedia", "bn:Bhagat_Singh"},
	} {
		got, ok := ParsePersonLink(link)
		if !ok || got != want {
			t.Errorf("%q = %+v %v, want %+v", link, got, ok, want)
		}
	}
	for _, link := range []string{"", "Bhagat Singh", "https://openlibrary.org/works/OL1W",
		"https://www.imdb.com/name/nm0000001/", "https://evil.example/authors/OL1A", "https://www.wikidata.org/"} {
		if got, ok := ParsePersonLink(link); ok {
			t.Errorf("%q read as %+v", link, got)
		}
	}
}
