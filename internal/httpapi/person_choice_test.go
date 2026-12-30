package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"tippani/internal/metadata"
)

// WHICH PERSON IS MEANT, WHEN SEVERAL SHARE A NAME (ADR-0995).
//
// What a person would say: when more than one person has the name and nothing in
// my library tells them apart, the app asks me instead of picking the one who
// wrote the most; it fills nothing until I answer; "None of these" is the end of
// it; a book of mine that only one of them wrote settles it without asking; and
// "Not this person?" lets me put a wrong one right, without touching what I
// uploaded or typed.
//
// WHAT THE TEST KNOWS, declared: the addresses of the routes and the JSON they
// answer, which is the contract the web and Android screens are built to; the
// shapes of the suppliers' answers (Open Library, Wikidata, Wikipedia, TMDB,
// IGDB), stood in for by stub servers because a test may not reach them; and two
// seams, srv.findPeople and srv.personByRef, put back to the real search
// (newTestServer finds nobody), and srv.fetchImage, which stands in for the
// download of a picture.

// ---- the suppliers ----

type olAuthor struct {
	key, name, born, died, qid string
	works                      []string
	photo                      int
}

type wdItem struct {
	id, label, about, born, died, image, signature, article string
	openLibrary                                             []string
	aliases                                                 []string
	// notable is the items of the works Wikidata calls notable.
	notable []string
}

func (it wdItem) entity() map[string]any {
	claim := func(v any) []any {
		return []any{map[string]any{"mainsnak": map[string]any{"datavalue": map[string]any{"value": v}}, "rank": "normal"}}
	}
	when := func(year string) []any {
		return claim(map[string]any{"time": "+" + year + "-01-01T00:00:00Z", "precision": 9})
	}
	claims := map[string]any{"P31": claim(map[string]any{"id": "Q5"})}
	if it.born != "" {
		claims["P569"] = when(it.born)
	}
	if it.died != "" {
		claims["P570"] = when(it.died)
	}
	if it.image != "" {
		claims["P18"] = claim(it.image)
	}
	if it.signature != "" {
		claims["P109"] = claim(it.signature)
	}
	var ol []any
	for _, k := range it.openLibrary {
		ol = append(ol, claim(k)...)
	}
	if len(ol) > 0 {
		claims["P648"] = ol
	}
	var notable []any
	for _, id := range it.notable {
		notable = append(notable, claim(map[string]any{"id": id})...)
	}
	if len(notable) > 0 {
		claims["P800"] = notable
	}
	var aliases []any
	for _, a := range it.aliases {
		aliases = append(aliases, map[string]any{"value": a})
	}
	e := map[string]any{
		"labels":       map[string]any{"en": map[string]any{"value": it.label}},
		"descriptions": map[string]any{"en": map[string]any{"value": it.about}},
		"aliases":      map[string]any{"en": aliases},
		"claims":       claims,
		"sitelinks":    map[string]any{},
	}
	if it.article != "" {
		e["sitelinks"] = map[string]any{"enwiki": map[string]any{"title": it.article}}
	}
	return e
}

// choiceSuppliers is every supplier a person is asked of, in one place.
type choiceSuppliers struct {
	mu      sync.Mutex
	authors []olAuthor
	items   []wdItem
	// asked counts every request any stub was sent.
	asked atomic.Int64
}

func (cs *choiceSuppliers) openLibrary(w http.ResponseWriter, r *http.Request) {
	cs.asked.Add(1)
	cs.mu.Lock()
	defer cs.mu.Unlock()
	send := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	if r.URL.Path == "/search/authors.json" {
		q := metadata.FoldName(r.URL.Query().Get("q"))
		docs := []any{}
		for _, a := range cs.authors {
			if strings.HasPrefix(metadata.FoldName(a.name), q) {
				docs = append(docs, map[string]any{"key": a.key, "name": a.name, "birth_date": a.born,
					"death_date": a.died, "work_count": len(a.works)})
			}
		}
		send(map[string]any{"docs": docs})
		return
	}
	for _, a := range cs.authors {
		switch r.URL.Path {
		case "/authors/" + a.key + ".json":
			d := map[string]any{"name": a.name, "birth_date": a.born, "death_date": a.died,
				"remote_ids": map[string]any{"wikidata": a.qid}}
			if a.photo != 0 {
				d["photos"] = []int{a.photo}
			}
			send(d)
			return
		case "/authors/" + a.key + "/works.json":
			entries := []any{}
			for _, t := range a.works {
				entries = append(entries, map[string]any{"title": t})
			}
			send(map[string]any{"entries": entries})
			return
		}
	}
	http.NotFound(w, r)
}

