package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"tippani/internal/metadata"
)

// A NAME AND SOME TITLES IS NOT ANOTHER PERSON; A BUSY SUPPLIER IS ASKED AGAIN;
// AND A QUESTION NOBODY ANSWERED LEAVES NOTHING BEHIND (ADR-0995).
//
// What a person would say: a famous author is filled in although Open Library
// holds empty copies of them; if I press "Not this person?" and cross it out,
// nothing has changed; and the chooser says when picking would write over what
// is on the page.
//
// WHAT THE TEST KNOWS is what person_choice_test.go declares, and its suppliers.

// tagore, sagan are Open Library as it answers for those names: one record that
// is the person, and copies holding a name and some titles. One of Tagore's
// copies says a year of death and nothing else.
func tagore(poetHolds ...string) *choiceSuppliers {
	works := append([]string{"Creative Unity", "Stray Birds"}, poetHolds...)
	cs := &choiceSuppliers{authors: []olAuthor{
		{key: "OL1770A", name: "Rabindranath Tagore", born: "1861", died: "1941", qid: "Q7241", photo: 6, works: works},
		{key: "OL16803667A", name: "Rabindranath Tagore", died: "1941", works: []string{"Sâdhanâ", "A casa e o mundo"}},
	}, items: []wdItem{{id: "Q7241", label: "Rabindranath Tagore", about: "Bengali poet", born: "1861", died: "1941",
		openLibrary: []string{"OL1770A"}}}}
	for i, name := range []string{"Rabindranath Tagore", "Rabindranath Tagore", "rabindranath tagore", "Rabindranath tagore",
		"RABINDRANATH TAGORE", "Rabindranath Tagore.", "rabindranath tagore"} {
		cs.authors = append(cs.authors, olAuthor{key: fmt.Sprintf("OL9%dA", i), name: name, works: []string{"Gitanjali", "Mashi"}})
	}
	return cs
}

func sagan() *choiceSuppliers {
	return &choiceSuppliers{authors: []olAuthor{
		{key: "OL450295A", name: "Carl Sagan", born: "1934", died: "1996", qid: "Q410", photo: 7,
			works: []string{"Cosmos", "Pale Blue Dot"}},
		{key: "OL16682820A", name: "Carl Sagan", works: []string{"Cosmos", "Other Worlds"}},
		{key: "OL16886368A", name: "Carl Sagan", works: []string{"Contacto"}},
	}, items: []wdItem{{id: "Q410", label: "Carl Sagan", about: "American astrophysicist", born: "1934", died: "1996",
		openLibrary: []string{"OL450295A"}}}}
}

// askedAuthor gives the reader a book by name and draws the name's portrait.
func askedAuthor(t *testing.T, cs *choiceSuppliers, name, title string) (*testClient, wirePortrait) {
	t.Helper()
	_, c := choiceWorld(t, cs)
	c.mustDo("POST", "/books", map[string]any{"title": title, "author": name}, http.StatusCreated)
	return c, askPortrait(t, c, "author", name)
}

func TestEmptyCopiesOfAWellKnownAuthorAreNotOtherPeople(t *testing.T) {
	for _, tc := range []struct {
		why, name, holds, want string
		who                    *choiceSuppliers
	}{
		{"Tagore, no book of theirs on any record", "Rabindranath Tagore", "A Collection", "OL1770A", tagore()},
		{"Tagore, a book the poet and the copies all list", "Rabindranath Tagore", "Gitanjali", "OL1770A", tagore("Gitanjali")},
		{"Sagan, no book of theirs on any record", "Carl Sagan", "A Collection", "OL450295A", sagan()},
		{"Sagan, Cosmos, which a copy lists too", "Carl Sagan", "Cosmos", "OL450295A", sagan()},
	} {
		t.Run(tc.why, func(t *testing.T) {
			c, got := askedAuthor(t, tc.who, tc.name, tc.holds)
			if !got.Resolved || got.Choice != nil || got.Person.SourceID != tc.want {
				t.Fatalf("not filled in: %+v", got)
			}
			if n := waiting(t, c).Count; n != 0 {
				t.Errorf("%d questions waiting", n)
			}
		})
	}
}

