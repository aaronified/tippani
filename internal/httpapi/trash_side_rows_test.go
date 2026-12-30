package httpapi

// Undo gives back everything a delete took: what the ebook reader and the KOReader kept of a book,
// what Audiobookshelf and Grimmory said of it, the records of the people the delete's own cleanup
// removed, and nothing that was replaced or removed on purpose while the entry waited.
//
// WHAT THIS KNOWS: the routes and answer fields a client uses. Declared exceptions:
//
//   - The guard reads the SCHEMA and writes rows into the tables it finds. "Every table a delete
//     touches is carried" is a claim about tables that no request can enumerate, and it has to
//     fail when a migration adds one.
//   - A sticker is written into the database, and a record's number is read from it, where the
//     routes that would do it are not the thing under test.
//   - A portrait is looked for on disk: whether the FILE came back is what is asked.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"tippani/internal/grimmory/grimmoryfake"
)

func undoLast(t *testing.T, c *testClient) {
	t.Helper()
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)
}

type keptOfABook struct {
	Marks, Words, Shelf, Place, Koreader string
}

func TestUndoGivesBackWhatTheReaderAppAndTheKOReaderKeptOfABook(t *testing.T) {
	for _, how := range []string{"one book", "a selection"} {
		t.Run(how, func(t *testing.T) {
			w := koShelfWorld(t)
			c, book := w.alice, w.book
			kobo := koDeviceFor(t, w.srv, c, "Kobo")
			shelf := "/koreader/devices/" + itoa(koDeviceID(t, c, "Kobo"))
			c.mustDo("PUT", shelf+"/shelf/"+itoa(book), nil, http.StatusOK)
			doc := luaStylePartialMD5(w.data)
			kobo.mustDo("PUT", "/koreader/v1/books/"+doc+"/progress", map[string]any{"position": "p1", "percentage": 0.2}, http.StatusOK)
			c.mustDo("POST", "/bookmarks", map[string]any{"work_id": book, "location": "cfi-1", "label": "mark"}, http.StatusCreated)
			c.mustDo("POST", "/saved-words", map[string]any{"language": "en", "word": "warren", "work_id": book}, http.StatusCreated)
			c.mustDo("PUT", "/reading-progress/"+itoa(book), map[string]any{"format": "epub", "location": "cfi-9", "fraction": 0.3}, http.StatusOK)
			kept := func() keptOfABook {
				return keptOfABook{
					Marks:    c.mustDo("GET", "/bookmarks?work_id="+itoa(book), nil, http.StatusOK).Body.String(),
					Words:    c.mustDo("GET", "/saved-words", nil, http.StatusOK).Body.String(),
					Shelf:    c.mustDo("GET", shelf+"/shelf", nil, http.StatusOK).Body.String(),
					Place:    c.mustDo("GET", "/reading-progress/"+itoa(book)+"?format=EPUB", nil, http.StatusOK).Body.String(),
					Koreader: kobo.mustDo("GET", "/koreader/v1/books/"+doc+"/progress", nil, http.StatusOK).Body.String(),
				}
			}
			before := kept()
			if !strings.Contains(before.Koreader, `"book_id":`+itoa(book)) || !strings.Contains(before.Shelf, "Dust of Dreams") {
				t.Fatalf("setup: %+v", before)
			}

			if how == "one book" {
				c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
			} else {
				other := c.newBook("Other")
				c.putSource(sourceFields("book", other), "o.txt", []byte(prose))
				c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
				before = kept()
				c.mustDo("POST", "/books/bulk/delete",
					map[string]any{"ids": []int64{book, other}, "confirm": bulkDeletePhrase("book", 2)}, http.StatusOK)
			}
			undoLast(t, c)

			if after := kept(); after != before {
				t.Errorf("after Undo:\n%+v\nwas:\n%+v", after, before)
			}
		})
	}
}

// What was taken up again while the book waited is the reader's later word, and stays.
func TestUndoLeavesAWordSavedForAnotherBookWhereItIs(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	first, second := c.newBook("First"), c.newBook("Second")
	word := map[string]any{"language": "en", "word": "warren", "work_id": first}
	c.mustDo("POST", "/saved-words", word, http.StatusCreated)
	c.mustDo("DELETE", "/books/"+itoa(first), nil, http.StatusOK)
	word["work_id"] = second
	c.mustDo("POST", "/saved-words", word, http.StatusOK)
	undoLast(t, c)
	if got := c.mustDo("GET", "/saved-words", nil, http.StatusOK).Body.String(); !strings.Contains(got, `"work_id":`+itoa(second)) {
		t.Errorf("the word was taken back from the book it was saved for since: %s", got)
	}
}