func (cs *choiceSuppliers) wikidata(w http.ResponseWriter, r *http.Request) {
	cs.asked.Add(1)
	cs.mu.Lock()
	defer cs.mu.Unlock()
	send := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	q := r.URL.Query()
	switch q.Get("action") {
	case "wbsearchentities":
		key := metadata.FoldName(q.Get("search"))
		hits := []any{}
		for _, it := range cs.items {
			names := append([]string{it.label}, it.aliases...)
			if slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(metadata.FoldName(n), key) }) {
				hits = append(hits, map[string]any{"id": it.id})
			}
		}
		send(map[string]any{"search": hits})
	case "wbgetentities":
		found := map[string]any{}
		for _, id := range strings.Split(q.Get("ids"), "|") {
			for _, it := range cs.items {
				if it.id == id {
					found[id] = it.entity()
				}
			}
		}
		send(map[string]any{"entities": found})
	case "wbgetclaims":
		claims := map[string]any{}
		for _, it := range cs.items {
			if it.id == q.Get("entity") {
				if v, ok := it.entity()["claims"].(map[string]any)[q.Get("property")]; ok {
					claims[q.Get("property")] = v
				}
			}
		}
		send(map[string]any{"claims": claims})
	default:
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/wiki/Special:EntityData/"), ".json")
		for _, it := range cs.items {
			if it.id == id {
				send(map[string]any{"entities": map[string]any{id: it.entity()}})
				return
			}
		}
		http.NotFound(w, r)
	}
}

func (cs *choiceSuppliers) wikipedia(w http.ResponseWriter, r *http.Request) {
	cs.asked.Add(1)
	cs.mu.Lock()
	defer cs.mu.Unlock()
	titles := r.URL.Query().Get("titles")
	pages := []any{}
	for _, it := range cs.items {
		if it.article != "" && slices.Contains(strings.Split(titles, "|"), it.article) {
			pages = append(pages, map[string]any{"title": it.article, "extract": it.label + " was " + it.about + ".",
				"pageprops": map[string]any{"wikibase_item": it.id}})
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"query": map[string]any{"pages": pages}})
}

// choiceWorld is a server whose people come from stub suppliers, with a reader
// signed in.
func choiceWorld(t *testing.T, cs *choiceSuppliers) (*Server, *testClient) {
	t.Helper()
	srv := newTestServer(t)
	for _, s := range []struct {
		set     func(*testing.T, string)
		handler http.HandlerFunc
	}{
		{metadata.SetOpenLibraryBaseForTest, cs.openLibrary},
		{metadata.SetWikidataBaseForTest, cs.wikidata},
		{metadata.SetWikipediaBaseForTest, cs.wikipedia},
	} {
		stub := httptest.NewServer(s.handler)
		t.Cleanup(stub.Close)
		s.set(t, stub.URL)
	}
	srv.findPeople, srv.personByRef = metadata.SearchPeople, metadata.PersonByRef
	photo := aSignaturePhoto(t)
	var n atomic.Int64
	srv.fetchImage = func(_ context.Context, rawURL, dir string) (string, error) {
		data := []byte("jpeg " + rawURL)
		ext := "jpg"
		if strings.Contains(rawURL, "signature") {
			data, ext = photo, "png"
		}
		name := fmt.Sprintf("%016x.%s", n.Add(1)+0xfeed00, ext)
		return name, os.WriteFile(filepath.Join(dir, name), data, 0o600)
	}
	return srv, signupAdmin(t, srv.Handler())
}

// bhagatSingh is Open Library and Wikidata as they stood for the report: several
// authors of exactly this name, one of them a mixed record with more works than
// the revolutionary, who alone has a Wikidata item and so a signature.
func bhagatSingh() *choiceSuppliers {
	mixed := []string{"Introduction to computer science", "Jail Diary", "Why I Am an Atheist and Other Writings",
		"Indian election reports", "Complete Course in Computers", "Microbiology for Medical Sciences"}
	for i := range 19 {
		mixed = append(mixed, fmt.Sprintf("Computer Fundamentals %d", i))
	}
	return &choiceSuppliers{
		authors: []olAuthor{
			{key: "OL820117A", name: "Bhagat Singh", photo: 12, works: mixed},
			{key: "OL4769985A", name: "Bhagat Singh", born: "1907", died: "1931", qid: "Q377808", photo: 7116922,
				works: []string{"Keno Ami Nastik", "Bhagat Singh Jail Note Book", "Bhagatasimha", "Selected Writings",
					"On the path of liberation", "The Jail Notebook and Other Writings"}},
			{key: "OL14995950A", name: "Bhagat SINGH", works: []string{"Why I Am an Atheist and Other Works"}},
			{key: "OL6600191A", name: "Bhagat Singh.", born: "1965", works: []string{"Celebrating nature"}},
			{key: "OL2346374A", name: "Bhagat Singh Thind", works: []string{"Radiant Road to Reality"}},
		},
		items: []wdItem{{id: "Q377808", label: "Bhagat Singh", about: "Indian revolutionary (1907–1931)",
			born: "1907", died: "1931", image: "Bhagat Singh 1929.jpg", signature: "Bhagat Singh signature.svg",
			article: "Bhagat Singh", openLibrary: []string{"OL4769985A", "OL179543A"}},
			// What makes the fourth record a person and not a bare copy of the name.
			{id: "Q1000001", label: "Bhagat SINGH", about: "writer of pamphlets", openLibrary: []string{"OL14995950A"}}},
	}
}

// ---- what the screens read ----

type wireChoiceRef struct {
	ID      int64  `json:"id"`
	State   string `json:"state"`
	Options int    `json:"options"`
}

type wireWork struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Role   string `json:"role"`
	Quotes int    `json:"quotes"`
	Quote  string `json:"quote"`
}

