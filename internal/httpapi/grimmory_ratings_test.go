package httpapi

// RATINGS AND READING STATE BETWEEN THE SHELF AND GRIMMORY, as a reader uses them through the API (ADR-0956, ADR-0957): the
// reader's own book and audiobook ratings and the route that writes them, the rating a book inherits from Grimmory where there
// is none of the reader's own, Grimmory's read status taken onto the shelf by the three-way compare, and the push back, which
// is off until the reader turns it on and which stops, and switches itself off, when Grimmory does not take a write.
//
// WHAT IT KNOWS, declared because a test here may not know the code: PUT /books/{id}/ratings, PATCH and GET
// /integrations/grimmory, PUT /books/{id}/status, the book list row and detail with their `ratings`, the sync feed, and
// grimmoryfake (which records what is written to it and can enforce a scale or answer with a different value). Exceptions, each
// because no request can show the thing: none beyond the ones grimmory_integration_test.go declares.
//
// NOTHING HERE PROVES GRIMMORY DOES WHAT THE FAKE DOES. The write routes and their values were read from the published
// reference (ADR-0957), so these cases prove what this code does with those shapes.

import (
	"net/http"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

type ratingSideOut struct {
	Own       *int `json:"own"`
	Inherited *struct {
		Value  int    `json:"value"`
		Source string `json:"source"`
	} `json:"inherited"`
}

type ratingsOut struct {
	Book  ratingSideOut `json:"book"`
	Audio ratingSideOut `json:"audio"`
}

// ratedRow is a book's list row, as the phone reads it.
type ratedRow struct {
	ID            int64      `json:"id"`
	Title         string     `json:"title"`
	Status        string     `json:"status"`
	Progress      int        `json:"progress"`
	AudioStatus   string     `json:"audio_status"`
	AudioProgress int        `json:"audio_progress"`
	Ratings       ratingsOut `json:"ratings"`
}

type grimSettingsOut struct {
	RatingScale int    `json:"rating_scale"`
	RatingWords string `json:"rating_words"`
	Push        bool   `json:"push"`
	PushWords   string `json:"push_words"`
	LastMessage string `json:"last_message"`
	LastOutcome string `json:"last_outcome"`
}

// rows is every book's list row by title.
func (w *grimWorld) rows() map[string]ratedRow {
	w.t.Helper()
	list := decode[struct {
		Books []ratedRow `json:"books"`
	}](w.t, w.c.mustDo("GET", "/books", nil, http.StatusOK))
	out := map[string]ratedRow{}
	for _, b := range list.Books {
		out[b.Title] = b
	}
	return out
}

func (w *grimWorld) settings() grimSettingsOut {
	w.t.Helper()
	return decode[grimSettingsOut](w.t, w.c.mustDo("GET", "/integrations/grimmory", nil, http.StatusOK))
}

func (w *grimWorld) patch(body map[string]any) grimSettingsOut {
	w.t.Helper()
	return decode[grimSettingsOut](w.t, w.c.mustDo("PATCH", "/integrations/grimmory", body, http.StatusOK))
}

func (w *grimWorld) rate(id int64, body map[string]any) ratedRow {
	w.t.Helper()
	return decode[ratedRow](w.t, w.c.mustDo("PUT", "/books/"+itoa(id)+"/ratings", body, http.StatusOK))
}

func (w *grimWorld) setStatus(id int64, status string) {
	w.t.Helper()
	w.c.mustDo("PUT", "/books/"+itoa(id)+"/status", map[string]any{"status": status}, http.StatusOK)
}

func (w *grimWorld) addDracula() *grimmoryfake.Book {
	return w.fk.Add(grimmoryfake.Book{ID: 13, Title: "Dracula", Authors: []string{"Bram Stoker"}, PublishedDate: "1897-05-26", ISBN13: "9780141439846",
		Primary: &grimmoryfake.File{BookType: "AUDIOBOOK", Extension: "m4b", FileName: "dracula.m4b"}, DurationSeconds: 54000,
		PersonalRating: grimmoryfake.Rating(4), Rating: 3.9, ReadStatus: "UNREAD"})
}

func own(v int) *int { return &v }

func wantSide(t *testing.T, what string, got ratingSideOut, own *int, inherited int) {
	t.Helper()
	switch {
	case (own == nil) != (got.Own == nil) || (own != nil && *own != *got.Own):
		t.Fatalf("%s: own = %v, want %v", what, ptrStr(got.Own), ptrStr(own))
	case inherited == 0 && got.Inherited != nil:
		t.Fatalf("%s: inherited %+v, want none", what, *got.Inherited)
	case inherited != 0 && (got.Inherited == nil || got.Inherited.Value != inherited || got.Inherited.Source != "grimmory"):
		t.Fatalf("%s: inherited %+v, want %d from grimmory", what, got.Inherited, inherited)
	}
}

func ptrStr(p *int) string {
	if p == nil {
		return "null"
	}
	return itoa(int64(*p))
}

func TestRatingsMyOwnAreWrittenOnTheirOwnRouteAndAnAbsentKeepsANullClears(t *testing.T) {
	w := newGrimWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	id := w.rows()["Sapiens"].ID

	if r := w.rows()["Sapiens"].Ratings; r.Book.Own != nil || r.Audio.Own != nil || r.Book.Inherited != nil || r.Audio.Inherited != nil {
		t.Fatalf("a book nobody rated has ratings: %+v", r)
	}
	// Half stars, 0 to 10: 7 is three and a half stars.
	got := w.rate(id, map[string]any{"book": 7})
	wantSide(t, "book after 7", got.Ratings.Book, own(7), 0)
	wantSide(t, "audio untouched", got.Ratings.Audio, nil, 0)
	// A key that is absent keeps what is stored.
	got = w.rate(id, map[string]any{"audio": 9})
	wantSide(t, "book kept", got.Ratings.Book, own(7), 0)
	wantSide(t, "audio after 9", got.Ratings.Audio, own(9), 0)
	// null clears, and so does 0.
	got = w.rate(id, map[string]any{"book": nil})
	wantSide(t, "book cleared by null", got.Ratings.Book, nil, 0)
	wantSide(t, "audio kept", got.Ratings.Audio, own(9), 0)
	got = w.rate(id, map[string]any{"audio": 0})
	wantSide(t, "audio cleared by 0", got.Ratings.Audio, nil, 0)

	// The list row says what the detail says.
	w.rate(id, map[string]any{"book": 10, "audio": 1})
	row := w.rows()["Sapiens"].Ratings
	wantSide(t, "list book", row.Book, own(10), 0)
	wantSide(t, "list audio", row.Audio, own(1), 0)
	detail := decode[ratedRow](t, w.c.mustDo("GET", "/books/"+itoa(id), nil, http.StatusOK)).Ratings
	wantSide(t, "detail book", detail.Book, own(10), 0)
	wantSide(t, "detail audio", detail.Audio, own(1), 0)

	// Bad values are told in plain words and change nothing.
	for _, body := range []map[string]any{{"book": 11}, {"book": -1}, {"book": 4.5}, {"book": "5"}, {"audio": true}, {"audio": 100}} {
		rec := w.c.do("PUT", "/books/"+itoa(id)+"/ratings", body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "whole number of half stars from 0 to 10") {
			t.Fatalf("%v: %d %s", body, rec.Code, rec.Body)
		}
	}
	if rec := w.c.do("PUT", "/books/"+itoa(id)+"/ratings", map[string]any{}); rec.Code != http.StatusBadRequest {
		t.Fatalf("an empty body: %d %s", rec.Code, rec.Body)
	}
	if got := w.rows()["Sapiens"].Ratings; got.Book.Own == nil || *got.Book.Own != 10 {
		t.Fatalf("a refused write changed the rating: %+v", got)
	}
	// An ordinary save of the book never rewrites a rating.
	w.c.mustDo("PUT", "/books/"+itoa(id), map[string]any{"title": "Sapiens", "author": "Yuval Noah Harari"}, http.StatusOK)
	if got := w.rows()["Sapiens"].Ratings; got.Book.Own == nil || *got.Book.Own != 10 {
		t.Fatalf("a save of the book cleared its rating: %+v", got)
	}

	// Another reader's book is not there to rate.
	bob := addUser(t, w.srv.Handler(), w.c, "bob")
	if rec := bob.do("PUT", "/books/"+itoa(id)+"/ratings", map[string]any{"book": 3}); rec.Code != http.StatusNotFound {
		t.Fatalf("another reader rated my book: %d %s", rec.Code, rec.Body)
	}
	if got := w.rows()["Sapiens"].Ratings; got.Book.Own == nil || *got.Book.Own != 10 {
		t.Fatalf("another reader changed my rating: %+v", got)
	}
}

func TestRatingsGrimmorysIsInheritedWhereIHaveNoneAndNeverCopiedIn(t *testing.T) {
	w := newGrimWorld(t)
	fkDune := w.addDune() // an ebook and an audiobook; personal 8, public 4.3
	w.addSapiens()        // a PDF; rated by nobody
	w.addDracula()        // an audiobook only; personal 4, public 3.9
	w.connect()
	w.patch(map[string]any{"rating_scale": 0}) // a new connection counts out of 10; this test is about before it is said
	w.sync()
	rows := w.rows()
	dune, sap, dra := rows["Dune"], rows["Sapiens"], rows["Dracula"]

	// Until the reader says how many stars Grimmory counts to, NOTHING is inherited: the public rating the books carry (4.3 and
	// 3.9 here) is a provider rating, not the reader's (ADR-0963), and a whole number of an unknown range cannot be turned into
	// half stars.
	if s := w.settings(); s.RatingScale != 0 || !strings.Contains(s.RatingWords, "Nothing is taken from Grimmory as your rating") {
		t.Fatalf("the scale before it is said: %+v", s)
	}
	wantSide(t, "Dune book, before the scale", dune.Ratings.Book, nil, 0)
	wantSide(t, "Dune audio: a book held with a text file is rated as the book", dune.Ratings.Audio, nil, 0)
	wantSide(t, "Sapiens", sap.Ratings.Book, nil, 0)
	wantSide(t, "Dracula book", dra.Ratings.Book, nil, 0)
	wantSide(t, "Dracula audio, before the scale", dra.Ratings.Audio, nil, 0)

	cursor := fetchSyncPage(t, w.c, "", 0).Next
	// Out of 10: the reader's own Grimmory rating is the half-star number itself.
	if s := w.patch(map[string]any{"rating_scale": 10}); s.RatingScale != 10 || !strings.Contains(s.RatingWords, "out of 10") {
		t.Fatalf("after saying 10: %+v", s)
	}
	rows = w.rows()
	wantSide(t, "Dune out of 10", rows["Dune"].Ratings.Book, nil, 8)
	wantSide(t, "Dracula out of 10", rows["Dracula"].Ratings.Audio, nil, 4)
	// Saying it changes what every linked book inherits, so every one reaches the phone.
	page := fetchSyncPage(t, w.c, cursor, 0)
	heard := map[int64]ratingsOut{}
	for _, raw := range page.Rows["books"] {
		var row ratedRow
		mustUnmarshal(t, raw, &row)
		heard[row.ID] = row.Ratings
	}
	if r, ok := heard[dune.ID]; !ok {
		t.Fatalf("Dune did not reach the feed: %+v", page.Rows)
	} else {
		wantSide(t, "Dune in the feed", r.Book, nil, 8)
	}
	if _, ok := heard[dra.ID]; !ok {
		t.Fatalf("Dracula did not reach the feed: %+v", page.Rows)
	}
	// Out of 5: whole stars, so 4 is 8 half stars. (A value above the scale is held to the top of it.)
	w.patch(map[string]any{"rating_scale": 5})
	rows = w.rows()
	wantSide(t, "Dune out of 5", rows["Dune"].Ratings.Book, nil, 10)
	wantSide(t, "Dracula out of 5", rows["Dracula"].Ratings.Audio, nil, 8)

	// My own rating hides the inherited one, and is never overwritten by it; clearing it brings the inherited one back.
	got := w.rate(dune.ID, map[string]any{"book": 6})
	wantSide(t, "Dune with my own", got.Ratings.Book, own(6), 0)
	got = w.rate(dune.ID, map[string]any{"book": nil})
	wantSide(t, "Dune cleared", got.Ratings.Book, nil, 10)
	// It follows Grimmory until I rate it: a new rating there is a new inherited value here.
	w.fk.Set(fkDune.ID, func(b *grimmoryfake.Book) { b.PersonalRating = grimmoryfake.Rating(2) })
	w.sync()
	wantSide(t, "Dune after Grimmory changed", w.rows()["Dune"].Ratings.Book, nil, 4)
	// Never copied in: the stored own rating is still none.
	var stored int
	if err := w.srv.Store.DB.QueryRow(`SELECT rating_book FROM books WHERE id = ?`, dune.ID).Scan(&stored); err != nil || stored != 0 {
		t.Fatalf("an inherited rating was written as the reader's own: %d %v", stored, err)
	}

	// Bad settings are told in plain words.
	for _, body := range []map[string]any{{"rating_scale": 7}, {"rating_scale": -5}, {}} {
		if rec := w.c.do("PATCH", "/integrations/grimmory", body); rec.Code != http.StatusBadRequest {
			t.Fatalf("%v: %d %s", body, rec.Code, rec.Body)
		}
	}
}

func TestGrimmoryReadStateComesOntoTheShelfByTheThreeWayCompareAndNothingIsSentWhilePushIsOff(t *testing.T) {
	w := newGrimWorld(t)
	dune := w.addDune()
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.TextPercent = grimmoryfake.Percent(40) })
	dra := w.addDracula()
	w.fk.Set(dra.ID, func(b *grimmoryfake.Book) { b.ReadStatus, b.AudioPercent = "READING", grimmoryfake.Percent(25) })
	w.connect()
	job := w.sync()
	rows := w.rows()
	if d := rows["Dune"]; d.Status != "reading" || d.Progress != 40 || d.AudioStatus != "" {
		t.Fatalf("Dune: %+v", d)
	}
	// An audio-only Grimmory book gives its state to the audiobook side.
	if d := rows["Dracula"]; d.Status != "" || d.AudioStatus != "reading" || d.AudioProgress != 25 {
		t.Fatalf("Dracula: %+v", d)
	}
	if job.Counts["state_to_shelf"] != 2.0 || job.Counts["state_to_grimmory"] != 0.0 {
		t.Fatalf("counts: %v", job.Counts)
	}

	// Only Grimmory changes: it goes onto the shelf, and a finish is a finish.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "READ" })
	w.sync()
	if d := w.rows()["Dune"]; d.Status != "completed" || d.Progress != 100 {
		t.Fatalf("Dune after READ: %+v", d)
	}
	// Only the shelf changes, with pushing off: nothing is sent, and the shelf is left as it is, not put back.
	duneID := w.rows()["Dune"].ID
	w.setStatus(duneID, "")
	w.sync()
	w.sync()
	if d := w.rows()["Dune"]; d.Status != "" {
		t.Fatalf("a change on the shelf was undone by a sync: %+v", d)
	}
	// Both change: Grimmory wins, because it knows what was read.
	w.setStatus(duneID, "reading")
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "PAUSED" })
	w.sync()
	if d := w.rows()["Dune"]; d.Status != "paused" {
		t.Fatalf("both changed, Grimmory should win: %+v", d)
	}
	// A progress made in Grimmory while the status stays moves the shelf's percent.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus, b.TextPercent = "READING", grimmoryfake.Percent(55) })
	w.sync()
	if d := w.rows()["Dune"]; d.Status != "reading" || d.Progress != 55 {
		t.Fatalf("Dune reading at 55: %+v", d)
	}
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.TextPercent = grimmoryfake.Percent(70) })
	w.sync()
	if d := w.rows()["Dune"]; d.Progress != 70 {
		t.Fatalf("Grimmory's new percent was not taken: %+v", d)
	}

	// An answer that leaves the status out says nothing: it is not read as "not started".
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "" })
	job = w.sync()
	if d := w.rows()["Dune"]; d.Status != "reading" {
		t.Fatalf("a missing status was read as not started: %+v", d)
	}
	if strings.Contains(strings.Join(logOf(t, w.c, job.ID), "\n"), "not one of the words") {
		t.Fatal("a status that was simply absent was reported as an unknown word")
	}
	// A word that is not one of Grimmory's leaves the book alone and is named once in the log.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "MAYBE" })
	job = w.sync()
	if d := w.rows()["Dune"]; d.Status != "reading" {
		t.Fatalf("an unknown status changed the shelf: %+v", d)
	}
	if !strings.Contains(strings.Join(logOf(t, w.c, job.ID), "\n"), `"MAYBE"`) {
		t.Fatal("the unknown status was not named in the log")
	}
	// A finished book can only be started again or cleared: Grimmory's PAUSED does not undo it, and the sync still succeeds.
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "READ" })
	w.sync()
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus = "ABANDONED" })
	job = w.sync()
	if d := w.rows()["Dune"]; d.Status != "completed" {
		t.Fatalf("after READ then ABANDONED the finished book was changed: %+v", d)
	}
	if !strings.Contains(strings.Join(logOf(t, w.c, job.ID), "\n"), "is finished on your shelf") {
		t.Fatal("a refused move was not named in the log")
	}

	if n := w.fk.WriteCount(); n != 0 {
		t.Fatalf("%d writes reached Grimmory with pushing off: %+v", n, w.fk.Writes)
	}
	// The reads log kept step with the status (the one status machine ran).
	if reads := decode[struct {
		Reads []readRow `json:"reads"`
	}](t, w.c.mustDo("GET", "/books/"+itoa(duneID), nil, http.StatusOK)).Reads; len(reads) == 0 {
		t.Fatal("the read log has no read after the book was read")
	}
}

