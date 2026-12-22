package httpapi

// A film already in the library is filled in from Wikipedia (ADR-0971): the description it has none of, and only that. The
// journey is the reader's — press Fill gaps over works they own and read what the works say afterwards. Wikipedia is an httptest
// stand-in that answers the way MediaWiki's search does.

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"tippani/internal/metadata"
)

// matrixWikipedia knows the film and three look-alikes ranked above it: the franchise, the sequel and a namesake from another
// year. Only "The Matrix (1999 film)" is the work.
func matrixWikipedia(t *testing.T) *atomic.Int32 {
	t.Helper()
	asked := new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		_, _ = w.Write([]byte(`{"query":{"pages":[
			{"title":"The Matrix (franchise)","index":1,"extract":"The franchise."},
			{"title":"The Matrix Reloaded","index":2,"extract":"The sequel."},
			{"title":"The Matrix (1960 film)","index":3,"extract":"A namesake."},
			{"title":"The Matrix (1999 film)","index":4,"extract":"The Matrix is a 1999 science fiction film."}]}}`))
	}))
	t.Cleanup(srv.Close)
	metadata.SetWikipediaBaseForTest(t, srv.URL)
	return asked
}

func fillOneFilm(t *testing.T, c *testClient, id int64) (status string, filled []string) {
	t.Helper()
	res := decode[fillResp](t, c.mustDo("POST", "/metadata/fill", map[string]any{"movie_ids": []int64{id}}, http.StatusOK))
	if len(res.Results) != 1 {
		t.Fatalf("fill: %+v", res.Results)
	}
	return res.Results[0].Status, res.Results[0].Filled
}

func TestFillingGapsTakesAnEmptyDescriptionFromWikipediaAndNeverOverwritesOne(t *testing.T) {
	srv := newTestServer(t)
	asked := matrixWikipedia(t)
	// The catalogue the film is pinned to knows the film and has no overview for it.
	srv.TVDB = newTVDBStub(t, `{"data":{"id":70,"name":"The Matrix","year":"1999","overview":"","characters":[]}}`)
	c := signupAdmin(t, srv.Handler())

	nextID := 69
	pinned := func(title, description string) int64 {
		nextID++
		m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": title, "media_type": "movie"}, http.StatusCreated))
		c.mustDo("PUT", "/movies/"+itoa(m.ID), map[string]any{
			"title": title, "media_type": "movie", "tvdb_id": nextID, "release_year": 1999, "description": description,
		}, http.StatusOK)
		return m.ID
	}
	descriptionOf := func(id int64) string {
		return decode[movieDetail](t, c.mustDo("GET", "/movies/"+itoa(id), nil, http.StatusOK)).Description
	}

	// A FILM WITH NO DESCRIPTION GETS WIKIPEDIA'S, and says whose it is.
	empty := pinned("The Matrix", "")
	if status, filled := fillOneFilm(t, c, empty); status != "ok" || len(filled) != 1 || filled[0] != "description" {
		t.Fatalf("fill = %s %v", status, filled)
	}
	if got := descriptionOf(empty); got != "The Matrix is a 1999 science fiction film." {
		t.Fatalf("the description is %q — the look-alikes ranked above the film were not turned down", got)
	}
	if by := sourcesByField(t, c, empty)["description"]; by != "wikipedia" {
		t.Errorf("the description is credited to %q, want wikipedia", by)
	}

	// A DESCRIPTION THE READER TYPED IS LEFT ALONE, and a second fill of the filled one changes nothing.
	typed := pinned("The Matrix", "My own words.")
	if _, filled := fillOneFilm(t, c, typed); len(filled) != 0 {
		t.Errorf("a typed description was overwritten: filled %v", filled)
	}
	if got := descriptionOf(typed); got != "My own words." {
		t.Fatalf("the typed description is now %q", got)
	}
	if _, filled := fillOneFilm(t, c, empty); len(filled) != 0 {
		t.Errorf("a filled description was filled again: %v", filled)
	}

	// A GUESS IS NEVER THE ONLY ANSWER: a film pinned to nothing is not asked, whatever Wikipedia would say.
	m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "The Matrix", "media_type": "movie"}, http.StatusCreated))
	before := asked.Load()
	if status, filled := fillOneFilm(t, c, m.ID); status != "unpinned" || len(filled) != 0 {
		t.Errorf("an unpinned film was filled: %s %v", status, filled)
	}
	if got := descriptionOf(m.ID); got != "" || asked.Load() != before {
		t.Errorf("an unpinned film was guessed at: description %q, %d asks", got, asked.Load()-before)
	}
}

// WHAT WIKIPEDIA SAYS ABOUT A PICTURE: a poster-less film is offered the article's picture, naming Wikipedia, and a film with a
// poster is not offered one. Read from the review's preview, which writes nothing, so no image is downloaded.
func TestTheReviewOffersWikipediasPictureOnlyWhereThereIsNone(t *testing.T) {
	srv := newTestServer(t)
	wiki := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"query":{"pages":[{"title":"The Matrix (1999 film)","index":1,"extract":"A film.",
			"original":{"source":"https://upload.wikimedia.org/matrix.jpg"}}]}}`))
	}))
	defer wiki.Close()
	metadata.SetWikipediaBaseForTest(t, wiki.URL)
	srv.TVDB = newTVDBStub(t, `{"data":{"id":70,"name":"The Matrix","year":"1999","overview":"A hacker learns the truth.","characters":[]}}`)
	c := signupAdmin(t, srv.Handler())

	nextID := 69
	posterFor := func(poster string) (offered string, sources []string) {
		nextID++
		m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "The Matrix", "media_type": "movie"}, http.StatusCreated))
		c.mustDo("PUT", "/movies/"+itoa(m.ID), map[string]any{"title": "The Matrix", "media_type": "movie", "tvdb_id": nextID, "release_year": 1999}, http.StatusOK)
		if poster != "" {
			if _, err := srv.Store.DB.Exec(`UPDATE movies SET poster_path = ? WHERE id = ?`, poster, m.ID); err != nil {
				t.Fatal(err)
			}
		}
		res := decode[reverifyResp](t, c.mustDo("POST", "/metadata/reverify", map[string]any{"movie_ids": []int64{m.ID}}, http.StatusOK))
		for _, d := range res.Items[0].Diffs {
			if d.Field == "poster" {
				offered = d.Fresh.(string)
			}
		}
		return offered, res.Items[0].Sources
	}
	got, sources := posterFor("")
	if got != "https://upload.wikimedia.org/matrix.jpg" || len(sources) != 2 || sources[0] != "tvdb" || sources[1] != "wikipedia" {
		t.Errorf("a film with no poster: offered %q from %v", got, sources)
	}
	if got, _ := posterFor("/MediaCover/existing.jpg"); got == "https://upload.wikimedia.org/matrix.jpg" {
		t.Errorf("a film with a poster was offered Wikipedia's picture over it")
	}
}