type wireOption struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Born       string   `json:"born"`
	Died       string   `json:"died"`
	About      string   `json:"about"`
	Image      string   `json:"image"`
	Signature  string   `json:"signature"`
	Works      []string `json:"works"`
	WorksTotal int      `json:"works_total"`
	Sources    []string `json:"sources"`
}

type wireChoice struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	Kind      string       `json:"kind"`
	State     string       `json:"state"`
	Options   []wireOption `json:"options"`
	Works     []wireWork   `json:"works"`
	LinkKinds []string     `json:"link_kinds"`
}

type wireList struct {
	Choices []struct {
		ID      int64     `json:"id"`
		Name    string    `json:"name"`
		Kind    string    `json:"kind"`
		Options int       `json:"options"`
		Work    *wireWork `json:"work"`
	} `json:"choices"`
	Count int `json:"count"`
}

type wirePortrait struct {
	Resolved bool           `json:"resolved"`
	Choice   *wireChoiceRef `json:"choice"`
	Person   struct {
		Source    string `json:"source"`
		SourceID  string `json:"source_id"`
		Born      string `json:"born"`
		ImagePath string `json:"image_path"`
		Signature string `json:"signature_path"`
	} `json:"person"`
}

type wirePerson struct {
	ID        int64          `json:"id"`
	Bio       string         `json:"bio"`
	Born      string         `json:"born"`
	Died      string         `json:"died"`
	Source    string         `json:"source"`
	SourceID  string         `json:"source_id"`
	Links     string         `json:"links"`
	ImagePath string         `json:"image_path"`
	Signature string         `json:"signature_path"`
	Choice    *wireChoiceRef `json:"choice"`
}

func askPortrait(t *testing.T, c *testClient, kind, name string) wirePortrait {
	t.Helper()
	return decode[wirePortrait](t, c.mustDo("POST", "/people/portrait", map[string]any{"kind": kind, "name": name}, http.StatusOK))
}

func waiting(t *testing.T, c *testClient) wireList {
	t.Helper()
	return decode[wireList](t, c.mustDo("GET", "/people/choices", nil, http.StatusOK))
}

func question(t *testing.T, c *testClient, id int64) wireChoice {
	t.Helper()
	return decode[wireChoice](t, c.mustDo("GET", "/people/choices/"+itoa(id), nil, http.StatusOK))
}

func readPerson(t *testing.T, c *testClient, id int64) wirePerson {
	t.Helper()
	return decode[wirePerson](t, c.mustDo("GET", "/people/id/"+itoa(id), nil, http.StatusOK))
}

// theRevolutionary is the option born in 1907.
func theRevolutionary(t *testing.T, q wireChoice) wireOption {
	t.Helper()
	i := slices.IndexFunc(q.Options, func(o wireOption) bool { return o.Born == "1907" })
	if i < 0 {
		t.Fatalf("no option born 1907 among %+v", q.Options)
	}
	return q.Options[i]
}

func answerChoice(t *testing.T, c *testClient, id int64, body map[string]any) {
	t.Helper()
	c.mustDo("POST", "/people/choices/"+itoa(id)+"/answer", body, http.StatusOK)
}

// aWrongBhagatSingh is the record the old guess left: identified as the mixed
// Open Library record, as PUT /people saves what a fetch once wrote.
func aWrongBhagatSingh(t *testing.T, c *testClient) int64 {
	t.Helper()
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	return decode[struct {
		ID int64 `json:"id"`
	}](t, c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Bhagat Singh",
		"source": "openlibrary", "source_id": "OL820117A"}, http.StatusOK)).ID
}

// ---- the tests ----

func TestANameSeveralPeopleShareBecomesAQuestionAndNothingIsFilled(t *testing.T) {
	cs := bhagatSingh()
	_, c := choiceWorld(t, cs)
	book := decode[struct {
		ID int64 `json:"id"`
	}](t, c.mustDo("POST", "/books", map[string]any{"title": "Why I Am an Atheist", "author": "Bhagat Singh"}, http.StatusCreated))
	c.mustDo("POST", "/annotations", map[string]any{"book_id": book.ID, "quote": "Any man who stands for progress has to criticise."}, http.StatusCreated)

	got := askPortrait(t, c, "author", "Bhagat Singh")
	if got.Resolved || got.Choice == nil || got.Choice.State != "waiting" || got.Choice.Options != 4 {
		t.Fatalf("the portrait of a shared name: %+v", got)
	}
	if got.Person.Source != "" || got.Person.ImagePath != "" || got.Person.Born != "" {
		t.Fatalf("something was filled before the reader chose: %+v", got.Person)
	}

	list := waiting(t, c)
	if list.Count != 1 || len(list.Choices) != 1 || list.Choices[0].Name != "Bhagat Singh" || list.Choices[0].Options != 4 ||
		list.Choices[0].Work == nil || list.Choices[0].Work.Title != "Why I Am an Atheist" {
		t.Fatalf("what Checks lists: %+v", list)
	}

	q := question(t, c, list.Choices[0].ID)
	if len(q.Works) != 1 || q.Works[0].Role != "author" || q.Works[0].Quotes != 1 || q.Works[0].Quote == "" {
		t.Fatalf("the reader's own work on the question: %+v", q.Works)
	}
	if !slices.Equal(q.LinkKinds, []string{"wikipedia", "wikidata", "openlibrary"}) {
		t.Errorf("the links the field takes: %v", q.LinkKinds)
	}
	for _, o := range q.Options {
		if strings.Contains(o.Name, "Thind") {
			t.Errorf("somebody of another name is offered: %+v", o)
		}
		if len(o.Works) > 5 {
			t.Errorf("%d works offered for one person", len(o.Works))
		}
	}
	r := theRevolutionary(t, q)
	if r.Died != "1931" || r.About != "Indian revolutionary (1907–1931)" || r.Signature == "" || r.Image == "" ||
		!slices.Equal(r.Sources, []string{"wikipedia", "openlibrary"}) {
		t.Fatalf("what the revolutionary's option shows: %+v", r)
	}
	// Its pictures come by the same route as a cover.
	c.mustDo("GET", "/covers/"+r.Image, nil, http.StatusOK)
	c.mustDo("GET", "/covers/"+r.Signature, nil, http.StatusOK)

	// Drawing the screen again asks nobody anything.
	before := cs.asked.Load()
	if again := askPortrait(t, c, "author", "bhagat  singh"); again.Choice == nil || again.Choice.ID != got.Choice.ID {
		t.Fatalf("the second look: %+v", again)
	}
	c.mustDo("POST", "/people/lookup", map[string]any{"kind": "author", "name": "Bhagat Singh"}, http.StatusOK)
	if n := cs.asked.Load(); n != before {
		t.Errorf("the suppliers were asked %d more times while a question waited", n-before)
	}
}

