package httpapi

// Undo gives back what hangs off a quote or a work by its number rather than by a foreign key:
// the recall history, the dismissed cleanup findings, the passage around a quote and the files
// refused to a work. A delete clears all four by trigger.
//
// WHAT THIS KNOWS: the routes and answer fields a client uses. Declared exceptions:
//
//   - The guard reads the SCHEMA and writes rows into the tables it finds. "Every table keyed
//     by an item's kind and id is carried" is a claim about tables that no request can
//     enumerate, and it has to fail when a migration adds one.
//   - A highlight is moved to another book in the database, which no request does.

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// card is what the review popup shows of one quote: how often it was answered, and each answer.
func card(t *testing.T, c *testClient, kind string, id int64) recallCardResp {
	t.Helper()
	return decode[recallCardResp](t, c.mustDo("GET", "/review/card?kind="+kind+"&id="+itoa(id), nil, http.StatusOK))
}

func answerTwice(t *testing.T, c *testClient, kind string, id int64) {
	t.Helper()
	for _, a := range [][2]string{{"daily", "got"}, {"practice", "forgot"}} {
		c.mustDo("POST", "/review/answer",
			map[string]any{"kind": kind, "id": id, "mode": a[0], "result": a[1]}, http.StatusOK)
	}
}

// ignoreDoubleSpace dismisses that finding on one quote.
func ignoreDoubleSpace(t *testing.T, c *testClient, kind string, id int64) {
	t.Helper()
	for _, it := range cleanupList(t, c, "").Items {
		for _, f := range it.Findings {
			if it.Kind == kind && it.ID == id && f.Rule == "double-space" {
				c.mustDo("POST", "/cleanup/ignore", map[string]any{"items": []map[string]any{
					{"kind": kind, "id": id, "field": f.Field, "rule": f.Rule, "match_hash": f.Hash},
				}}, http.StatusOK)
				return
			}
		}
	}
	t.Fatalf("no double-space finding on %s %d", kind, id)
}

func dismissed(t *testing.T, c *testClient, kind string, id int64) bool {
	t.Helper()
	for _, it := range cleanupList(t, c, "ignored").Items {
		if it.Kind == kind && it.ID == id {
			return true
		}
	}
	return false
}

func TestUndoBringsBackWhatAQuoteKeepsByItsNumber(t *testing.T) {
	const words = "It was a bright cold  day in April, and the clocks were striking thirteen."
	const srt = "1\n00:00:01,000 --> 00:00:04,000\n" +
		"It was a bright cold day in April, and the clocks were striking thirteen.\n"

	// Each case makes one quote, its work and the file it came from, and names the delete.
	type made struct {
		id     int64
		delete string
	}
	cases := []struct {
		name, review, cleanup, context string
		make                           func(t *testing.T, c *testClient) made
	}{
		{"a highlight", kindBook, "book", "annotation", func(t *testing.T, c *testClient) made {
			book := c.newBook("Nineteen Eighty-Four")
			id := c.newHighlight(book, words)
			c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
			return made{id, "/annotations/" + itoa(id)}
		}},
		{"a highlight, with its book", kindBook, "book", "annotation", func(t *testing.T, c *testClient) made {
			book := c.newBook("Nineteen Eighty-Four")
			id := c.newHighlight(book, words)
			c.putSource(sourceFields("book", book), "b.txt", []byte(prose))
			return made{id, "/books/" + itoa(book)}
		}},
		{"a film line", kindScreen, "screen", "dialogue", func(t *testing.T, c *testClient) made {
			film := c.newScreen("1984", "movie")
			id := c.newLine(film, words, nil)
			c.putSource(sourceFields("screen", film), "f.srt", []byte(srt))
			return made{id, "/dialogues/" + itoa(id)}
		}},
		{"a film line, with its film", kindScreen, "screen", "dialogue", func(t *testing.T, c *testClient) made {
			film := c.newScreen("1984", "movie")
			id := c.newLine(film, words, nil)
			c.putSource(sourceFields("screen", film), "f.srt", []byte(srt))
			return made{id, "/movies/" + itoa(film)}
		}},
		{"a standalone quote", kindUtterance, "quote", "utterance", func(t *testing.T, c *testClient) made {
			id := idOf(t, c.mustDo("POST", "/quotes", map[string]any{
				"quote": words, "speaker": "Orwell", "work_title": "1984", "kind": "essay",
			}, http.StatusCreated).Body.Bytes())
			c.putSource(sourceFields("utterance", id), "e.txt", []byte(prose))
			return made{id, "/quotes/" + itoa(id)}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := signupAdmin(t, newTestServer(t).Handler())
			m := tc.make(t, c)
			answerTwice(t, c, tc.review, m.id)
			ignoreDoubleSpace(t, c, tc.cleanup, m.id)
			before, around := card(t, c, tc.review, m.id), c.contextOf(tc.context, m.id)
			if before.Logged != 2 || around.Body == "" || !dismissed(t, c, tc.cleanup, m.id) {
				t.Fatalf("setup: %+v %+v", before, around)
			}

			c.mustDo("DELETE", m.delete, nil, http.StatusOK)
			restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

			if after := card(t, c, tc.review, m.id); after.Logged != 2 || !reflect.DeepEqual(after.History, before.History) {
				t.Errorf("the recall history came back as %d answers: %+v, was %+v", after.Logged, after.History, before.History)
			}
			if got := c.contextOf(tc.context, m.id); got.Body != around.Body {
				t.Errorf("the passage around it came back as %q, was %q", got.Body, around.Body)
			}
			if !dismissed(t, c, tc.cleanup, m.id) {
				t.Error("the dismissed finding is being asked about again")
			}
		})
	}
}