func grimKept(w *grimWorld, id int64) (string, int) {
	w.t.Helper()
	b := decode[struct {
		Formats         []grimFormatOut `json:"formats"`
		ProviderRatings []providerOut   `json:"provider_ratings"`
		GrimmoryLimited []limitOut      `json:"grimmory_limited"`
	}](w.t, w.c.mustDo("GET", "/books/"+itoa(id), nil, http.StatusOK))
	return jsonText(w.t, b), w.status().Linked
}

func grimWithEverything(t *testing.T) (*grimWorld, int64) {
	w := newGrimWorld(t)
	w.republic()
	w.fk.Set(40, func(b *grimmoryfake.Book) { b.ProviderRatings = map[string]float64{"goodreads": 4.4} })
	w.connect()
	w.sync()
	id := w.idOf("The Republic")
	w.editBook(id, func(m map[string]any) { m["published_year"] = -380; m["published_circa"] = true })
	w.patch(map[string]any{"push_metadata": true})
	w.sync()
	wantLimit(t, "setup", w.detail(id).GrimmoryLimited, limitOut{"published_year", "range"})
	return w, id
}

func TestUndoGivesBackWhatGrimmorySaidOfABook(t *testing.T) {
	w, id := grimWithEverything(t)
	before, linked := grimKept(w, id)
	if linked != 1 || !strings.Contains(before, "goodreads") || !strings.Contains(before, "epub") {
		t.Fatalf("setup: %d %s", linked, before)
	}
	w.c.mustDo("DELETE", "/books/"+itoa(id), nil, http.StatusOK)
	w.sync()
	undoLast(t, w.c)
	if after, n := grimKept(w, id); after != before || n != linked {
		t.Errorf("after Undo, %d linked: %s\nwas %d: %s", n, after, linked, before)
	}
}

// Another server's book numbers mean nothing: what the old one said does not come back onto the book.
func TestUndoAfterConnectingAnotherGrimmoryBringsNothingOfTheOldOne(t *testing.T) {
	w, id := grimWithEverything(t)
	w.c.mustDo("DELETE", "/books/"+itoa(id), nil, http.StatusOK)
	other := grimmoryfake.New()
	t.Cleanup(other.Close)
	other.Password = grimPassword
	w.fk = other
	w.connectAs(w.c)
	undoLast(t, w.c)
	got, linked := grimKept(w, id)
	if linked != 0 || strings.Contains(got, "goodreads") || strings.Contains(got, "epub") || strings.Contains(got, "published_year") {
		t.Errorf("the old server's answers came back: %d linked, %s", linked, got)
	}
}

func TestUndoLinksABookToAudiobookshelfAgain(t *testing.T) {
	w := newABSWorld(t)
	w.addSapiens()
	w.connect()
	w.sync()
	linked := w.status().Linked
	w.c.mustDo("DELETE", "/books/"+itoa(w.books()["Sapiens"].ID), nil, http.StatusOK)
	undoLast(t, w.c)
	if got := w.status().Linked; got != linked || linked != 1 {
		t.Errorf("linked %d after Undo, was %d", got, linked)
	}
}

type savedPerson struct {
	Exists bool `json:"exists"`
	Person struct {
		ID        int64    `json:"id"`
		Bio       string   `json:"bio"`
		ImagePath string   `json:"image_path"`
		Aliases   []string `json:"aliases"`
	} `json:"person"`
}

// writePerson saves a record with a biography and a portrait, and answers what is shown of it.
func writePerson(t *testing.T, c *testClient, kind, name string) string {
	t.Helper()
	c.mustDo("PUT", "/people", map[string]any{"kind": kind, "name": name, "bio": "Wrote and played."}, http.StatusOK)
	p := decode[savedPerson](t, c.mustDo("GET", "/people?kind="+kind+"&name="+name, nil, http.StatusOK))
	uploadPictureTo(t, c, "/people/id/"+itoa(p.Person.ID)+"/portrait", pngMagic, http.StatusOK)
	return shownPerson(t, c, kind, name)
}

func shownPerson(t *testing.T, c *testClient, kind, name string) string {
	t.Helper()
	return c.mustDo("GET", "/people?kind="+kind+"&name="+name, nil, http.StatusOK).Body.String()
}