// A copy that holds the reader's book is still not taken over the person, and
// the person is not taken over it: the reader says.
func TestACopyHoldingTheReadersBookIsOfferedAndNeverTakenByItself(t *testing.T) {
	c, got := askedAuthor(t, sagan(), "Carl Sagan", "Contacto")
	if got.Choice == nil || got.Choice.Options != 2 || got.Person.Source != "" {
		t.Fatalf("a copy holds the only matching book: %+v", got)
	}
	q := question(t, c, got.Choice.ID)
	born := []string{q.Options[0].Born, q.Options[1].Born}
	if !slices.Contains(born, "1934") || !slices.Contains(born, "") {
		t.Fatalf("offered %+v", q.Options)
	}
}

// Where no record says anything about anybody, the one holding the book is it.
func TestAmongRecordsThatSayNothingTheReadersBookSettlesIt(t *testing.T) {
	bare := func() *choiceSuppliers {
		return &choiceSuppliers{authors: []olAuthor{
			{key: "OL1A", name: "A. Nobody", works: []string{"First"}},
			{key: "OL2A", name: "A. Nobody", works: []string{"Second"}},
		}}
	}
	if _, got := askedAuthor(t, bare(), "A. Nobody", "Second"); !got.Resolved || got.Person.SourceID != "OL2A" {
		t.Fatalf("one holds the book: %+v", got)
	}
	if _, got := askedAuthor(t, bare(), "A. Nobody", "Third"); got.Choice == nil || got.Choice.Options != 2 {
		t.Fatalf("neither does: %+v", got)
	}
}

func TestBhagatSinghIsStillAskedWithTheRevolutionaryFirst(t *testing.T) {
	cs := bhagatSingh()
	cs.items = append(cs.items,
		wdItem{id: "Q75591643", label: "BHAGAT SINGH", about: "Indian", born: "1977"},
		wdItem{id: "Q90139388", label: "Bhagat Singh", about: "researcher"})
	c, got := askedAuthor(t, cs, "Bhagat Singh", "A Collection")
	if got.Choice == nil || got.Person.Source != "" {
		t.Fatalf("filled in without asking: %+v", got)
	}
	q := question(t, c, got.Choice.ID)
	if q.Options[0].Born != "1907" || q.Options[0].Signature == "" {
		t.Fatalf("the revolutionary is not first: %+v", q.Options)
	}
}

// ---- "Not this person?", then the cross ----

func askAfresh(t *testing.T, c *testClient, id int64) wireChoiceAfresh {
	t.Helper()
	return decode[wireChoiceAfresh](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/choices", nil, http.StatusOK))
}

type wireChoiceAfresh struct {
	wireChoice
	Filled   bool `json:"filled"`
	Replaces bool `json:"replaces"`
}

func TestAskingAfreshAndCrossingItOutLeavesNoTrace(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	id := aWrongBhagatSingh(t, c)
	was := readPerson(t, c, id)

	first := askAfresh(t, c, id)
	// The cross sends nothing: the question is simply not answered.
	if n := waiting(t, c).Count; n != 0 {
		t.Fatalf("%d questions on Checks after a cross", n)
	}
	if p := readPerson(t, c, id); p.Choice != nil || p.SourceID != was.SourceID {
		t.Fatalf("the record after a cross: %+v", p)
	}
	fetched := decode[struct {
		Choice *wireChoiceRef `json:"choice"`
	}](t, c.mustDo("POST", "/people/id/"+itoa(id)+"/fetch", nil, http.StatusOK))
	if fetched.Choice != nil {
		t.Fatalf("Fetch is blocked by a question crossed out: %+v", fetched.Choice)
	}
	if got := askPortrait(t, c, "author", "Bhagat Singh"); got.Choice != nil {
		t.Fatalf("the portrait is blocked: %+v", got.Choice)
	}

	// Asked again, the new question takes the old one's place and can be answered.
	second := askAfresh(t, c, id)
	c.mustDo("GET", "/people/choices/"+itoa(first.ID), nil, http.StatusNotFound)
	answerChoice(t, c, second.ID, map[string]any{"option": theRevolutionary(t, second.wireChoice).ID})
	if p := readPerson(t, c, id); p.SourceID != "OL4769985A" {
		t.Fatalf("after answering: %+v", p)
	}
}

func TestAQuestionAlreadyOnChecksStaysThereWhenAskedAfresh(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Bhagat Singh"}, http.StatusCreated)
	askPortrait(t, c, "author", "Bhagat Singh")
	id := recordID(t, c, "Bhagat Singh")
	if id == 0 {
		id = makePerson(t, c, "Bhagat Singh")
	}
	// The record gets an identity while its question waits.
	c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Bhagat Singh",
		"source": "openlibrary", "source_id": "OL820117A"}, http.StatusOK)
	askAfresh(t, c, id)
	if n := waiting(t, c).Count; n != 1 {
		t.Fatalf("%d questions on Checks, want the one that was there", n)
	}
}

