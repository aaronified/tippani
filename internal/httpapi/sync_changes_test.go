package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// GET /sync/changes, used the way the phone uses it (ADR-0950).
//
// THE PHONE IS THE TEST'S ONLY OBSERVER. `phone` below keeps what the app keeps —
// every row it was sent, by list and id — and applies each page the way the app
// will: rows are upserts, `deleted` removes, `reset` throws everything away and
// starts again. After every change a reader makes, the phone syncs, and what it
// then holds is compared, BYTE FOR BYTE, with what the six list endpoints answer.
// That one comparison is the contract: a change the feed failed to carry, a row it
// sent in a different shape, a deletion it never said, a row of somebody else's —
// each is a difference between the phone and the lists.
//
// WHAT THIS FILE KNOWS, AND WHY. The API is the surface a phone sees, so the routes
// and the JSON field names of the API are what a user of it knows, and those are
// used throughout. Three exceptions, each declared:
//
//   - The retention test makes a hundred days pass by moving the log's own clock
//     column (`sync_changes.changed_at`) back, through the database. Arranging the
//     world, not asserting on it: the assertion is what a phone is then told.
//   - The route sweep at the end reads server.go's route table, because "every
//     route that can delete a synced row has been thought about" is a claim about
//     the routes, and no request can enumerate them.
//   - Setup may write a review row directly, as trash_restore_test.go does, where
//     no route sets one without a quiz.

// syncKeys are the six lists a page carries, each under its list endpoint's key,
// with the route that list comes from and the kind a deletion names it by.
var syncKeys = []struct{ key, route, kind string }{
	{"books", "/books", "book"},
	{"movies", "/movies", "movie"},
	{"annotations", "/annotations", "annotation"},
	{"dialogues", "/dialogues", "dialogue"},
	{"utterances", "/quotes", "utterance"},
	{"boards", "/boards", "board"},
}

type syncPage struct {
	Rows    map[string][]json.RawMessage
	Deleted []syncDeletion
	Next    string
	More    bool
	Reset   bool
	Reason  string
}

