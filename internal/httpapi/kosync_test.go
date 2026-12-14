package httpapi

// READEST SAVES A PLACE AND THE KOREADER SEES IT, AND THE OTHER WAY ROUND (ADR-0975). The credential is made the way a
// person makes one for any reader app (pair, then claim), and Readest's side is played as Readest plays it: the
// protocol's own X-Auth headers first, then basic auth with the credential as the password. What this file knows beyond
// the screen: the addresses under /kosync/, their fields, and the plugin's /koreader/v1/ place to see the two meet.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type kosyncClient struct {
	t     *testing.T
	h     http.Handler
	token string
}

func (k kosyncClient) do(method, path, body string, basic bool) *httptest.ResponseRecorder {
	k.t.Helper()
	req := httptest.NewRequest(method, "/api/kosync"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if basic {
		req.SetBasicAuth("anyone", k.token)
	} else {
		req.Header.Set("X-Auth-User", "alice")
		req.Header.Set("X-Auth-Key", "5f4dcc3b5aa765d61d8327deb882cf99") // an MD5 of a password, which cannot be matched
	}
	rec := httptest.NewRecorder()
	k.h.ServeHTTP(rec, req)
	return rec
}

func TestReadestAndTheKOReaderShareABooksPlace(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	pair := decode[struct {
		Code string `json:"code"`
	}](t, alice.mustDo("POST", "/auth/devices/pair", map[string]string{"scope": "koreader"}, http.StatusCreated))
	anon := &testClient{t: t, h: h}
	claim := decode[struct {
		Token string `json:"token"`
	}](t, anon.mustDo("POST", "/auth/devices/claim", map[string]string{"code": pair.Code, "name": "Readest"}, http.StatusCreated))
	readest := kosyncClient{t: t, h: h, token: claim.Token}
	kobo := koDeviceFor(t, srv, alice, "Alice's Kobo")

	// The protocol's own headers cannot be matched to a credential kept as a hash, so they are refused, and the
	// credential as a basic-auth password is what opens the door.
	if rec := readest.do("GET", "/users/auth", "", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("X-Auth headers alone were answered %d, want 401", rec.Code)
	}
	if rec := readest.do("GET", "/users/auth", "", true); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authorized":"OK"`) {
		t.Fatalf("basic auth was answered %d %s", rec.Code, rec.Body.String())
	}
	if rec := (kosyncClient{t: t, h: h, token: "nonsense"}).do("GET", "/users/auth", "", true); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a wrong credential was answered %d, want 401", rec.Code)
	}
	// A refused client tries to register; accounts are made in Tippani.
	if rec := readest.do("POST", "/users/create", `{"username":"x","password":"y"}`, false); rec.Code != http.StatusPaymentRequired {
		t.Fatalf("registering was answered %d, want 402", rec.Code)
	}

	// A book with no place is an empty answer, not an error.
	if rec := readest.do("GET", "/syncs/progress/"+koBook, "", true); rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "{}" {
		t.Fatalf("a book with no place was answered %d %s", rec.Code, rec.Body.String())
	}

	// Readest saves a place; the Kobo is offered it.
	put := `{"document":"` + koBook + `","progress":"/body/DocFragment[7]/body/p[3]/text().0","percentage":0.31,"device":"Readest on a Pixel","device_id":"abc-123"}`
	if rec := readest.do("PUT", "/syncs/progress", put, true); rec.Code != http.StatusOK {
		t.Fatalf("saving a place was answered %d %s", rec.Code, rec.Body.String())
	}
	got := decode[koProgress](t, kobo.mustDo("GET", "/koreader/v1/books/"+koBook+"/progress", nil, http.StatusOK))
	if got.Position != "/body/DocFragment[7]/body/p[3]/text().0" || got.Percentage != 0.31 || got.Device != "Readest on a Pixel" {
		t.Fatalf("the Kobo was told %+v, want Readest's place", got)
	}

	// And Readest is told its own write back, with the id it can recognise.
	var back map[string]any
	rec := readest.do("GET", "/syncs/progress/"+koBook, "", true)
	_ = json.Unmarshal(rec.Body.Bytes(), &back)
	if back["device_id"] != "abc-123" || back["percentage"] != 0.31 || back["timestamp"].(float64) < 1e9 {
		t.Fatalf("Readest read back %v", back)
	}

	// The Kobo then reads further; Readest is told that place, and no longer its own id.
	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress",
		map[string]any{"position": "/body/DocFragment[9]/body/p[1]/text().0", "percentage": 0.52}, http.StatusOK)
	rec = readest.do("GET", "/syncs/progress/"+koBook, "", true)
	back = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &back)
	if back["progress"] != "/body/DocFragment[9]/body/p[1]/text().0" || back["device"] != "Alice's Kobo" || back["device_id"] != "" {
		t.Fatalf("Readest was told %v, want the Kobo's later place", back)
	}

	// A book that is not a hash is refused, and a percentage a hair over 1 is kept at 1.
	if rec := readest.do("PUT", "/syncs/progress", `{"document":"nope","progress":"x","percentage":0.1}`, true); rec.Code != http.StatusBadRequest {
		t.Fatalf("a document that is no hash was answered %d, want 400", rec.Code)
	}
	readest.do("PUT", "/syncs/progress", `{"document":"`+koBook+`","progress":"x","percentage":1.0000001,"device_id":"abc-123"}`, true)
	rec = readest.do("GET", "/syncs/progress/"+koBook, "", true)
	back = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &back)
	if back["percentage"] != 1.0 {
		t.Fatalf("a percentage just over 1 was kept as %v", back["percentage"])
	}
}

func TestAnotherReadersReadestSeesNoPlaceOfMine(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")
	credential := func(c *testClient) kosyncClient {
		pair := decode[struct {
			Code string `json:"code"`
		}](t, c.mustDo("POST", "/auth/devices/pair", map[string]string{"scope": "koreader"}, http.StatusCreated))
		claim := decode[struct {
			Token string `json:"token"`
		}](t, (&testClient{t: t, h: h}).mustDo("POST", "/auth/devices/claim", map[string]string{"code": pair.Code, "name": "Readest"}, http.StatusCreated))
		return kosyncClient{t: t, h: h, token: claim.Token}
	}
	areadest, breadest := credential(alice), credential(bob)
	areadest.do("PUT", "/syncs/progress", `{"document":"`+koBook+`","progress":"x","percentage":0.5}`, true)
	if rec := breadest.do("GET", "/syncs/progress/"+koBook, "", true); strings.TrimSpace(rec.Body.String()) != "{}" {
		t.Fatalf("Bob's Readest was told %s about Alice's book, want nothing", rec.Body.String())
	}
}