func TestUndoGivesBackThePeopleADeleteRemoved(t *testing.T) {
	cases := []struct {
		name, kind, person string
		make               func(c *testClient) string // the path that deletes it
	}{
		{"a book, its author", "author", "Herbert", func(c *testClient) string {
			return "/books/" + itoa(idOf(c.t, c.mustDo("POST", "/books",
				map[string]any{"title": "Dune", "author": "Herbert"}, http.StatusCreated).Body.Bytes()))
		}},
		{"a film, its actor", "actor", "Pacino", func(c *testClient) string {
			film := c.newScreen("Heat", "movie")
			c.newLine(film, "hello", map[string]any{"actor": "Pacino", "character": "Vincent"})
			c.mustDo("GET", "/movies/"+itoa(film)+"/cast", nil, http.StatusOK)
			return "/movies/" + itoa(film)
		}},
		{"a line, its actor", "actor", "Pacino", func(c *testClient) string {
			film := c.newScreen("Heat", "movie")
			return "/dialogues/" + itoa(c.newLine(film, "hello", map[string]any{"actor": "Pacino"}))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(t)
			c := signupAdmin(t, srv.Handler())
			path := tc.make(c)
			before := writePerson(t, c, tc.kind, tc.person)
			image := decodeText[savedPerson](t, before).Person.ImagePath

			c.mustDo("DELETE", path, nil, http.StatusOK)
			if gone := decodeText[savedPerson](t, shownPerson(t, c, tc.kind, tc.person)); gone.Exists {
				t.Fatalf("setup: the delete did not remove the record")
			}
			undoLast(t, c)

			if after := shownPerson(t, c, tc.kind, tc.person); after != before {
				t.Errorf("after Undo:\n%s\nwas:\n%s", after, before)
			}
			if _, err := os.Stat(filepath.Join(srv.coversDir(), image)); err != nil {
				t.Errorf("the portrait did not come back: %v", err)
			}
		})
	}
}

// Both entries hold the one portrait, and throwing one away must not take it from the other.
func TestEmptyingOneEntryLeavesAPortraitAnotherStillHolds(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	book := func(title string) int64 {
		return idOf(t, c.mustDo("POST", "/books", map[string]any{"title": title, "author": "Herbert"}, http.StatusCreated).Body.Bytes())
	}
	first, second := book("Dune"), book("Messiah")
	image := decodeText[savedPerson](t, writePerson(t, c, "author", "Herbert")).Person.ImagePath
	c.mustDo("DELETE", "/books/"+itoa(first), nil, http.StatusOK)
	older := binOf(t, c).Trash[0].ID
	c.mustDo("DELETE", "/books/"+itoa(second), nil, http.StatusOK)
	c.mustDo("DELETE", "/trash/"+itoa(older), nil, http.StatusOK)
	undoLast(t, c)
	if _, err := os.Stat(filepath.Join(srv.coversDir(), image)); err != nil {
		t.Errorf("the portrait did not come back: %v", err)
	}
}

// A record made again under the same name while the work waited takes back what it lacks, and keeps
// what it was given.
func TestUndoFillsARecordMadeAgainSince(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := idOf(t, c.mustDo("POST", "/books", map[string]any{"title": "Dune", "author": "Herbert"}, http.StatusCreated).Body.Bytes())
	writePerson(t, c, "author", "Herbert")
	c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
	c.mustDo("POST", "/books", map[string]any{"title": "Messiah", "author": "Herbert"}, http.StatusCreated)
	undoLast(t, c)
	if got := decodeText[savedPerson](t, shownPerson(t, c, "author", "Herbert")); got.Person.Bio != "Wrote and played." || got.Person.ImagePath == "" {
		t.Errorf("the record made since has not taken back the biography and portrait: %+v", got)
	}
}

// The cleanup unlinks the other works that cast a person who had lines only in the deleted one.
func TestUndoLinksAnotherWorksCastToTheReturnedPerson(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	heat, serpico := c.newScreen("Heat", "movie"), c.newScreen("Serpico", "movie")
	line := c.newLine(heat, "hello", map[string]any{"actor": "Pacino"})
	c.mustDo("POST", "/movies/"+itoa(serpico)+"/cast", map[string]any{"character": "Frank", "actor": "Pacino"}, http.StatusCreated)
	writePerson(t, c, "actor", "Pacino")
	cast := func() string {
		return c.mustDo("GET", "/movies/"+itoa(serpico)+"/cast", nil, http.StatusOK).Body.String()
	}
	before := cast()
	c.mustDo("DELETE", "/dialogues/"+itoa(line), nil, http.StatusOK)
	if cast() == before {
		t.Fatalf("setup: the delete left the other film's cast linked: %s", before)
	}
	undoLast(t, c)
	if after := cast(); after != before {
		t.Errorf("after Undo:\n%s\nwas:\n%s", after, before)
	}
}

