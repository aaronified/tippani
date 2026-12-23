package httpapi

import (
	"net/http"
	"slices"
	"testing"
)

// A WORK IS COUNTED ONCE, however many rows name the record on it. Two parts in
// one film are two cast rows, and the People and Characters lists, and the merge
// search, counted rows: one film read "2 works".
func TestAWorkIsCountedOnceHoweverManyRowsNameTheRecord(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	film := decode[movieDetail](t, c.mustDo("POST", "/movies",
		map[string]any{"title": "Harbour Lights"}, http.StatusCreated)).ID
	for _, part := range []struct{ character, actor string }{
		{"Ilse Varn", "Marta Quell"},
		{"The Keeper", "Marta Quell"},
		{"Ilse Varn", "Piet Arden"},
	} {
		c.mustDo("POST", "/movies/"+itoa(film)+"/cast",
			map[string]any{"character": part.character, "actor": part.actor}, http.StatusCreated)
	}
	// Reading the cast is what files a character record for each part.
	c.mustDo("GET", "/movies/"+itoa(film)+"/cast", nil, http.StatusOK)

	people := decode[struct {
		People []personRecordResp `json:"people"`
	}](t, c.mustDo("GET", "/people/records", nil, http.StatusOK)).People
	i := slices.IndexFunc(people, func(p personRecordResp) bool { return p.Name == "Marta Quell" })
	if i < 0 {
		t.Fatalf("the performer is not listed: %+v", people)
	}
	if people[i].Works != 1 {
		t.Errorf("two parts in one film read %d works, want 1", people[i].Works)
	}

	type hit struct {
		Name  string `json:"name"`
		Works int    `json:"works"`
	}
	found := decode[struct {
		People []hit `json:"people"`
	}](t, c.mustDo("GET", "/people/search?q=marta", nil, http.StatusOK)).People
	if len(found) != 1 || found[0].Works != 1 {
		t.Errorf("the merge search reads %+v, want one record on 1 work", found)
	}

	// Ilse Varn is on two cast rows of the same film, one a performer.
	for _, path := range []string{"/characters", "/characters/search?q=ilse"} {
		list := decode[struct {
			Characters []hit `json:"characters"`
		}](t, c.mustDo("GET", path, nil, http.StatusOK)).Characters
		j := slices.IndexFunc(list, func(h hit) bool { return h.Name == "Ilse Varn" })
		if j < 0 || list[j].Works != 1 {
			t.Errorf("GET %s reads %+v, want Ilse Varn on 1 work", path, list)
		}
	}
}

// A GAME'S STUDIO IS A STUDIO ON THE PEOPLE LIST. It is filed as the game's
// director credit, and the list passed that on: a clapper board for a studio,
// and a Studios filter that did not find it.
func TestAGamesStudioIsListedAsAStudioAndNotADirector(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	c.mustDo("POST", "/movies",
		map[string]any{"title": "Marram Field", "media_type": "game", "director": "Netherfield Works"},
		http.StatusCreated)

	list := decode[struct {
		People []struct {
			Name    string   `json:"name"`
			Kinds   []string `json:"kinds"`
			WorksIn []struct {
				Roles []string `json:"roles"`
			} `json:"works_in"`
		} `json:"people"`
	}](t, c.mustDo("GET", "/people/records", nil, http.StatusOK)).People
	if len(list) != 1 {
		t.Fatalf("want the one studio, got %+v", list)
	}
	if !slices.Equal(list[0].Kinds, []string{"studio"}) {
		t.Errorf("the studio's roles read %v, want [studio]", list[0].Kinds)
	}
	if len(list[0].WorksIn) != 1 || !slices.Equal(list[0].WorksIn[0].Roles, []string{"studio"}) {
		t.Errorf("the studio's work reads %+v, want one game credited as studio", list[0].WorksIn)
	}
}
