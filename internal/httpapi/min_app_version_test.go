package httpapi

import (
	"net/http"
	"regexp"
	"testing"
)

// The Android app said "Connected" to a server too old for it, because the only
// thing a server told it was the server's own version. The handshake now says
// what the server requires of the app, in a form the app can compare with its
// own version and print to the reader (ADR-0979).
//
// Asked the way the app asks: anonymously, before it holds a token, against a
// real server over a real SQLite file.
func TestCapabilitiesSayTheLowestAppVersionTheServerServes(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	signupAdmin(t, h) // a server that has been set up, as a phone meets it

	anon := &testClient{t: t, h: h}
	got := decode[struct {
		MinAppVersion     string   `json:"min_app_version"`
		MinClientRevision int      `json:"min_client_revision"`
		APIRevision       int      `json:"api_revision"`
		Features          []string `json:"features"`
		Version           string   `json:"version"`
	}](t, anon.mustDo("GET", "/capabilities", nil, http.StatusOK))

	// The first app release that asked this server what it is. Nothing has been
	// removed since, so every app from it on is served.
	if got.MinAppVersion != "0.2.0" {
		t.Errorf("min_app_version = %q, want %q", got.MinAppVersion, "0.2.0")
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(got.MinAppVersion) {
		t.Errorf("min_app_version %q is not a version an app can compare with its own", got.MinAppVersion)
	}
	if got.APIRevision < 33 {
		t.Errorf("api_revision = %d; it did not rise for the new field", got.APIRevision)
	}

	// An app built before this field reads the rest of the answer exactly as it
	// did: nothing it relied on moved or changed type.
	if got.MinClientRevision != 1 || got.Version == "" || len(got.Features) == 0 {
		t.Errorf("the older fields changed: min_client_revision %d, version %q, %d features",
			got.MinClientRevision, got.Version, len(got.Features))
	}
}