// What a quote or a cast row points at can be removed while it waits. Undo still brings it back.
func TestUndoAfterWhatItPointedAtWasRemoved(t *testing.T) {
	t.Run("a character record", func(t *testing.T) {
		srv := newTestServer(t)
		c := signupAdmin(t, srv.Handler())
		film := c.newScreen("Heat", "movie")
		// A cast row with no line under it: nothing but the restore can write it again.
		c.mustDo("POST", "/movies/"+itoa(film)+"/cast", map[string]any{"character": "Vincent", "actor": "Pacino"}, http.StatusCreated)
		var character string
		if err := srv.Store.DB.QueryRow(`SELECT character_id FROM work_cast`).Scan(&character); err != nil {
			t.Fatal(err)
		}
		c.mustDo("DELETE", "/movies/"+itoa(film), nil, http.StatusOK)
		c.mustDo("DELETE", "/characters/"+character, nil, http.StatusOK)
		restore(t, c, filmEntry(t, c), http.StatusOK)
		if got := c.mustDo("GET", "/movies/"+itoa(film)+"/cast", nil, http.StatusOK).Body.String(); !strings.Contains(got, "Vincent") {
			t.Errorf("the cast row did not come back without its character record: %s", got)
		}
	})
	t.Run("a sticker", func(t *testing.T) {
		srv := newTestServer(t)
		c := signupAdmin(t, srv.Handler())
		id := newUtterance(t, c, map[string]any{"quote": "loose"}).ID
		if _, err := srv.Store.DB.Exec(`INSERT INTO stickers (id, user_id, path) VALUES (5, 1, 'x'); UPDATE utterances SET sticker_id = 5`); err != nil {
			t.Fatal(err)
		}
		c.mustDo("DELETE", "/quotes/"+itoa(id), nil, http.StatusOK)
		// Another sticker takes the number: the quote must not wear it.
		if _, err := srv.Store.DB.Exec(`DELETE FROM stickers; INSERT INTO stickers (id, user_id, path) VALUES (5, 1, 'another')`); err != nil {
			t.Fatal(err)
		}
		undoLast(t, c)
		var n int
		if err := srv.Store.DB.QueryRow(`SELECT count(*) FROM utterances WHERE sticker_id IS NULL`).Scan(&n); err != nil || n != 1 {
			t.Errorf("the quote came back wearing a sticker that was not its own: %d %v", n, err)
		}
	})
	t.Run("a board", func(t *testing.T) {
		c := signupAdmin(t, newTestServer(t).Handler())
		board := idOf(t, c.mustDo("POST", "/boards", map[string]any{"name": "Sayings"}, http.StatusCreated).Body.Bytes())
		id := newUtterance(t, c, map[string]any{"quote": "loose", "board_id": board}).ID
		c.mustDo("DELETE", "/quotes/"+itoa(id), nil, http.StatusOK)
		c.mustDo("DELETE", "/boards/"+itoa(board), nil, http.StatusNoContent)
		undoLast(t, c)
		if got := c.mustDo("GET", "/quotes", nil, http.StatusOK).Body.String(); !strings.Contains(got, "loose") {
			t.Errorf("the quote did not come back: %s", got)
		}
	})
	t.Run("a place already taken", func(t *testing.T) {
		srv := newTestServer(t)
		c := signupAdmin(t, srv.Handler())
		book := c.newBook("First")
		c.mustDo("POST", "/bookmarks", map[string]any{"work_id": book, "location": "l"}, http.StatusCreated)
		c.mustDo("DELETE", "/books/"+itoa(book), nil, http.StatusOK)
		// No request can write a mark on a binned book; a row that finds its key taken must
		// still cost the reader nothing but itself.
		if _, err := srv.Store.DB.Exec(`PRAGMA foreign_keys = OFF; INSERT INTO bookmarks (user_id, work_id, location) VALUES (1, ?, 'l'); PRAGMA foreign_keys = ON`, book); err != nil {
			t.Fatal(err)
		}
		undoLast(t, c)
		c.mustDo("GET", "/books/"+itoa(book), nil, http.StatusOK)
	})
	t.Run("a read logged elsewhere has taken its number", func(t *testing.T) {
		c := signupAdmin(t, newTestServer(t).Handler())
		first, second := c.newBook("First"), c.newBook("Second")
		read := map[string]any{"finished_at": "2025-01-02", "outcome": "finished"}
		c.mustDo("POST", "/books/"+itoa(first)+"/reads", read, http.StatusCreated)
		c.mustDo("DELETE", "/books/"+itoa(first), nil, http.StatusOK)
		c.mustDo("POST", "/books/"+itoa(second)+"/reads", read, http.StatusCreated)
		undoLast(t, c)
		if got := c.mustDo("GET", "/books/"+itoa(first), nil, http.StatusOK).Body.String(); !strings.Contains(got, "2025-01-02") {
			t.Errorf("the read did not come back: %s", got)
		}
	})
}

