package httpapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tippani/internal/grimmory/grimmoryfake"
	"tippani/internal/metadata"
)

// #243 (W-315): a reader's save beside a job that writes book after book.

// holdTheLock takes the database's write lock, as a job's long write does, and
// lets it go after d.
func holdTheLock(t *testing.T, srv *Server, d time.Duration) {
	t.Helper()
	tx, err := srv.Store.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	let := time.AfterFunc(d, func() { _ = tx.Rollback() })
	t.Cleanup(func() {
		if let.Stop() {
			_ = tx.Rollback()
		}
	})
}

func TestAJobStandsAsideWhileAReaderIsSaving(t *testing.T) {
	w := newGrimWorld(t)
	for i := range 20 {
		w.fk.Add(grimmoryfake.Book{ID: 100 + i, Title: fmt.Sprintf("Book %d", i), Authors: []string{"A. Writer"}, Primary: grimEpub("x")})
	}
	w.connect()

	// A save whose body has not all arrived: the request is in the server until
	// the rest of it does.
	body, send := io.Pipe()
	saved := make(chan *httptest.ResponseRecorder)
	go func() { saved <- w.c.doRaw("POST", "/people/ensure", body, "application/json") }()
	if _, err := io.WriteString(send, `{"kind":"author",`); err != nil {
		t.Fatal(err)
	}

	job := decode[struct {
		JobID int64 `json:"job_id"`
	}](t, w.c.do("POST", "/integrations/grimmory/sync", nil)).JobID
	// The sync request is itself done, so only the save is left to stand aside
	// for. Unhindered, these 20 books take well under this.
	time.Sleep(2500 * time.Millisecond)
	if n := w.bookCount(); n >= 10 {
		t.Errorf("the sync went on beside a save that was in hand: %d of 20 books in 2.5 s", n)
	}

	_, _ = io.WriteString(send, `"name":"Someone New"}`)
	_ = send.Close()
	if rec := <-saved; rec.Code != http.StatusOK {
		t.Fatalf("the save: %d %s", rec.Code, rec.Body)
	}
	if j := w.c.jobEnded(job); j.State != "succeeded" || w.bookCount() != 20 {
		t.Fatalf("the sync ended %s with %d books", j.State, w.bookCount())
	}
}

func TestAFetchOutlastsALockHeldPastOneWait(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	c.mustDo("PUT", "/people", map[string]any{"kind": "author", "name": "Ursula K. Le Guin"}, http.StatusOK)
	id := recordID(t, c, "Ursula K. Le Guin")
	// The lock is taken once the lookup has answered, so only the write meets it,
	// and held past the five seconds one try waits.
	srv.resolveAuthor = func(context.Context, string, []string) (metadata.AuthorResolution, error) {
		holdTheLock(t, srv, 6*time.Second)
		return metadata.AuthorResolution{Key: "OL2A", Bio: "An American author.",
			Links: map[string]string{"openlibrary": "https://openlibrary.org/authors/OL2A"}}, nil
	}
	rec := c.do("POST", "/people/id/"+itoa(id)+"/fetch", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("the fetch: %d %s", rec.Code, rec.Body)
	}
	if got := decode[struct {
		Person struct {
			Bio string `json:"bio"`
		} `json:"person"`
	}](t, rec); got.Person.Bio != "An American author." {
		t.Fatalf("what was looked up was not kept: %s", rec.Body)
	}
}

func TestASaveThatNeverGetsTheLockSaysTippaniIsBusy(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	holdTheLock(t, srv, 30*time.Second)
	rec := c.do("POST", "/people/ensure", map[string]any{"kind": "author", "name": "Someone"})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	got := decode[struct {
		Error string `json:"error"`
	}](t, rec)
	const said = "Tippani is busy saving other changes and could not finish this. Try again in a minute."
	if got.Error != said {
		t.Fatalf("the reader was told %q", got.Error)
	}
}

// The first request of a day also stamps that the bin was swept, and a reader's
// page must not stand behind a job for that.
func TestTheFirstPageOfADayDoesNotWaitForAWriter(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	if err := srv.Store.SetSetting(purgeStampKey, "2000-01-01"); err != nil {
		t.Fatal(err)
	}
	holdTheLock(t, srv, 30*time.Second)
	start := time.Now()
	c.mustDo("GET", "/people?kind=author", nil, http.StatusOK)
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("the page waited %v for the write lock", took)
	}
}
