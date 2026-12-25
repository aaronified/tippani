package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tippani/internal/auth"
)

// The sign-on address is opened by navigation, so every refusal has to send the
// browser to a page of the app: a JSON answer is what the reader would be shown
// (W-293). A link goes back to Profile, where it was asked for (W-292).
func TestARefusedSignOnRedirectsToAPage(t *testing.T) {
	srv := newTestServer(t)
	// A provider nothing answers on.
	srv.OIDC = &auth.OIDC{Issuer: "http://127.0.0.1:9", ClientID: "tippani", Name: "Authelia"}
	h := srv.Handler()
	alice := signupAdmin(t, h)

	press := func(query string) string {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/auth/oidc/login"+query, nil)
		req.AddCookie(alice.cookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound {
			t.Fatalf("login%s: %d %s", query, rec.Code, rec.Body)
		}
		return rec.Header().Get("Location")
	}

	if loc := press("?link=1"); !strings.HasPrefix(loc, "/profile?oidc_error=") || !strings.Contains(loc, "could+not+be+reached") {
		t.Fatalf("a failed link: redirected to %s", loc)
	}
	// Past the limit of five a minute.
	for range 6 {
		press("")
	}
	for query, page := range map[string]string{"": "/?oidc_error=", "?link=1": "/profile?oidc_error="} {
		if loc := press(query); !strings.HasPrefix(loc, page) || !strings.Contains(loc, "too+many+attempts") {
			t.Errorf("rate limited%s: redirected to %s", query, loc)
		}
	}
}
