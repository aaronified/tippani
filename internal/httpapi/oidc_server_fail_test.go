package httpapi

// The sign-on callback is reached by the browser navigating to it, so whatever
// it answers is the page the reader is left on. A failure inside the server used
// to answer JSON there (W-305). Each of the three is forced with a trigger that
// refuses the write, and each has to come back to the app with words.

import (
	"net/url"
	"testing"
)

func TestOIDCServerFailuresComeBackToTheAppInWords(t *testing.T) {
	const said = "single sign-on failed on the server; try again"
	refused := func(t *testing.T, srv *Server, on string) {
		t.Helper()
		if _, err := srv.Store.DB.Exec(`CREATE TRIGGER refuse BEFORE ` + on + ` BEGIN SELECT RAISE(ABORT, 'refused by the test'); END`); err != nil {
			t.Fatal(err)
		}
	}
	check := func(t *testing.T, got, page string) {
		t.Helper()
		loc, err := url.Parse(got)
		if err != nil {
			t.Fatal(err)
		}
		if loc.Path != page || loc.Query().Get("oidc_error") != said {
			t.Fatalf("redirected to %q, want %s with %q", got, page, said)
		}
	}

	t.Run("linking", func(t *testing.T) {
		srv := newTestServer(t)
		idp := withOIDC(t, srv)
		h := srv.Handler()
		alice := signupAdmin(t, h)
		refused(t, srv, "UPDATE OF oidc_subject ON users")
		loc, _ := signInWithOIDC(t, h, idp, "?link=1", alice.cookie)
		check(t, loc, "/profile")
	})

	t.Run("making the account", func(t *testing.T) {
		srv := newTestServer(t)
		idp := withOIDC(t, srv)
		srv.OIDCAutoCreate = true
		refused(t, srv, "INSERT ON users")
		loc, cookie := signInWithOIDC(t, srv.Handler(), idp, "", nil)
		if cookie != nil {
			t.Fatal("a session was made with no account")
		}
		check(t, loc, "/")
	})

	t.Run("making the session", func(t *testing.T) {
		srv := newTestServer(t)
		idp := withOIDC(t, srv)
		srv.OIDCAutoCreate = true
		refused(t, srv, "INSERT ON sessions")
		loc, cookie := signInWithOIDC(t, srv.Handler(), idp, "", nil)
		if cookie != nil {
			t.Fatal("a cookie was set for a session that was not stored")
		}
		check(t, loc, "/")
	})
}