// The numbers a binned row had are free while it waits, and the next answer or dismissal takes
// them: Undo must not collide with those.
func TestUndoAfterOtherAnswersHaveBeenGiven(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := c.newBook("B")
	first, second := c.newHighlight(book, "one  line"), c.newHighlight(book, "another  line")
	answerTwice(t, c, kindBook, first)
	ignoreDoubleSpace(t, c, "book", first)

	c.mustDo("DELETE", "/annotations/"+itoa(first), nil, http.StatusOK)
	answerTwice(t, c, kindBook, second)
	ignoreDoubleSpace(t, c, "book", second)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	for _, id := range []int64{first, second} {
		if n := card(t, c, kindBook, id).Logged; n != 2 || !dismissed(t, c, "book", id) {
			t.Errorf("highlight %d: %d answers, dismissed %v", id, n, dismissed(t, c, "book", id))
		}
	}
}

// A file removed while the quote waited takes its passages with it, and the quote still comes back.
func TestUndoAfterTheSourceFileWasRemoved(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := c.newBook("B")
	hl := c.newHighlight(book, "It was a bright cold day in April, and the clocks were striking thirteen.")
	src := decode[workSourceRow](t, c.putSource(sourceFields("book", book), "b.txt", []byte(prose)))

	c.mustDo("DELETE", "/annotations/"+itoa(hl), nil, http.StatusOK)
	c.mustDo("DELETE", "/sources/"+itoa(src.ID), nil, http.StatusNoContent)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	c.mustDo("GET", "/quotes/annotation/"+itoa(hl)+"/context", nil, http.StatusNotFound)
	if got := annotationsOf(t, c); len(got) != 1 {
		t.Errorf("the highlight did not come back: %+v", got)
	}
}

