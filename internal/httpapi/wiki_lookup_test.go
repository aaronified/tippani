package httpapi

// What the Android app asks when a reader points at a word or a name (ADR-0971): GET /lookup/wiki. The journey is the API's
// own: a reader asks, a second reader asks about the first's work, a wiki is down, and the server is switched offline. The two
// wikis are httptest stand-ins (Fandom is not reachable from where this runs, and no test may reach the real Wikipedia).

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"tippani/internal/metadata"
)

type wikiLookupResp struct {
	Wikipedia *struct {
		Title   string `json:"title"`
		Extract string `json:"extract"`
		URL     string `json:"url"`
		Image   string `json:"image"`
	} `json:"wikipedia"`
	Fandom *struct {
		Wiki    string `json:"wiki"`
		Title   string `json:"title"`
		Extract string `json:"extract"`
		URL     string `json:"url"`
		Image   string `json:"image"`
	} `json:"fandom"`
}

// wikiStandIns stands up a Wikipedia that knows "Hydra" (a disambiguation page ranked first, then the article) and a Fandom
// whose only wiki is `witcher`, and counts what each was asked.
func wikiStandIns(t *testing.T) (wikipediaAsked, fandomAsked *atomic.Int32) {
	t.Helper()
	wikipediaAsked, fandomAsked = new(atomic.Int32), new(atomic.Int32)
	long := strings.Repeat("A long sentence about the hydra. ", 120) // well over 2000 characters
	wikipedia := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wikipediaAsked.Add(1)
		if !strings.Contains(r.URL.Query().Get("gsrsearch"), "Hydra") {
			_, _ = w.Write([]byte(`{"batchcomplete":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"query":{"pages":[
			{"pageid":1,"title":"Hydra (disambiguation)","index":1,"extract":"Hydra may refer to:","pageprops":{"disambiguation":""},"fullurl":"https://en.wikipedia.org/wiki/Hydra_(disambiguation)"},
			{"pageid":2,"title":"Lernaean Hydra","index":2,"extract":` + strconv.Quote(long) + `,"fullurl":"https://en.wikipedia.org/wiki/Lernaean_Hydra","original":{"source":"https://upload.wikimedia.org/hydra.jpg"}}]}}`))
	}))
	t.Cleanup(wikipedia.Close)
	fandom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fandomAsked.Add(1)
		slug := strings.Trim(strings.TrimSuffix(r.URL.Path, "/api.php"), "/")
		if slug != "witcher" || !strings.Contains(r.URL.Query().Get("gsrsearch"), "Geralt") {
			_, _ = w.Write([]byte(`{"batchcomplete":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"query":{"pages":[
			{"pageid":9,"title":"Geralt of Rivia","index":1,"extract":"Geralt is a witcher.","fullurl":"https://witcher.fandom.com/wiki/Geralt_of_Rivia","original":{"source":"https://static.wikia.nocookie.net/geralt.jpg"}}]}}`))
	}))
	t.Cleanup(fandom.Close)
	metadata.SetWikipediaBaseForTest(t, wikipedia.URL)
	metadata.SetFandomAndScrapeBasesForTest(t, fandom.URL+"/%s", "")
	return
}

