package httpapi

// A film's export from 1.1.0 or earlier, imported back into the library it came from (#14).
//
// WHAT THIS FILE KNOWS: POST /movies, /dialogues and /books to arrange the library, POST
// /import/markdown and the approve that follows it, GET /books and /movies/{id}/dialogues
// to see what the import kept, and the shape 1.1.0's film export wrote, typed out here as
// the reader's old file: frontmatter of title and year only, and lines that carry nothing
// but their words. That file has nothing in it that says "film".

import (
	"net/http"
	"testing"
)

const legacyFilmExport = "---\ntitle: Casablanca\nyear: 1942\n---\n\n" +
	"> Round up the usual suspects.\n\n" +
	"> Of all the gin joints in all the towns in all the world.\n- note: kept on paper\n"

func TestAnOldFilmExportComesBackAsTheFilmItCameFrom(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	film := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "Casablanca", "release_year": 1942}, http.StatusCreated))
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": film.ID, "quote": "Round up the usual suspects."}, http.StatusCreated)

	res := decode[struct {
		MovieID int64 `json:"movie_id"`
		Added   int   `json:"added"`
		Skipped int   `json:"skipped"`
	}](t, c.importApprove("/import/markdown", "casablanca.md", []byte(legacyFilmExport)))
	if res.MovieID != film.ID || res.Added != 1 || res.Skipped != 1 {
		t.Fatalf("the old export did not come home to the film: %+v", res)
	}
	books := decode[struct {
		Books []struct{ Title string } `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, 200))
	if len(books.Books) != 0 {
		t.Fatalf("the film's lines became a book: %+v", books.Books)
	}
}

// The library is what decides, so a title the reader keeps as a book stays a book, and a
// title they keep as nothing at all is still the historical book.
func TestAFileThatNamesNoKindIsStillABookWhenTheLibrarySaysNothingElse(t *testing.T) {
	for name, arrange := range map[string]func(c *testClient){
		"a book of that title too": func(c *testClient) {
			c.mustDo("POST", "/movies", map[string]any{"title": "Casablanca"}, http.StatusCreated)
			c.mustDo("POST", "/books", map[string]any{"title": "Casablanca"}, http.StatusCreated)
		},
		"no such title": func(c *testClient) {},
	} {
		srv := newTestServer(t)
		c := signupAdmin(t, srv.Handler())
		arrange(c)
		res := decode[struct {
			BookID  int64 `json:"book_id"`
			MovieID int64 `json:"movie_id"`
		}](t, c.importApprove("/import/markdown", "casablanca.md", []byte(legacyFilmExport)))
		if res.BookID == 0 || res.MovieID != 0 {
			t.Errorf("%s: %+v", name, res)
		}
	}
}
