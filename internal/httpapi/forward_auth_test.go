package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The proxy in these tests is 10.0.0.5. The test client's own address (httptest's 192.0.2.1) is not on the list, which is how
// a request that did not come through the proxy is told from one that did.
const fwdProxyAddr = "10.0.0.5:44321"

// fwdServer is a server with forward-auth on for 10.0.0.5, an admin alice and a reader bob.
func fwdServer(t *testing.T, create bool) (*Server, http.Handler) {
	t.Helper()
	srv := newTestServer(t)
	srv.TrustedProxy = true
	fa, err := ParseForwardAuth("remote-user", "10.0.0.5, 172.18.0.0/16", create, true)
	if err != nil || fa == nil {
		t.Fatalf("parse: %v %v", fa, err)
	}
	srv.FwdAuth = fa
	h := srv.Handler()
	admin := signupAdmin(t, h)
	addUser(t, h, admin, "bob")
	return srv, h
}

// fwdReq sends one GET as if from remote, with the proxy's header set when name is not empty.
func fwdReq(h http.Handler, remote, name, path string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", apiPath(path), nil)
	req.RemoteAddr = remote
	if name != "" {
		req.Header.Set("Remote-User", name)
	}
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func fwdUserOf(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("not signed in: %d %s", rec.Code, rec.Body)
	}
	var me struct {
		Username    string `json:"username"`
		ForwardAuth struct {
			State string `json:"state"`
			User  string `json:"user"`
		} `json:"forward_auth"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	return me.Username + "|" + me.ForwardAuth.State
}

func userCount(t *testing.T, srv *Server) int {
	t.Helper()
	var n int
	if err := srv.Store.DB.QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestForwardAuthIsOffUnlessTheHeaderTheProxyAndItsAddressAreAllSet(t *testing.T) {
	cases := []struct {
		name         string
		header       string
		proxies      string
		trustedProxy bool
		wantNil      bool
		wantErr      string
	}{
		{"no header is off, quietly", "", "10.0.0.5", true, true, ""},
		{"a header without the trusted-proxy switch is refused", "Remote-User", "10.0.0.5", false, true, "TIPPANI_TRUSTED_PROXY=1"},
		{"a header without the proxy's address is refused", "Remote-User", "", true, true, "TIPPANI_FORWARD_AUTH_PROXIES"},
		{"only blanks in the list is the same as none", "Remote-User", " , ,", true, true, "TIPPANI_FORWARD_AUTH_PROXIES"},
		{"a bad entry is refused, not skipped", "Remote-User", "10.0.0.5, not-an-ip", true, true, "not an address"},
		{"a bad range is refused", "Remote-User", "10.0.0.0/99", true, true, "not an address"},
		{"a header that is not a name is refused", "Remote User", "10.0.0.5", true, true, "not a header name"},
		{"all set is on", "Remote-User", "10.0.0.5, 172.18.0.0/16, ::1", true, false, ""},
	}
	for _, c := range cases {
		fa, err := ParseForwardAuth(c.header, c.proxies, false, c.trustedProxy)
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: err = %v, want it to say %q", c.name, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
			continue
		}
		if (fa == nil) != c.wantNil {
			t.Errorf("%s: got %+v, want nil=%v", c.name, fa, c.wantNil)
		}
	}
}

func TestAHeaderFromTheProxySignsTheReaderInIgnoringCase(t *testing.T) {
	_, h := fwdServer(t, false)

	rec := fwdReq(h, fwdProxyAddr, "BOB", "/auth/me", nil)
	if got := fwdUserOf(t, rec); got != "bob|signed_in" {
		t.Fatalf("got %q, want bob signed in by the proxy", got)
	}
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly {
		t.Fatalf("no session cookie was set, or it is readable by scripts: %+v", cookie)
	}
	// The cookie is the same session a password sign-in gives: it works on its own, with no header at all.
	rec = fwdReq(h, "192.0.2.77:1", "", "/auth/me", func(r *http.Request) { r.AddCookie(cookie) })
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"username":"bob"`) {
		t.Fatalf("the session the proxy made did not work alone: %d %s", rec.Code, rec.Body)
	}
	// The next request through the proxy with that cookie makes no new session.
	rec = fwdReq(h, fwdProxyAddr, "bob", "/auth/me", func(r *http.Request) { r.AddCookie(cookie) })
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("a reader already signed in as bob got another session")
	}
	// An address inside a listed range is the proxy as well.
	if got := fwdUserOf(t, fwdReq(h, "172.18.9.9:1", "alice", "/auth/me", nil)); got != "alice|signed_in" {
		t.Fatalf("an address in a listed CIDR: got %q", got)
	}
}

