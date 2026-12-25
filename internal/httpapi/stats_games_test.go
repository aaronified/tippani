package httpapi

// A game is filed with the films and its studio sits in movies.director (0040), so a breakdown that
// reads the column without the medium counts "Ninefold Quest" among the films and names its studio a
// director.

import (
	"net/http"
	"testing"
)

func TestStatsKeepsGamesAndStudiosOutOfFilmsAndDirectors(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	for _, w := range []struct{ title, kind, maker string }{
		{"Tallow Nights", "movie", "Quillon Vasse"},
		{"Ferry Bell", "show", "Orla Quince"},
		{"Tallow Quest", "game", "Ostrander Forge"},
		// Quoted by nobody: the two passes are separate, so a shelved game is its own case.
		{"Lamp Ledger", "game", "Brackwater Works"},
	} {
		made := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{
			"title": w.title, "media_type": w.kind, "director": w.maker,
		}, http.StatusCreated))
		if w.title != "Lamp Ledger" {
			c.mustDo("POST", "/dialogues", map[string]any{"movie_id": made.ID, "quote": "Said in " + w.title}, http.StatusCreated)
		}
	}

	st := getStats(t, c)
	// name -> quotes, per kind.
	want := map[string]map[string]int{
		"films":     {"Tallow Nights": 1},
		"shows":     {"Ferry Bell": 1},
		"games":     {"Tallow Quest": 1, "Lamp Ledger": 0},
		"directors": {"Quillon Vasse": 1, "Orla Quince": 1},
		"studios":   {"Ostrander Forge": 1, "Brackwater Works": 0},
	}
	for kind, rows := range want {
		got := map[string]int{}
		for _, r := range st.Breakdown[kind].Top {
			got[r.Name] = r.Quotes
		}
		if len(got) != len(rows) || st.Breakdown[kind].Count != len(rows) {
			t.Errorf("%s = %v (count %d), want %v", kind, got, st.Breakdown[kind].Count, rows)
			continue
		}
		for name, quotes := range rows {
			if q, ok := got[name]; !ok || q != quotes {
				t.Errorf("%s = %v, want %v", kind, got, rows)
			}
		}
	}
}
