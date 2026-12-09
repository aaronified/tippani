package grimmory

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"tippani/internal/abs"
	"tippani/internal/grimmory/grimmoryfake"
)

func ctx(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}

func start(t *testing.T) (*grimmoryfake.Server, *Client) {
	t.Helper()
	f := grimmoryfake.New()
	t.Cleanup(f.Close)
	return f, New(f.URL, abs.NewHTTPClient(), nil)
}

func signedIn(t *testing.T) (*grimmoryfake.Server, *Client) {
	t.Helper()
	f, c := start(t)
	if _, err := c.Login(ctx(t), "test", "1234"); err != nil {
		t.Fatal(err)
	}
	return f, c
}

func TestCheckSaysWhetherItIsAGrimmory(t *testing.T) {
	f, c := start(t)
	if err := c.Check(ctx(t)); err != nil {
		t.Fatalf("a Grimmory: %v", err)
	}
	f.IsGrimmory = false
	if err := c.Check(ctx(t)); KindOf(err) != BadResponse {
		t.Fatalf("some other program: %v, want BadResponse", err)
	}
	f.Down = true
	if err := c.Check(ctx(t)); KindOf(err) != Server {
		t.Fatalf("a server that is down: %v, want Server", err)
	}
}

func TestLoginKeepsThePairAndAWrongPasswordIsOneAttempt(t *testing.T) {
	f, c := start(t)
	var kept []Tokens
	c.OnTokens = func(tk Tokens) error { kept = append(kept, tk); return nil }
	if _, err := c.Login(ctx(t), "test", "nope"); KindOf(err) != Unauthorised {
		t.Fatalf("wrong password: %v, want Unauthorised", err)
	}
	if f.Logins != 1 {
		t.Fatalf("a wrong password made %d attempts, want exactly 1", f.Logins)
	}
	tk, err := c.Login(ctx(t), "test", "1234")
	if err != nil || tk.Access == "" || tk.Refresh == "" {
		t.Fatalf("login = %+v, %v", tk, err)
	}
	if len(kept) != 1 || kept[0].Refresh != tk.Refresh {
		t.Fatalf("the pair was not handed to OnTokens first: %+v", kept)
	}
}

func TestLoginReadsTheCommonSpellingsOfItsAnswer(t *testing.T) {
	for name, set := range map[string]func(*grimmoryfake.Server){
		"plain":   func(*grimmoryfake.Server) {},
		"wrapped": func(f *grimmoryfake.Server) { f.Wrap = true },
		"snake":   func(f *grimmoryfake.Server) { f.Snake = true },
		"both":    func(f *grimmoryfake.Server) { f.Wrap, f.Snake = true, true },
	} {
		t.Run(name, func(t *testing.T) {
			f, c := start(t)
			set(f)
			if _, err := c.Login(ctx(t), "test", "1234"); err != nil {
				t.Fatal(err)
			}
			if _, err := c.Libraries(ctx(t)); err != nil {
				t.Fatalf("a client signed in this way could not list: %v", err)
			}
		})
	}
}