func TestAHeaderFromAnywhereElseIsIgnoredAndStripped(t *testing.T) {
	_, h := fwdServer(t, false)

	// From an address that is not the proxy: nobody is signed in.
	if rec := fwdReq(h, "203.0.113.9:5555", "alice", "/auth/me", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a forged header from outside signed somebody in: %d %s", rec.Code, rec.Body)
	}
	// X-Forwarded-For does not make a stranger the proxy: the list is checked against the socket's address.
	rec := fwdReq(h, "203.0.113.9:5555", "alice", "/auth/me", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "10.0.0.5") })
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("X-Forwarded-For named the proxy and a stranger was trusted: %d %s", rec.Code, rec.Body)
	}

	// Whatever handler is behind it, the header never arrives: not from outside, and not from the proxy either.
	srv := newTestServer(t)
	srv.TrustedProxy = true
	srv.FwdAuth, _ = ParseForwardAuth("Remote-User", "10.0.0.5", false, true)
	var seen []string
	probe := srv.forwardAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Remote-User"))
	}))
	for _, remote := range []string{"203.0.113.9:1", fwdProxyAddr} {
		req := httptest.NewRequest("GET", "/api/anything", nil)
		req.RemoteAddr = remote
		req.Header.Set("Remote-User", "alice")
		probe.ServeHTTP(httptest.NewRecorder(), req)
	}
	if len(seen) != 2 || seen[0] != "" || seen[1] != "" {
		t.Fatalf("the header reached a handler: %q", seen)
	}
}