func TestPickingAPersonFillsThemInAndEndsTheQuestion(t *testing.T) {
	srv, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	ref := askPortrait(t, c, "author", "Bhagat Singh").Choice
	q := question(t, c, ref.ID)
	r := theRevolutionary(t, q)
	others := 0
	for _, o := range q.Options {
		if o.ID != r.ID && o.Image != "" {
			others++
		}
	}
	if others == 0 {
		t.Fatal("set-up: nobody else has a picture to leave behind")
	}

	res := decode[struct {
		Answered string     `json:"answered"`
		Changed  bool       `json:"changed"`
		Person   wirePerson `json:"person"`
	}](t, c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"option": r.ID}, http.StatusOK))
	if res.Answered != "picked" || !res.Changed {
		t.Fatalf("the answer: %+v", res)
	}
	p := readPerson(t, c, res.Person.ID)
	if p.Source != "openlibrary" || p.SourceID != "OL4769985A" || p.Born != "1907" || p.Died != "1931" || p.Bio == "" {
		t.Fatalf("the record after picking: %+v", p)
	}
	if p.Signature != r.Signature || p.ImagePath != r.Image {
		t.Fatalf("the pictures after picking: %+v, the option showed %+v", p, r)
	}
	if !strings.Contains(p.Links, "OL4769985A") || !strings.Contains(p.Links, "wikipedia.org/wiki/Bhagat_Singh") {
		t.Errorf("the links: %q", p.Links)
	}
	if n := waiting(t, c).Count; n != 0 {
		t.Errorf("%d questions still waiting", n)
	}
	c.mustDo("GET", "/people/choices/"+itoa(ref.ID), nil, http.StatusNotFound)
	// The pictures nobody was chosen by are not left on the disk.
	if n := filesIn(t, srv.coversDir()); n != 2 {
		t.Errorf("%d files kept (%d others had a picture), want the portrait and the signature", n, others)
	}
}

func TestNoneOfTheseIsNotAskedAboutAgain(t *testing.T) {
	cs := bhagatSingh()
	_, c := choiceWorld(t, cs)
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	ref := askPortrait(t, c, "author", "Bhagat Singh").Choice
	answerChoice(t, c, ref.ID, map[string]any{"none": true})

	before := cs.asked.Load()
	got := askPortrait(t, c, "author", "Bhagat Singh")
	if got.Resolved || got.Choice == nil || got.Choice.State != "none" || got.Person.Source != "" {
		t.Fatalf("after None of these: %+v", got)
	}
	if n := waiting(t, c).Count; n != 0 {
		t.Errorf("%d questions waiting after None of these", n)
	}
	id := recordID(t, c, "Bhagat Singh")
	if id != 0 {
		if p := readPerson(t, c, id); p.Source != "" || p.Signature != "" {
			t.Errorf("filled in after None of these: %+v", p)
		}
	}
	if n := cs.asked.Load(); n != before {
		t.Errorf("the suppliers were asked %d more times", n-before)
	}
}

func TestABookOnlyOneOfThemWroteSettlesIt(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	// Only the revolutionary's record holds it, though the mixed one holds more.
	c.mustDo("POST", "/books", map[string]any{"title": "Keno Ami Nastik: Selections", "author": "Bhagat Singh"}, http.StatusCreated)

	got := askPortrait(t, c, "author", "Bhagat Singh")
	if !got.Resolved || got.Choice != nil {
		t.Fatalf("a name the library settles: %+v", got)
	}
	if got.Person.SourceID != "OL4769985A" || got.Person.Born != "1907" || got.Person.Signature == "" {
		t.Fatalf("filled in as %+v", got.Person)
	}
	if n := waiting(t, c).Count; n != 0 {
		t.Errorf("%d questions waiting", n)
	}
}

