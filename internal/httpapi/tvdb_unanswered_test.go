package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"tippani/internal/metadata"
)

// W-330: "Cast from TheTVDB" said TheTVDB had no match for a title when TheTVDB had never been asked, or had not
// answered.

// With no key, a title with no TheTVDB id is refused for the key and not for the id: the id's refusal is what sends
// the screen off to search, and there is nothing to search TheTVDB with. A record named in the request is not kept.
func TestTVDBCastFillWithoutAKeyOrAnIDSaysTheKey(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	id := decode[struct{ ID int64 }](t, c.mustDo("POST", "/movies",
		map[string]any{"title": "Some Film", "media_type": "movie"}, http.StatusCreated)).ID
	srv.TVDB = &metadata.TVDB{}
	path := "/movies/" + strconv.FormatInt(id, 10) + "/cast/tvdb"

	for _, body := range []any{nil, map[string]any{"tvdb_id": 297762}} {
		got := decode[struct {
			Error string `json:"error"`
		}](t, c.mustDo("POST", path, body, http.StatusServiceUnavailable))
		if got.Error != "no TheTVDB key configured" {
			t.Errorf("with body %v: error %q", body, got.Error)
		}
	}
	kept := decode[struct {
		TVDBID int64 `json:"tvdb_id"`
	}](t, c.mustDo("GET", "/movies/"+strconv.FormatInt(id, 10), nil, http.StatusOK))
	if kept.TVDBID != 0 {
		t.Errorf("tvdb_id = %d was kept by a request that could not be carried out", kept.TVDBID)
	}
}

// The lookup says TheTVDB did not answer, and why, both beside TMDB's hits and beside the error when TMDB has none.
// It says nothing of the kind when TheTVDB answered.
func TestMovieLookupSaysWhenTheTVDBDidNotAnswer(t *testing.T) {
	type reply struct {
		Candidates []metadata.MovieCandidate `json:"candidates"`
		Warning    string                    `json:"warning"`
		TVDBFailed *string                   `json:"tvdb_failed"`
	}
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer broken.Close()
	answering := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			_, _ = w.Write([]byte(`{"data":{"token":"tok"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer answering.Close()
	tmdb := newAnsweringTMDB(t)
	defer tmdb.Close()
	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer empty.Close()

	for _, tc := range []struct {
		name, tvdb, tmdb string
		status, hits     int
		failed           *string
	}{
		{"unreachable, TMDB has it", gone.URL, tmdb.URL, 200, 1, ptr("unreachable")},
		{"an error from it, TMDB has it", broken.URL, tmdb.URL, 200, 1, ptr("")},
		{"unreachable, TMDB has nothing", gone.URL, empty.URL, 502, 0, ptr("unreachable")},
		{"answering with nothing", answering.URL, tmdb.URL, 200, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(t)
			srv.TMDB.Key, srv.TMDB.BaseURL = "testkey", tc.tmdb
			srv.TVDB = &metadata.TVDB{Key: "testkey", BaseURL: tc.tvdb}
			c := signupAdmin(t, srv.Handler())
			got := decode[reply](t, c.mustDo("POST", "/movies/lookup",
				map[string]any{"title": "Suicide Squad"}, tc.status))
			if len(got.Candidates) != tc.hits || got.Warning != "" {
				t.Errorf("got %d hit(s), warning %q", len(got.Candidates), got.Warning)
			}
			switch {
			case tc.failed == nil && got.TVDBFailed != nil:
				t.Errorf("tvdb_failed = %q of a supplier that answered", *got.TVDBFailed)
			case tc.failed != nil && got.TVDBFailed == nil:
				t.Errorf("tvdb_failed is absent, want %q", *tc.failed)
			case tc.failed != nil && *got.TVDBFailed != *tc.failed:
				t.Errorf("tvdb_failed = %q, want %q", *got.TVDBFailed, *tc.failed)
			}
		})
	}
}