func TestANameTippaniHasNoAccountForIsRefusedWithWordsAndMakesNothing(t *testing.T) {
	srv, h := fwdServer(t, false)
	before := userCount(t, srv)

	rec := fwdReq(h, fwdProxyAddr, "carol", "/auth/me", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("an unknown name was signed in: %d %s", rec.Code, rec.Body)
	}
	rec = fwdReq(h, fwdProxyAddr, "carol", "/auth/status", nil)
	var st struct {
		ForwardAuth struct {
			Enabled bool   `json:"enabled"`
			State   string `json:"state"`
			User    string `json:"user"`
			Words   string `json:"words"`
		} `json:"forward_auth"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	fa := st.ForwardAuth
	if !fa.Enabled || fa.State != "unknown" || fa.User != "carol" ||
		!strings.Contains(fa.Words, "no account with that name") || !strings.Contains(fa.Words, "sign in here with a password") {
		t.Fatalf("status = %+v, want unknown with plain words naming carol", fa)
	}
	if got := userCount(t, srv); got != before {
		t.Fatalf("an account was made for a name the create flag did not allow: %d -> %d", before, got)
	}
}

func TestTheCreateFlagMakesAReaderWhoseOnlyDoorIsTheProxy(t *testing.T) {
	srv, h := fwdServer(t, true)
	before := userCount(t, srv)

	if got := fwdUserOf(t, fwdReq(h, fwdProxyAddr, "carol", "/auth/me", nil)); got != "carol|signed_in" {
		t.Fatalf("got %q, want carol made and signed in", got)
	}
	if got := userCount(t, srv); got != before+1 {
		t.Fatalf("users %d -> %d, want one more", before, got)
	}
	var admin bool
	if err := srv.Store.DB.QueryRow(`SELECT is_admin FROM users WHERE username = 'carol'`).Scan(&admin); err != nil || admin {
		t.Fatalf("carol is admin=%v (%v): a header never makes an admin once there is one", admin, err)
	}
	// Nobody knows her password, so the password door stays shut.
	c := &testClient{t: t, h: h}
	if rec := c.do("POST", "/auth/login", map[string]string{"username": "carol", "password": "anything-at-all"}); rec.Code == http.StatusOK {
		t.Fatalf("carol signed in with a password nobody knows")
	}
	// The same name again signs in as her, and makes nobody new.
	fwdReq(h, fwdProxyAddr, "CAROL", "/auth/me", nil)
	if got := userCount(t, srv); got != before+1 {
		t.Fatalf("a second sign-in as the same name made another account: %d", got)
	}
}

func TestOnAnEmptyServerTheCreateFlagMakesTheFirstAccountTheAdminAsOnboardingDoes(t *testing.T) {
	// Recorded, not hidden: this is why the create flag is its own switch and is off by default.
	srv := newTestServer(t)
	srv.TrustedProxy = true
	srv.FwdAuth, _ = ParseForwardAuth("Remote-User", "10.0.0.5", true, true)
	h := srv.Handler()
	if got := fwdUserOf(t, fwdReq(h, fwdProxyAddr, "first", "/auth/me", nil)); got != "first|signed_in" {
		t.Fatalf("got %q", got)
	}
	var admin bool
	if err := srv.Store.DB.QueryRow(`SELECT is_admin FROM users WHERE username = 'first'`).Scan(&admin); err != nil || !admin {
		t.Fatalf("first account admin=%v (%v), want true: the same rule onboarding and single sign-on follow", admin, err)
	}
}

func TestADeviceTokenIsNotTouchedByTheProxysHeader(t *testing.T) {
	srv, h := fwdServer(t, true)
	phone := pairDevice(t, srv, h, "bob")
	before := userCount(t, srv)

	// The phone goes through the proxy too, and the proxy's header names somebody else: the token still wins.
	req := httptest.NewRequest("GET", apiPath("/auth/me"), nil)
	req.RemoteAddr = fwdProxyAddr
	req.Header.Set("Remote-User", "alice")
	req.Header.Set("Authorization", "Bearer "+phone.bearer)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := fwdUserOf(t, rec); strings.HasPrefix(got, "alice") || !strings.HasPrefix(got, "bob|") {
		t.Fatalf("the proxy's header overrode a device token: %q", got)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			t.Fatalf("a bearer request was given a session cookie")
		}
	}
	// And a token on its own, with no header, works exactly as before.
	if rec := phone.do("GET", "/auth/me", nil); rec.Code != http.StatusOK {
		t.Fatalf("token alone: %d %s", rec.Code, rec.Body)
	}
	if got := userCount(t, srv); got != before {
		t.Fatalf("a bearer request made an account")
	}
}

func TestLoggingOutIsRefusedWithWordsWhenTheProxySignedTheReaderIn(t *testing.T) {
	_, h := fwdServer(t, false)
	first := fwdReq(h, fwdProxyAddr, "bob", "/auth/me", nil)
	var cookie *http.Cookie
	for _, c := range first.Result().Cookies() {
		if c.Name == sessionCookie {
			cookie = c
		}
	}
	var buf bytes.Buffer
	req := httptest.NewRequest("POST", apiPath("/auth/logout"), &buf)
	req.RemoteAddr = fwdProxyAddr
	req.Host = "example.test"
	req.Header.Set("Origin", "http://example.test")
	req.Header.Set("Remote-User", "bob")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var body struct {
		OK          bool   `json:"ok"`
		ForwardAuth bool   `json:"forward_auth"`
		Words       string `json:"words"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: %v", rec.Body, err)
	}
	if body.OK || !body.ForwardAuth || !strings.Contains(body.Words, "Sign out of the proxy") {
		t.Fatalf("logout answered %+v, want the proxy's words", body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie && c.MaxAge < 0 {
			t.Fatalf("the session was cleared although the proxy would sign the reader straight back in")
		}
	}
}

func TestSigningInByHeaderCountsAgainstTheLoginLimiter(t *testing.T) {
	_, h := fwdServer(t, false)
	// Six requests with no cookie, each asking for a new session, from one address: the sixth is held, as five a minute is
	// what a password sign-in gets.
	var last string
	for i := 0; i < 7; i++ {
		rec := fwdReq(h, fwdProxyAddr, "carol", "/auth/status", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "198.51.100.7") })
		var st struct {
			ForwardAuth struct {
				State string `json:"state"`
			} `json:"forward_auth"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &st)
		last = st.ForwardAuth.State
	}
	if last != "limited" {
		t.Fatalf("after seven sign-ins from one address the state is %q, want limited", last)
	}
	// A different reader's address has its own count.
	rec := fwdReq(h, fwdProxyAddr, "bob", "/auth/me", func(r *http.Request) { r.Header.Set("X-Forwarded-For", "198.51.100.8") })
	if got := fwdUserOf(t, rec); got != "bob|signed_in" {
		t.Fatalf("another address was held by the first one's count: %q", got)
	}
}

func TestPasswordSignInIsUnaffectedByForwardAuthBeingOn(t *testing.T) {
	_, h := fwdServer(t, false)
	c := &testClient{t: t, h: h}
	rec := c.do("POST", "/auth/login", map[string]string{"username": "bob", "password": "supersecret"})
	if rec.Code != http.StatusOK {
		t.Fatalf("password sign-in with forward-auth on: %d %s", rec.Code, rec.Body)
	}
}

func TestWithForwardAuthOffTheStatusSaysNothingAndTheHeaderDoesNothing(t *testing.T) {
	srv := newTestServer(t)
	srv.TrustedProxy = true
	h := srv.Handler()
	admin := signupAdmin(t, h)
	addUser(t, h, admin, "bob")
	if rec := fwdReq(h, fwdProxyAddr, "bob", "/auth/me", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("the header signed somebody in with forward-auth off: %d %s", rec.Code, rec.Body)
	}
	rec := fwdReq(h, fwdProxyAddr, "", "/auth/status", nil)
	if !strings.Contains(rec.Body.String(), `"forward_auth":null`) {
		t.Fatalf("status with it off: %s", rec.Body)
	}
}
