package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

// A YEAR THAT IS A GUESS HAS TO STAY A GUESS THROUGH ITS OWN EXPORT (ADR-0980).
//
// The work form and the app both print "c. 380 BCE" for a circa year, and the
// Markdown export wrote only the number — so a library rebuilt from its own export
// came back with every estimate turned into a date. The book half was worse: the
// export had always written `year:` and the book parser had never read it, so the
// year itself did not survive.
//
// Each test goes the way a library is actually moved: the reader's export, read
// back by a SECOND account through the staging queue and approved, so nothing on
// the far side can be matched to the row it came from.

type circaBook struct {
	ID    int64 `json:"id"`
	Year  int   `json:"published_year"`
	Circa bool  `json:"published_circa"`
}

type circaMovie struct {
	ID    int64 `json:"id"`
	Year  int   `json:"release_year"`
	Circa bool  `json:"release_circa"`
}

func onlyBook(t *testing.T, c *testClient) circaBook {
	t.Helper()
	list := decode[struct {
		Books []circaBook `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, http.StatusOK))
	if len(list.Books) != 1 {
		t.Fatalf("expected one book, got %+v", list.Books)
	}
	return decode[circaBook](t, c.mustDo("GET", "/books/"+itoa(list.Books[0].ID), nil, http.StatusOK))
}

func onlyMovie(t *testing.T, c *testClient) circaMovie {
	t.Helper()
	list := decode[struct {
		Movies []circaMovie `json:"movies"`
	}](t, c.mustDo("GET", "/movies", nil, http.StatusOK))
	if len(list.Movies) != 1 {
		t.Fatalf("expected one film, got %+v", list.Movies)
	}
	return decode[circaMovie](t, c.mustDo("GET", "/movies/"+itoa(list.Movies[0].ID), nil, http.StatusOK))
}

func TestACircaYearSurvivesTheBookExportAndImport(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	made := decode[circaBook](t, c.mustDo("POST", "/books", map[string]any{
		"title": "The Analects", "author": "Confucius",
		"published_year": -479, "published_circa": true,
	}, http.StatusCreated))
	c.mustDo("POST", "/annotations", map[string]any{
		"book_id": made.ID, "quote": "Real knowledge is to know the extent of one's ignorance.",
	}, http.StatusCreated)

	md := c.mustDo("GET", "/books/"+itoa(made.ID)+"/export?format=md", nil, http.StatusOK).Body.String()
	// The number stays a bare number on its own line, which is what every server
	// older than this one reads; the guess is a key they ignore.
	for _, want := range []string{"\nyear: -479\n", "\nyear_circa: true\n"} {
		if !strings.Contains(md, want) {
			t.Fatalf("the export is missing %q:\n%s", want, md)
		}
	}

	other := addUser(t, h, c, "second")
	if rec := other.importApprove("/import/markdown", "analects.md", []byte(md)); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	if got := onlyBook(t, other); got.Year != -479 || !got.Circa {
		t.Fatalf("the round trip lost the guess: year %d circa %v", got.Year, got.Circa)
	}
}

func TestACircaYearSurvivesTheFilmExportAndImport(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	made := decode[circaMovie](t, c.mustDo("POST", "/movies", map[string]any{
		"title": "Lost Reel", "director": "Unknown", "media_type": "movie",
		"release_year": 1903, "release_circa": true,
	}, http.StatusCreated))
	c.mustDo("POST", "/dialogues", map[string]any{
		"movie_id": made.ID, "quote": "Hold the train!",
	}, http.StatusCreated)

	md := c.mustDo("GET", "/movies/"+itoa(made.ID)+"/export", nil, http.StatusOK).Body.String()
	for _, want := range []string{"\nyear: 1903\n", "\nyear_circa: true\n"} {
		if !strings.Contains(md, want) {
			t.Fatalf("the export is missing %q:\n%s", want, md)
		}
	}

	other := addUser(t, h, c, "second")
	if rec := other.importApprove("/import/markdown", "reel.md", []byte(md)); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	if got := onlyMovie(t, other); got.Year != 1903 || !got.Circa {
		t.Fatalf("the round trip lost the guess: year %d circa %v", got.Year, got.Circa)
	}
}

// AN EXACT YEAR WRITES NO LINE, so a file for a work nobody marked exports
// byte-for-byte as it did before, and comes back exact.
func TestAnExactYearWritesNoCircaLineAndComesBackExact(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	made := decode[circaBook](t, c.mustDo("POST", "/books", map[string]any{
		"title": "Middlemarch", "author": "George Eliot", "published_year": 1871,
	}, http.StatusCreated))
	c.mustDo("POST", "/annotations", map[string]any{"book_id": made.ID, "quote": "the growing good of the world"}, http.StatusCreated)

	md := c.mustDo("GET", "/books/"+itoa(made.ID)+"/export?format=md", nil, http.StatusOK).Body.String()
	if strings.Contains(md, "year_circa") {
		t.Fatalf("an exact year wrote a circa line:\n%s", md)
	}
	other := addUser(t, h, c, "second")
	if rec := other.importApprove("/import/markdown", "mm.md", []byte(md)); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	if got := onlyBook(t, other); got.Year != 1871 || got.Circa {
		t.Fatalf("an exact year came back as year %d circa %v", got.Year, got.Circa)
	}
}

// THE FLAG IS A FACT ABOUT ONE YEAR, so it is filled only with that year. A book
// the reader already dated keeps its own year AND its own exactness; one with no
// year takes both from the file.
func TestAnImportFillsTheYearAndItsCircaOnlyAsAPair(t *testing.T) {
	file := []byte("---\ntitle: The Analects\nauthor: Confucius\nyear: -479\nyear_circa: true\ntype: book\n---\n\n> Real knowledge\n")

	h := newTestServer(t).Handler()
	dated := signupAdmin(t, h)
	dated.mustDo("POST", "/books", map[string]any{
		"title": "The Analects", "author": "Confucius", "published_year": -500,
	}, http.StatusCreated)
	if rec := dated.importApprove("/import/markdown", "a.md", file); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	if got := onlyBook(t, dated); got.Year != -500 || got.Circa {
		t.Fatalf("a file overwrote the reader's own year: year %d circa %v", got.Year, got.Circa)
	}

	undated := addUser(t, h, dated, "second")
	undated.mustDo("POST", "/books", map[string]any{"title": "The Analects", "author": "Confucius"}, http.StatusCreated)
	if rec := undated.importApprove("/import/markdown", "a.md", file); rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
	if got := onlyBook(t, undated); got.Year != -479 || !got.Circa {
		t.Fatalf("a blank year was not filled as a pair: year %d circa %v", got.Year, got.Circa)
	}
}
