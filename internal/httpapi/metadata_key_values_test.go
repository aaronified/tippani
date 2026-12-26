package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tippani/internal/metadata"
	"tippani/internal/olog"
)

// THE SUPPLIER KEYS, READ BACK (ADR-0991). One route answers with stored
// secrets, so what is under test is who it answers, and that nothing it answered
// with is kept or printed.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the Server's
// TMDBBuiltin, TVDBBuiltin and IGDB fields, which are how a build gives the
// server the keys it falls back to and no request can; the Devices field, which
// mints the app's credential as pairing does; and the journal tables' names and
// columns (system_logs, jobs, job_logs), as request_log_test.go does, because
// "no value is in any log" is a promise no one read of the API shows whole.

// What a reader saved, and what the build carries. Each is unlike any other
// string in an answer or a log, so finding one is finding a leak.
const (
	kvTMDB, kvTVDB, kvPIN       = "saved-tmdb-7f31", "saved-tvdb-8a02", "saved-pin-4419"
	kvGoogle, kvCookie          = "saved-google-c55e", "session-id=saved-cookie-90ab"
	kvIGDBID, kvIGDBSecret      = "saved-igdb-id-12cd", "saved-igdb-secret-34ef"
	kvBuiltTMDB, kvBuiltTVDB    = "builtin-tmdb-d4e5", "builtin-tvdb-f6a7"
	kvDomain                    = "www.amazon.de"
	kvPath                      = "/admin/metadata-keys/values"
	kvNothingSavedWithBuiltins  = `{"tmdb_key":"","tvdb_key":"","tvdb_pin":"","google_books_key":"","amazon_cookie":"","amazon_domain":"","igdb_client_id":"","igdb_secret":"","google_scrape":false,"default":{"tmdb_key":"builtin-tmdb-d4e5","tvdb_key":"builtin-tvdb-f6a7","igdb_client_id":"","igdb_secret":""}}`
	kvEverythingSavedAsAnswered = `{"tmdb_key":"saved-tmdb-7f31","tvdb_key":"saved-tvdb-8a02","tvdb_pin":"saved-pin-4419","google_books_key":"saved-google-c55e","amazon_cookie":"session-id=saved-cookie-90ab","amazon_domain":"www.amazon.de","igdb_client_id":"saved-igdb-id-12cd","igdb_secret":"saved-igdb-secret-34ef","google_scrape":true,"default":{"tmdb_key":"builtin-tmdb-d4e5","tvdb_key":"builtin-tvdb-f6a7","igdb_client_id":"","igdb_secret":""}}`
)

var kvSecrets = []string{kvTMDB, kvTVDB, kvPIN, kvGoogle, "saved-cookie-90ab", kvIGDBID, kvIGDBSecret, kvBuiltTMDB, kvBuiltTVDB}

func kvServer(t *testing.T) (*Server, http.Handler, *testClient) {
	t.Helper()
	srv := newTestServer(t)
	srv.TMDBBuiltin, srv.TVDBBuiltin = kvBuiltTMDB, kvBuiltTVDB
	h := srv.Handler()
	return srv, h, signupAdmin(t, h)
}

func kvSave(admin *testClient) {
	admin.t.Helper()
	admin.mustDo("PUT", "/admin/metadata-keys", map[string]any{
		"tmdb_key": kvTMDB, "tvdb_key": kvTVDB, "tvdb_pin": kvPIN, "google_books_key": kvGoogle,
		"amazon_cookie": kvCookie, "amazon_domain": kvDomain, "igdb_client_id": kvIGDBID,
		"igdb_secret": kvIGDBSecret, "google_scrape": true,
	}, http.StatusOK)
}

func kvIs(t *testing.T, who string, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("%s got\n%s\nwant\n%s", who, got, want)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("%s: Cache-Control = %q, want no-store", who, got)
	}
}

func TestAnAdminReadsTheSavedAndTheDefaultKeys(t *testing.T) {
	srv, h, admin := kvServer(t)
	kvIs(t, "an admin with nothing saved", admin.mustDo("GET", kvPath, nil, 200), kvNothingSavedWithBuiltins)

	kvSave(admin)
	kvIs(t, "the admin's browser", admin.mustDo("GET", kvPath, nil, 200), kvEverythingSavedAsAnswered)
	kvIs(t, "the admin's paired app", pairDevice(t, srv, h, "alice").mustDo("GET", kvPath, nil, 200), kvEverythingSavedAsAnswered)
}

// A server built with no key of its own, and one an embedder gave an IGDB pair.
func TestTheDefaultKeysAreEmptyWhereTheServerHasNone(t *testing.T) {
	srv := newTestServer(t)
	admin := signupAdmin(t, srv.Handler())
	kvIs(t, "a server with no key of its own", admin.mustDo("GET", kvPath, nil, 200),
		`{"tmdb_key":"","tvdb_key":"","tvdb_pin":"","google_books_key":"","amazon_cookie":"","amazon_domain":"","igdb_client_id":"","igdb_secret":"","google_scrape":false,"default":{"tmdb_key":"","tvdb_key":"","igdb_client_id":"","igdb_secret":""}}`)

	srv.IGDB = &metadata.IGDB{ClientID: "given-id", ClientSecret: "given-secret"}
	got := decode[metadataKeyDefaultsAnswer](t, admin.mustDo("GET", kvPath, nil, 200)).Default
	if got["igdb_client_id"] != "given-id" || got["igdb_secret"] != "given-secret" {
		t.Errorf("default IGDB pair = %q / %q", got["igdb_client_id"], got["igdb_secret"])
	}
}

