package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"tippani/internal/metadata"
)

// A SPEAKER ONLY THE SCREEN KNOWS, A COUNT OF WORKS THAT ADDS UP, AND A COMPANY
// THAT IS CALLED ONE (ADR-0995).
//
// What a person would say: if somebody I quote is known to TMDB alone, take them
// only where one person there has exactly that name; "5 of 27" must not count a
// book twice; and a studio's refused link must not tell me to paste something it
// will not take.
//
// WHAT THE TEST KNOWS is what person_choice_test.go declares, and its suppliers.

// tmdbNamed is a TMDB holding people by id, answering every search with all of
// them in the order given, as its search answers with whoever is nearest.
func tmdbNamed(t *testing.T, srv *Server, people ...[2]string) {
	t.Helper()
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search/person" {
			var hits []string
			for i, p := range people {
				hits = append(hits, fmt.Sprintf(`{"id":%d,"name":%q}`, i+1, p[0]))
			}
			fmt.Fprintf(w, `{"results":[%s]}`, strings.Join(hits, ","))
			return
		}
		for i, p := range people {
			if r.URL.Path == fmt.Sprintf("/person/%d", i+1) {
				fmt.Fprintf(w, `{"name":%q,"biography":"Known from the screen.","birthday":%q,"profile_path":"/p%d.jpg",
					"combined_credits":{"cast":[{"title":"A Film","vote_count":9}],"crew":[]}}`, p[0], p[1], i+1)
				return
			}
		}
		// The ids beside a person, which the link lookup once asked of its first answer.
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(stub.Close)
	srv.TMDB = &metadata.TMDB{Key: "test-key", BaseURL: stub.URL}
}

type wireLinks struct {
	Links  map[string]string `json:"links"`
	Choice *wireChoiceRef    `json:"choice"`
}

// aSpeaker quotes name, then draws the portrait and looks the links up.
func aSpeaker(t *testing.T, name string, people ...[2]string) (*testClient, wirePortrait, wireLinks) {
	t.Helper()
	srv, c := choiceWorld(t, &choiceSuppliers{})
	tmdbNamed(t, srv, people...)
	c.mustDo("POST", "/quotes", map[string]any{"quote": "A line.", "speaker": name}, http.StatusCreated)
	got := askPortrait(t, c, "speaker", name)
	links := decode[wireLinks](t, c.mustDo("POST", "/people/lookup",
		map[string]any{"kind": "speaker", "name": name}, http.StatusOK))
	return c, got, links
}

func TestASpeakerOnlyTMDBKnowsIsTakenWhereOneHasExactlyTheName(t *testing.T) {
	_, got, links := aSpeaker(t, "Asha Devi", [2]string{"Asha Devi Rao", "1950-01-01"}, [2]string{"Asha Devi", "1971-05-02"})
	if got.Choice != nil || got.Person.SourceID != "2" || got.Person.Born != "1971" || got.Person.ImagePath == "" {
		t.Fatalf("the one person of the name: %+v", got)
	}
	if links.Links["tmdb"] != "https://www.themoviedb.org/person/2" {
		t.Fatalf("their links: %+v", links)
	}
}

func TestASpeakerSeveralOnTMDBShareIsAskedAboutAndNothingIsFilled(t *testing.T) {
	c, got, links := aSpeaker(t, "Asha Devi", [2]string{"Asha Devi", "1950-01-01"}, [2]string{"Asha Devi", "1971-05-02"})
	if got.Choice == nil || got.Choice.Options != 2 || got.Person.Source != "" {
		t.Fatalf("two people of the name: %+v", got)
	}
	if len(links.Links) != 0 || links.Choice == nil {
		t.Fatalf("the link lookup filled something: %+v", links)
	}
	q := question(t, c, got.Choice.ID)
	born := []string{q.Options[0].Born, q.Options[1].Born}
	slices.Sort(born)
	if !slices.Equal(born, []string{"1950", "1971"}) {
		t.Fatalf("offered %+v", q.Options)
	}
}

func TestASpeakerTMDBKnowsOnlyNearlyIsNobody(t *testing.T) {
	_, got, links := aSpeaker(t, "Asha Devi", [2]string{"Asha Devi Rao", "1950-01-01"}, [2]string{"Asha Devika", "1971-05-02"})
	if got.Choice != nil || got.Person.Source != "" {
		t.Fatalf("a near name was taken: %+v", got)
	}
	if len(links.Links) != 0 || links.Choice != nil {
		t.Fatalf("the link lookup took a near name: %+v", links)
	}
}

// Wikidata's two notable works are two of Open Library's twenty-five, so the
// person has twenty-five and not twenty-seven.
func TestAWorkTwoSourcesListIsCountedOnce(t *testing.T) {
	cs := bhagatSingh()
	works := []string{"Jail Note Book", "Why I Am an Atheist"}
	for i := range 23 {
		works = append(works, fmt.Sprintf("Letters %d", i))
	}
	cs.authors[1].works = works
	cs.items[0].notable = []string{"Q9001", "Q9002"}
	cs.items = append(cs.items, wdItem{id: "Q9001", label: "Jail Note Book"}, wdItem{id: "Q9002", label: "Why I Am an Atheist"})
	_, c := choiceWorld(t, cs)
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	q := question(t, c, askPortrait(t, c, "author", "Bhagat Singh").Choice.ID)
	if got := theRevolutionary(t, q).WorksTotal; got != 25 {
		t.Errorf("%d works, want 25", got)
	}
}

// A second record of one person that lists a book the first lists too.
func TestAWorkTwoRecordsOfOnePersonListIsCountedOnce(t *testing.T) {
	cs := bhagatSingh()
	cs.authors = append(cs.authors, olAuthor{key: "OL555A", name: "Bhagat Singh", died: "1931",
		works: []string{"Keno Ami Nastik", "A New One"}})
	_, c := choiceWorld(t, cs)
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	q := question(t, c, askPortrait(t, c, "author", "Bhagat Singh").Choice.ID)
	// Six of the revolutionary's and the one new title.
	if got := theRevolutionary(t, q).WorksTotal; got != 7 {
		t.Errorf("%d works, want 7", got)
	}
}

func TestAStudiosRefusedLinkNamesOnlyTheLinksACompanyHas(t *testing.T) {
	srv, c := choiceWorld(t, &choiceSuppliers{})
	srv.IGDB = igdbCompanies(t, `[{"id":1,"name":"Monolith","start_date":760000000,"developed":[{"name":"Blood"}]},
		{"id":2,"name":"Monolith","start_date":940000000,"developed":[{"name":"Baten Kaitos"}]}]`)
	c.mustDo("POST", "/movies", map[string]any{"title": "Night Shift", "media_type": "game", "director": "Monolith"}, http.StatusCreated)
	ref := askPortrait(t, c, "studio", "Monolith").Choice
	refused := func(link, want string) {
		t.Helper()
		got := decode[struct {
			Error string `json:"error"`
		}](t, c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"link": link}, http.StatusBadRequest))
		if got.Error != want {
			t.Errorf("%s: %q, want %q", link, got.Error, want)
		}
	}
	refused("https://openlibrary.org/authors/OL1A", "paste a Wikipedia or Wikidata link")
	refused("https://www.wikidata.org/wiki/Q42", "that link does not lead to a company")
}