// filmEntry is the bin entry of the deleted film, which need not be the newest.
func filmEntry(t *testing.T, c *testClient) int64 {
	t.Helper()
	for _, e := range binOf(t, c).Trash {
		if e.Kind == "movie" {
			return e.ID
		}
	}
	t.Fatal("no film in the bin")
	return 0
}

func TestUndoOfAQuoteWhoseWorkIsGoneSaysWhatToRestoreFirst(t *testing.T) {
	for _, work := range []string{"books", "movies"} {
		t.Run(work, func(t *testing.T) {
			c := signupAdmin(t, newTestServer(t).Handler())
			var id, line int64
			path := "/annotations/"
			if work == "books" {
				id = c.newBook("Dune")
				line = c.newHighlight(id, "fear is the mind-killer")
			} else {
				id, path = c.newScreen("Dune", "movie"), "/dialogues/"
				line = c.newLine(id, "fear is the mind-killer", nil)
			}
			c.mustDo("DELETE", path+itoa(line), nil, http.StatusOK)
			quote := binOf(t, c).Trash[0].ID
			c.mustDo("DELETE", "/"+work+"/"+itoa(id), nil, http.StatusOK)
			said := func() string {
				return c.mustDo("POST", "/trash/"+itoa(quote)+"/restore", nil, http.StatusConflict).Body.String()
			}
			if got := said(); !strings.Contains(got, "restore «Dune» from the bin first") {
				t.Errorf("said %s", got)
			}
			var whole int64
			for _, e := range binOf(t, c).Trash {
				if e.ID != quote {
					whole = e.ID
				}
			}
			restore(t, c, whole, http.StatusOK)
			restore(t, c, quote, http.StatusOK)

			c.mustDo("DELETE", path+itoa(line), nil, http.StatusOK)
			quote = binOf(t, c).Trash[0].ID
			c.mustDo("DELETE", "/"+work+"/"+itoa(id), nil, http.StatusOK)
			for _, e := range binOf(t, c).Trash {
				if e.ID != quote {
					c.mustDo("DELETE", "/trash/"+itoa(e.ID), nil, http.StatusOK)
				}
			}
			if got := said(); !strings.Contains(got, "deleted for good") {
				t.Errorf("said %s", got)
			}
		})
	}
}

// A different file is a different edition (sources.go): a passage read from the old one does not come
// back against the new one. The same file again keeps it.
func TestUndoKeepsAPassageOnlyWithTheFileItWasReadFrom(t *testing.T) {
	const words = "It was a bright cold day in April, and the clocks were striking thirteen."
	for name, file := range map[string]string{"another file": prose + "\n\nAn afterword.", "the same file": prose} {
		t.Run(name, func(t *testing.T) {
			c := signupAdmin(t, newTestServer(t).Handler())
			book := c.newBook("B")
			hl := c.newHighlight(book, words)
			c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
			c.mustDo("DELETE", "/annotations/"+itoa(hl), nil, http.StatusOK)
			c.putSource(sourceFields("book", book), "b.txt", []byte(file))
			undoLast(t, c)
			want := http.StatusNotFound
			if file == prose {
				want = http.StatusOK
			}
			c.mustDo("GET", "/quotes/annotation/"+itoa(hl)+"/context", nil, want)
		})
	}
}

