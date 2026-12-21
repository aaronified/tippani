package httpapi

import (
	"testing"
)

// A SIGNED-IN READER WHOSE SESSION CANNOT BE READ IS NOT SIGNED OUT (#49).
//
// A journey under CPU throttling landed on the sign-in form with nobody having
// signed out. That was never reproduced, but the path that would produce it is
// plain: Sessions.Validate answered ErrInvalidSession for ANY failure of its read,
// requireAuth answered every such failure 401 "not logged in", and the app's boot
// takes a 401 from /auth/me as signed out. A read that failed under load therefore
// looked exactly like a cookie that had gone.
//
// The failure here is a real one on a real SQLite file: the sessions table is
// renamed out from under the server for the length of one request, so the read
// fails the way any read can, and is put back. What is asserted is what a client
// sees: 503 with the code the app's busy screen listens for, and the same cookie
// still good afterwards. A cookie the server does not know is still 401.
//
// THE MUTATION: drop the `!errors.Is(err, auth.ErrInvalidSession)` branch from
// requireAuth, or have Validate map every error to ErrInvalidSession again — red
// on the 503, "got 401".
func TestASessionThatCannotBeReadIsNotASignOut(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	c := signupAdmin(t, h)
	c.mustDo("GET", "/auth/me", nil, 200)

	if _, err := srv.Store.DB.Exec(`ALTER TABLE sessions RENAME TO sessions_away`); err != nil {
		t.Fatal(err)
	}
	rec := c.do("GET", "/auth/me", nil)
	if _, err := srv.Store.DB.Exec(`ALTER TABLE sessions_away RENAME TO sessions`); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 503 {
		t.Fatalf("a session that could not be read answered %d %s; want 503, not a sign-out", rec.Code, rec.Body)
	}
	if got := decode[map[string]any](t, rec)["code"]; got != "TIP-AUTH-003" {
		t.Fatalf("the refusal's code = %v; want TIP-AUTH-003, which the app's busy screen listens for", got)
	}

	// STILL SIGNED IN: the same cookie works the moment the database answers.
	c.mustDo("GET", "/auth/me", nil, 200)

	// AND A COOKIE THE SERVER DOES NOT KNOW IS STILL A SIGN-OUT.
	unknown := *c.cookie
	unknown.Value = "0000000000000000000000000000000000000000000000000000000000000000"
	stranger := &testClient{t: t, h: h, cookie: &unknown}
	stranger.mustDo("GET", "/auth/me", nil, 401)
}