// A question set aside stands in nobody's way once the record it was about is
// gone and the name has to be asked about for real.
func TestAQuestionSetAsideGivesWayToOneThatMustBeAsked(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	id := aWrongBhagatSingh(t, c)
	aside := askAfresh(t, c, id)
	// The book goes, and its author with it; the name comes back with a new book.
	books := decode[struct {
		Books []struct {
			ID int64 `json:"id"`
		} `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, http.StatusOK))
	c.mustDo("DELETE", "/books/"+itoa(books.Books[0].ID), nil, http.StatusOK)
	c.mustDo("POST", "/books", map[string]any{"title": "Another Collection", "author": "Bhagat Singh"}, http.StatusCreated)

	got := askPortrait(t, c, "author", "Bhagat Singh")
	if got.Choice == nil || got.Choice.State != "waiting" || got.Choice.ID == aside.ID {
		t.Fatalf("asked by name afterwards: %+v", got)
	}
	if n := waiting(t, c).Count; n != 1 {
		t.Fatalf("%d questions on Checks", n)
	}
}

// ---- what picking would write over ----

func TestAQuestionSaysWhatTheRecordHoldsAndWhatPickingWouldReplace(t *testing.T) {
	_, c := choiceWorld(t, bhagatSingh())
	id := aWrongBhagatSingh(t, c)
	if q := askAfresh(t, c, id); !q.Filled || q.Replaces {
		t.Fatalf("an identity and no facts: filled %v replaces %v", q.Filled, q.Replaces)
	}
	c.mustDo("PUT", "/people/id/"+itoa(id), map[string]any{"born": "1900"}, http.StatusOK)
	if q := askAfresh(t, c, id); !q.Filled || !q.Replaces {
		t.Fatalf("an identity and a birth year: filled %v replaces %v", q.Filled, q.Replaces)
	}
	// "None of these" keeps what is there.
	q := askAfresh(t, c, id)
	answerChoice(t, c, q.ID, map[string]any{"none": true})
	if p := readPerson(t, c, id); p.Born != "1900" || p.SourceID != "OL820117A" {
		t.Fatalf("after None of these: %+v", p)
	}
}

func TestANameWithNothingOnItsRecordHasNothingToReplace(t *testing.T) {
	c, got := askedAuthor(t, bhagatSingh(), "Bhagat Singh", "A Collection")
	q := decode[wireChoiceAfresh](t, c.mustDo("GET", "/people/choices/"+itoa(got.Choice.ID), nil, http.StatusOK))
	if q.Filled || q.Replaces {
		t.Fatalf("filled %v replaces %v", q.Filled, q.Replaces)
	}
}

// ---- a supplier that is busy ----

func TestABusySupplierIsAskedAgainTwiceAndNoMore(t *testing.T) {
	for _, tc := range []struct {
		why, after   string
		status, busy int
		want         int
		atLeast      time.Duration
	}{
		{"429 twice", "0", http.StatusTooManyRequests, 2, http.StatusOK, 0},
		{"503 once, saying a second", "1", http.StatusServiceUnavailable, 1, http.StatusOK, time.Second},
		{"429 saying nothing", "", http.StatusTooManyRequests, 1, http.StatusOK, time.Second},
		{"429 three times", "0", http.StatusTooManyRequests, 3, http.StatusBadGateway, 0},
		{"500, which is not busy", "0", http.StatusInternalServerError, 1, http.StatusBadGateway, 0},
	} {
		t.Run(tc.why, func(t *testing.T) {
			cs := sagan()
			_, c := choiceWorld(t, cs)
			var refused atomic.Int64
			stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if refused.Add(1) <= int64(tc.busy) {
					if tc.after != "" {
						w.Header().Set("Retry-After", tc.after)
					}
					w.WriteHeader(tc.status)
					return
				}
				cs.wikidata(w, r)
			}))
			t.Cleanup(stub.Close)
			metadata.SetWikidataBaseForTest(t, stub.URL)

			c.mustDo("POST", "/books", map[string]any{"title": "A Collection", "author": "Carl Sagan"}, http.StatusCreated)
			started := time.Now()
			c.mustDo("POST", "/people/portrait", map[string]any{"kind": "author", "name": "Carl Sagan"}, tc.want)
			if took := time.Since(started); took < tc.atLeast {
				t.Errorf("asked again after %v, want at least %v", took, tc.atLeast)
			}
		})
	}
}
