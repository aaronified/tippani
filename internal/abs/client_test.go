// WHAT THIS FILE KNOWS, declared because a test here may not know the code: the client is the observable unit (it is a
// library, not a screen), so these tests call it directly, and they know the routes and headers of ABS 2.37.2, because
// the fake server (absfake) answers on them. Everything is driven at a real HTTP server on a loopback port; nothing is
// mocked, so the client's real transport, gate and redirect rules are what run.
package abs_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"tippani/internal/abs"
	"tippani/internal/abs/absfake"
)

func newClient(fk *absfake.Server) *abs.Client {
	return abs.New(fk.URL, abs.NewHTTPClient(), nil)
}

func signedIn(t *testing.T, fk *absfake.Server) (*abs.Client, *[]abs.Tokens) {
	t.Helper()
	c := newClient(fk)
	var kept []abs.Tokens
	c.OnTokens = func(tk abs.Tokens) error { kept = append(kept, tk); return nil }
	if _, err := c.Login(context.Background(), "test", "1234"); err != nil {
		t.Fatalf("login: %v", err)
	}
	return c, &kept
}

func TestStatusRecognisesAnAudiobookshelfAndRefusesAnythingElse(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	st, err := newClient(fk).Status(context.Background())
	if err != nil || st.Version != "2.37.2" || !st.HasPassword() {
		t.Fatalf("status = %+v, %v", st, err)
	}
	fk.IsABS = false
	_, err = newClient(fk).Status(context.Background())
	if abs.KindOf(err) != abs.BadResponse {
		t.Fatalf("a server that is not Audiobookshelf: %v", err)
	}
}

func TestLoginKeepsTheTokenPairAndAWrongPasswordIsOneAttempt(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	c, kept := signedIn(t, fk)
	if len(*kept) != 1 || (*kept)[0].Access != "access-1" || (*kept)[0].Refresh != "refresh-1" || (*kept)[0].UserID != "u-test" {
		t.Fatalf("kept pair: %+v", *kept)
	}
	if c.Tokens().Access != "access-1" {
		t.Fatalf("held pair: %+v", c.Tokens())
	}

	bad := newClient(fk)
	_, err := bad.Login(context.Background(), "test", "wrong")
	if abs.KindOf(err) != abs.Unauthorised {
		t.Fatalf("wrong password: %v", err)
	}
	if fk.Logins != 2 {
		t.Fatalf("a failed login must be one request, not retried: %d logins in all", fk.Logins)
	}
}

func TestATooManyLoginsAnswerIsSaidPlainly(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	fk.LoginLimit = 0
	_, err := newClient(fk).Login(context.Background(), "test", "1234")
	if abs.KindOf(err) != abs.RateLimited {
		t.Fatalf("429: %v", err)
	}
}

func TestAnExpiredAccessTokenIsRefreshedOnceAndTheCallRepeated(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	fk.Add(absfake.Item{ID: "li-1", Title: "Sapiens", Author: "Yuval Noah Harari"})
	c, kept := signedIn(t, fk)

	fk.ExpireAccess = true
	libs, err := c.Libraries(context.Background())
	if err != nil || len(libs) != 2 || !libs[0].IsBooks() || libs[1].IsBooks() {
		t.Fatalf("libraries after a refresh: %+v, %v", libs, err)
	}
	if fk.Refreshes != 1 || len(*kept) != 2 || (*kept)[1].Refresh != "refresh-2" {
		t.Fatalf("refreshes %d, kept %+v", fk.Refreshes, *kept)
	}
	// The next call uses the new pair and refreshes nothing.
	if _, err := c.Items(context.Background(), "lib-1", 0, 10); err != nil {
		t.Fatal(err)
	}
	if fk.Refreshes != 1 {
		t.Fatalf("refreshed again: %d", fk.Refreshes)
	}
}

func TestRefreshTokensRotateSoCallsThatMeetAnExpiredTokenTogetherShareOneRefresh(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	c, _ := signedIn(t, fk)
	// Both calls hold the old access token when it stops working; a second refresh with the old refresh token would
	// be refused by the fake, as a real server refuses a spent one, and one of the calls would fail.
	fk.ExpireCurrent()
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := c.Libraries(context.Background())
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("one of two simultaneous calls failed: %v", err)
		}
	}
	if fk.Refreshes != 1 {
		t.Fatalf("refreshes = %d, want one shared", fk.Refreshes)
	}
}

func TestARefusedRefreshTokenMeansSignInAgain(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	c, _ := signedIn(t, fk)
	// Another sign-in elsewhere replaced the pair, so the one this client holds is spent.
	other := newClient(fk)
	if _, err := other.Login(context.Background(), "test", "1234"); err != nil {
		t.Fatal(err)
	}
	_, err := c.Libraries(context.Background())
	if abs.KindOf(err) != abs.Unauthorised {
		t.Fatalf("a spent pair: %v", err)
	}
}

func TestAFailureToKeepARotatedPairStopsTheCall(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	c, _ := signedIn(t, fk)
	c.OnTokens = func(abs.Tokens) error { return errors.New("disk full") }
	fk.ExpireAccess = true
	if _, err := c.Libraries(context.Background()); err == nil {
		t.Fatal("a pair that could not be kept must not be used as if it had been")
	}
}

