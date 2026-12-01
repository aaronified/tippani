package httpapi

// THE GATEWAY TO AUDIOBOOKSHELF (ADR-0938), as the phone uses it: browse and play through the server, a token for the
// bytes that go direct, and nothing outside the list. WHAT IT KNOWS: the addresses under /integrations/abs, the JSON
// fields they answer, and absfake on a loopback port. Every case is a sentence a reader would say.

import (
	"net/http"
	"strings"
	"testing"
)

func TestTheAllowListHoldsWhatThePhoneNeedsAndNothingElse(t *testing.T) {
	yes := [][2]string{
		{"GET", "libraries"}, {"GET", "libraries/lib-1/items"}, {"GET", "libraries/lib-1/series"}, {"GET", "items/li-1"},
		{"GET", "me"}, {"GET", "me/items-in-progress"}, {"POST", "items/li-1/play"}, {"POST", "session/ses-1/sync"},
		{"POST", "session/ses-1/close"}, {"POST", "session/local"}, {"PATCH", "me/progress/li-1"},
		{"POST", "me/item/li-1/bookmark"}, {"DELETE", "me/item/li-1/bookmark/120"}, {"GET", "me/listening-sessions"},
		{"GET", "me/progress/pr-1/remove-from-continue-listening"},
	}
	no := [][2]string{
		{"GET", "users"}, {"GET", "items/li-1/cover"}, {"GET", "items/li-1/file/123"}, {"GET", "items/li-1/download"},
		{"DELETE", "libraries/lib-1"}, {"POST", "libraries"}, {"PATCH", "items/li-1/media"}, {"GET", "backups"},
		{"GET", "../users"}, {"GET", "libraries/../users"}, {"GET", "items/li-1/../../users"}, {"GET", ""},
		{"DELETE", "items/li-1"}, {"POST", "me/item/li-1/bookmark/120"}, {"GET", "libraries//items"},
		{"GET", "api-keys"}, {"GET", "me/items-in-progress/x"},
	}
	for _, c := range yes {
		if !absCallAllowed(c[0], c[1]) {
			t.Errorf("%s %s should be allowed", c[0], c[1])
		}
	}
	for _, c := range no {
		if absCallAllowed(c[0], c[1]) {
			t.Errorf("%s %s must not be allowed", c[0], c[1])
		}
	}
}

func TestIBrowseMyLibrariesAndAnItemThroughTheServer(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	rec := w.c.mustDo("GET", "/integrations/abs/api/libraries", nil, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"lib-1"`) {
		t.Fatalf("libraries: %s", rec.Body.String())
	}
	rec = w.c.mustDo("GET", "/integrations/abs/api/items/li-1?expanded=1", nil, http.StatusOK)
	if !strings.Contains(rec.Body.String(), "Sapiens") {
		t.Fatalf("item: %s", rec.Body.String())
	}
}

func TestACallOutsideTheListIsRefusedAndNeverReachesAudiobookshelf(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	for _, p := range []string{"/integrations/abs/api/users", "/integrations/abs/api/items/li-1/cover",
		"/integrations/abs/api/items/li-1/file/9", "/integrations/abs/api/libraries/lib-1/../users"} {
		before := w.fk.CallsTo("/api/users") + w.fk.CallsTo("/api/items/li-1/cover") + w.fk.CallsTo("/api/items/li-1/file")
		// The mux turns a dot-dot path into a redirect to the cleaned path, which is not on the list either.
		if rec := w.c.do("GET", p, nil); rec.Code != http.StatusNotFound && rec.Code != http.StatusTemporaryRedirect {
			t.Fatalf("%s answered %d", p, rec.Code)
		}
		if after := w.fk.CallsTo("/api/users") + w.fk.CallsTo("/api/items/li-1/cover") + w.fk.CallsTo("/api/items/li-1/file"); after != before {
			t.Fatalf("%s reached Audiobookshelf", p)
		}
	}
	w.c.mustDo("DELETE", "/integrations/abs/api/libraries/lib-1", nil, http.StatusNotFound)
}

func TestIStartAPlaybackSessionAndKeepABookmarkThroughTheServer(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	rec := w.c.mustDo("POST", "/integrations/abs/api/items/li-1/play", map[string]any{"deviceInfo": map[string]any{"clientName": "Tippani"}}, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"contentUrl"`) || w.fk.Sessions != 1 {
		t.Fatalf("play: %s sessions %d", rec.Body.String(), w.fk.Sessions)
	}
	w.c.mustDo("POST", "/integrations/abs/api/session/ses-li-1/close", map[string]any{"timeListened": 30}, http.StatusOK)
	w.c.mustDo("POST", "/integrations/abs/api/me/item/li-1/bookmark", map[string]any{"time": 120.5, "title": "Here"}, http.StatusOK)
	if len(w.fk.Bookmarks) != 1 || w.fk.Bookmarks[0]["title"] != "Here" {
		t.Fatalf("bookmarks: %v", w.fk.Bookmarks)
	}
}

func TestAnExpiredAccessTokenIsRefreshedOnceAndTheCallStillAnswers(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	before := w.fk.Refreshes
	w.fk.ExpireAccess = true
	w.c.mustDo("GET", "/integrations/abs/api/libraries", nil, http.StatusOK)
	if w.fk.Refreshes != before+1 {
		t.Fatalf("refreshes %d, want %d", w.fk.Refreshes, before+1)
	}
}

func TestAnAudiobookshelfThatRefusesMeIsNeverAnsweredWith401(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	// The refresh token the server holds is spent behind its back: the next call cannot recover.
	w.fk.ExpireCurrent()
	w.fk.ExpireAccess = true
	rec := w.c.do("GET", "/integrations/abs/api/libraries", nil)
	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("a 401 would sign the phone out of Tippani: %s", rec.Body.String())
	}
	if rec.Code != http.StatusConflict && rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAnUnconnectedReaderIsToldSo(t *testing.T) {
	w := newABSWorld(t)
	rec := w.c.mustDo("GET", "/integrations/abs/api/libraries", nil, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), "not connected") {
		t.Fatalf("body: %s", rec.Body.String())
	}
	w.c.mustDo("GET", "/integrations/abs/token", nil, http.StatusConflict)
}

func TestThePhoneGetsAnAccessTokenForTheDirectBytesAndNeverTheRefreshToken(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	rec := w.c.mustDo("GET", "/integrations/abs/token", nil, http.StatusOK)
	got := decode[struct {
		Address string `json:"address"`
		Token   string `json:"access_token"`
	}](t, rec)
	if got.Address != w.fk.URL || got.Token == "" || got.Token != w.fk.CurrentAccess() {
		t.Fatalf("token answer: %+v (fake accepts %q)", got, w.fk.CurrentAccess())
	}
	var refresh string
	if err := w.srv.Store.DB.QueryRow(`SELECT refresh_token FROM abs_connections LIMIT 1`).Scan(&refresh); err != nil {
		t.Fatal(err)
	}
	if refresh == "" || strings.Contains(rec.Body.String(), refresh) {
		t.Fatalf("the refresh token must not be in the answer: %s", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("the token must not be cached")
	}
}

func TestTheGatewayWordsAnAudiobookshelfFailureAndKeepsItOffTheAudio(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.fk.Down = true
	rec := w.c.do("GET", "/integrations/abs/api/libraries", nil)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("no words: %s", rec.Body.String())
	}
}
