package httpapi

// A KOREADER PAIRS, SENDS A BOOK'S PLACE AND NOTES, AND ANOTHER READER'S DEVICE SEES
// NONE OF IT (ADR-0953). The device is made the way a person makes one: the reader
// asks for a code for a KOReader (POST /auth/devices/pair), the plugin trades it for a
// credential (POST /auth/devices/claim), then talks to /koreader/v1/. What this file
// knows beyond the screen: those addresses and their fields, and the import queue's
// GET /import/staged to see what a send left waiting.

import (
	"net/http"
	"strings"
	"testing"
)

const koBook = "0123456789abcdef0123456789abcdef"

// koDeviceFor pairs a KOReader for the signed-in reader and returns a client that
// carries only its credential.
func koDeviceFor(t *testing.T, srv *Server, c *testClient, name string) *testClient {
	t.Helper()
	pair := decode[struct {
		Code string `json:"code"`
	}](t, c.mustDo("POST", "/auth/devices/pair", map[string]string{"scope": "koreader"}, http.StatusCreated))
	anon := &testClient{t: t, h: c.h}
	claim := decode[struct {
		Token string `json:"token"`
	}](t, anon.mustDo("POST", "/auth/devices/claim", map[string]string{"code": pair.Code, "name": name}, http.StatusCreated))
	return &testClient{t: t, h: c.h, bearer: claim.Token}
}

func TestAKOReaderKeepsABooksPlace(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	kobo := koDeviceFor(t, srv, alice, "Alice's Kobo")
	kindle := koDeviceFor(t, srv, alice, "Alice's Kindle")

	kobo.mustDo("GET", "/koreader/v1/ping", nil, http.StatusOK)
	kobo.mustDo("GET", "/koreader/v1/books/"+koBook+"/progress", nil, http.StatusNotFound)

	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress",
		map[string]any{"position": "/body/DocFragment[7]", "percentage": 0.31}, http.StatusOK)
	got := decode[koProgress](t, kindle.mustDo("GET", "/koreader/v1/books/"+koBook+"/progress", nil, http.StatusOK))
	if got.Position != "/body/DocFragment[7]" || got.Percentage != 0.31 || got.Device != "Alice's Kobo" {
		t.Fatalf("the Kindle was told %+v, want the Kobo's place", got)
	}

	// The newer write wins, whichever device it comes from.
	kindle.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress",
		map[string]any{"position": "/body/DocFragment[9]", "percentage": 0.52}, http.StatusOK)
	got = decode[koProgress](t, kobo.mustDo("GET", "/koreader/v1/books/"+koBook+"/progress", nil, http.StatusOK))
	if got.Position != "/body/DocFragment[9]" || got.Device != "Alice's Kindle" {
		t.Fatalf("the Kobo was told %+v, want the Kindle's later place", got)
	}

	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress", map[string]any{"position": "x", "percentage": 1.5}, http.StatusBadRequest)
	kobo.mustDo("PUT", "/koreader/v1/books/not-a-hash/progress", map[string]any{"position": "x"}, http.StatusBadRequest)
}

func TestAKOReaderCredentialOpensOnlyTheKOReaderDoor(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	kobo := koDeviceFor(t, srv, alice, "Kobo")

	kobo.mustDo("GET", "/books", nil, http.StatusUnauthorized)
	kobo.mustDo("GET", "/auth/me", nil, http.StatusUnauthorized)

	// A browser session and a phone's token do not open it either.
	alice.mustDo("GET", "/koreader/v1/ping", nil, http.StatusUnauthorized)
	phone := pairDevice(t, srv, h, "alice")
	phone.mustDo("GET", "/koreader/v1/ping", nil, http.StatusUnauthorized)
	phone.mustDo("GET", "/books", nil, http.StatusOK)

	// Revoking it from the device list ends it.
	devices := decode[struct {
		Devices []struct {
			ID    int64  `json:"id"`
			Name  string `json:"name"`
			Scope string `json:"scope"`
		} `json:"devices"`
	}](t, alice.mustDo("GET", "/auth/devices", nil, http.StatusOK))
	var id int64
	for _, d := range devices.Devices {
		if d.Name == "Kobo" {
			if d.Scope != "koreader" {
				t.Errorf("the list says the Kobo's scope is %q", d.Scope)
			}
			id = d.ID
		}
	}
	if id == 0 {
		t.Fatal("the Kobo is not in the device list")
	}
	alice.mustDo("DELETE", "/auth/devices/"+itoa(id), nil, http.StatusNoContent)
	kobo.mustDo("GET", "/koreader/v1/ping", nil, http.StatusUnauthorized)
}