// A highlight that has moved to a book with a file of its own keeps the passage read from the
// first one.
func TestUndoKeepsAPassageReadFromAnotherBooksFile(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	from, to := c.newBook("From"), c.newBook("To")
	hl := c.newHighlight(from, "It was a bright cold day in April, and the clocks were striking thirteen.")
	c.newHighlight(to, "The hallway smelt of boiled cabbage and old rag mats.")
	c.putSource(sourceFields("book", from), "b.txt", []byte(prose))
	c.putSource(sourceFields("book", to), "c.txt", []byte(prose))
	if _, err := srv.Store.DB.Exec(`UPDATE annotations SET book_id = ? WHERE id = ?`, to, hl); err != nil {
		t.Fatal(err)
	}

	c.mustDo("DELETE", "/books/"+itoa(to), nil, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	if got := c.contextOf("annotation", hl); !strings.Contains(got.Body, "striking thirteen") {
		t.Errorf("the passage did not come back: %+v", got)
	}
}

// One passage can be reached twice by one selection: through the file of the book it was read
// from, and through the highlight that has since moved to another book.
func TestUndoOfTwoBooksThatShareAPassage(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	from, to := c.newBook("From"), c.newBook("To")
	hl := c.newHighlight(from, "It was a bright cold day in April, and the clocks were striking thirteen.")
	c.putSource(sourceFields("book", from), "b.txt", []byte(prose))
	if _, err := srv.Store.DB.Exec(`UPDATE annotations SET book_id = ? WHERE id = ?`, to, hl); err != nil {
		t.Fatal(err)
	}

	c.mustDo("POST", "/books/bulk/delete",
		map[string]any{"ids": []int64{from, to}, "confirm": bulkDeletePhrase("book", 2)}, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	if got := c.contextOf("annotation", hl); !strings.Contains(got.Body, "striking thirteen") {
		t.Errorf("the passage did not come back: %+v", got)
	}
}

func TestUndoRemembersTheFilesRefusedToAWork(t *testing.T) {
	_, c, _, film, _, _ := mountFixture(t)
	var token, refused string
	for _, cand := range c.scan().Candidates {
		if cand.WorkID == film && cand.Subject == "screen" {
			token, refused = cand.Token, cand.Rel
		}
	}
	c.mustDo("POST", "/sources/ignore-found", map[string]any{"tokens": []string{token}}, http.StatusOK)

	c.mustDo("DELETE", "/movies/"+itoa(film), nil, http.StatusOK)
	restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

	for _, cand := range c.scan().Candidates {
		if cand.Rel == refused {
			t.Errorf("a refused file is offered again after Undo: %+v", cand)
		}
	}
}

// THE GUARD. Every table that names a book, film, highlight, line or quote by its number gets a
// row here, the item is binned and put back, and the row must be there again. A new such table
// has no row below and fails the run until it has one, and then until the bin carries it.
func TestEveryTableKeyedByAnItemComesBackFromTheBin(t *testing.T) {
	// How each table names an item of each kind: the columns to write beside its number, and
	// the values. {id} is the item.
	type row struct{ cols, vals, where string }
	quoteRows := func(review, cleanup, subject string) map[string]row {
		byKind := func(kind string) row {
			return row{"", "", "kind = '" + kind + "' AND item_id = {id}"}
		}
		with := func(r row, cols, vals string) row { r.cols, r.vals = cols, vals; return r }
		return map[string]row{
			"item_reviews":      with(byKind(review), "kind, item_id, stability, review_count, last_touched_at", "'"+review+"', {id}, 9, 1, '2026-01-01'"),
			"item_recalls":      with(byKind(review), "user_id, kind, item_id, result, stability, answered_at", "1, '"+review+"', {id}, 'got', 2, '2026-01-01'"),
			"anthology_entries": with(byKind(review), "anthology_id, position, kind, item_id", "1, {id}, '"+review+"', {id}"),
			"anthology_removed": with(byKind(review), "anthology_id, position, kind, item_id", "2, {id}, '"+review+"', {id}"),
			"cleanup_ignores":   with(byKind(cleanup), "user_id, kind, item_id, field, rule, match_hash", "1, '"+cleanup+"', {id}, 'quote', 'r', 'h'"),
			"source_context": {"user_id, source_id, subject, item_id, body, unit, stored_before, stored_after",
				"1, 900, '" + subject + "', {id}, 'around', 'paragraph', 0, 0", "subject = '" + subject + "' AND item_id = {id}"},
		}
	}
	workRows := func(kind, ignore string) map[string]row {
		where := "kind = '" + kind + "' AND work_id = {id}"
		return map[string]row{
			"work_reads":        {"user_id, kind, work_id, finished_at", "1, '" + kind + "', {id}, '2026-01-01'", where},
			"work_cast":         {"user_id, kind, work_id, character, character_key", "1, '" + kind + "', {id}, 'X', 'x'", where},
			"work_person":       {"user_id, kind, work_id, person_id, role, ordering", "1, '" + kind + "', {id}, 900, 'r', 9", where + " AND role = 'r'"},
			"work_field_source": {"user_id, kind, work_id, field, source, at", "1, '" + kind + "', {id}, 'f', 's', '2026-01-01'", where + " AND field = 'f'"},
			"cleanup_ignores": {"user_id, kind, item_id, field, rule, match_hash", "1, '" + ignore + "', {id}, 'source', 'r', 'h'",
				"kind = '" + ignore + "' AND item_id = {id}"},
		}
	}
	rows := map[string]map[string]row{
		"annotations": quoteRows("book", "book", "annotation"),
		"dialogues":   quoteRows("screen", "screen", "dialogue"),
		"utterances":  quoteRows("utterance", "quote", "utterance"),
		"books":       workRows("book", "work-book"),
		"movies":      workRows("movie", "work-screen"),
	}
	// Named by number and deliberately not carried, with the reason.
	excused := map[string]string{
		"abs_editions":          "item_id is Audiobookshelf's own id",
		"grimmory_editions":     "item_id is Grimmory's own id",
		"grimmory_formats":      "what Grimmory says of an edition, which the delete dismisses (ADR-0955)",
		"grimmory_pushed":       "what was last sent to that edition",
		"provider_ratings":      "a supplier's own figures, read again from it",
		"library_scan_findings": "what the last Scan of a folder found; Scan finds it again",
		"sync_changes":          "the phone's change log, written by the item's own triggers",
	}

	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())

	// What the schema says names an item: whatever an item's delete triggers clear, and any
	// table with an item_id or a work_id column.
	names := func(query string, args ...any) []string { return schemaStrings(t, srv, query, args...) }
	cleared := regexp.MustCompile(`(?i)DELETE\s+FROM\s+(\w+)`)
	for item := range rows {
		for _, body := range names(`SELECT sql FROM sqlite_master WHERE type = 'trigger' AND tbl_name = ? AND sql LIKE '%AFTER DELETE%'`, item) {
			for _, m := range cleared.FindAllStringSubmatch(body, -1) {
				if _, ok := rows[item][m[1]]; !ok && excused[m[1]] == "" && !strings.HasSuffix(m[1], "_fts") {
					t.Errorf("a delete from %s clears %s and the bin is not known to carry it", item, m[1])
				}
			}
		}
	}
	for _, table := range names(`SELECT name FROM sqlite_master WHERE type = 'table' AND sql NOT LIKE 'CREATE VIRTUAL%'`) {
		if len(names(`SELECT name FROM pragma_table_info(?) WHERE name IN ('item_id', 'work_id')
		              AND EXISTS(SELECT 1 FROM pragma_table_info(?) WHERE name IN ('kind', 'subject'))`, table, table)) == 0 {
			continue
		}
		known := excused[table] != ""
		for _, byTable := range rows {
			_, ok := byTable[table]
			known = known || ok
		}
		if !known {
			t.Errorf("%s names items by kind and id and the bin is not known to carry it", table)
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
	exec(`INSERT INTO people (id, user_id, name) VALUES (900, 1, 'Someone')`)
	exec(`INSERT INTO work_sources (id, user_id, subject, role, format, path) VALUES (900, 1, 'utterance', 'text', 'txt', 'x')`)

	for _, binned := range []struct{ item, path string }{
		{"annotations", "/annotations/"}, {"dialogues", "/dialogues/"}, {"utterances", "/quotes/"},
		{"books", "/books/"}, {"movies", "/movies/"},
	} {
		// The item to bin, and for a work a quote under it, whose rows must come back too.
		ids := map[string]int64{}
		switch binned.item {
		case "annotations", "books":
			book := c.newBook("B " + binned.item)
			ids["books"], ids["annotations"] = book, c.newHighlight(book, "of "+binned.item)
		case "dialogues", "movies":
			film := c.newScreen("F "+binned.item, "movie")
			ids["movies"], ids["dialogues"] = film, c.newLine(film, "of "+binned.item, nil)
		default:
			ids["utterances"] = newUtterance(t, c, map[string]any{"quote": "of " + binned.item}).ID
		}
		seeded := []string{binned.item}
		if child := map[string]string{"books": "annotations", "movies": "dialogues"}[binned.item]; child != "" {
			seeded = append(seeded, child)
		}
		at := func(s, item string) string { return strings.ReplaceAll(s, "{id}", itoa(ids[item])) }
		count := func() map[string]int {
			got := map[string]int{}
			for _, item := range seeded {
				for table, r := range rows[item] {
					var n int
					if err := srv.Store.DB.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE ` + at(r.where, item)).Scan(&n); err != nil {
						t.Fatal(err)
					}
					got[table+" of "+item] = n
				}
			}
			return got
		}
		for _, item := range seeded {
			for table, r := range rows[item] {
				exec(fmt.Sprintf(`INSERT OR IGNORE INTO %s (%s) VALUES (%s)`, table, r.cols, at(r.vals, item)))
			}
		}
		before := count()
		for k, n := range before {
			if n == 0 {
				t.Fatalf("setup: no row in %s", k)
			}
		}

		c.mustDo("DELETE", binned.path+itoa(ids[binned.item]), nil, http.StatusOK)
		restore(t, c, binOf(t, c).Trash[0].ID, http.StatusOK)

		for k, n := range count() {
			if n != before[k] {
				t.Errorf("binning %s: %s came back with %d rows, had %d", binned.item, k, n, before[k])
			}
		}
	}
}

func schemaStrings(t *testing.T, s *Server, query string, args ...any) []string {
	t.Helper()
	rows, err := s.Store.DB.Query(query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}
