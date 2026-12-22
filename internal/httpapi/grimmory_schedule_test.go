package httpapi

// THE GRIMMORY HALF OF THE CLOCK AND THE AUDIOBOOK THAT TWO SOURCES HOLD (ADR-0961, ADR-0962). It knows the addresses under
// /integrations/grimmory and /integrations/abs, the job list, the book rows (status and audio_status, as the shelf shows them)
// and the two fakes. It reads grimmory_connections.needs_login directly to set a sign-in as refused, because no request makes
// Grimmory refuse one.

import (
	"net/http"
	"testing"
	"time"

	"tippani/internal/abs/absfake"
	"tippani/internal/grimmory/grimmoryfake"
)

func TestTheOneClockQueuesAGrimmorySyncForEachConnectedReaderAndNeverTwoAtOnce(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	if st := decode[grimStatusOut](t, bob.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK)); st.Connected {
		t.Fatal("bob sees alice's connection")
	}

	stop := w.srv.StartSchedule(20 * time.Millisecond)
	deadline := time.Now().Add(20 * time.Second)
	for w.bookCount() == 0 {
		if time.Now().After(deadline) {
			stop()
			t.Fatal("the clock never synced Grimmory")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stop()
	// Stopped means stopped: let what is queued finish, then nothing more arrives.
	time.Sleep(200 * time.Millisecond)
	n := len(w.c.jobs("view=past&kind=grimmory.sync&limit=100").Jobs)
	time.Sleep(150 * time.Millisecond)
	if after := len(w.c.jobs("view=past&kind=grimmory.sync&limit=100").Jobs); after != n {
		t.Fatalf("the clock kept queueing after it was stopped: %d then %d", n, after)
	}
	for _, j := range w.c.jobs("view=past&kind=grimmory.sync&limit=100").Jobs {
		if j.State != "succeeded" {
			t.Fatalf("a scheduled sync ended %s: %s", j.State, j.Error)
		}
	}
	if w.bookCount() != 1 {
		t.Fatalf("books: %d", w.bookCount())
	}
	if got := len(bob.jobs("view=past&kind=grimmory.sync").Jobs); got != 0 {
		t.Fatalf("bob has %d Grimmory syncs", got)
	}
}

func TestTheClockSkipsAGrimmoryThatNeedsASignInOrHasNoLibraryOrWhileOffline(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	queued := func() int { return len(w.c.jobs("view=past&kind=grimmory.sync&limit=100").Jobs) }

	// Connected with no library chosen: nothing is queued.
	w.connectAs(w.c)
	w.srv.grimTick()
	time.Sleep(50 * time.Millisecond)
	if queued() != 0 {
		t.Fatal("a Grimmory with no library chosen was synced by the clock")
	}

	// A library chosen, but the sign-in was refused: nothing is queued either.
	w.c.mustDo("PUT", "/integrations/grimmory/libraries", map[string]any{"libraries": []string{"1"}}, http.StatusOK)
	if _, err := w.srv.Store.DB.Exec(`UPDATE grimmory_connections SET needs_login = 1`); err != nil {
		t.Fatal(err)
	}
	w.srv.grimTick()
	time.Sleep(50 * time.Millisecond)
	if queued() != 0 {
		t.Fatal("a Grimmory that needs a sign-in was synced by the clock")
	}
	if _, err := w.srv.Store.DB.Exec(`UPDATE grimmory_connections SET needs_login = 0`); err != nil {
		t.Fatal(err)
	}

	// Offline mode: nothing is queued and nothing reaches Grimmory.
	calls := len(w.fk.Calls)
	t.Setenv("TIPPANI_OFFLINE", "1")
	w.srv.grimTick()
	time.Sleep(50 * time.Millisecond)
	if queued() != 0 || len(w.fk.Calls) != calls {
		t.Fatalf("the clock reached Grimmory while offline: %d jobs, calls %v", queued(), w.fk.Calls[calls:])
	}

	// Online again, one tick queues one sync, and a second tick while it waits queues no second.
	t.Setenv("TIPPANI_OFFLINE", "")
	w.srv.grimTick()
	w.srv.grimTick()
	deadline := time.Now().Add(20 * time.Second)
	for queued() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("a tick queued no sync")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// bothSources is a world where one reader has Dracula in Audiobookshelf and in Grimmory (as an audiobook file only).
type bothSources struct {
	*grimWorld
	abs *absWorld
}

func newBothSources(t *testing.T) *bothSources {
	t.Helper()
	g := newGrimWorld(t)
	fk := absfake.New()
	t.Cleanup(fk.Close)
	fk.Password = absPassword
	a := &absWorld{t: t, srv: g.srv, fk: fk, c: g.c}
	fk.Add(absfake.Item{ID: "li-3", Title: "Dracula", Author: "Bram Stoker", Year: "1897", Duration: 54000})
	return &bothSources{grimWorld: g, abs: a}
}

func TestAudiobookshelfWinsAnAudiobookThatGrimmoryHoldsToo(t *testing.T) {
	b := newBothSources(t)
	// Audiobookshelf says 50 percent in; Grimmory says 25 percent and reading. They are the same book.
	b.abs.fk.SetProgress("li-3", 27000, false, time.Now().Add(-48*time.Hour).UnixMilli(), 0)
	dra := b.addDracula()
	b.fk.Set(dra.ID, func(bk *grimmoryfake.Book) { bk.ReadStatus, bk.AudioPercent = "READING", grimmoryfake.Percent(25) })

	b.abs.connect()
	b.abs.sync()
	b.connect()
	job := b.sync()

	rows := b.rows()
	if len(rows) != 1 {
		t.Fatalf("the two sources made %d books, not one: %v", len(rows), rows)
	}
	d := rows["Dracula"]
	if d.AudioStatus != "reading" || d.AudioProgress != 50 {
		t.Fatalf("Grimmory's 25 percent replaced Audiobookshelf's position: %+v", d)
	}
	if job.Counts["audio_left_to_abs"] != 1.0 || job.Counts["state_to_shelf"] != 0.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	// Grimmory moves on; Audiobookshelf's position stands. Run it twice: the base was not disturbed either.
	b.fk.Set(dra.ID, func(bk *grimmoryfake.Book) { bk.ReadStatus, bk.AudioPercent = "READ", grimmoryfake.Percent(100) })
	b.sync()
	b.sync()
	if d := b.rows()["Dracula"]; d.AudioStatus != "reading" || d.AudioProgress != 50 {
		t.Fatalf("Grimmory finishing the audiobook moved the shelf: %+v", d)
	}
	// The audiobook rating still inherits from the Grimmory audiobook edition (ADR-0956), and is not state.
	if got := b.rows()["Dracula"].Ratings.Audio; got.Inherited == nil {
		t.Fatalf("the audiobook rating no longer inherits: %+v", got)
	}
}

func TestWhenAudiobookshelfNoLongerHoldsTheAudiobookGrimmoryIsTheSourceAgain(t *testing.T) {
	b := newBothSources(t)
	b.abs.fk.SetProgress("li-3", 27000, false, time.Now().Add(-48*time.Hour).UnixMilli(), 0)
	dra := b.addDracula()
	b.fk.Set(dra.ID, func(bk *grimmoryfake.Book) { bk.ReadStatus, bk.AudioPercent = "READING", grimmoryfake.Percent(25) })
	b.abs.connect()
	b.abs.sync()
	b.connect()
	b.sync()

	// Audiobookshelf drops the item (another stays, as an empty library is an answer the client refuses): its edition is
	// marked missing, so it no longer holds the book.
	b.abs.fk.Add(absfake.Item{ID: "li-9", Title: "Walden", Author: "Henry David Thoreau", Year: "1854", Duration: 3600})
	b.abs.fk.Remove("li-3")
	b.abs.sync()
	b.fk.Set(dra.ID, func(bk *grimmoryfake.Book) { bk.ReadStatus, bk.AudioPercent = "PAUSED", grimmoryfake.Percent(60) })
	job := b.sync()
	if d := b.rows()["Dracula"]; d.AudioStatus != "paused" {
		t.Fatalf("with Audiobookshelf gone, Grimmory should be the source: %+v", d)
	}
	if job.Counts["audio_left_to_abs"] != 0.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
}