func TestGrimmoryPushSendsOnlyWhatTheReaderAllowedAndOnlyOnce(t *testing.T) {
	w := newGrimWorld(t)
	dune := w.addDune()
	w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus, b.PersonalRating = "UNREAD", nil })
	dra := w.addDracula()
	w.fk.Set(dra.ID, func(b *grimmoryfake.Book) { b.PersonalRating = nil })
	w.connect()
	w.patch(map[string]any{"rating_scale": 0}) // a new connection counts out of 10; this test is about before it is said
	w.sync()
	duneID, draID := w.rows()["Dune"].ID, w.rows()["Dracula"].ID
	w.rate(duneID, map[string]any{"book": 7})
	w.rate(draID, map[string]any{"audio": 9})
	w.setStatus(duneID, "completed")

	// Off: nothing leaves, whatever the shelf holds.
	if s := w.settings(); s.Push || !strings.Contains(s.PushWords, "Nothing is sent") {
		t.Fatalf("push by default: %+v", s)
	}
	w.sync()
	if n := w.fk.WriteCount(); n != 0 {
		t.Fatalf("%d writes with push off: %+v", n, w.fk.Writes)
	}
	// Turning it on writes nothing by itself.
	w.patch(map[string]any{"push": true})
	if n := w.fk.WriteCount(); n != 0 {
		t.Fatalf("turning push on wrote to Grimmory")
	}
	// On, but Grimmory's scale not said: the state goes, no rating does.
	job := w.sync()
	if job.Counts["state_to_grimmory"] != 1.0 || job.Counts["ratings_sent"] != 0.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	if n := w.fk.WriteCount(); n != 1 {
		t.Fatalf("writes: %+v", w.fk.Writes)
	}
	if lw := w.fk.LastWrite(); lw.Method != "POST" || lw.Path != "/api/v1/books/status" || lw.Body["status"] != "READ" {
		t.Fatalf("the state written: %+v", lw)
	}
	if st := w.settings(); !strings.Contains(st.PushWords, "ratings are not") {
		t.Fatalf("push words without a scale: %q", st.PushWords)
	}
	// Sent once: the same state is not sent at the next run.
	w.sync()
	if n := w.fk.WriteCount(); n != 1 {
		t.Fatalf("the state was sent again: %+v", w.fk.Writes)
	}

	// Out of 5: 7 half stars is three and a half, which rounds up to 4. An audio-only book is sent the audiobook rating.
	w.patch(map[string]any{"rating_scale": 5})
	job = w.sync()
	if job.Counts["ratings_sent"] != 2.0 {
		t.Fatalf("counts: %v", job.Counts)
	}
	byBook := map[int]int{}
	for _, wr := range w.fk.Writes[1:] {
		if wr.Path != "/api/v1/books/personal-rating" || wr.Method != "PUT" {
			t.Fatalf("an unexpected write: %+v", wr)
		}
		byBook[wr.Body["ids"].([]int)[0]] = wr.Body["rating"].(int)
	}
	if byBook[11] != 4 || byBook[13] != 5 {
		t.Fatalf("the ratings written (book id to stars): %v", byBook)
	}
	// What Grimmory holds now is what it was sent, and sending is not repeated.
	if r := w.rows()["Dune"].Ratings; r.Book.Own == nil || *r.Book.Own != 7 {
		t.Fatalf("my own rating changed: %+v", r)
	}
	w.sync()
	if n := w.fk.WriteCount(); n != 3 {
		t.Fatalf("a rating was sent again: %+v", w.fk.Writes)
	}
	// A rating that rounds to what Grimmory already holds is not sent (8 is also four stars).
	w.rate(duneID, map[string]any{"book": 8})
	w.sync()
	if n := w.fk.WriteCount(); n != 3 {
		t.Fatalf("a rating Grimmory already holds was sent: %+v", w.fk.Writes)
	}
	// A cleared rating is not sent: Grimmory has no way to say "no rating" here.
	w.rate(duneID, map[string]any{"book": nil})
	w.sync()
	if n := w.fk.WriteCount(); n != 3 {
		t.Fatalf("a cleared rating was written: %+v", w.fk.Writes)
	}

	// Saying the scale is 10 sends again, by the new scale: 9 half stars is 9.
	w.rate(duneID, map[string]any{"book": 9})
	w.patch(map[string]any{"rating_scale": 10})
	w.sync()
	last := w.fk.LastWrite()
	if last.Path != "/api/v1/books/personal-rating" || last.Body["rating"].(int) != 9 {
		t.Fatalf("after the scale changed: %+v (all: %+v)", last, w.fk.Writes)
	}
}