// THE GUARD. It walks the schema for every table a bin delete can reach: by a foreign key to a row
// that goes, by a trigger on a delete, or by naming a work or a quote by (kind, id). Each gets a row
// here that must be there again, unchanged, after Undo, or is excused by name with the reason. A new
// such table has neither and fails the run.
func TestEveryTableADeleteReachesComesBackFromTheBin(t *testing.T) {
	// What a row must be again after Undo. `put` writes it, `is` reads it as one text. {id} is the
	// item, {p} the person the delete's cleanup removes.
	type kept struct{ put, is string }
	count := func(table, where, cols string) string {
		return `SELECT COALESCE(group_concat(x, ';'), '') FROM (SELECT ` + cols + ` AS x FROM ` + table + ` WHERE ` + where + ` ORDER BY 1)`
	}
	quoteRows := func(review, cleanup, subject, join, fk string) map[string]kept {
		by := "kind = '" + review + "' AND item_id = {id}"
		return map[string]kept{
			"item_reviews": {`INSERT INTO item_reviews (kind, item_id, stability, review_count, last_touched_at) VALUES ('` + review + `', {id}, 9, 1, '2026-01-01')`,
				count("item_reviews", by, "stability")},
			"item_recalls": {`INSERT INTO item_recalls (user_id, kind, item_id, result, stability, answered_at) VALUES (1, '` + review + `', {id}, 'got', 2, '2026-01-01')`,
				count("item_recalls", by, "result")},
			"anthology_entries": {`INSERT INTO anthology_entries (anthology_id, position, kind, item_id, note) VALUES (1, {id}, '` + review + `', {id}, 'n')`,
				count("anthology_entries", by, "note")},
			"anthology_removed": {`INSERT INTO anthology_removed (anthology_id, position, kind, item_id) VALUES (2, {id}, '` + review + `', {id})`,
				count("anthology_removed", by, "anthology_id")},
			"cleanup_ignores": {`INSERT INTO cleanup_ignores (user_id, kind, item_id, field, rule, match_hash) VALUES (1, '` + cleanup + `', {id}, 'quote', 'r', 'h')`,
				count("cleanup_ignores", "kind = '"+cleanup+"' AND item_id = {id}", "rule")},
			"source_context": {`INSERT INTO source_context (user_id, source_id, subject, item_id, body, unit, stored_before, stored_after) VALUES (1, 900, '` + subject + `', {id}, 'around', 'paragraph', 0, 0)`,
				count("source_context", "subject = '"+subject+"' AND item_id = {id}", "body")},
			join: {`INSERT INTO ` + join + ` (` + fk + `, tag_id) VALUES ({id}, 900)`,
				count(join, fk+" = {id}", "tag_id")},
		}
	}
	workRows := func(kind, ignore, subject, genres, genreFK string) map[string]kept {
		by := "kind = '" + kind + "' AND work_id = {id}"
		return map[string]kept{
			"work_reads": {`INSERT INTO work_reads (user_id, kind, work_id, finished_at) VALUES (1, '` + kind + `', {id}, '2026-01-01')`,
				count("work_reads", by, "finished_at")},
			"work_cast": {`INSERT INTO work_cast (user_id, kind, work_id, character, character_key, actor, actor_id) VALUES (1, '` + kind + `', {id}, 'X', 'x', 'Someone', {p})`,
				count("work_cast", by, "character || ' ' || COALESCE(actor_id = {p}, 0)")},
			"work_person": {`INSERT INTO work_person (user_id, kind, work_id, person_id, role, credit_as, ordering) VALUES (1, '` + kind + `', {id}, {p}, 'r', 'as', 9)`,
				count("work_person", by+" AND role = 'r'", "credit_as || ' ' || (person_id = {p})")},
			"work_field_source": {`INSERT INTO work_field_source (user_id, kind, work_id, field, source, at) VALUES (1, '` + kind + `', {id}, 'f', 's', '2026-01-01')`,
				count("work_field_source", by+" AND field = 'f'", "source")},
			"work_sources": {`INSERT INTO work_sources (user_id, subject, subject_id, role, format, path, origin) VALUES (1, '` + subject + `', {id}, 'text', 'txt', 'x', 'mount')`,
				count("work_sources", "subject = '"+subject+"' AND subject_id = {id}", "path")},
			"cleanup_ignores": {`INSERT INTO cleanup_ignores (user_id, kind, item_id, field, rule, match_hash) VALUES (1, '` + ignore + `', {id}, 'source', 'r', 'h')`,
				count("cleanup_ignores", "kind = '"+ignore+"' AND item_id = {id}", "rule")},
			genres: {`INSERT INTO ` + genres + ` (` + genreFK + `, genre_id) VALUES ({id}, 900)`,
				count(genres+" j JOIN genres g ON g.id = j.genre_id", "j."+genreFK+" = {id}", "g.name")},
		}
	}
	books := workRows("book", "work-book", "book", "book_genres", "book_id")
	books["bookmarks"] = kept{`INSERT INTO bookmarks (user_id, work_id, location, label) VALUES (1, {id}, 'l', 'mine')`,
		count("bookmarks", "work_id = {id}", "label")}
	books["reading_progress"] = kept{`INSERT INTO reading_progress (user_id, work_id, format, location, updated_at) VALUES (1, {id}, 'EPUB', 'here', '2026-01-01')`,
		count("reading_progress", "work_id = {id}", "location")}
	books["koreader_shelf"] = kept{`INSERT INTO koreader_shelf (user_id, device_name, book_id) VALUES (1, 'Kobo', {id})`,
		count("koreader_shelf", "book_id = {id}", "device_name")}
	books["saved_words"] = kept{`INSERT INTO saved_words (user_id, language, word, work_id) VALUES (1, 'en', 'w', {id})`,
		count("saved_words", "word = 'w'", "COALESCE(work_id = {id}, 0)")}
	books["koreader_progress"] = kept{`INSERT INTO koreader_progress (user_id, doc, book_id) VALUES (1, 'd', {id})`,
		count("koreader_progress", "doc = 'd'", "COALESCE(book_id = {id}, 0)")}
	books["abs_editions"] = kept{`INSERT INTO abs_editions (user_id, item_id, book_id) VALUES (1, 'a', {id})`,
		count("abs_editions", "item_id = 'a'", "state")}
	books["grimmory_editions"] = kept{`INSERT INTO grimmory_editions (id, user_id, item_id, book_id) VALUES (900, 1, 'g', {id})`,
		count("grimmory_editions", "item_id = 'g'", "state")}
	books["grimmory_formats"] = kept{`INSERT INTO grimmory_formats (user_id, edition_id, book_id, format) VALUES (1, 900, {id}, 'EPUB')`,
		count("grimmory_formats", "book_id = {id}", "format")}
	books["grimmory_pushed"] = kept{`INSERT INTO grimmory_pushed (user_id, edition_id, book_id, field, limited) VALUES (1, 900, {id}, 'title', 'length')`,
		count("grimmory_pushed", "book_id = {id}", "limited")}
	books["provider_ratings"] = kept{`INSERT INTO provider_ratings (user_id, edition_id, book_id, provider, value, scale) VALUES (1, 900, {id}, 'goodreads', 4, 5)`,
		count("provider_ratings", "book_id = {id}", "provider")}
	// The record the delete's cleanup removes, with all that hangs off it.
	for name, k := range map[string]kept{
		"people":         {"", count("people", "name = 'Someone'", "bio")},
		"person_kinds":   {`INSERT OR IGNORE INTO person_kinds (person_id, kind) VALUES ({p}, 'author')`, count("person_kinds k JOIN people p ON p.id = k.person_id", "p.name = 'Someone'", "kind")},
		"person_alias":   {`INSERT INTO person_alias (user_id, person_id, alias, alias_key) VALUES (1, {p}, 'S.', 's.')`, count("person_alias", "alias_key = 's.'", "alias")},
		"person_choices": {`INSERT INTO person_choices (user_id, name_key, name, kind, person_id) VALUES (1, 'someone', 'Someone', 'author', {p})`, count("person_choices", "name_key = 'someone'", "COALESCE(person_id = {p}, 0)")},
	} {
		books[name] = k
	}
	cases := map[string]map[string]kept{
		"annotations": quoteRows("book", "book", "annotation", "annotation_tags", "annotation_id"),
		"dialogues":   quoteRows("screen", "screen", "dialogue", "dialogue_tags", "dialogue_id"),
		"utterances":  quoteRows("utterance", "quote", "utterance", "utterance_tags", "utterance_id"),
		"books":       books,
		"movies":      workRows("movie", "work-screen", "screen", "movie_genres", "movie_id"),
	}
	excused := map[string]string{
		"sync_changes":          "the phone's change log, written again by the restore's own inserts; an old tombstone would delete on the phone",
		"library_scan_findings": "what the last Scan of a folder found; the next Scan finds it again, and a stored one can name a file that has gone",
		"genres":                "comes back by name, checked through book_genres and movie_genres",
	}

	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	// What the schema says a delete reaches. people and genres are roots too: a delete's own
	// cleanup removes them.
	names := func(query string, args ...any) []string { return schemaStrings(t, srv, query, args...) }
	tables := names(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE '%\_fts%' ESCAPE '\'`)
	writes := regexp.MustCompile(`(?i)(DELETE\s+FROM|UPDATE)\s+(\w+)`)
	reached := map[string]string{}
	goes := map[string]bool{"books": true, "movies": true, "annotations": true, "dialogues": true, "utterances": true,
		"people": true, "genres": true, "work_sources": true}
	for grown := true; grown; {
		before := len(goes) + len(reached)
		for _, table := range tables {
			for _, fk := range names(`SELECT "table" || ' ' || on_delete FROM pragma_foreign_key_list(?)`, table) {
				parent, action, _ := strings.Cut(fk, " ")
				if goes[parent] {
					reached[table] = "has a foreign key to " + parent
					if action == "CASCADE" {
						goes[table] = true
					}
				}
			}
		}
		for table := range goes {
			for _, body := range names(`SELECT sql FROM sqlite_master WHERE type = 'trigger' AND tbl_name = ? AND sql LIKE '%AFTER DELETE%'`, table) {
				for _, m := range writes.FindAllStringSubmatch(body, -1) {
					if strings.HasSuffix(m[2], "_fts") {
						continue
					}
					reached[m[2]] = "is written by a delete from " + table
					if strings.HasPrefix(strings.ToUpper(m[1]), "DELETE") {
						goes[m[2]] = true
					}
				}
			}
		}
		grown = len(goes)+len(reached) != before
	}
	for _, table := range tables {
		if len(names(`SELECT name FROM pragma_table_info(?) WHERE name IN ('item_id', 'work_id', 'subject_id')
		              AND EXISTS(SELECT 1 FROM pragma_table_info(?) WHERE name IN ('kind', 'subject'))`, table, table)) > 0 {
			reached[table] = "names an item by kind and id"
		}
	}
	for table, why := range reached {
		known := excused[table] != "" || cases[table] != nil
		for _, byTable := range cases {
			_, ok := byTable[table]
			known = known || ok
		}
		if !known {
			t.Errorf("%s %s and the bin is not known to carry it", table, why)
		}
	}

	exec := func(q string) {
		t.Helper()
		if _, err := srv.Store.DB.Exec(q); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	newAnthology(t, c, "Kept")
	newAnthology(t, c, "Dropped")
	exec(`INSERT INTO tags (id, user_id, name) VALUES (900, 1, 'a tag')`)
	exec(`INSERT INTO work_sources (id, user_id, subject, role, format, path, origin) VALUES (900, 1, 'utterance', 'text', 'txt', 'x', 'mount')`)

	for _, binned := range []struct{ item, path string }{
		{"annotations", "/annotations/"}, {"dialogues", "/dialogues/"}, {"utterances", "/quotes/"},
		{"books", "/books/"}, {"movies", "/movies/"},
	} {
		// The item to bin, and for a work a quote under it, whose rows must come back too.
		ids := map[string]int64{}
		var person int64 = 1
		switch binned.item {
		case "annotations":
			book := c.newBook("B " + binned.item)
			ids["annotations"] = c.newHighlight(book, "of "+binned.item)
		case "books":
			ids["books"] = idOf(t, c.mustDo("POST", "/books", map[string]any{"title": "B", "author": "Someone"}, http.StatusCreated).Body.Bytes())
			ids["annotations"] = c.newHighlight(ids["books"], "of "+binned.item)
			exec(`UPDATE people SET bio = 'b' WHERE name = 'Someone'`)
			if err := srv.Store.DB.QueryRow(`SELECT id FROM people WHERE name = 'Someone'`).Scan(&person); err != nil {
				t.Fatal(err)
			}
		case "dialogues", "movies":
			film := c.newScreen("F "+binned.item, "movie")
			ids["movies"], ids["dialogues"] = film, c.newLine(film, "of "+binned.item, nil)
			if binned.item == "movies" {
				res, err := srv.Store.DB.Exec(`INSERT INTO people (user_id, name) VALUES (1, 'Someone else')`)
				if err != nil {
					t.Fatal(err)
				}
				person, _ = res.LastInsertId()
			}
		default:
			ids["utterances"] = newUtterance(t, c, map[string]any{"quote": "of " + binned.item}).ID
		}
		if binned.item == "books" || binned.item == "movies" {
			// A delete's own cleanup drops a genre nothing wears, and Undo makes it again by name.
			exec(`DELETE FROM genres; INSERT INTO genres (id, user_id, name) VALUES (900, 1, 'a genre')`)
		}
		seeded := []string{binned.item}
		if child := map[string]string{"books": "annotations", "movies": "dialogues"}[binned.item]; child != "" {
			seeded = append(seeded, child)
		}
		at := func(s, item string) string {
			return strings.ReplaceAll(strings.ReplaceAll(s, "{id}", itoa(ids[item])), "{p}", itoa(person))
		}
		read := func() map[string]string {
			got := map[string]string{}
			for _, item := range seeded {
				for table, k := range cases[item] {
					var s string
					if err := srv.Store.DB.QueryRow(at(k.is, item)).Scan(&s); err != nil {
						t.Fatalf("%s: %v", table, err)
					}
					got[table+" of "+item] = s
				}
			}
			return got
		}
		for _, item := range seeded {
			// Editions first: the formats, what was sent and the ratings point at one.
			if k, ok := cases[item]["grimmory_editions"]; ok {
				exec(at(k.put, item))
			}
			for table, k := range cases[item] {
				if table != "grimmory_editions" && k.put != "" {
					exec(at(k.put, item))
				}
			}
		}
		before := read()
		for k, s := range before {
			if s == "" {
				t.Fatalf("setup: no row in %s", k)
			}
		}

		c.mustDo("DELETE", binned.path+itoa(ids[binned.item]), nil, http.StatusOK)
		undoLast(t, c)

		for k, s := range read() {
			if s != before[k] {
				t.Errorf("binning %s: %s is %q after Undo, was %q", binned.item, k, s, before[k])
			}
		}
	}
}

func jsonText(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func decodeText[T any](t *testing.T, s string) T {
	t.Helper()
	var v T
	mustUnmarshal(t, []byte(s), &v)
	return v
}
