package httpapi

import (
	"net/http"
	"testing"
)

// IGDB names two genres with their abbreviation after them. A title saved with one
// keeps the word, and a save naming it both ways writes it once: the second link to
// one genre row would be refused and the save with it (#165).
func TestAGenreIsKeptWithoutIGDBsAbbreviation(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	id := idOf(t, c.mustDo("POST", "/movies", map[string]any{
		"title": "A Game of Roles", "media_type": "game",
		"genres": []string{"Role-playing", "Role-playing (RPG)", "real time strategy (RTS)"},
	}, http.StatusCreated).Body.Bytes())

	got := decode[struct {
		Genres []string `json:"genres"`
	}](t, c.mustDo("GET", "/movies/"+itoa(id), nil, http.StatusOK))
	want := map[string]bool{"Role-playing": true, "Real Time Strategy": true}
	if len(got.Genres) != len(want) {
		t.Fatalf("genres = %q, want the two without their abbreviations", got.Genres)
	}
	for _, g := range got.Genres {
		if !want[g] {
			t.Errorf("genres = %q, want the two without their abbreviations", got.Genres)
		}
	}
}