func TestGrimmoryPushStopsAndSwitchesItselfOffWhenGrimmoryDoesNotTakeAWrite(t *testing.T) {
	// A write Grimmory refuses (here a rating out of its range) stops the pushing at the first one, says why, and leaves the
	// sync itself succeeded and the reading state taken from Grimmory as usual.
	setup := func(t *testing.T) (*grimWorld, int64, int64) {
		w := newGrimWorld(t)
		dune := w.addDune()
		w.fk.Set(dune.ID, func(b *grimmoryfake.Book) { b.ReadStatus, b.PersonalRating = "UNREAD", nil })
		dra := w.addDracula()
		w.fk.Set(dra.ID, func(b *grimmoryfake.Book) { b.PersonalRating = nil })
		w.connect()
		w.sync()
		duneID, draID := w.rows()["Dune"].ID, w.rows()["Dracula"].ID
		w.rate(duneID, map[string]any{"book": 9})
		w.rate(draID, map[string]any{"audio": 9})
		w.patch(map[string]any{"push": true, "rating_scale": 10})
		return w, duneID, draID
	}
	off := func(t *testing.T, w *grimWorld, words string, writes int) {
		t.Helper()
		s := w.settings()
		if s.Push || s.LastOutcome != "ok" || !strings.Contains(s.LastMessage, words) {
			t.Fatalf("after the refused write: %+v (wanted %q in the message)", s, words)
		}
		if n := w.fk.WriteCount(); n != writes {
			t.Fatalf("%d writes, want %d (pushing stops at the first refusal): %+v", n, writes, w.fk.Writes)
		}
		// Switched off, so the next run sends nothing and does not try again.
		w.sync()
		if n := w.fk.WriteCount(); n != writes {
			t.Fatalf("a later run wrote again: %+v", w.fk.Writes)
		}
	}

	t.Run("a rating outside Grimmory's range is refused", func(t *testing.T) {
		w, _, _ := setup(t)
		w.fk.RatingScale = 5 // the reader said 10, Grimmory counts to 5
		w.sync()
		off(t, w, "did not take a rating", 1)
	})
	t.Run("an answer that holds another rating than the one sent", func(t *testing.T) {
		w, _, _ := setup(t)
		w.fk.RatingEcho = grimmoryfake.Rating(3)
		w.sync()
		off(t, w, "may count to a different number", 1)
	})
	t.Run("a status word that is not understood the same way", func(t *testing.T) {
		w, duneID, _ := setup(t)
		w.setStatus(duneID, "completed")
		w.fk.StatusEcho = "PAUSED"
		w.sync()
		off(t, w, "not being understood the same way", 1)
	})
	t.Run("an account that may not write", func(t *testing.T) {
		w, _, _ := setup(t)
		w.fk.RefuseWrites = true
		w.sync()
		off(t, w, "did not take a rating", 1)
	})
}

// The owner confirmed Grimmory counts its own rating out of 10 (9 December 2026), so a NEW connection starts there; one that
// already exists keeps whatever it has, and sending stays off until the reader switches it on.
func TestANewGrimmoryConnectionCountsOutOfTenAndAnOldOneKeepsItsScale(t *testing.T) {
	w := newGrimWorld(t)
	w.connect()
	s := w.settings()
	if s.RatingScale != 10 || !strings.Contains(s.RatingWords, "out of 10") || s.Push {
		t.Fatalf("a new connection: %+v", s)
	}
	w.patch(map[string]any{"rating_scale": 5})
	w.connect() // signing in again over the same connection
	if s := w.settings(); s.RatingScale != 5 {
		t.Fatalf("signing in again changed the scale the reader chose: %+v", s)
	}
	w.patch(map[string]any{"rating_scale": 0})
	w.connect()
	if s := w.settings(); s.RatingScale != 0 {
		t.Fatalf("signing in again put back a scale the reader had cleared: %+v", s)
	}
}