func TestOnePersonOfTheNameIsFilledInWithoutAsking(t *testing.T) {
	cs := &choiceSuppliers{authors: []olAuthor{
		{key: "OL1A", name: "Ursula K. Le Guin", born: "1929", died: "2018", works: []string{"The Dispossessed"}},
		{key: "OL2A", name: "Ursula K. Le Guin Trust", works: []string{"A Catalogue"}},
	}}
	_, c := choiceWorld(t, cs)
	got := askPortrait(t, c, "author", "Ursula K Le Guin")
	if !got.Resolved || got.Choice != nil || got.Person.SourceID != "OL1A" {
		t.Fatalf("the only person of the name: %+v", got)
	}
}

func TestNotThisPersonPutsAWrongOneRightAndKeepsTheReadersOwn(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	id := aWrongBhagatSingh(t, c)
	if rec := postSignature(c, fmt.Sprintf("/people/id/%d/portrait", id), aSignaturePhoto(t), nil); rec.Code != http.StatusOK {
		t.Fatalf("upload a portrait: %d %s", rec.Code, rec.Body)
	}
	mine := "https://example.org/my-essays | Mine"
	c.mustDo("PUT", "/people/id/"+itoa(id), map[string]any{"links": mine}, http.StatusOK)
	was := readPerson(t, c, id)
	if was.ImagePath == "" || was.Signature != "" {
		t.Fatalf("set-up: %+v", was)
	}

	q := decode[wireChoice](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/choices", nil, http.StatusOK))
	if len(q.Options) != 4 {
		t.Fatalf("asked afresh: %+v", q)
	}
	answerChoice(t, c, q.ID, map[string]any{"option": theRevolutionary(t, q).ID})

	p := readPerson(t, c, id)
	if p.SourceID != "OL4769985A" || p.Born != "1907" || p.Signature == "" {
		t.Fatalf("after choosing: %+v", p)
	}
	if p.ImagePath != was.ImagePath {
		t.Errorf("the portrait the reader uploaded was replaced by %q", p.ImagePath)
	}
	if !strings.Contains(p.Links, "example.org/my-essays | Mine") {
		t.Errorf("the reader's own link is gone: %q", p.Links)
	}

	// A later Fetch asks by name, where Open Library's fullest record is the
	// mixed one. It must not take the record back to it, nor ask again who is
	// meant.
	fetched := decode[struct {
		Choice *wireChoiceRef `json:"choice"`
	}](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/fetch", nil, http.StatusOK))
	if n := waiting(t, c).Count; fetched.Choice != nil || n != 0 {
		t.Fatalf("a Fetch on a chosen person asked again: %+v, %d waiting", fetched.Choice, n)
	}
	after := readPerson(t, c, id)
	if after.SourceID != "OL4769985A" || after.Born != "1907" || strings.Contains(after.Links, "OL820117A") {
		t.Fatalf("a Fetch afterwards: %+v", after)
	}
}

func TestChoosingAnotherPersonTakesAwayWhatWasFetchedForTheOldOne(t *testing.T) {
	cs := bhagatSingh()
	_, c := choiceWorld(t, cs)
	c.mustDo("POST", "/books", map[string]any{"title": "Celebrating nature", "author": "Bhagat Singh"}, http.StatusCreated)
	// The library settles the naturalist, who is filled in.
	if got := askPortrait(t, c, "author", "Bhagat Singh"); got.Person.SourceID != "OL6600191A" || got.Person.Born != "1965" {
		t.Fatalf("set-up: %+v", got)
	}
	id := recordID(t, c, "Bhagat Singh")
	c.mustDo("POST", "/people/id/"+itoa(id)+"/fetch", nil, http.StatusOK)
	was := readPerson(t, c, id)
	if !strings.Contains(was.Links, "OL6600191A") {
		t.Fatalf("set-up: the naturalist's links: %+v", was)
	}

	q := decode[wireChoice](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/choices", nil, http.StatusOK))
	answerChoice(t, c, q.ID, map[string]any{"option": theRevolutionary(t, q).ID})
	p := readPerson(t, c, id)
	if p.Born != "1907" || p.Died != "1931" || strings.Contains(p.Links, "OL6600191A") || !strings.Contains(p.Links, "OL4769985A") {
		t.Fatalf("after choosing the other person: %+v", p)
	}
}

func TestAPastedLinkAnswersTheQuestion(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	ref := askPortrait(t, c, "author", "Bhagat Singh").Choice

	for _, bad := range []string{"https://example.org/bhagat", "not a link", "https://www.imdb.com/name/nm1/"} {
		rec := c.do("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"link": bad})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("link %q = %d, want 400", bad, rec.Code)
		}
	}
	c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"none": true, "option": 1}, http.StatusBadRequest)
	c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{}, http.StatusBadRequest)
	c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"option": 999999}, http.StatusNotFound)
	c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer",
		map[string]any{"link": "https://www.wikidata.org/wiki/Q999"}, http.StatusBadRequest)
	if n := waiting(t, c).Count; n != 1 {
		t.Fatalf("a refused answer ended the question: %d waiting", n)
	}

	// A phone that sends its answer twice, because the first reply never reached
	// it, is told the same thing twice.
	link := map[string]any{"link": "https://en.wikipedia.org/wiki/Bhagat_Singh"}
	for range 2 {
		if rec := postKeyed(t, c, "POST", "/people/choices/"+itoa(ref.ID)+"/answer", link, "answer-1"); rec.Code != http.StatusOK {
			t.Fatalf("a repeated answer: %d %s", rec.Code, rec.Body)
		}
	}
	p := readPerson(t, c, recordID(t, c, "Bhagat Singh"))
	if p.SourceID != "OL4769985A" || p.Born != "1907" || p.Signature == "" {
		t.Fatalf("after pasting the article: %+v", p)
	}
	if n := waiting(t, c).Count; n != 0 {
		t.Errorf("%d questions still waiting", n)
	}
}

