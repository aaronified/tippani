package httpapi

import (
	"net/http"
	"testing"
)

// A STUDIO IS NOT A DIRECTOR, though movies.director holds both (0040). The vocabulary tells them
// apart, `studio=` narrows to games and counts only them, and `director=` goes on matching a game
// so that a chip or a fill rule saved before `studio` existed keeps its rows (#180).
func TestAStudioIsNotOfferedAsADirector(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	film := idOf(t, c.mustDo("POST", "/movies", map[string]any{"title": "Tallow Nights", "director": "Quillon Vasse"}, 201).Body.Bytes())
	game := idOf(t, c.mustDo("POST", "/movies", map[string]any{"title": "Tallow Quest", "media_type": "game", "director": "Ostrander Forge"}, 201).Body.Bytes())
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": film, "quote": "a film line"}, 201)
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": game, "quote": "a game line"}, 201)

	v := decode[struct {
		Directors []string `json:"directors"`
		Studios   []string `json:"studios"`
	}](t, c.mustDo("GET", "/search/vocabulary", nil, 200))
	if len(v.Directors) != 1 || v.Directors[0] != "Quillon Vasse" {
		t.Errorf("directors = %v, want only the film's", v.Directors)
	}
	if len(v.Studios) != 1 || v.Studios[0] != "Ostrander Forge" {
		t.Errorf("studios = %v, want only the game's", v.Studios)
	}

	got := countsOf(t, c, "")
	if len(got["studio"]) != 1 || got["studio"]["Ostrander Forge"] != 2 {
		t.Errorf("studio counts = %v, want the game and its line", got["studio"])
	}

	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"studio=Ostrander+Forge", []string{"Tallow Quest"}},
		{"director=Ostrander+Forge", []string{"Tallow Quest"}},
		{"studio=Quillon+Vasse", nil},
	} {
		res := decode[searchResults](t, c.mustDo("GET", "/search?q=Tallow&"+tc.query, nil, http.StatusOK))
		var titles []string
		for _, m := range res.Movies {
			titles = append(titles, m.Title)
		}
		if len(titles) != len(tc.want) || (len(tc.want) == 1 && titles[0] != tc.want[0]) {
			t.Errorf("%s found %v, want %v", tc.query, titles, tc.want)
		}
	}
}

// The review of a re-verify names each title by its own kind, so the answer has to say it: a game
// is not a film, and the director column's row on one is its studio.
func TestAReverifyItemSaysWhichMediumItIs(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	game := idOf(t, c.mustDo("POST", "/movies", map[string]any{"title": "Tallow Quest", "media_type": "game"}, 201).Body.Bytes())

	res := decode[struct {
		Items []struct {
			MediaType string `json:"media_type"`
		} `json:"items"`
	}](t, c.mustDo("POST", "/metadata/reverify", map[string]any{"movie_ids": []int64{game}}, http.StatusOK))
	if len(res.Items) != 1 || res.Items[0].MediaType != "game" {
		t.Errorf("reverify items = %+v, want one game", res.Items)
	}
}
