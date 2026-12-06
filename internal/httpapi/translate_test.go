package httpapi

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"tippani/internal/translate"
)

// A stand-in for the engine: a python one-liner serving the same two routes and counting its starts in a file.
const stubEngine = `#!/usr/bin/env python3
import sys, json, os
from http.server import BaseHTTPRequestHandler, HTTPServer
a = sys.argv[1:]
port = int(a[a.index("--port") + 1])
open(os.environ["STUB_LOG"], "a").write("start\n")
class H(BaseHTTPRequestHandler):
    def log_message(self, *x): pass
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b"[]")
    def do_POST(self):
        b = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.send_response(200); self.end_headers()
        self.wfile.write(json.dumps({"translatedText": "[" + b["target"] + "] " + b["q"]}).encode())
HTTPServer(("127.0.0.1", port), H).serve_forever()
`

func translateWorld(t *testing.T, installed bool) (*Server, *testClient, *testClient, string) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is needed for the stand-in engine")
	}
	srv := newTestServer(t)
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("STUB_LOG", log)
	if installed {
		script := filepath.Join(t.TempDir(), "libretranslate")
		if err := os.WriteFile(script, []byte(stubEngine), 0o755); err != nil {
			t.Fatal(err)
		}
		srv.translator = translate.New(script, filepath.Join(srv.DataDir, "translate"), func() bool { return false })
		srv.translator.Ready = 20e9
	} else {
		srv.translator = translate.New("", "", nil)
	}
	h := srv.Handler()
	admin := signupAdmin(t, h)
	return srv, admin, addUser(t, h, admin, "bob"), log
}

func starts(t *testing.T, log string) int {
	b, _ := os.ReadFile(log)
	n := 0
	for _, c := range b {
		if c == '\n' {
			n++
		}
	}
	return n
}

func features(t *testing.T, c *testClient) map[string]bool {
	got := decode[struct {
		Features []string `json:"features"`
	}](t, c.mustDo("GET", "/capabilities", nil, http.StatusOK))
	m := map[string]bool{}
	for _, f := range got.Features {
		m[f] = true
	}
	return m
}

func TestTranslationIsOffUntilAnAdminSwitchesItOn(t *testing.T) {
	_, admin, reader, log := translateWorld(t, true)
	body := map[string]string{"text": "নমস্কার", "from": "bn", "to": "en"}
	reader.mustDo("POST", "/translate", body, http.StatusNotFound)
	if features(t, reader)["translate"] {
		t.Fatal("translate advertised while switched off")
	}
	if starts(t, log) != 0 {
		t.Fatal("the engine ran while off")
	}
	reader.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": true}, http.StatusForbidden)
	admin.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": true}, http.StatusOK)
	if !features(t, reader)["translate"] {
		t.Fatal("translate not advertised once on")
	}
	got := decode[struct {
		Text   string `json:"text"`
		Cached bool   `json:"cached"`
	}](t, reader.mustDo("POST", "/translate", body, http.StatusOK))
	if got.Text != "[en] নমস্কার" || got.Cached {
		t.Fatalf("got %+v", got)
	}
	admin.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": false}, http.StatusOK)
	reader.mustDo("POST", "/translate", body, http.StatusNotFound)
}

func TestAQuoteIsTranslatedOnce(t *testing.T) {
	_, admin, reader, log := translateWorld(t, true)
	admin.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": true}, http.StatusOK)
	body := map[string]string{"text": "অতি সন্ন্যাসীতে গাজন নষ্ট", "from": "bn", "to": "en"}
	first := decode[struct{ Cached bool }](t, reader.mustDo("POST", "/translate", body, http.StatusOK))
	second := decode[struct{ Cached bool }](t, reader.mustDo("POST", "/translate", body, http.StatusOK))
	if first.Cached || !second.Cached {
		t.Fatalf("cached: %v then %v", first.Cached, second.Cached)
	}
	if n := starts(t, log); n != 1 {
		t.Fatalf("engine started %d times for one quote", n)
	}
}

func TestSwitchingOnNeedsAnInstalledEngine(t *testing.T) {
	_, admin, reader, _ := translateWorld(t, false)
	admin.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": true}, http.StatusConflict)
	got := decode[struct{ Installed, Enabled bool }](t, admin.mustDo("GET", "/admin/translate", nil, http.StatusOK))
	if got.Installed || got.Enabled {
		t.Fatalf("%+v", got)
	}
	reader.mustDo("POST", "/translate", map[string]string{"text": "x", "from": "bn", "to": "en"}, http.StatusNotFound)
}

func TestTranslateRefusesWhatItCannotUse(t *testing.T) {
	_, admin, reader, log := translateWorld(t, true)
	admin.mustDo("PUT", "/admin/translate", map[string]bool{"enabled": true}, http.StatusOK)
	reader.mustDo("POST", "/translate", map[string]string{"text": "x", "from": "bengali!", "to": "en"}, http.StatusBadRequest)
	reader.mustDo("POST", "/translate", map[string]string{"text": " ", "from": "bn", "to": "en"}, http.StatusBadRequest)
	reader.mustDo("POST", "/translate", map[string]string{"text": "x", "from": "en", "to": "en"}, http.StatusBadRequest)
	if starts(t, log) != 0 {
		t.Fatal("a refused request started the engine")
	}
}