func TestASpeakersQuestionShowsTheQuoteAndTheWork(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/quotes", map[string]any{"quote": "Revolution is an inalienable right of mankind.",
		"speaker": "Bhagat Singh", "work_title": "Why I Am an Atheist"}, http.StatusCreated)

	got := askPortrait(t, c, "speaker", "Bhagat Singh")
	if got.Choice == nil || got.Person.Source != "" {
		t.Fatalf("a speaker's shared name: %+v", got)
	}
	q := question(t, c, got.Choice.ID)
	if q.Kind != "speaker" || len(q.Works) != 1 || q.Works[0].Title != "Why I Am an Atheist" || q.Works[0].Role != "speaker" ||
		q.Works[0].Quotes != 1 || q.Works[0].Quote == "" {
		t.Fatalf("the question: %+v", q)
	}
	answerChoice(t, c, q.ID, map[string]any{"option": theRevolutionary(t, q).ID})
	p := readPerson(t, c, recordID(t, c, "Bhagat Singh"))
	if p.Source != "wikidata" || p.SourceID != "Q377808" || p.Signature == "" {
		t.Fatalf("a speaker after picking: %+v", p)
	}
}

func TestEveryDoorThatLooksANameUpAsksInsteadOfGuessing(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	id := makePerson(t, c, "Bhagat Singh")

	fetched := decode[struct {
		Person wirePerson     `json:"person"`
		Choice *wireChoiceRef `json:"choice"`
	}](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/fetch", nil, http.StatusOK))
	if fetched.Choice == nil || fetched.Person.Source != "" {
		t.Fatalf("Fetch: %+v", fetched)
	}
	sig := decode[struct {
		Found  bool           `json:"found"`
		Choice *wireChoiceRef `json:"choice"`
	}](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/signature/fetch", nil, http.StatusOK))
	if sig.Found || sig.Choice == nil {
		t.Fatalf("the signature's Fetch: %+v", sig)
	}
	links := decode[struct {
		Links  map[string]string `json:"links"`
		Choice *wireChoiceRef    `json:"choice"`
	}](t, c.mustDo("POST", "/people/lookup", map[string]any{"kind": "author", "name": "Bhagat Singh"}, http.StatusOK))
	if len(links.Links) != 0 || links.Choice == nil {
		t.Fatalf("Look up: %+v", links)
	}
	check := decode[struct {
		Items []struct {
			Status string         `json:"status"`
			Diffs  []any          `json:"diffs"`
			Choice *wireChoiceRef `json:"choice"`
		} `json:"items"`
	}](t, c.mustDo("POST", "/metadata/reverify",
		map[string]any{"people": []map[string]string{{"kind": "author", "name": "Bhagat Singh"}}}, http.StatusOK))
	if len(check.Items) != 1 || check.Items[0].Status != "choose" || len(check.Items[0].Diffs) != 0 || check.Items[0].Choice == nil {
		t.Fatalf("Re-verify: %+v", check.Items)
	}
	if p := readPerson(t, c, id); p.Source != "" || p.Choice == nil || p.Choice.State != "waiting" {
		t.Fatalf("the record: %+v", p)
	}
}

func TestFetchingEveryMissingPersonCountsTheOnesTheReaderMustChoose(t *testing.T) {
	srv, c := choiceWorld(t, bhagatSingh())
	queueing(t, srv)
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	makePerson(t, c, "Bhagat Singh")

	job := c.waitJob(c.mustStart("people", map[string]any{"missing": true}).ID, "succeeded")
	got := decode[struct {
		Job struct {
			Counts map[string]any `json:"counts"`
		} `json:"job"`
	}](t, c.mustDo("GET", "/jobs/"+itoa(job.ID), nil, http.StatusOK))
	if got.Job.Counts["choose"] != float64(1) || got.Job.Counts["ok"] != float64(0) || got.Job.Counts["failed"] != float64(0) {
		t.Fatalf("the job's counts: %v", got.Job.Counts)
	}
	if n := waiting(t, c).Count; n != 1 {
		t.Errorf("%d questions waiting after the job", n)
	}
}

func TestAnotherReaderCannotSeeOrAnswerAQuestion(t *testing.T) {
	srv, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	id := makePerson(t, c, "Bhagat Singh")
	ref := askPortrait(t, c, "author", "Bhagat Singh").Choice
	r := theRevolutionary(t, question(t, c, ref.ID))
	bob := addUser(t, srv.Handler(), c, "bob")

	if n := waiting(t, bob).Count; n != 0 {
		t.Errorf("bob sees %d of alice's questions", n)
	}
	bob.mustDo("GET", "/people/choices/"+itoa(ref.ID), nil, http.StatusNotFound)
	bob.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"option": r.ID}, http.StatusNotFound)
	bob.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"none": true}, http.StatusNotFound)
	bob.mustDo("POST", "/people/id/"+itoa(id)+"/choices", nil, http.StatusNotFound)
	bob.mustDo("GET", "/covers/"+r.Image, nil, http.StatusNotFound)
	bob.mustDo("GET", "/covers/"+r.Signature, nil, http.StatusNotFound)
	if n := waiting(t, c).Count; n != 1 {
		t.Errorf("alice has %d questions", n)
	}

	// Bob's own question about the same name is his own, and alice's answer to
	// hers leaves it and its pictures.
	bob.mustDo("POST", "/books", map[string]any{"title": "Another", "author": "Bhagat Singh"}, http.StatusCreated)
	his := askPortrait(t, bob, "author", "Bhagat Singh").Choice
	mine := theRevolutionary(t, question(t, bob, his.ID))
	c.mustDo("POST", "/people/choices/"+itoa(ref.ID)+"/answer", map[string]any{"none": true}, http.StatusOK)
	answerChoice(t, bob, his.ID, map[string]any{"option": mine.ID})
	bob.mustDo("GET", "/covers/"+mine.Signature, nil, http.StatusOK)
	c.mustDo("GET", "/covers/"+r.Signature, nil, http.StatusOK)
}