func TestItemsArePagedAndReadForgivingly(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	for i := 0; i < 5; i++ {
		fk.Add(absfake.Item{ID: "li-" + string(rune('a'+i)), Title: "Book " + string(rune('A'+i)), Author: "An Author", Year: "2015", Series: "The Cycle #2"})
	}
	c, _ := signedIn(t, fk)
	var seen []string
	for page := 0; ; page++ {
		p, err := c.Items(context.Background(), "lib-1", page, 2)
		if err != nil {
			t.Fatal(err)
		}
		if p.Total != 5 {
			t.Fatalf("total = %d", p.Total)
		}
		for _, b := range p.Books {
			seen = append(seen, b.ID)
			if b.Series != "The Cycle" || b.SeriesIndex != 2 || b.Year != 2015 || b.LibraryID != "lib-1" {
				t.Fatalf("item read as %+v", b)
			}
		}
		if len(p.Books) == 0 || (page+1)*2 >= p.Total {
			break
		}
	}
	if len(seen) != 5 {
		t.Fatalf("paging saw %v", seen)
	}
}

func TestItemDetailCarriesTheDescriptionPublisherAndGenres(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	fk.Add(absfake.Item{ID: "li-1", Title: "Sapiens", Author: "Yuval Noah Harari", Description: " A brief history. ",
		Publisher: "Harvill Secker", Genres: []string{"History", "Science"}, Series: "Cycle #1"})
	c, _ := signedIn(t, fk)
	d, err := c.Item(context.Background(), "li-1")
	if err != nil || d.Description != "A brief history." || d.Publisher != "Harvill Secker" ||
		len(d.Genres) != 2 || d.Series != "Cycle" || d.SeriesIndex != 1 {
		t.Fatalf("detail = %+v, %v", d, err)
	}
}

func TestWritesThatAnswerABareOKAreNotErrors(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	fk.Add(absfake.Item{ID: "li-1", Title: "Sapiens", Author: "H"})
	c, _ := signedIn(t, fk)
	ctx := context.Background()
	yes, ct, dur := true, 1800.0, 3600.0
	if err := c.SetProgress(ctx, "li-1", abs.ProgressPatch{Finished: &yes}); err != nil {
		t.Fatalf("PATCH answered a bare OK: %v", err)
	}
	if p := fk.ProgressOf("li-1"); p == nil || !p.Finished {
		t.Fatalf("progress after PATCH: %+v", p)
	}
	no := false
	if err := c.SetProgress(ctx, "li-1", abs.ProgressPatch{Finished: &no, CurrentTime: &ct, Duration: &dur}); err != nil {
		t.Fatal(err)
	}
	last := fk.Patches[len(fk.Patches)-1]
	if last["progress"] != 0.5 || last["currentTime"] != 1800.0 {
		t.Fatalf("body sent: %v", last)
	}
	ps, err := c.MyProgress(ctx)
	if err != nil || len(ps) != 1 || ps[0].ID != "pr-li-1" || ps[0].Finished {
		t.Fatalf("my progress: %+v, %v", ps, err)
	}
	if err := c.ResetProgress(ctx, ps[0].ID); err != nil {
		t.Fatalf("DELETE answered a bare OK: %v", err)
	}
	if fk.ProgressOf("li-1") != nil {
		t.Fatal("progress survived its reset")
	}
}

func TestACoverComesBackAsBytesAndAMissingOneAsNothing(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	fk.Add(absfake.Item{ID: "li-1", Title: "A", Author: "B"})
	fk.Add(absfake.Item{ID: "li-2", Title: "C", Author: "D", NoCover: true})
	c, _ := signedIn(t, fk)
	if b, err := c.Cover(context.Background(), "li-1"); err != nil || len(b) < 512 {
		t.Fatalf("cover: %d bytes, %v", len(b), err)
	}
	if b, err := c.Cover(context.Background(), "li-2"); err != nil || b != nil {
		t.Fatalf("no cover: %d bytes, %v", len(b), err)
	}
}

func TestADownServerIsAServerFailureAndAnOfflineSwitchRefusesBeforeAnyCall(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	c, _ := signedIn(t, fk)
	fk.Down = true
	if _, err := c.Libraries(context.Background()); abs.KindOf(err) != abs.Server {
		t.Fatalf("503: %v", err)
	}
	fk.Down = false
	before := len(fk.Calls)
	t.Setenv("TIPPANI_OFFLINE", "1")
	_, err := c.Libraries(context.Background())
	if abs.KindOf(err) != abs.Offline {
		t.Fatalf("offline: %v", err)
	}
	if len(fk.Calls) != before {
		t.Fatal("a request left the machine while the offline switch was on")
	}
}

func TestARedirectIsNotFollowed(t *testing.T) {
	fk := absfake.New()
	defer fk.Close()
	// The address of a server that answers 302 to its own /status is what a http-to-https proxy looks like.
	redirecting := absfake.New()
	defer redirecting.Close()
	redirecting.Redirect = fk.URL
	_, err := newClient(redirecting).Status(context.Background())
	if abs.KindOf(err) != abs.BadResponse {
		t.Fatalf("a redirect: %v", err)
	}
	if fk.CallsTo("GET /status") != 0 {
		t.Fatal("the redirect was followed")
	}
}
