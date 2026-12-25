package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tippani/internal/metadata"
)

// A supplier that fails has not said there is nobody (issue 189, W-215): the
// check reports that it could not be made, not "no confident match".
func TestReverifyAPersonWhoseSupplierFailedIsNotSaidToHaveNoMatch(t *testing.T) {
	srv := newTestServer(t)
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "token") {
			fmt.Fprint(w, `{"access_token":"t","expires_in":3600}`)
			return
		}
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	t.Cleanup(down.Close)
	srv.TMDB = &metadata.TMDB{Key: "test-key", BaseURL: down.URL}
	srv.IGDB = &metadata.IGDB{ClientID: "id", ClientSecret: "secret", BaseURL: down.URL, TokenURL: down.URL + "/token"}
	h := srv.Handler()
	c := signupAdmin(t, h)

	for _, kind := range []string{"director", "actor", "studio", "publisher"} {
		name := "Unanswered " + kind
		c.mustDo("PUT", "/people", map[string]any{"kind": kind, "name": name, "bio": "kept"}, 200)
		res := decode[reverifyResp](t, c.mustDo("POST", "/metadata/reverify", map[string]any{
			"people": []map[string]any{{"kind": kind, "name": name}},
		}, 200))
		if len(res.Items) != 1 || res.Items[0].Status != "fetch_failed" || res.Items[0].Error != "lookup failed — try again in a moment" {
			t.Errorf("%s whose supplier failed: %+v", kind, res.Items)
		}
	}
}

// The library's own cast can name an actor or director the supplier then fails
// to answer for. With nothing to propose, that is not "up to date" either.
func TestReverifyAPinnedPersonWhoseSupplierFailedIsNotUpToDate(t *testing.T) {
	srv := newTestServer(t)
	tmdbStandIn(t, srv, `{"results":[{"id":7}]}`)
	h := srv.Handler()
	c := signupAdmin(t, h)
	c.mustDo("PUT", "/people", map[string]any{"kind": "director", "name": "Oriel Thistlewick"}, 200)
	first := decode[reverifyResp](t, c.mustDo("POST", "/metadata/reverify", map[string]any{
		"people": []map[string]any{{"kind": "director", "name": "Oriel Thistlewick"}},
	}, 200))
	c.mustDo("POST", "/metadata/reverify/apply", map[string]any{"items": []map[string]any{{
		"type": "person", "kind": "director", "name": "Oriel Thistlewick",
		"set": map[string]any{"identity": "tmdb:7", "bio": "Made two films.", "born": "1931"},
	}}}, 200)
	if len(first.Items) != 1 || first.Items[0].Status != "ok" {
		t.Fatalf("setup: %+v", first.Items)
	}

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusInternalServerError)
	}))
	t.Cleanup(down.Close)
	srv.TMDB = &metadata.TMDB{Key: "test-key", BaseURL: down.URL}
	res := decode[reverifyResp](t, c.mustDo("POST", "/metadata/reverify", map[string]any{
		"people": []map[string]any{{"kind": "director", "name": "Oriel Thistlewick"}},
	}, 200))
	if len(res.Items) != 1 || res.Items[0].Status != "fetch_failed" {
		t.Errorf("a pinned director whose supplier failed: %+v", res.Items)
	}
}

// Both refusals name every role a person can have (issue 189, W-216).
func TestReverifyRefusesARoleNamingEveryRole(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	c := signupAdmin(t, h)
	want := "kind must be author, actor, director, speaker, translator, editor, studio or publisher, with a name"

	res := decode[reverifyResp](t, c.mustDo("POST", "/metadata/reverify", map[string]any{
		"people": []map[string]any{{"kind": "composer", "name": "Oriel Thistlewick"}},
	}, 200))
	if len(res.Items) != 1 || res.Items[0].Error != want {
		t.Errorf("the check: %+v", res.Items)
	}
	applied := decode[reverifyApplyResp](t, c.mustDo("POST", "/metadata/reverify/apply", map[string]any{
		"items": []map[string]any{{"type": "person", "kind": "composer", "name": "Oriel Thistlewick",
			"set": map[string]any{"bio": "x"}}},
	}, 200))
	if len(applied.Results) != 1 || applied.Results[0].Error != want {
		t.Errorf("the apply: %+v", applied.Results)
	}
}
