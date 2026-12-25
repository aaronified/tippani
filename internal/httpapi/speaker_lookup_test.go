package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tippani/internal/metadata"
)

// #243 (W-316, ADR-0990): a speaker has no book to be told apart by, so they are
// looked up by name on Wikipedia and Wikidata, and only one clear person answers.

type wikiPerson struct {
	title, qid, born, died string
	aliases, anyLanguage   []string
	human, shared          bool
}

// wikis stands in for Wikipedia and Wikidata, holding the article each name
// leads to.
func wikis(t *testing.T, byName map[string]wikiPerson) {
	t.Helper()
	wp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := map[string]any{"missing": true, "title": r.URL.Query().Get("titles")}
		if p, ok := byName[r.URL.Query().Get("titles")]; ok {
			props := map[string]any{"wikibase_item": p.qid}
			if p.shared {
				props["disambiguation"] = ""
			}
			page = map[string]any{"title": p.title, "pageprops": props,
				"extract": p.title + " was someone.\nA second paragraph.",
				"fullurl": "https://en.wikipedia.org/wiki/" + strings.ReplaceAll(p.title, " ", "_")}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"query": map[string]any{"pages": []any{page}}})
	}))
	t.Cleanup(wp.Close)
	wd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("ids")
		for _, p := range byName {
			if p.qid != id {
				continue
			}
			value := func(v any) []any {
				return []any{map[string]any{"mainsnak": map[string]any{"datavalue": map[string]any{"value": v}}}}
			}
			kind := "Q4167410" // not a human
			if p.human {
				kind = "Q5"
			}
			claims := map[string]any{"P31": value(map[string]any{"id": kind}), "P18": value(p.qid + " portrait.jpg")}
			if p.born != "" {
				claims["P569"] = value(map[string]any{"time": p.born, "precision": 9})
			}
			if p.died != "" {
				claims["P570"] = value(map[string]any{"time": p.died, "precision": 11})
			}
			named := func(names []string) []any {
				out := []any{}
				for _, a := range names {
					out = append(out, map[string]any{"value": a})
				}
				return out
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"entities": map[string]any{id: map[string]any{
				"labels": map[string]any{"en": map[string]any{"value": p.title}}, "aliases": map[string]any{"en": named(p.aliases), "mul": named(p.anyLanguage)}, "claims": claims}}})
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(wd.Close)
	metadata.SetWikipediaBaseForTest(t, wp.URL)
	metadata.SetWikidataBaseForTest(t, wd.URL)
}

type fetchedSpeaker struct {
	Bio       string `json:"bio"`
	Born      string `json:"born"`
	Died      string `json:"died"`
	ImagePath string `json:"image_path"`
	Links     string `json:"links"`
	Source    string `json:"source"`
}

// fetchSpeaker adds a quote said by name and presses Fetch on their record.
func fetchSpeaker(t *testing.T, c *testClient, name string) fetchedSpeaker {
	t.Helper()
	c.mustDo("POST", "/quotes", map[string]any{"quote": "something " + name + " said", "speaker": name}, http.StatusCreated)
	id := idOf(t, c.mustDo("POST", "/people/ensure", map[string]any{"kind": "speaker", "name": name}, http.StatusOK).Body.Bytes())
	rec := c.mustDo("POST", "/people/id/"+itoa(id)+"/fetch", nil, http.StatusOK)
	return decode[struct {
		Person fetchedSpeaker `json:"person"`
	}](t, rec).Person
}

// openLibraryKnowsNobody keeps the test off Open Library.
func openLibraryKnowsNobody(srv *Server) {
	srv.resolveAuthor = func(context.Context, string, []string) (metadata.AuthorResolution, error) {
		return metadata.AuthorResolution{}, nil
	}
}

func TestASpeakerIsFetchedFromWikipediaByName(t *testing.T) {
	srv := newTestServer(t)
	openLibraryKnowsNobody(srv)
	asked := downloads(t, srv)
	c := signupAdmin(t, srv.Handler())
	wikis(t, map[string]wikiPerson{
		"Mustafa Kemal Atatürk": {title: "Mustafa Kemal Atatürk", qid: "Q5152", human: true, born: "+1881-00-00T00:00:00Z", died: "+1938-11-10T00:00:00Z"},
		// A redirect to the person's article under a name they are also called,
		// which Wikidata files under every language at once.
		"Gandhi":    {title: "Mahatma Gandhi", qid: "Q1001", human: true, anyLanguage: []string{"Gandhi"}, born: "+1869-10-02T00:00:00Z"},
		"Aristotle": {title: "Aristotle", qid: "Q868", human: true, born: "-0384-00-00T00:00:00Z"},
	})

	got := fetchSpeaker(t, c, "Mustafa Kemal Atatürk")
	if got.Born != "1881" || got.Died != "1938" || got.Bio != "Mustafa Kemal Atatürk was someone." || got.ImagePath == "" || got.Source != "wikidata" {
		t.Fatalf("the speaker: %+v", got)
	}
	if !strings.Contains(got.Links, "en.wikipedia.org/wiki/Mustafa_Kemal_Atat") || !strings.Contains(got.Links, "wikidata.org/wiki/Q5152") {
		t.Fatalf("the links: %s", got.Links)
	}
	if len(*asked) == 0 || !strings.Contains((*asked)[0], "commons.wikimedia.org/wiki/Special:FilePath/Q5152%20portrait.jpg") {
		t.Fatalf("the picture asked for: %v", *asked)
	}
	if got := fetchSpeaker(t, c, "Gandhi"); got.Born != "1869" {
		t.Fatalf("a name the person is also called: %+v", got)
	}
	if got := fetchSpeaker(t, c, "Aristotle"); got.Born != "384 BCE" {
		t.Fatalf("a birth before the common era: %+v", got)
	}
}

func TestASpeakerWhoseNameIsNotOneClearPersonGetsNobodysLife(t *testing.T) {
	srv := newTestServer(t)
	openLibraryKnowsNobody(srv)
	asked := downloads(t, srv)
	c := signupAdmin(t, srv.Handler())
	born := "+1900-00-00T00:00:00Z"
	wikis(t, map[string]wikiPerson{
		// The page at a shared name lists them.
		"John Smith": {title: "John Smith", qid: "Q245903", shared: true, human: true, born: born},
		// The name leads to a thing.
		"Mom": {title: "Mother", qid: "Q7560", aliases: []string{"Mom"}, born: born},
		// The name leads to somebody else who is written about.
		"Priya Sharma": {title: "Rahul Verma", qid: "Q42", human: true, born: born},
	})
	for _, name := range []string{"John Smith", "Mom", "Priya Sharma", "My old teacher"} {
		if got := fetchSpeaker(t, c, name); got != (fetchedSpeaker{}) {
			t.Errorf("%s was given somebody's life: %+v", name, got)
		}
	}
	if len(*asked) != 0 {
		t.Errorf("pictures asked for: %v", *asked)
	}
}