func TestAnAnswerWithNoTokenIsABadResponseNotASignIn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"hello":"world"}`)) }))
	defer srv.Close()
	c := New(srv.URL, srv.Client(), nil)
	if _, err := c.Login(ctx(t), "a", "b"); KindOf(err) != BadResponse {
		t.Fatalf("got %v, want BadResponse", err)
	}
}

func TestAnExpiredAccessTokenIsRefreshedOnceAndTheCallRepeated(t *testing.T) {
	f, c := signedIn(t)
	var saved []Tokens
	c.OnTokens = func(tk Tokens) error { saved = append(saved, tk); return nil }
	f.ExpireCurrent()
	if _, err := c.Libraries(ctx(t)); err != nil {
		t.Fatal(err)
	}
	if f.Refreshes != 1 || len(saved) != 1 {
		t.Fatalf("refreshes = %d, saved = %d, want 1 and 1", f.Refreshes, len(saved))
	}
	if c.Tokens().Access != f.CurrentAccess() {
		t.Fatal("the client does not hold the new access token")
	}
}

func TestConcurrentCallsShareOneRefresh(t *testing.T) {
	f, c := signedIn(t)
	f.ExpireCurrent()
	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := c.Libraries(ctx(t))
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("a concurrent call failed: %v", err)
		}
	}
	if f.Refreshes != 1 {
		t.Fatalf("%d refreshes for six calls, want 1: a rotating token was spent twice", f.Refreshes)
	}
}

func TestASpentRefreshTokenMeansSignInAgain(t *testing.T) {
	f, c := signedIn(t)
	f.ExpireCurrent()
	// Another client spends the pair first.
	other := New(f.URL, abs.NewHTTPClient(), &Tokens{Access: "old", Refresh: c.Tokens().Refresh})
	if _, err := other.Libraries(ctx(t)); err != nil {
		t.Fatalf("the other client: %v", err)
	}
	if _, err := c.Libraries(ctx(t)); KindOf(err) != Unauthorised {
		t.Fatalf("got %v, want Unauthorised", err)
	}
}

func TestAKeepFailureEndsTheCall(t *testing.T) {
	f, c := signedIn(t)
	c.OnTokens = func(Tokens) error { return errors.New("disk full") }
	f.ExpireCurrent()
	if _, err := c.Libraries(ctx(t)); err == nil || !strings.Contains(err.Error(), "could not be kept") {
		t.Fatalf("got %v, want the keep failure", err)
	}
}

func TestBooksArePagedAndCarryTheirFormats(t *testing.T) {
	f, c := signedIn(t)
	for i := 0; i < 5; i++ {
		f.Add(grimmoryfake.Book{Title: "Book " + strconv.Itoa(i), Authors: []string{"An Author"},
			Primary: &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: "b.epub", SizeKB: 100}})
	}
	var got []Book
	for page := 0; ; page++ {
		p, err := c.Books(ctx(t), page, 2)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, p.Books...)
		if p.Last || len(p.Books) == 0 {
			break
		}
	}
	if len(got) != 5 {
		t.Fatalf("read %d books in pages of two, want 5", len(got))
	}
	if len(got[0].Files) != 1 || got[0].Files[0].Format != "epub" || got[0].Files[0].Extension != "epub" {
		t.Fatalf("files = %+v", got[0].Files)
	}
}

func TestAServerWithNoPageRouteIsReadAsOneList(t *testing.T) {
	f, c := signedIn(t)
	f.NoPaging = true
	for i := 0; i < 3; i++ {
		f.Add(grimmoryfake.Book{Title: "T" + strconv.Itoa(i)})
	}
	p, err := c.Books(ctx(t), 0, 2)
	if err != nil || len(p.Books) != 3 || !p.Last {
		t.Fatalf("page 0 = %d books, last %v, %v; want all 3 as the last page", len(p.Books), p.Last, err)
	}
	if p2, err := c.Books(ctx(t), 1, 2); err != nil || len(p2.Books) != 0 || !p2.Last {
		t.Fatalf("page 1 = %+v, %v; want nothing, last", p2, err)
	}
	if n := f.CallsTo("GET /api/v1/books/page"); n != 1 {
		t.Fatalf("the page route was asked %d times, want once and then remembered", n)
	}
}

func TestBookReadsEveryFieldTheSyncUses(t *testing.T) {
	f, c := signedIn(t)
	b := f.Add(grimmoryfake.Book{Title: " Dune ", Subtitle: "Book One", Authors: []string{"Frank Herbert", "Someone Else"}, Publisher: "Chilton",
		Description: "A desert.", ISBN13: "9780441013593", Language: "en", SeriesName: "Dune", SeriesNumber: 1, PublishedDate: "1965-08-01",
		PageCount: 412, Categories: []string{"Science fiction"}, Narrator: "Scott Brick", ReadStatus: "READING", PersonalRating: grimmoryfake.Rating(8),
		Rating: 4.3, DurationSeconds: 3600 * 21,
		Primary:      &grimmoryfake.File{BookType: "EPUB", Extension: "epub", FileName: "dune.epub"},
		Alternatives: []grimmoryfake.File{{BookType: "AUDIOBOOK", Extension: "m4b", FileName: "dune.m4b"}, {BookType: "EPUB", Extension: "epub"}},
		Shelves:      []string{"Favourites"}})
	got, err := c.Book(ctx(t), strconv.Itoa(b.ID))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Dune" || got.Author() != "Frank Herbert, Someone Else" || got.Year != 1965 || got.ISBN != "9780441013593" ||
		got.Series != "Dune" || got.SeriesIndex != 1 || got.Pages != 412 || got.Publisher != "Chilton" || got.Description != "A desert." ||
		got.Narrator != "Scott Brick" || got.ReadStatus != "READING" || !got.HasPersonalRating || got.PersonalRating != 8 || got.Rating != 4.3 ||
		got.DurationSeconds != 3600*21 || len(got.Genres) != 1 || len(got.Shelves) != 1 {
		t.Fatalf("book = %+v", got)
	}
	if len(got.Files) != 2 || got.Files[0].Format != "epub" || got.Files[1].Format != "audiobook" || got.Files[1].Extension != "m4b" || !got.HasAudio() {
		t.Fatalf("files = %+v (a format listed twice must be one)", got.Files)
	}
}

func TestAnUnratedBookHasNoRatingAndANullStatusIsEmpty(t *testing.T) {
	f, c := signedIn(t)
	f.Add(grimmoryfake.Book{ID: 7, Title: "Plain"})
	b, err := c.Book(ctx(t), "7")
	if err != nil {
		t.Fatal(err)
	}
	if b.HasPersonalRating || b.PersonalRating != 0 || b.ReadStatus != "" || len(b.Files) != 0 {
		t.Fatalf("book = %+v: a null rating is not a rating of 0", b)
	}
}

func TestPublishedDatesInTheirUsualWrittenForms(t *testing.T) {
	for _, c := range []struct {
		in   any
		want int
	}{{"2020-05-01", 2020}, {"1999", 1999}, {[]any{2001.0, 2.0, 3.0}, 2001}, {"", 0}, {nil, 0}, {"x", 0}} {
		if got := yearOf(c.in); got != c.want {
			t.Errorf("yearOf(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestAFileWithNoTypeIsNamedByItsExtension(t *testing.T) {
	b := bookFrom(map[string]any{"id": 1.0, "primaryFile": map[string]any{"fileName": "x.CBZ"}})
	if len(b.Files) != 1 || b.Files[0].Format != "cbz" || b.Files[0].Extension != "cbz" {
		t.Fatalf("files = %+v", b.Files)
	}
}

func TestCoverIsFetchedAndAMissingOneIsNil(t *testing.T) {
	f, c := signedIn(t)
	a := f.Add(grimmoryfake.Book{Title: "With"})
	n := f.Add(grimmoryfake.Book{Title: "Without", NoCover: true})
	ba, _ := c.Book(ctx(t), strconv.Itoa(a.ID))
	data, err := c.Cover(ctx(t), ba)
	if err != nil || len(data) == 0 {
		t.Fatalf("cover = %d bytes, %v", len(data), err)
	}
	bn, _ := c.Book(ctx(t), strconv.Itoa(n.ID))
	if data, err := c.Cover(ctx(t), bn); data != nil || err != nil {
		t.Fatalf("no cover = %v, %v; want nil, nil", data, err)
	}
}

func TestACoverAddressOnAnotherHostIsNeverCalled(t *testing.T) {
	var hit bool
	evil := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	defer evil.Close()
	_, c := signedIn(t)
	if _, err := c.Cover(ctx(t), Book{ID: "1", ThumbnailURL: evil.URL + "/steal"}); err != nil {
		t.Logf("cover: %v", err)
	}
	if hit {
		t.Fatal("a cover address on another host was fetched, with the reader's token")
	}
}

func TestNoRedirectIsFollowed(t *testing.T) {
	f, c := start(t)
	f.Redirect = "http://127.0.0.1:1"
	if err := c.Check(ctx(t)); KindOf(err) != BadResponse {
		t.Fatalf("got %v, want BadResponse for a redirect", err)
	}
}

func TestWordsAreShownForEveryKind(t *testing.T) {
	for k := Network; k <= Offline; k++ {
		if w := Words(&Error{Kind: k}); w == "" || w == Words(nil) {
			t.Errorf("kind %d has no words of its own: %q", k, w)
		}
	}
}

// A real Grimmory v3.5.1 answered the health check with exactly this, with no sign-in (the owner's own server, 9 December
// 2026), and answered a blank sign-in with the 400 below.
const realHealth = `{"data":{"status":"UP","message":"Application is running smoothly.","timestamp":"2026-12-09T21:56:56.888825963","version":"v3.5.1"},"message":"Pong","status":200,"timestamp":"2026-12-09T21:56:56.888840924"}`
const realValidation = `{"details":["username: Username must not be blank","password: Password must not be blank"],"message":"Validation error","status":400,"timestamp":"2026-12-09T21:57:02.844929389"}`

func serverAnswering(t *testing.T, status int, ctype, body string) *Client {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ctype)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	return New(ts.URL, abs.NewHTTPClient(), nil)
}

func TestCheckAcceptsTheRealHealthAnswerAndRefusesAWebPage(t *testing.T) {
	if err := serverAnswering(t, 200, "application/json", realHealth).Check(ctx(t)); err != nil {
		t.Fatalf("the answer a real Grimmory gave: %v", err)
	}
	// Grimmory answers 200 with its web page for a route it does not know; so can any single-page app.
	page := `<!doctype html><html><head><title>Grimmory</title></head><body></body></html>`
	if err := serverAnswering(t, 200, "text/html", page).Check(ctx(t)); KindOf(err) != BadResponse {
		t.Fatalf("a web page on the health route: %v, want BadResponse", err)
	}
	if err := serverAnswering(t, 200, "application/json", `{"data":{"status":"DOWN"}}`).Check(ctx(t)); KindOf(err) != BadResponse {
		t.Fatalf("a health check that says DOWN: %v, want BadResponse", err)
	}
}

func TestLoginSaysWhyAValidationErrorHappened(t *testing.T) {
	_, err := serverAnswering(t, 400, "application/json", realValidation).Login(ctx(t), "", "")
	if KindOf(err) != Rejected {
		t.Fatalf("a 400 that says why: %v, want Rejected", err)
	}
	words := Words(err)
	for _, want := range []string{"Validation error", "username: Username must not be blank", "password: Password must not be blank"} {
		if !strings.Contains(words, want) {
			t.Fatalf("the words %q leave out %q", words, want)
		}
	}
	// A 400 that says nothing stays a plain bad answer, with the status.
	if _, err := serverAnswering(t, 400, "text/plain", "bad").Login(ctx(t), "a", "b"); KindOf(err) != BadResponse {
		t.Fatalf("a bare 400: %v, want BadResponse", err)
	}
}

func TestTheFakeAnswersABlankSignInAsAGrimmoryDoes(t *testing.T) {
	_, c := start(t)
	_, err := c.Login(ctx(t), "", "")
	if KindOf(err) != Rejected || !strings.Contains(Words(err), "Username must not be blank") {
		t.Fatalf("blank sign-in against the fake: %v", err)
	}
}