type metadataKeyDefaultsAnswer struct {
	Default map[string]string `json:"default"`
}

func TestNobodyElseReadsTheKeys(t *testing.T) {
	srv, h, admin := kvServer(t)
	kvSave(admin)
	bob := addUser(t, h, admin, "bob")

	token := func(c *testClient, method, path string, body any, field string, status int) string {
		t.Helper()
		v, _ := decode[map[string]any](t, c.mustDo(method, path, body, status))[field].(string)
		if v == "" {
			t.Fatalf("%s %s gave no %s", method, path, field)
		}
		return v
	}
	// The admin's own lesser credentials, each made the way a person makes one.
	widget := token(admin, "POST", "/auth/widget-key", nil, "key", 200)
	code := token(admin, "POST", "/koreader/setup", nil, "code", http.StatusCreated)
	anon := &testClient{t: t, h: h}
	koreader := token(anon, "POST", "/auth/devices/claim", map[string]string{"code": code, "name": "Kobo"}, "token", http.StatusCreated)
	app := pairDevice(t, srv, h, "alice")
	app.mustDo("GET", kvPath, nil, 200)

	send := func(header, value string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", apiPath(kvPath), nil)
		if header != "" {
			req.Header.Set(header, value)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	basic := func(password string) string {
		req := httptest.NewRequest("GET", "/", nil)
		req.SetBasicAuth("alice", password)
		return req.Header.Get("Authorization")
	}

	cases := []struct {
		who    string
		rec    *httptest.ResponseRecorder
		status int
	}{
		{"nobody signed in", send("", "", nil), 401},
		{"a reader who is not an admin", bob.do("GET", kvPath, nil), 403},
		{"that reader's paired app", pairDevice(t, srv, h, "bob").do("GET", kvPath, nil), 403},
		{"the admin's KOReader", send("Authorization", "Bearer "+koreader, nil), 401},
		{"the admin's KOReader as a password", send("Authorization", basic(koreader), nil), 401},
		{"the admin's account password", send("Authorization", basic("supersecret"), nil), 401},
		{"the admin's widget key", send("Authorization", "Bearer "+widget, nil), 401},
		{"the widget key in its own header", send("X-API-Key", widget, nil), 401},
		{"a bad token beside the admin's cookie", send("Authorization", "Bearer nothing", admin.cookie), 401},
	}
	for _, c := range cases {
		if c.rec.Code != c.status {
			t.Errorf("%s: status %d, want %d (%s)", c.who, c.rec.Code, c.status, c.rec.Body)
		}
		for _, secret := range kvSecrets {
			if strings.Contains(c.rec.Body.String(), secret) {
				t.Errorf("%s was told %q", c.who, secret)
			}
		}
	}

	// Signed out of the app: its credential stops with it.
	admin.mustDo("POST", "/auth/devices/revoke-all", nil, http.StatusNoContent)
	if rec := app.do("GET", kvPath, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("a revoked app: status %d, want 401", rec.Code)
	}
}

func TestReadingTheKeysPutsNoneOfThemInALog(t *testing.T) {
	srv, h, admin := kvServer(t)
	lb := keeping(t, srv)
	kvSave(admin)
	bob := addUser(t, h, admin, "bob")
	terminal := olog.CaptureForTest(t)
	was := olog.DebugEnabled()
	olog.SetLevel("debug")
	olog.SetSink(func(e olog.Entry) { lb.System(e.Level, e.Code, e.Line) })
	t.Cleanup(func() {
		olog.SetSink(nil)
		if !was {
			olog.SetLevel("")
		}
	})

	kvIs(t, "the admin", admin.mustDo("GET", kvPath, nil, 200), kvEverythingSavedAsAnswered)
	bob.mustDo("GET", kvPath, nil, http.StatusForbidden)
	flushed(t, lb)

	// The request itself is kept and printed, so an empty log cannot pass this.
	if !strings.Contains(terminal.String(), "metadata-keys/values") {
		t.Fatalf("the request left no line to read:\n%s", terminal)
	}
	var kept int
	for deadline := time.Now().Add(5 * time.Second); ; {
		if err := srv.Store.DB.QueryRow(`SELECT count(*) FROM system_logs WHERE instr(line, 'metadata-keys/values') > 0`).Scan(&kept); err != nil {
			t.Fatal(err)
		}
		if kept > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if kept == 0 {
		t.Fatal("the request left no line in the system log")
	}

	for _, secret := range kvSecrets {
		if strings.Contains(terminal.String(), secret) {
			t.Errorf("%q reached stdout or stderr:\n%s", secret, terminal)
		}
		for _, q := range []string{
			`SELECT count(*) FROM system_logs WHERE instr(line, ?) > 0`,
			`SELECT count(*) FROM job_logs WHERE instr(line, ?) > 0`,
			`SELECT count(*) FROM jobs WHERE instr(error || subject || params || result, ?) > 0`,
		} {
			var n int
			if err := srv.Store.DB.QueryRow(q, secret).Scan(&n); err != nil || n != 0 {
				t.Errorf("%q is kept: %d row(s) for %s (%v)", secret, n, q, err)
			}
		}
	}
}
