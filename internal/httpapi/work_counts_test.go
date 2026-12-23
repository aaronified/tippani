package httpapi

import (
	"net/http"
	"testing"
)

// The single-work fetch counts what the work holds (#158): the Details sheet reads
// these, and a fetch that did not select them answered nothing, so a work with
// lines said "0 QUOTES". Favourites are counted apart from the total.
func TestASingleWorkSaysHowManyQuotesItHolds(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	c := signupAdmin(t, h)

	b := decode[bookDetail](t, c.mustDo("POST", "/books", map[string]any{"title": "Bleak House", "author": "Dickens"}, http.StatusCreated))
	for i, q := range []string{"Fog everywhere.", "Fog up the river.", "Fog down the river."} {
		c.mustDo("POST", "/annotations", map[string]any{"book_id": b.ID, "quote": q, "favorite": i == 0}, http.StatusCreated)
	}
	m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "Metropolis"}, http.StatusCreated))
	for i, q := range []string{"Head and hands.", "The mediator is the heart."} {
		c.mustDo("POST", "/dialogues", map[string]any{"movie_id": m.ID, "quote": q, "favorite": i < 2}, http.StatusCreated)
	}

	book := decode[struct {
		Quotes     int `json:"annotation_count"`
		Favourites int `json:"favourite_count"`
	}](t, c.mustDo("GET", "/books/"+itoa(b.ID), nil, http.StatusOK))
	if book.Quotes != 3 || book.Favourites != 1 {
		t.Fatalf("book: %d quotes, %d favourites; want 3 and 1", book.Quotes, book.Favourites)
	}
	film := decode[struct {
		Lines      int `json:"dialogue_count"`
		Favourites int `json:"favourite_count"`
	}](t, c.mustDo("GET", "/movies/"+itoa(m.ID), nil, http.StatusOK))
	if film.Lines != 2 || film.Favourites != 2 {
		t.Fatalf("film: %d lines, %d favourites; want 2 and 2", film.Lines, film.Favourites)
	}
}
