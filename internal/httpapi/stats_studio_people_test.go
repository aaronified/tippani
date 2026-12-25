package httpapi

// A game's studio sits in movies.director (0040), so the people tally and the
// favourite person named a company as a person (W-296). Its voice actors are
// people and stay.

import (
	"net/http"
	"testing"
)

func TestStatsDoesNotCountAStudioAsAPerson(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	work := func(title, kind, maker string) int64 {
		return decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{
			"title": title, "media_type": kind, "director": maker,
		}, http.StatusCreated)).ID
	}
	say := func(movie int64, quote, actor string) {
		c.mustDo("POST", "/dialogues", map[string]any{
			"movie_id": movie, "quote": quote, "actor": actor, "favorite": true,
		}, http.StatusCreated)
	}
	game := work("Tallow Quest", "game", "Ostrander Forge")
	// Quoted by nobody: a shelved game is read by a pass of its own.
	work("Lamp Ledger", "game", "Brackwater Works")
	film := work("Tallow Nights", "movie", "Quillon Vasse")
	for _, q := range []string{"The gate remembers.", "No map of the marsh.", "Count the bells."} {
		say(game, q, "Ida Mott")
	}
	say(game, "Said by nobody named.", "")
	say(film, "Rooms keep what we say.", "")

	st := getStats(t, c)
	got := map[string]int{}
	for _, r := range st.Breakdown["people"].Top {
		got[r.Name] = r.Quotes
	}
	want := map[string]int{"Ida Mott": 3, "Quillon Vasse": 1}
	if len(got) != len(want) || got["Ida Mott"] != 3 || got["Quillon Vasse"] != 1 || st.Breakdown["people"].Count != len(want) {
		t.Errorf("people = %v (count %d), want %v", got, st.Breakdown["people"].Count, want)
	}
	// The studio has four hearted lines to the actor's three.
	fav := decode[struct {
		Person *statsTop `json:"favourite_person"`
	}](t, c.mustDo("GET", "/stats", nil, http.StatusOK)).Person
	if fav == nil || fav.Title != "Ida Mott" || fav.Count != 3 {
		t.Errorf("favourite person = %+v, want Ida Mott with 3", fav)
	}
}
