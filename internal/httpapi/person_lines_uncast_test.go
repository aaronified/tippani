package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

// A film line can name its actor and no character, which a quote attached to a
// film often does. The actor's page has to open over it.
func TestAPersonPageOpensOnALineWithNoCharacter(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	film := newScreen(t, c, "Sholay", "movie", "")
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": film, "quote": "Holi kab hai?", "actor": "Amjad Khan"}, http.StatusCreated)

	page := c.mustDo("GET", "/people/id/"+itoa(recordID(t, c, "Amjad Khan")), nil, http.StatusOK)
	if !strings.Contains(page.Body.String(), "Holi kab hai?") {
		t.Errorf("the line is not on the actor's page: %s", page.Body.String())
	}
}