// screenSuppliers is a TMDB holding two actors called Steve McQueen.
func screenSuppliers(t *testing.T, srv *Server) *atomic.Int64 {
	t.Helper()
	var asked atomic.Int64
	people := map[string]string{
		"13565": `{"name":"Steve McQueen","biography":"American actor.","birthday":"1930-03-24","deathday":"1980-11-07",
			"profile_path":"/king.jpg","known_for_department":"Acting","external_ids":{},
			"combined_credits":{"cast":[{"title":"Bullitt","vote_count":900},{"title":"Papillon","vote_count":1000}],"crew":[]}}`,
		"17877": `{"name":"Steve McQueen","biography":"British film director.","birthday":"1969-10-09",
			"profile_path":"/director.jpg","known_for_department":"Directing","external_ids":{},
			"combined_credits":{"cast":[],"crew":[{"title":"Hunger","job":"Director","vote_count":500}]}}`,
	}
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Path == "/search/person" {
			fmt.Fprint(w, `{"results":[{"id":13565,"name":"Steve McQueen"},{"id":17877,"name":"Steve McQueen"}]}`)
			return
		}
		fmt.Fprint(w, people[strings.TrimPrefix(r.URL.Path, "/person/")])
	}))
	t.Cleanup(stub.Close)
	srv.TMDB = &metadata.TMDB{Key: "test-key", BaseURL: stub.URL}
	return &asked
}

func TestAnActorNoCastPinsIsAskedAboutAndAPinnedOneIsNot(t *testing.T) {
	srv, c := choiceWorld(t, &choiceSuppliers{})
	screenSuppliers(t, srv)
	m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "The Cincinnati Kid"}, http.StatusCreated))
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": m.ID, "quote": "A line.", "actor": "Steve McQueen"}, http.StatusCreated)

	got := askPortrait(t, c, "actor", "Steve McQueen")
	if got.Choice == nil || got.Choice.Options != 2 || got.Person.Source != "" {
		t.Fatalf("an actor added by hand: %+v", got)
	}
	answerChoice(t, c, got.Choice.ID, map[string]any{"none": true})

	// A film whose cast names them by id has said who they are.
	pinned := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "Heat"}, http.StatusCreated))
	if _, err := srv.Store.DB.Exec(`INSERT INTO work_cast (user_id, kind, work_id, character, character_key, actor, actor_key,
		provider_key, person_id, image_url, billing, origin, source)
		VALUES (1, 'movie', ?, 'Neil', 'neil', 'Al Pacino', 'al pacino', 'k', '1158',
		'https://image.tmdb.org/t/p/original/al.jpg', 0, 'provider', 'tmdb')`, pinned.ID); err != nil {
		t.Fatal(err)
	}
	al := askPortrait(t, c, "actor", "Al Pacino")
	if al.Choice != nil || al.Person.SourceID != "1158" {
		t.Fatalf("an actor a cast pins: %+v", al)
	}
}

// A work page's headshots go the same way, one name at a time.
func TestAWorkPagesHeadshotsAskRatherThanTakeTheFirstHit(t *testing.T) {
	srv, c := choiceWorld(t, &choiceSuppliers{})
	screenSuppliers(t, srv)
	m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "The Cincinnati Kid"}, http.StatusCreated))
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": m.ID, "quote": "A line.", "actor": "Steve McQueen"}, http.StatusCreated)

	got := decode[struct {
		Portraits int `json:"portraits"`
	}](t, c.mustDo("POST", "/movies/"+itoa(m.ID)+"/cast/art", map[string]any{"names": []string{"Steve McQueen"}}, http.StatusOK))
	if got.Portraits != 0 || waiting(t, c).Count != 1 {
		t.Fatalf("a headshot for a shared name: %+v, %d waiting", got, waiting(t, c).Count)
	}
}