func TestAnotherReadersKOReaderSeesNoPlaceOfMine(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")
	akobo := koDeviceFor(t, srv, alice, "Alice's Kobo")
	bkobo := koDeviceFor(t, srv, bob, "Bob's Kobo")

	akobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/progress", map[string]any{"position": "p", "percentage": 0.2}, http.StatusOK)
	bkobo.mustDo("GET", "/koreader/v1/books/"+koBook+"/progress", nil, http.StatusNotFound)
}

func TestAKOReadersNotesWaitInTheImportQueueOnce(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	kobo := koDeviceFor(t, srv, alice, "Kobo")

	notes := map[string]any{
		"title": "Invisible Cities", "authors": "Italo Calvino",
		"annotations": []map[string]any{
			{"text": "Cities, like dreams, are made of desires and fears.", "note": "the whole book", "chapter": "Cities & Memory 1", "pageno": 12, "datetime": "2026-12-01 09:30:00", "color": "red"},
			{"text": "", "note": "", "pageno": 40}, // a bookmark
			{"text": "The inferno of the living is not something to come.", "color": "gray"},
		},
	}
	first := decode[struct {
		Staged  int `json:"staged"`
		Skipped int `json:"skipped"`
	}](t, kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/annotations", notes, http.StatusOK))
	if first.Staged != 2 || first.Skipped != 1 {
		t.Fatalf("first send: %+v, want 2 staged and the bookmark skipped", first)
	}

	queue := alice.mustDo("GET", "/import/staged", nil, http.StatusOK).Body.String()
	for _, want := range []string{"Invisible Cities", "Cities, like dreams", "inferno of the living"} {
		if !strings.Contains(queue, want) {
			t.Errorf("the queue does not show %q: %s", want, queue)
		}
	}

	// The same book again, with one new note: only the new one is staged.
	notes["annotations"] = append(notes["annotations"].([]map[string]any),
		map[string]any{"text": "You take pleasure not in a city's seven or seventy wonders.", "pageno": 14})
	again := decode[struct {
		Staged int `json:"staged"`
	}](t, kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/annotations", notes, http.StatusOK))
	if again.Staged != 1 {
		t.Fatalf("second send staged %d, want only the one new note", again.Staged)
	}
	same := decode[struct {
		Staged    int  `json:"staged"`
		Unchanged bool `json:"unchanged"`
	}](t, kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/annotations", notes, http.StatusOK))
	if same.Staged != 0 || !same.Unchanged {
		t.Fatalf("a repeat send: %+v, want nothing staged", same)
	}

	kobo.mustDo("PUT", "/koreader/v1/books/"+koBook+"/annotations", map[string]any{"annotations": []any{}}, http.StatusBadRequest)
}

// TWO E-READERS PAIRED UNDER ONE NAME ARE TOLD APART (ADR-0976): each has a shelf named for it, so the second Kobo is
// "Kobo 2", and another reader's "Kobo" is its own.
func TestTwoKOReadersNeverShareAName(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")
	koDeviceFor(t, srv, alice, "Kobo")
	koDeviceFor(t, srv, alice, "kobo")
	koDeviceFor(t, srv, alice, "Kobo")
	koDeviceFor(t, srv, bob, "Kobo")

	names := func(c *testClient) []string {
		got := decode[struct {
			Devices []struct {
				Name string `json:"name"`
			} `json:"devices"`
		}](t, c.mustDo("GET", "/koreader/devices", nil, http.StatusOK))
		var out []string
		for _, d := range got.Devices {
			out = append(out, d.Name)
		}
		return out
	}
	if got := strings.Join(names(alice), ","); got != "Kobo 3,kobo 2,Kobo" {
		t.Fatalf("Alice's devices are named %q, want Kobo 3,kobo 2,Kobo (newest first)", got)
	}
	if got := strings.Join(names(bob), ","); got != "Kobo" {
		t.Fatalf("Bob's devices are named %q, want his own Kobo", got)
	}
}