func TestAReaderLooksAPhraseUpOnWikipediaAndOnAWorksOwnWiki(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	owner := signupAdmin(t, h)
	other := addUser(t, h, owner, "second")
	wikipediaAsked, fandomAsked := wikiStandIns(t)

	// Nobody signed in is nobody.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", apiPath("/lookup/wiki?q=Hydra"), nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out: %d %s", rec.Code, rec.Body)
	}

	caps := decode[capabilitiesResp](t, owner.mustDo("GET", "/capabilities", nil, http.StatusOK))
	found := false
	for _, f := range caps.Features {
		found = found || f == "wiki-lookup"
	}
	if !found || caps.APIRevision < 28 {
		t.Errorf("capabilities do not say a wiki lookup exists: revision %d, %v", caps.APIRevision, caps.Features)
	}

	// THE ANSWER: the disambiguation page ranked first is skipped, the article is taken, its extract is cut at 2000 characters,
	// and with no work there is no Fandom side and no Fandom request.
	got := decode[wikiLookupResp](t, owner.mustDo("GET", "/lookup/wiki?q="+url.QueryEscape("  Hydra  "), nil, http.StatusOK))
	if got.Wikipedia == nil || got.Wikipedia.Title != "Lernaean Hydra" || got.Wikipedia.URL != "https://en.wikipedia.org/wiki/Lernaean_Hydra" ||
		got.Wikipedia.Image != "https://upload.wikimedia.org/hydra.jpg" || !strings.HasPrefix(got.Wikipedia.Extract, "A long sentence") {
		t.Fatalf("wikipedia = %+v", got.Wikipedia)
	}
	if n := len([]rune(got.Wikipedia.Extract)); n > 2000 || n < 1990 {
		t.Errorf("the extract is %d characters, want it cut at 2000", n)
	}
	if got.Fandom != nil || fandomAsked.Load() != 0 {
		t.Errorf("fandom answered with no work: %+v after %d requests", got.Fandom, fandomAsked.Load())
	}
	// A language is accepted, and a phrase Wikipedia has nothing on is null.
	decode[wikiLookupResp](t, owner.mustDo("GET", "/lookup/wiki?q=Hydra&lang=bn", nil, http.StatusOK))
	if got := decode[wikiLookupResp](t, owner.mustDo("GET", "/lookup/wiki?q=zzzz", nil, http.StatusOK)); got.Wikipedia != nil {
		t.Errorf("an unknown phrase answered: %+v", got.Wikipedia)
	}

	// THE WORK'S OWN WIKI, the one the work stores.
	game := decode[movieDetail](t, owner.mustDo("POST", "/movies",
		map[string]any{"title": "The Witcher 3: Wild Hunt", "media_type": "game"}, http.StatusCreated))
	owner.mustDo("PUT", "/movies/"+itoa(game.ID), map[string]any{
		"title": "The Witcher 3: Wild Hunt", "media_type": "game", "fandom_wiki": "witcher",
	}, http.StatusOK)
	both := decode[wikiLookupResp](t, owner.mustDo("GET", "/lookup/wiki?q=Geralt&work_id="+itoa(game.ID), nil, http.StatusOK))
	if both.Fandom == nil || both.Fandom.Wiki != "witcher" || both.Fandom.Title != "Geralt of Rivia" ||
		both.Fandom.Extract != "Geralt is a witcher." || both.Fandom.Image != "https://static.wikia.nocookie.net/geralt.jpg" ||
		both.Fandom.URL != "https://witcher.fandom.com/wiki/Geralt_of_Rivia" {
		t.Fatalf("fandom = %+v", both.Fandom)
	}
	// The wiki has nothing under that name: null, and Wikipedia's side is unaffected.
	none := decode[wikiLookupResp](t, owner.mustDo("GET", "/lookup/wiki?q=Hydra&work_id="+itoa(game.ID), nil, http.StatusOK))
	if none.Fandom != nil || none.Wikipedia == nil {
		t.Errorf("a miss on one wiki disturbed the other: %+v", none)
	}

	// ANOTHER READER'S WORK IS NOT FOUND, as one that does not exist is: 404, not 403.
	other.mustDo("GET", "/lookup/wiki?q=Geralt&work_id="+itoa(game.ID), nil, http.StatusNotFound)
	other.mustDo("GET", "/lookup/wiki?q=Geralt&work_id=987654", nil, http.StatusNotFound)
	before := wikipediaAsked.Load()
	other.mustDo("GET", "/lookup/wiki?q=Hydra&work_id="+itoa(game.ID), nil, http.StatusNotFound)
	if wikipediaAsked.Load() != before {
		t.Error("a foreign work's lookup still went out to Wikipedia")
	}

	// VALIDATION.
	for _, bad := range []string{
		"", "q=", "q=%20%20", "q=" + strings.Repeat("x", 201), "q=Hydra&lang=en.evil.com", "q=Hydra&lang=EN/..",
		"q=Hydra&work_id=abc", "q=Hydra&work_id=0",
	} {
		owner.mustDo("GET", "/lookup/wiki?"+bad, nil, http.StatusBadRequest)
	}
	owner.mustDo("GET", "/lookup/wiki?q="+strings.Repeat("x", 200), nil, http.StatusOK)
}

func TestAWikiThatDoesNotAnswerIsNullAndNeverAServerError(t *testing.T) {
	srv := newTestServer(t)
	owner := signupAdmin(t, srv.Handler())
	game := decode[movieDetail](t, owner.mustDo("POST", "/movies",
		map[string]any{"title": "The Witcher 3: Wild Hunt", "media_type": "game", "fandom_wiki": "witcher"}, http.StatusCreated))
	owner.mustDo("PUT", "/movies/"+itoa(game.ID), map[string]any{
		"title": "The Witcher 3: Wild Hunt", "media_type": "game", "fandom_wiki": "witcher",
	}, http.StatusOK)
	wikiStandIns(t)

	// Wikipedia answering 500 and Fandom's host being gone: both sides null, 200.
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }))
	metadata.SetWikipediaBaseForTest(t, down.URL)
	gone := httptest.NewServer(http.NotFoundHandler())
	goneURL := gone.URL
	gone.Close()
	metadata.SetFandomAndScrapeBasesForTest(t, goneURL+"/%s", "")
	q := "/lookup/wiki?q=Hydra&work_id=" + itoa(game.ID)
	if got := decode[wikiLookupResp](t, owner.mustDo("GET", q, nil, http.StatusOK)); got.Wikipedia != nil || got.Fandom != nil {
		t.Fatalf("an unreachable upstream answered: %+v", got)
	}
	down.Close()
	if got := decode[wikiLookupResp](t, owner.mustDo("GET", q, nil, http.StatusOK)); got.Wikipedia != nil || got.Fandom != nil {
		t.Fatalf("a closed upstream answered: %+v", got)
	}
}

func TestOfflineModeAsksNeitherWikiAndAnswersNulls(t *testing.T) {
	srv := newTestServer(t)
	owner := signupAdmin(t, srv.Handler())
	wikipediaAsked, fandomAsked := wikiStandIns(t)
	game := decode[movieDetail](t, owner.mustDo("POST", "/movies",
		map[string]any{"title": "The Witcher 3: Wild Hunt", "media_type": "game"}, http.StatusCreated))
	owner.mustDo("PUT", "/movies/"+itoa(game.ID), map[string]any{
		"title": "The Witcher 3: Wild Hunt", "media_type": "game", "fandom_wiki": "witcher",
	}, http.StatusOK)

	q := "/lookup/wiki?q=Geralt+Hydra&work_id=" + itoa(game.ID)
	t.Setenv("TIPPANI_OFFLINE", "1")
	if got := decode[wikiLookupResp](t, owner.mustDo("GET", q, nil, http.StatusOK)); got.Wikipedia != nil || got.Fandom != nil {
		t.Fatalf("offline answered: %+v", got)
	}
	if wikipediaAsked.Load()+fandomAsked.Load() != 0 {
		t.Fatalf("offline still reached a wiki: wikipedia %d, fandom %d", wikipediaAsked.Load(), fandomAsked.Load())
	}
}