func fetchSyncPage(t *testing.T, c *testClient, since string, limit int) syncPage {
	t.Helper()
	q := url.Values{}
	if since != "" {
		q.Set("since", since)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/sync/changes"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(c.mustDo("GET", path, nil, http.StatusOK).Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	p := syncPage{Rows: map[string][]json.RawMessage{}}
	for k, v := range raw {
		switch k {
		case "deleted":
			mustUnmarshal(t, v, &p.Deleted)
		case "next":
			mustUnmarshal(t, v, &p.Next)
		case "more":
			mustUnmarshal(t, v, &p.More)
		case "reset":
			mustUnmarshal(t, v, &p.Reset)
		case "reason":
			mustUnmarshal(t, v, &p.Reason)
		default:
			var rows []json.RawMessage
			mustUnmarshal(t, v, &rows)
			p.Rows[k] = rows
		}
	}
	return p
}

func mustUnmarshal(t *testing.T, b []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
}

func rowID(t *testing.T, raw json.RawMessage) int64 {
	t.Helper()
	var r struct {
		ID int64 `json:"id"`
	}
	mustUnmarshal(t, raw, &r)
	return r.ID
}

func compact(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, raw); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// phone is the app's mirror of the library.
type phone struct {
	t      *testing.T
	c      *testClient
	cursor string
	limit  int
	rows   map[string]map[int64]string
	resets int
	// what the last sync() brought, for the tests that care which rows moved
	got     map[string][]int64
	deleted []syncDeletion
}

func newPhone(t *testing.T, c *testClient, limit int) *phone {
	return &phone{t: t, c: c, limit: limit, rows: emptyMirror(), got: map[string][]int64{}}
}

func emptyMirror() map[string]map[int64]string {
	m := map[string]map[int64]string{}
	for _, k := range syncKeys {
		m[k.key] = map[int64]string{}
	}
	return m
}

// sync pages until the server says there is no more, applying each page as it
// comes, as the app does. It returns how many pages that took.
func (p *phone) sync() int {
	p.t.Helper()
	p.got = map[string][]int64{}
	p.deleted = nil
	pages := 0
	for {
		pages++
		if pages > 500 {
			p.t.Fatal("the feed never said it was done")
		}
		pg := fetchSyncPage(p.t, p.c, p.cursor, p.limit)
		if pg.Reset {
			p.resets++
			if pg.Reason == "" {
				p.t.Error("a reset gave no reason")
			}
			p.rows = emptyMirror()
			p.cursor = ""
			continue
		}
		p.apply(pg)
		if pg.Next == "" {
			p.t.Fatal("a page gave no cursor")
		}
		p.cursor = pg.Next
		if !pg.More {
			return pages
		}
	}
}

func (p *phone) apply(pg syncPage) {
	p.t.Helper()
	for _, k := range syncKeys {
		rows, ok := pg.Rows[k.key]
		if !ok {
			p.t.Fatalf("a page has no %q list: %v", k.key, pg.Rows)
		}
		for _, raw := range rows {
			id := rowID(p.t, raw)
			p.rows[k.key][id] = compact(p.t, raw)
			p.got[k.key] = append(p.got[k.key], id)
		}
	}
	for _, d := range pg.Deleted {
		found := false
		for _, k := range syncKeys {
			if k.kind == d.Kind {
				delete(p.rows[k.key], d.ID)
				found = true
			}
		}
		if !found {
			p.t.Fatalf("a deletion names a kind no list has: %+v", d)
		}
		p.deleted = append(p.deleted, d)
	}
}

// listsOf is what the six list endpoints say, in the phone's own shape.
func listsOf(t *testing.T, c *testClient) map[string]map[int64]string {
	t.Helper()
	out := emptyMirror()
	for _, k := range syncKeys {
		raw := map[string]json.RawMessage{}
		mustUnmarshal(t, c.mustDo("GET", k.route, nil, http.StatusOK).Body.Bytes(), &raw)
		var rows []json.RawMessage
		mustUnmarshal(t, raw[k.key], &rows)
		for _, r := range rows {
			out[k.key][rowID(t, r)] = compact(t, r)
		}
	}
	return out
}

// mustMatch fails unless the phone holds exactly what the lists say.
func (p *phone) mustMatch(step string) {
	p.t.Helper()
	want := listsOf(p.t, p.c)
	for _, k := range syncKeys {
		for id, w := range want[k.key] {
			got, ok := p.rows[k.key][id]
			switch {
			case !ok:
				p.t.Errorf("%s: the phone never got %s %d", step, k.key, id)
			case got != w:
				p.t.Errorf("%s: the phone's %s %d is stale or differs\nphone: %s\nlist:  %s", step, k.key, id, got, w)
			}
		}
		for id := range p.rows[k.key] {
			if _, ok := want[k.key][id]; !ok {
				p.t.Errorf("%s: the phone still holds %s %d, which the server no longer has", step, k.key, id)
			}
		}
	}
}

func (p *phone) wasDeleted(kind string, id int64) bool {
	for _, d := range p.deleted {
		if d.Kind == kind && d.ID == id {
			return true
		}
	}
	return false
}

func (p *phone) brought(key string, id int64) bool {
	for _, g := range p.got[key] {
		if g == id {
			return true
		}
	}
	return false
}

func tagIDByName(t *testing.T, c *testClient, name string) int64 {
	t.Helper()
	var got struct {
		Tags []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"tags"`
	}
	mustUnmarshal(t, c.mustDo("GET", "/tags", nil, 200).Body.Bytes(), &got)
	for _, tg := range got.Tags {
		if tg.Name == name {
			return tg.ID
		}
	}
	t.Fatalf("no tag %q in %+v", name, got.Tags)
	return 0
}

func trashIDOf(t *testing.T, rec []byte) int64 {
	t.Helper()
	var r struct {
		TrashID int64 `json:"trash_id"`
	}
	mustUnmarshal(t, rec, &r)
	if r.TrashID == 0 {
		t.Fatalf("no trash_id in %s", rec)
	}
	return r.TrashID
}

// A library built, edited, merged, binned, restored and pruned of tags, with the
// phone syncing by cursor after every step — and holding exactly what the lists
// say after each one. Paged at two rows a page throughout, so every step also
// crosses page boundaries.
func TestAPhoneThatSyncsByCursorHoldsExactlyWhatTheListsSay(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	ph := newPhone(t, c, 2)

	book := idOf(t, c.mustDo("POST", "/books", map[string]any{
		"title": "The Dispossessed", "author": "Ursula K. Le Guin", "genres": []string{"science fiction"},
	}, 201).Body.Bytes())
	ann := idOf(t, c.mustDo("POST", "/annotations", map[string]any{
		"book_id": book, "quote": "You cannot buy the revolution", "tags": []string{"politics"},
		"character": "Shevek",
	}, 201).Body.Bytes())
	ann2 := idOf(t, c.mustDo("POST", "/annotations", map[string]any{
		"book_id": book, "quote": "True journey is return",
	}, 201).Body.Bytes())
	film := idOf(t, c.mustDo("POST", "/movies", map[string]any{"title": "Casablanca"}, 201).Body.Bytes())
	line := idOf(t, c.mustDo("POST", "/dialogues", map[string]any{
		"movie_id": film, "quote": "Here's looking at you, kid", "character": "Rick", "actor": "Humphrey Bogart",
	}, 201).Body.Bytes())
	board := idOf(t, c.mustDo("POST", "/boards", map[string]any{"name": "Sayings"}, 201).Body.Bytes())
	q1 := idOf(t, c.mustDo("POST", "/quotes", map[string]any{
		"quote": "Waste not, want not", "board_id": board, "tags": []string{"politics"},
	}, 201).Body.Bytes())

	if pages := ph.sync(); pages < 3 {
		t.Errorf("a first sync of this library at two rows a page took %d page(s)", pages)
	}
	ph.mustMatch("first sync")
	// The same library in one page, with no `since` on it at all.
	whole := newPhone(t, c, 0)
	if pages := whole.sync(); pages != 1 {
		t.Errorf("a first sync at the default limit took %d pages", pages)
	}
	whole.mustMatch("first sync in one page")

	// A quote moved to another board changes both boards' counts. The quote brings
	// the board it went to; the one it left has to come by itself.
	shelf := idOf(t, c.mustDo("POST", "/boards", map[string]any{"name": "Shelf"}, 201).Body.Bytes())
	ph.sync()
	c.mustDo("PUT", "/quotes/"+itoa(q1), map[string]any{
		"quote": "Waste not, want not", "board_id": shelf, "tags": []string{"politics"},
	}, http.StatusOK)
	ph.sync()
	if !ph.brought("boards", board) {
		t.Errorf("the board a quote left was not resent with its new count: %v", ph.got)
	}
	ph.mustMatch("move a quote to another board")

	// Nothing changed: one empty page, and the cursor holds.
	before := ph.cursor
	ph.sync()
	for _, k := range syncKeys {
		if len(ph.got[k.key]) != 0 {
			t.Errorf("an idle sync brought %s %v", k.key, ph.got[k.key])
		}
	}
	if ph.cursor != before {
		t.Errorf("an idle sync moved the cursor from %q to %q", before, ph.cursor)
	}

	// An edit brings that row, and its book (whose noted_count it changes) — and
	// nothing else: the feed costs what changed.
	c.mustDo("PUT", "/annotations/"+itoa(ann), map[string]any{
		"quote": "You cannot buy the revolution", "note": "Odo", "tags": []string{"politics"}, "character": "Shevek",
	}, 200)
	ph.sync()
	if !ph.brought("annotations", ann) || !ph.brought("books", book) {
		t.Errorf("an edit did not bring the highlight and its book: %v", ph.got)
	}
	if len(ph.got["dialogues"])+len(ph.got["utterances"])+len(ph.got["movies"]) != 0 || ph.brought("annotations", ann2) {
		t.Errorf("an edit to one highlight brought rows it did not touch: %v", ph.got)
	}
	ph.mustMatch("edit a highlight")

	// A tag renamed changes every quote that wears it, of every kind.
	c.mustDo("PUT", "/tags/"+itoa(tagIDByName(t, c, "politics")),
		map[string]string{"name": "anarchy", "color": "blue", "style": "tape"}, 200)
	ph.sync()
	if !ph.brought("annotations", ann) || !ph.brought("utterances", q1) {
		t.Errorf("a renamed tag did not resend the quotes wearing it: %v", ph.got)
	}
	ph.mustMatch("rename a tag")

	// A read logged changes the book's read_count and last_read_at.
	read := idOf(t, c.mustDo("POST", "/books/"+itoa(book)+"/reads", map[string]any{
		"started_at": "2020", "finished_at": "2020-05", "outcome": "finished",
	}, 201).Body.Bytes())
	ph.sync()
	ph.mustMatch("log a read")
	c.mustDo("DELETE", "/reads/"+itoa(read), nil, http.StatusNoContent)
	ph.sync()
	ph.mustMatch("delete a read")

	// A review answered changes the quote row's review state.
	if _, err := srv.Store.DB.Exec(`INSERT INTO item_reviews (kind, item_id, stability, review_count, last_result, last_touched_at)
		VALUES ('screen', ?, 4.5, 2, 'got', '2026-07-01T00:00:00Z')`, line); err != nil {
		t.Fatal(err)
	}
	ph.sync()
	ph.mustMatch("a review answered")

	// A book's rename is repeated on every highlight row under it.
	c.mustDo("PUT", "/books/"+itoa(book), map[string]any{
		"title": "The Dispossessed: An Ambiguous Utopia", "author": "Ursula K. Le Guin",
		"genres": []string{"science fiction", "utopia"},
	}, 200)
	ph.sync()
	if !ph.brought("annotations", ann2) {
		t.Errorf("a renamed book did not resend its highlights, which repeat its title: %v", ph.got)
	}
	ph.mustMatch("rename a book")

	// A cast row added and deleted changes the film's lines' character chips.
	var cast struct {
		ID int64 `json:"id"`
	}
	mustUnmarshal(t, c.mustDo("POST", "/movies/"+itoa(film)+"/cast", map[string]any{
		"character": "Ilsa", "actor": "Ingrid Bergman",
	}, http.StatusCreated).Body.Bytes(), &cast)
	ph.sync()
	ph.mustMatch("add a cast row")
	c.mustDo("DELETE", "/cast/"+itoa(cast.ID), nil, http.StatusNoContent)
	ph.sync()
	ph.mustMatch("delete a cast row")
	// Rick's own row, the one his line's chip opens: deleting it changes the line.
	var rick int64
	for _, row := range castOf(t, c, "/movies/"+itoa(film)+"/cast").Cast {
		if row.Character == "Rick" {
			rick = row.ID
		}
	}
	if rick == 0 {
		t.Fatal("the film has no cast row for the line's character, so the step below tests nothing")
	}
	c.mustDo("DELETE", "/cast/"+itoa(rick), nil, http.StatusNoContent)
	ph.sync()
	if !ph.brought("dialogues", line) {
		t.Errorf("deleting the cast row a line's chip opens did not resend the line: %v", ph.got)
	}
	// The read that drew the line put Rick back on the cast and relinked the line
	// AFTER loading its speaker (cast_images.go adopts on read), so GET /dialogues
	// shows the line without a speaker once, too. The relink is a change to the
	// line, and the next sync carries it.
	ph.sync()
	ph.mustMatch("delete the line's own cast row")

	// A sticker's deletion clears it off the quote through a foreign key, which
	// is an update no handler writes.
	st := uploadSticker(t, c, "s.png", "star", pngMagic)
	c.mustDo("PUT", "/annotations/"+itoa(ann2), map[string]any{
		"quote": "True journey is return", "sticker_id": st.ID, "sticker_x": 0.5, "sticker_y": 0.5,
	}, 200)
	ph.sync()
	ph.mustMatch("seal a highlight")
	c.mustDo("DELETE", "/stickers/"+itoa(st.ID), nil, http.StatusOK)
	ph.sync()
	if !ph.brought("annotations", ann2) {
		t.Errorf("a deleted sticker did not resend the highlight it was on: %v", ph.got)
	}
	ph.mustMatch("delete a sticker")

	// A line deleted is a deletion, and its film's counts change.
	c.mustDo("DELETE", "/dialogues/"+itoa(line), nil, http.StatusOK)
	ph.sync()
	if !ph.wasDeleted("dialogue", line) || !ph.brought("movies", film) {
		t.Errorf("deleting a line: deleted %v, brought %v", ph.deleted, ph.got)
	}
	ph.mustMatch("delete a line")

	// A book deleted takes its highlights with it, and says so for each.
	binned := trashIDOf(t, c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK).Body.Bytes())
	ph.sync()
	for _, id := range []int64{ann, ann2} {
		if !ph.wasDeleted("annotation", id) {
			t.Errorf("highlight %d went with its book and the feed did not say so: %v", id, ph.deleted)
		}
	}
	if !ph.wasDeleted("book", book) {
		t.Errorf("the book's deletion was not sent: %v", ph.deleted)
	}
	ph.mustMatch("delete a book")

	// Restored from the bin, it is a change again — the same ids, whole.
	restore(t, c, binned, http.StatusOK)
	ph.sync()
	if !ph.brought("books", book) || !ph.brought("annotations", ann) || !ph.brought("annotations", ann2) {
		t.Errorf("a restore did not bring the book back whole: %v", ph.got)
	}
	ph.mustMatch("restore a book")

	// Two films merged: the one merged away is deleted, its lines move.
	film2 := idOf(t, c.mustDo("POST", "/movies", map[string]any{"title": "Casablanca (1942)"}, 201).Body.Bytes())
	line2 := idOf(t, c.mustDo("POST", "/dialogues", map[string]any{
		"movie_id": film2, "quote": "Round up the usual suspects",
	}, 201).Body.Bytes())
	ph.sync()
	c.mustDo("POST", "/movies/merge", map[string]any{"into": film, "from": []int64{film2}}, http.StatusOK)
	ph.sync()
	if !ph.wasDeleted("movie", film2) || !ph.brought("dialogues", line2) || !ph.brought("movies", film) {
		t.Errorf("a merge: deleted %v, brought %v", ph.deleted, ph.got)
	}
	ph.mustMatch("merge two films")

	// Two books merged, the same way.
	dupe := idOf(t, c.mustDo("POST", "/books", map[string]any{"title": "Dispossessed"}, 201).Body.Bytes())
	ann3 := idOf(t, c.mustDo("POST", "/annotations", map[string]any{"book_id": dupe, "quote": "Walls"}, 201).Body.Bytes())
	ph.sync()
	c.mustDo("POST", "/books/merge", map[string]any{"into": book, "from": []int64{dupe}}, http.StatusOK)
	ph.sync()
	if !ph.wasDeleted("book", dupe) || !ph.brought("annotations", ann3) {
		t.Errorf("a book merge: deleted %v, brought %v", ph.deleted, ph.got)
	}
	ph.mustMatch("merge two books")

	// Bulk deletes, every kind that has one.
	q2 := idOf(t, c.mustDo("POST", "/quotes", map[string]any{"quote": "A stitch in time", "board_id": board}, 201).Body.Bytes())
	ph.sync()
	c.mustDo("POST", "/quotes/bulk/delete", map[string]any{"ids": []int64{q1, q2}, "confirm": "delete 2 quotes"}, http.StatusOK)
	ph.sync()
	if !ph.wasDeleted("utterance", q1) || !ph.wasDeleted("utterance", q2) || !ph.brought("boards", board) {
		t.Errorf("a bulk quote delete: deleted %v, brought %v", ph.deleted, ph.got)
	}
	ph.mustMatch("bulk-delete quotes")
	c.mustDo("POST", "/annotations/bulk/delete", map[string]any{"ids": []int64{ann3}, "confirm": "delete 1 highlight"}, http.StatusOK)
	ph.sync()
	ph.mustMatch("bulk-delete highlights")
	c.mustDo("POST", "/dialogues/bulk/delete", map[string]any{"ids": []int64{line2}, "confirm": "delete 1 film line"}, http.StatusOK)
	ph.sync()
	ph.mustMatch("bulk-delete film lines")

	// A tag deleted leaves its quotes without it.
	c.mustDo("DELETE", "/tags/"+itoa(tagIDByName(t, c, "anarchy")), nil, http.StatusOK)
	ph.sync()
	if !ph.brought("annotations", ann) {
		t.Errorf("a deleted tag did not resend the highlight wearing it: %v", ph.got)
	}
	ph.mustMatch("delete a tag")

	// A board with quotes on it is deleted by moving them.
	other := idOf(t, c.mustDo("POST", "/boards", map[string]any{"name": "Elsewhere"}, 201).Body.Bytes())
	q3 := idOf(t, c.mustDo("POST", "/quotes", map[string]any{"quote": "Look before you leap", "board_id": board}, 201).Body.Bytes())
	ph.sync()
	c.mustDo("DELETE", "/boards/"+itoa(board), map[string]any{"move_to": other}, http.StatusNoContent)
	ph.sync()
	if !ph.wasDeleted("board", board) || !ph.brought("utterances", q3) || !ph.brought("boards", other) {
		t.Errorf("a board deleted: deleted %v, brought %v", ph.deleted, ph.got)
	}
	ph.mustMatch("delete a board")

	// The works' bulk deletes, and then the bin emptied: nothing comes back.
	c.mustDo("POST", "/movies/bulk/delete", map[string]any{"ids": []int64{film}, "confirm": "delete 1 title"}, http.StatusOK)
	c.mustDo("POST", "/books/bulk/delete", map[string]any{"ids": []int64{book}, "confirm": "delete 1 book"}, http.StatusOK)
	ph.sync()
	if !ph.wasDeleted("movie", film) || !ph.wasDeleted("book", book) || !ph.wasDeleted("annotation", ann) {
		t.Errorf("bulk-deleted works: %v", ph.deleted)
	}
	ph.mustMatch("bulk-delete works")
	c.mustDo("DELETE", "/trash", nil, http.StatusOK)
	ph.sync()
	ph.mustMatch("empty the bin")
	if ph.resets != 0 {
		t.Errorf("an ordinary library's sync was reset %d time(s)", ph.resets)
	}
}

// Thirty quotes saved in the same second, paged four at a time, while the reader
// edits one already sent, edits one not yet sent and deletes another: every quote
// reaches the phone exactly as it ends up, none twice in one state, and the one
// deleted does not linger.
func TestPagingHandsOutEveryRowWhileRowsShareASecondAndChangeMidway(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	var ids []int64
	for i := 0; i < 30; i++ {
		ids = append(ids, idOf(t, c.mustDo("POST", "/quotes", map[string]any{
			"quote": "Saying number " + strconv.Itoa(i),
		}, 201).Body.Bytes()))
	}
	ph := newPhone(t, c, 4)
	first := fetchSyncPage(t, c, "", 4)
	ph.apply(first)
	ph.cursor = first.Next
	if !first.More {
		t.Fatal("thirty quotes fit in a page of four")
	}
	sent := ph.got["utterances"]
	if len(sent) == 0 {
		t.Fatalf("the first page sent no quotes: %+v", first.Rows)
	}
	var unsent []int64
	for _, id := range ids {
		if !ph.brought("utterances", id) {
			unsent = append(unsent, id)
		}
	}
	c.mustDo("PUT", "/quotes/"+itoa(sent[0]), map[string]any{"quote": "Edited after it was sent"}, 200)
	c.mustDo("PUT", "/quotes/"+itoa(unsent[0]), map[string]any{"quote": "Edited before it was sent"}, 200)
	c.mustDo("DELETE", "/quotes/"+itoa(unsent[1]), nil, http.StatusOK)

	pages := 1 + ph.sync()
	ph.mustMatch("paging through a moving library")
	if pages < 8 {
		t.Errorf("thirty-odd rows at four a page took %d pages", pages)
	}
	if _, held := ph.rows["utterances"][unsent[1]]; held {
		t.Error("a quote deleted mid-way is still on the phone")
	}
}

// A highlight saved long ago and a book edited last week: paged one row at a time,
// the highlight's page carries its book too, so the phone never holds a quote
// whose work it has not been given.
func TestAQuotesPageBringsItsWork(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	book := idOf(t, c.mustDo("POST", "/books", map[string]any{"title": "Emma"}, 201).Body.Bytes())
	ann := idOf(t, c.mustDo("POST", "/annotations", map[string]any{"book_id": book, "quote": "Badly done, Emma!"}, 201).Body.Bytes())
	board := idOf(t, c.mustDo("POST", "/boards", map[string]any{"name": "Austen"}, 201).Body.Bytes())
	q := idOf(t, c.mustDo("POST", "/quotes", map[string]any{"quote": "Silly things do cease to be silly", "board_id": board}, 201).Body.Bytes())
	c.mustDo("PUT", "/books/"+itoa(book), map[string]any{"title": "Emma (1815)"}, 200)
	c.mustDo("PUT", "/boards/"+itoa(board), map[string]any{"name": "Jane Austen"}, http.StatusNoContent)

	since := ""
	for {
		pg := fetchSyncPage(t, c, since, 1)
		for _, raw := range pg.Rows["annotations"] {
			if rowID(t, raw) == ann && !containsID(t, pg.Rows["books"], book) {
				t.Errorf("the page carrying highlight %d did not carry its book", ann)
			}
		}
		for _, raw := range pg.Rows["utterances"] {
			if rowID(t, raw) == q && !containsID(t, pg.Rows["boards"], board) {
				t.Errorf("the page carrying quote %d did not carry its board", q)
			}
		}
		since = pg.Next
		if !pg.More {
			break
		}
	}
}

func containsID(t *testing.T, rows []json.RawMessage, id int64) bool {
	for _, r := range rows {
		if rowID(t, r) == id {
			return true
		}
	}
	return false
}

// Two readers. Bob's phone never hears of anything Alice owns — not her rows, not
// her deletions — and Alice's cursor in Bob's hands is a request to start again,
// never a window into her log.
func TestAnotherReadersSyncNeverMentionsMine(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")

	book := idOf(t, alice.mustDo("POST", "/books", map[string]any{"title": "Dune"}, 201).Body.Bytes())
	alice.mustDo("POST", "/annotations", map[string]any{"book_id": book, "quote": "Fear is the mind-killer"}, 201)
	alice.mustDo("POST", "/quotes", map[string]any{"quote": "Alice's own saying"}, 201)
	bobBook := idOf(t, bob.mustDo("POST", "/books", map[string]any{"title": "Emma"}, 201).Body.Bytes())

	ap := newPhone(t, alice, 0)
	bp := newPhone(t, bob, 0)
	ap.sync()
	bp.sync()
	bp.mustMatch("bob's first sync")
	for _, k := range syncKeys {
		for id := range bp.rows[k.key] {
			if k.key == "books" && id == bobBook {
				continue
			}
			if k.key == "boards" {
				continue // bob's own default board, which the lists also show him
			}
			t.Errorf("bob's phone holds %s %d", k.key, id)
		}
	}

	alice.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	bp.sync()
	if len(bp.deleted) != 0 {
		t.Errorf("alice's deletion reached bob's phone: %v", bp.deleted)
	}
	bp.mustMatch("after alice deletes")

	// Alice's cursor, presented by Bob.
	pg := fetchSyncPage(t, bob, ap.cursor, 0)
	if !pg.Reset {
		t.Fatalf("bob holding alice's cursor was answered with a page, not a reset: %+v", pg)
	}
	for k, rows := range pg.Rows {
		if len(rows) != 0 {
			t.Errorf("a reset carried %s: %s", k, rows)
		}
	}
	// Bob's own row by id is his; Alice's id in Bob's hands is a 404, not a 403.
	bob.mustDo("GET", "/books/"+itoa(bookOfAlice(t, alice)), nil, http.StatusNotFound)
}

func bookOfAlice(t *testing.T, alice *testClient) int64 {
	return idOf(t, alice.mustDo("POST", "/books", map[string]any{"title": "Alice's other book"}, 201).Body.Bytes())
}

// A phone that has been away longer than deletions are kept is told to start
// again — the server cannot say what it missed. A phone that was here more
// recently is not, and a new phone starting from nothing pages through without a
// reset however far the old deletions have been pruned.
func TestACursorOlderThanTheKeptDeletionsIsToldToStartAgain(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	for i := 0; i < 6; i++ {
		c.mustDo("POST", "/quotes", map[string]any{"quote": "Kept saying " + strconv.Itoa(i)}, 201)
	}
	gone := idOf(t, c.mustDo("POST", "/quotes", map[string]any{"quote": "Soon gone"}, 201).Body.Bytes())

	away := newPhone(t, c, 2)
	away.sync() // then the phone is put in a drawer

	c.mustDo("DELETE", "/quotes/"+itoa(gone), nil, http.StatusOK)
	recent := newPhone(t, c, 2)
	recent.sync()

	// A hundred days pass.
	if _, err := srv.Store.DB.Exec(`UPDATE sync_changes SET changed_at = datetime('now', '-100 days') WHERE deleted = 1`); err != nil {
		t.Fatal(err)
	}
	c.mustDo("POST", "/quotes", map[string]any{"quote": "Written after the hundred days"}, 201)

	// The recent phone syncs first; its sync is what prunes.
	recent.sync()
	if recent.resets != 0 {
		t.Errorf("a phone that saw the deletion was reset by its pruning")
	}
	recent.mustMatch("the recent phone")

	pg := fetchSyncPage(t, c, away.cursor, 2)
	if !pg.Reset {
		t.Fatalf("a phone that missed a pruned deletion was given a page, not a reset: %+v", pg)
	}
	away.sync()
	if away.resets != 1 {
		t.Errorf("the away phone was reset %d times, want once", away.resets)
	}
	away.mustMatch("the away phone after its reset")

	fresh := newPhone(t, c, 1)
	fresh.sync()
	if fresh.resets != 0 {
		t.Errorf("a new phone paging one row at a time was reset %d time(s) by deletions it never held", fresh.resets)
	}
	fresh.mustMatch("a new phone")
}

// A restore puts a different file under the server. Every cursor issued against
// the one it replaced is answered "reset", and after it the phone holds the
// restored library — without the book written after the backup.
func TestARestoredBackupSendsEveryPhoneBackToTheStart(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	admin.mustDo("POST", "/books", map[string]any{"title": "Original"}, 201)
	// The phone has synced before the backup is taken, so the backup carries this
	// reader's cursor state: the restore has to throw it away, not bring it back.
	ph := newPhone(t, admin, 0)
	ph.sync()
	backupNow(admin)
	admin.mustDo("POST", "/books", map[string]any{"title": "Extra"}, 201)
	ph.sync()

	safetyBackup(t, admin)
	admin.mustDo("POST", "/admin/restore", map[string]any{"password": testPw}, 200)
	fresh := &testClient{t: t, h: h}
	rec := fresh.do("POST", "/auth/login", map[string]string{"username": "alice", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("login after restore: %d %s", rec.Code, rec.Body)
	}
	fresh.cookie = cookieOf(t, rec)
	ph.c = fresh

	if pg := fetchSyncPage(t, fresh, ph.cursor, 0); !pg.Reset {
		t.Fatalf("a cursor from before the restore was given a page: %+v", pg)
	}
	ph.sync()
	ph.mustMatch("after the restore")
	for _, b := range ph.rows["books"] {
		if strings.Contains(b, `"Extra"`) {
			t.Errorf("the phone kept the book the restore took away: %s", b)
		}
	}
}

// An account deleted and brought back from the admin's bin is the same id with a
// new log; its old cursor is answered "reset".
func TestAnAccountBroughtBackFromTheBinStartsItsPhoneAgain(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	bob := addUser(t, h, admin, "bob")
	bob.mustDo("POST", "/books", map[string]any{"title": "Emma"}, 201)
	ph := newPhone(t, bob, 0)
	ph.sync()

	var users struct {
		Users []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"users"`
	}
	mustUnmarshal(t, admin.mustDo("GET", "/admin/users", nil, 200).Body.Bytes(), &users)
	var bobID int64
	for _, u := range users.Users {
		if u.Username == "bob" {
			bobID = u.ID
		}
	}
	binned := trashIDOf(t, admin.mustDo("DELETE", "/admin/users/"+itoa(bobID), nil, http.StatusOK).Body.Bytes())
	restore(t, admin, binned, http.StatusOK)

	back := &testClient{t: t, h: h}
	rec := back.do("POST", "/auth/login", map[string]string{"username": "bob", "password": "supersecret"})
	if rec.Code != 200 {
		t.Fatalf("bob signing in after his account came back: %d %s", rec.Code, rec.Body)
	}
	back.cookie = cookieOf(t, rec)
	if pg := fetchSyncPage(t, back, ph.cursor, 0); !pg.Reset {
		t.Fatalf("bob's cursor from before his account was deleted was given a page: %+v", pg)
	}
	ph.c = back
	ph.sync()
	ph.mustMatch("bob's account back")
}

// The handshake says the feed is here, both ways a client may ask; the feed's
// bounds are the list endpoints' bounds; and a cursor this server did not issue
// is refused rather than guessed at.
func TestTheSyncFeedIsAdvertisedAndBounded(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	var caps struct {
		Revision int      `json:"api_revision"`
		Sync     int      `json:"incremental_sync"`
		Features []string `json:"features"`
	}
	mustUnmarshal(t, c.mustDo("GET", "/capabilities", nil, 200).Body.Bytes(), &caps)
	if caps.Sync != 1 || caps.Revision < 20 {
		t.Errorf("capabilities: incremental_sync=%d api_revision=%d", caps.Sync, caps.Revision)
	}
	found := false
	for _, f := range caps.Features {
		found = found || f == "incremental-sync"
	}
	if !found {
		t.Errorf("features do not name incremental-sync: %v", caps.Features)
	}
	for _, bad := range []string{"limit=0", "limit=1001", "limit=x", "since=nonsense", "since=1.abc.-1.0", "since=2.abc.1.0"} {
		c.mustDo("GET", "/sync/changes?"+bad, nil, http.StatusBadRequest)
	}
	c.mustDo("GET", "/sync/changes?limit=1000", nil, http.StatusOK)
	(&testClient{t: t, h: srv.Handler()}).mustDo("GET", "/sync/changes", nil, http.StatusUnauthorized)

	// The lists still answer as they did: one key each, nothing of the feed's.
	for _, k := range syncKeys {
		raw := map[string]json.RawMessage{}
		mustUnmarshal(t, c.mustDo("GET", k.route, nil, http.StatusOK).Body.Bytes(), &raw)
		for key := range raw {
			if key != k.key && !(k.key == "boards" && key == "total") {
				t.Errorf("GET %s gained %q", k.route, key)
			}
		}
	}
}

// THE SWEEP. Every route that can delete, merge, replace or bring back a row is
// named here with what it does to the feed, so a new one cannot arrive unconsidered.
// "exercised" routes are pressed by a test in this file and the phone checked
// after; the rest say why the feed is not theirs to worry about. The change log is
// written by triggers (store.TestEverySyncedTableLogsItsChanges), so what this
// table guards is the judgement, not the plumbing: a route that reaches a synced
// row by some path nobody thought of is a route somebody now has to think about.
var syncRouteVerdicts = map[string]string{
	"DELETE /books/{id}":                               "exercised",
	"DELETE /movies/{id}":                              "exercised: as a bulk delete of one, and by a merge",
	"DELETE /annotations/{id}":                         "exercised: through bulk delete, the same delete per row",
	"DELETE /dialogues/{id}":                           "exercised",
	"DELETE /quotes/{id}":                              "exercised",
	"DELETE /boards/{id}":                              "exercised",
	"POST /books/bulk/delete":                          "exercised",
	"POST /movies/bulk/delete":                         "exercised",
	"POST /annotations/bulk/delete":                    "exercised",
	"POST /dialogues/bulk/delete":                      "exercised",
	"POST /quotes/bulk/delete":                         "exercised",
	"POST /books/merge":                                "exercised",
	"POST /movies/merge":                               "exercised",
	"POST /trash/{id}/restore":                         "exercised: a book, and an account",
	"DELETE /trash":                                    "exercised: purges bin entries, whose rows are already deleted",
	"DELETE /trash/{id}":                               "purges one bin entry, whose rows are already deleted",
	"DELETE /tags/{id}":                                "exercised",
	"POST /tags/merge":                                 "rewrites tag joins, which are a feeder table (the delete-a-tag step proves the join triggers)",
	"DELETE /reads/{id}":                               "exercised",
	"DELETE /cast/{id}":                                "exercised",
	"DELETE /stickers/{id}":                            "exercised: nulls sticker_id through a foreign key",
	"DELETE /admin/users/{id}":                         "exercised: the account's log goes with it, and its restore resets",
	"POST /admin/restore":                              "exercised: swaps the file, every cursor resets",
	"POST /admin/restore/upload":                       "the same swap as /admin/restore",
	"POST /admin/reset":                                "a new empty database: no state row survives, so every cursor resets",
	"DELETE /people/{id}":                              "nulls work_cast.actor_id and dialogues.actor_id, both rows with update triggers",
	"POST /people/merge":                               "rewrites people references held by work_cast and dialogues, which have update triggers",
	"DELETE /characters/{id}":                          "nulls work_cast.character_id, a feeder update",
	"DELETE /characters/{id}/works/{cast}":             "removes a cast row, the same trigger as DELETE /cast/{id}",
	"POST /characters/merge":                           "rewrites work_cast.character_id, a feeder update",
	"DELETE /cast/{id}/actor":                          "an update of a cast row's actor, a feeder update",
	"POST /metadata/reverify/apply":                    "writes provider fields into works with ordinary UPDATEs, which the works' own triggers log",
	"POST /admin/update/apply":                         "replaces the server binary, not the library",
	"POST /replace/apply":                              "rewrites quote text with ordinary UPDATEs, which the quote tables' own triggers log",
	"POST /auth/me/preferences/reset":                  "may change the credit separators that split a line's character chips: the one decoration ADR-0950 says the log cannot follow",
	"DELETE /people/id/{id}/aliases":                   "a person record's aliases; no list row shows them",
	"DELETE /characters/{id}/aliases":                  "a character record's aliases; no list row shows them",
	"DELETE /anthologies/{id}":                         "anthologies are not a synced kind",
	"DELETE /anthologies/{id}/entries/{kind}/{itemID}": "anthologies are not a synced kind; the quote itself is untouched",
	"DELETE /anthologies/{id}/sections/{sid}":          "anthologies are not a synced kind",
	"DELETE /anthologies/{id}/cover":                   "anthologies are not a synced kind",
	"DELETE /anthologies/{id}/poster":                  "anthologies are not a synced kind",
	"DELETE /import/staged":                            "the staging queue; nothing there is in the library yet",
	"DELETE /sources/{id}":                             "a work's source file record; no list row shows it",
	"DELETE /fonts/{id}":                               "a font, not library content",
	"DELETE /saved-words/{id}":                         "a saved dictionary word, kept in its own list the app reads whole (ADR-0970), not library content",
	"DELETE /bookmarks/{id}":                           "a bookmark, kept in its own list the app reads whole (ADR-0970), not library content",
	"DELETE /auth/oidc/link":                           "a sign-in link, not library content",
	"DELETE /auth/widget-key":                          "a widget key, not library content",
	"DELETE /auth/me/avatar":                           "the reader's avatar, not library content",
	"DELETE /koreader/devices/{id}/shelf/{book}":       "a book taken off a KOReader's shelf; the shelf is its own list, read through GET /koreader/devices/{id}/shelf, and no list row shows it (ADR-0972)",
	"DELETE /auth/devices/{id}":                        "a device token; the phone holding it can no longer ask",
	"DELETE /integrations/abs":                         "the Audiobookshelf connection; the linked books stay as they are",
	"DELETE /integrations/grimmory":                    "the Grimmory connection; the linked books and the file types they were given stay as they are",
	"DELETE /integrations/grimmory/database":           "the read-only database login kept on the Grimmory connection (and, with the administrator login given again, the database user); no book or quote changes",
	"DELETE /admin/models/speech/{id}":                 "speech model files, not library content",
	"DELETE /review/practice":                          "a practice round, not library content",
}

func TestEveryRouteThatCanDeleteIsAccountedForInTheSyncFeed(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(".", "server.go"))
	if err != nil {
		t.Fatal(err)
	}
	route := regexp.MustCompile(`mux\.Handle\("((?:DELETE|POST) [^"]+)"`)
	shape := regexp.MustCompile(`^DELETE |/(delete|merge|restore|reset|apply)(/|$)`)
	var found, undecided []string
	for _, m := range route.FindAllStringSubmatch(string(src), -1) {
		r := m[1]
		if !shape.MatchString(r) || strings.HasPrefix(r, "POST /auth/restore") {
			continue // the onboarding restore runs only on an empty server, with no reader to sync
		}
		found = append(found, r)
		if _, ok := syncRouteVerdicts[r]; !ok {
			undecided = append(undecided, r)
		}
	}
	if len(found) < 40 {
		t.Fatalf("the sweep found only %d routes; it has stopped seeing the route table: %v", len(found), found)
	}
	sort.Strings(undecided)
	if len(undecided) > 0 {
		t.Fatalf("these routes can delete or rewrite rows and say nothing about the sync feed: %v\n"+
			"add each to syncRouteVerdicts with what it does to GET /sync/changes", undecided)
	}
}
