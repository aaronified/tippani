package httpapi

// A READER DOWNLOADS A BOOK FILE OF THEIR OWN GRIMMORY (ADR-0968), as the phone does: asks where, then fetches from there.
//
// WHAT IT KNOWS, declared because a test here may not know the code: GET /books/{id}/grimmory-file, the answer's url,
// access_token, format and size_kb, the sync that gives a book its files, and grimmoryfake. The bytes themselves are not
// served by this server and nothing here pretends they are.

import (
	"net/http"
	"strings"
	"testing"
)

type grimFileOut struct {
	URL         string `json:"url"`
	AccessToken string `json:"access_token"`
	Format      string `json:"format"`
	SizeKB      int64  `json:"size_kb"`
}

func TestAReaderIsToldWhereToFetchABooksFileAndWithWhat(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.addSapiens()
	w.connect()
	w.sync()
	books := w.books()
	dune, sapiens := books["Dune"].ID, books["Sapiens"].ID

	got := decode[grimFileOut](t, w.c.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file?format=epub", nil, http.StatusOK))
	if !strings.HasPrefix(got.URL, w.fk.URL+"/api/v1/books/11/content?") || !strings.Contains(got.URL, "bookType=EPUB") {
		t.Fatalf("url: %q", got.URL)
	}
	if got.AccessToken == "" || got.Format != "EPUB" || got.SizeKB != 900 {
		t.Fatalf("answer: %+v", got)
	}
	// The token is for the phone and for nothing that gets stored: it is not cached.
	if cc := w.c.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file?format=EPUB", nil, http.StatusOK).Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control %q", cc)
	}

	// A book is asked for the files it has and no others; the audiobook goes through Audiobookshelf's way, not this.
	w.c.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file?format=pdf", nil, http.StatusNotFound)
	w.c.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file?format=audiobook", nil, http.StatusBadRequest)
	w.c.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file", nil, http.StatusBadRequest)
	w.c.mustDo("GET", "/books/"+itoa(sapiens)+"/grimmory-file?format=pdf", nil, http.StatusOK)
	w.c.mustDo("GET", "/books/999999/grimmory-file?format=epub", nil, http.StatusNotFound)
}

func TestAnotherReadersBookFileIsNotFoundAndGetsNoToken(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.connect()
	w.sync()
	dune := w.books()["Dune"].ID
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	rec := bob.mustDo("GET", "/books/"+itoa(dune)+"/grimmory-file?format=epub", nil, http.StatusNotFound)
	if strings.Contains(rec.Body.String(), "access_token") {
		t.Fatalf("a token reached another reader: %s", rec.Body)
	}
}

func TestAFileIsNotOfferedOnceGrimmoryIsDisconnected(t *testing.T) {
	w := newGrimWorld(t)
	w.addDune()
	w.connect()
	w.sync()
	dune := w.books()["Dune"].ID
	w.c.mustDo("DELETE", "/integrations/grimmory", nil, http.StatusOK)
	rec := w.c.do("GET", "/books/"+itoa(dune)+"/grimmory-file?format=epub", nil)
	if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "access_token") {
		t.Fatalf("after disconnecting: %d %s", rec.Code, rec.Body)
	}
}