func TestAStudioNameSeveralCompaniesShareIsAskedAbout(t *testing.T) {
	srv, c := choiceWorld(t, &choiceSuppliers{})
	srv.IGDB = igdbCompanies(t, `[{"id":1,"name":"Monolith","start_date":760000000,"url":"https://www.igdb.com/companies/monolith",
		"logo":{"image_id":"aa1"},"developed":[{"name":"Blood"},{"name":"F.E.A.R."}]},
		{"id":2,"name":"Monolith","start_date":940000000,"developed":[{"name":"Baten Kaitos"}]}]`)
	c.mustDo("POST", "/movies", map[string]any{"title": "Night Shift", "media_type": "game", "director": "Monolith"}, http.StatusCreated)

	got := askPortrait(t, c, "studio", "Monolith")
	if got.Choice == nil || got.Choice.Options != 2 || got.Person.Source != "" {
		t.Fatalf("a studio name two companies share: %+v", got)
	}
	q := question(t, c, got.Choice.ID)
	if !slices.Equal(q.LinkKinds, []string{"wikipedia", "wikidata"}) || q.Options[0].Born != "" {
		t.Fatalf("a studio's question: %+v", q)
	}
	answerChoice(t, c, q.ID, map[string]any{"option": q.Options[0].ID})
	p := readPerson(t, c, recordID(t, c, "Monolith"))
	if p.Source != "igdb" || p.SourceID != "1" || p.Born != "" || p.ImagePath == "" {
		t.Fatalf("the studio after picking: %+v", p)
	}
}

func TestDeletingAnAccountLeavesNoneOfItsQuestionsPictures(t *testing.T) {
	srv, c := choiceWorld(t, bhagatSingh())
	bob := addUser(t, srv.Handler(), c, "bob")
	bob.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	askPortrait(t, bob, "author", "Bhagat Singh")
	if filesIn(t, srv.coversDir()) == 0 {
		t.Fatal("set-up: a question with no pictures")
	}
	users := decode[struct {
		Users []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"users"`
	}](t, c.mustDo("GET", "/admin/users", nil, http.StatusOK))
	for _, u := range users.Users {
		if u.Username == "bob" {
			c.mustDo("DELETE", "/admin/users/"+itoa(u.ID), nil, http.StatusOK)
		}
	}
	if n := filesIn(t, srv.coversDir()); n != 0 {
		t.Errorf("%d files left behind by the deleted account's questions", n)
	}
}

// The options a waiting question offers are a cache of what the suppliers said,
// and an account's bin does not keep them. A question left with nobody to offer
// must not stand in the way of asking again.
func TestARestoredAccountsQuestionIsAskedAgainAndNoneOfTheseStays(t *testing.T) {
	srv, c := choiceWorld(t, bhagatSingh())
	bob := addUser(t, srv.Handler(), c, "bob")
	bob.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	bob.mustDo("POST", "/quotes", map[string]any{"quote": "A line.", "speaker": "Bhagat Singh Thind"}, http.StatusCreated)
	askPortrait(t, bob, "author", "Bhagat Singh")

	var bobID int64
	if err := srv.Store.DB.QueryRow(`SELECT id FROM users WHERE username = 'bob'`).Scan(&bobID); err != nil {
		t.Fatal(err)
	}
	c.mustDo("DELETE", "/admin/users/"+itoa(bobID), nil, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)
	rec := bob.do("POST", "/auth/login", map[string]string{"username": "bob", "password": "supersecret"})
	bob.cookie = cookieOf(t, rec)

	if n := waiting(t, bob).Count; n != 0 {
		t.Fatalf("%d questions listed with nobody to offer", n)
	}
	got := askPortrait(t, bob, "author", "Bhagat Singh")
	if got.Choice == nil || got.Choice.Options != 4 {
		t.Fatalf("asked again after the restore: %+v", got)
	}
	answerChoice(t, bob, got.Choice.ID, map[string]any{"none": true})
	bob.mustDo("POST", "/quotes", map[string]any{"quote": "Another.", "speaker": "Bhagat Singh"}, http.StatusCreated)
	if got := askPortrait(t, bob, "speaker", "Bhagat Singh"); got.Choice == nil || got.Choice.State != "none" {
		t.Fatalf("None of these for one role: %+v", got)
	}
}

// A question whose name the library no longer credits, and no person carries, has
// nothing to choose for.
func TestAQuestionAboutANameNoLongerCreditedLeavesTheList(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	book := decode[struct {
		ID int64 `json:"id"`
	}](t, c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated))
	ref := askPortrait(t, c, "author", "Bhagat Singh").Choice
	c.mustDo("PUT", "/books/"+itoa(book.ID), map[string]any{"title": "A Collection", "author": "Somebody Else"}, http.StatusOK)
	// The person outlives the credit, and while they do the question stands.
	if n := waiting(t, c).Count; n != 1 {
		t.Fatalf("%d questions while the person is still there", n)
	}
	c.mustDo("DELETE", "/people/"+itoa(recordID(t, c, "Bhagat Singh")), nil, http.StatusOK)

	if list := waiting(t, c); list.Count != 0 {
		t.Fatalf("a question about nobody in the library: %+v", list)
	}
	c.mustDo("GET", "/people/choices/"+itoa(ref.ID), nil, http.StatusNotFound)
}
