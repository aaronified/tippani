package store

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The phone's change log (0098, ADR-0950) is written by triggers, so that no code
// path can delete or change a synced row without the log hearing of it. These tests
// are about the schema, which is the thing that can quietly lose a trigger: a later
// migration that rebuilds a table drops every trigger on it, and 0018 and 0029 each
// had to put the FTS and review triggers back for exactly that reason.
//
// THIS FILE KNOWS TABLE AND TRIGGER NAMES, as every test in this package does: the
// schema is the unit here. What a reader sees of it is tested in
// internal/httpapi/sync_changes_test.go, through GET /sync/changes and the lists.

// syncedTables are the tables whose rows a phone mirrors, by the kind the log calls
// them. A row of each changes, appears and disappears, so each needs all three.
var syncedTables = map[string]string{
	"books": "book", "movies": "movie", "annotations": "annotation",
	"dialogues": "dialogue", "utterances": "utterance", "boards": "board",
}

// syncFeeders are tables whose rows a synced row's JSON repeats, with the events
// that change that JSON. Each needs a trigger per event that writes sync_changes.
var syncFeeders = map[string][]string{
	"annotation_tags":  {"INSERT", "UPDATE", "DELETE"}, // a highlight's tags; a book's tagged_count
	"dialogue_tags":    {"INSERT", "UPDATE", "DELETE"},
	"utterance_tags":   {"INSERT", "UPDATE", "DELETE"},
	"tags":             {"UPDATE"}, // a rename; a deleted tag cascades into the joins above
	"book_genres":      {"INSERT", "UPDATE", "DELETE"},
	"grimmory_formats": {"INSERT", "UPDATE", "DELETE"}, // a book's file types, which its list row carries (0101)
	"provider_ratings": {"INSERT", "UPDATE", "DELETE"}, // a book's provider ratings, which its list row carries (0104)
	"grimmory_pushed":  {"INSERT", "UPDATE", "DELETE"}, // the fields Grimmory cannot hold as they are, which the list row names (0111)
	"movie_genres":     {"INSERT", "UPDATE", "DELETE"},
	"genres":           {"UPDATE"},
	"item_reviews":     {"INSERT", "UPDATE", "DELETE"}, // every quote row reports its review state
	"work_reads":       {"INSERT", "UPDATE", "DELETE"}, // read_count, last_read_at
	"work_cast":        {"INSERT", "UPDATE", "DELETE"}, // speaker_cast, character_images
	"characters":       {"UPDATE"},                     // the chip's name and face; a delete nulls work_cast
	"people":           {"UPDATE"},                     // the performer's face; a delete nulls work_cast
	"users":            {"DELETE"},                     // clears the account's log after its cascade
}

// syncNotFeeders are tables that point at a synced row and whose rows no list
// row shows, each with the reason. A table found by the sweep below that is in
// neither map fails the test: somebody has to decide.
var syncNotFeeders = map[string]string{
	"anthology_entries":     "an anthology is not a synced kind, and no quote row says which anthologies hold it",
	"anthology_removed":     "an anthology's memory of entries taken out; no quote row shows it",
	"anthology_sections":    "anthology structure, not a synced kind",
	"abs_editions":          "the Audiobookshelf link of a book; the book's list row carries nothing of it",
	"grimmory_editions":     "the Grimmory link of a book; the list row carries only its formats, which are grimmory_formats",
	"grimmory_annotations":  "which of Grimmory's annotations were already staged; the import queue is where they reach the library",
	"cleanup_ignores":       "Settings > Checks' dismissed findings; no list row shows them",
	"item_recalls":          "the quiz's recall log; the row reports item_reviews, not this",
	"library_scan_findings": "a library scan's findings about a work; not part of any list row",
	"source_context":        "the text around a quote in its source; read on its own route, not in the row",
	"saved_words":           "the reader's dictionary words; their own list, read whole, and no list row shows them (ADR-0970)",
	"bookmarks":             "the reader's bookmarks; their own list, read whole, and no list row shows them (ADR-0970)",
	"reading_progress":      "where the reader is in each file of a work; their own route, and no list row shows it (ADR-0970)",
	"work_person":           "a work's credited people records; the list row carries the credit TEXT, which is the work's own column",
	"koreader_progress":     "where a KOReader left a book, keyed by the file's hash; read on the device's own route, and no list row shows it (ADR-0972)",
	"koreader_shelf":        "which books sit on which KOReader's shelf; its own list on its own route, and no list row shows it (ADR-0972)",
	"work_sources":          "where a work's file came from; not part of any list row",
	"work_field_source":     "which provider filled each field; not part of any list row",
	"character_alias":       "a character record's other names; the chip shows the record's name",
	"person_alias":          "a person record's other names; no list row shows them",
	"person_kinds":          "which roles a person record holds; no list row shows them",
	"staged_quotes":         "the import staging queue; an import reaches the library by inserting into a synced table",
	"stickers":              "a sticker's deletion nulls the quote's sticker_id, which is the quote's own UPDATE trigger",
	"sync_state":            "the log's own bookkeeping",
}

// triggerEvents is, per table, the events that have a trigger writing sync_changes.
func triggerEvents(t *testing.T, s *Store) map[string]map[string]bool {
	t.Helper()
	rows, err := s.DB.Query(`SELECT tbl_name, sql FROM sqlite_master WHERE type = 'trigger'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]map[string]bool{}
	for rows.Next() {
		var tbl, sql string
		if err := rows.Scan(&tbl, &sql); err != nil {
			t.Fatal(err)
		}
		up := strings.ToUpper(sql)
		if !strings.Contains(up, "SYNC_CHANGES") {
			continue
		}
		for _, ev := range []string{"INSERT", "UPDATE", "DELETE"} {
			if strings.Contains(up, "AFTER "+ev) {
				if out[tbl] == nil {
					out[tbl] = map[string]bool{}
				}
				out[tbl][ev] = true
			}
		}
	}
	return out
}

func TestEverySyncedTableLogsItsChanges(t *testing.T) {
	s := openMigrated(t)
	have := triggerEvents(t, s)
	for table := range syncedTables {
		for _, ev := range []string{"INSERT", "UPDATE", "DELETE"} {
			if !have[table][ev] {
				t.Errorf("%s has no AFTER %s trigger writing sync_changes: a phone would never hear of that change. "+
					"A migration that rebuilds the table must recreate 0098's triggers.", table, ev)
			}
		}
	}
	for table, evs := range syncFeeders {
		for _, ev := range evs {
			if !have[table][ev] {
				t.Errorf("%s feeds a synced row but has no AFTER %s trigger writing sync_changes", table, ev)
			}
		}
	}
}

// TestEveryTableThatPointsAtASyncedRowIsDecided is the sweep. It finds the tables
// that hang off a synced row two ways the schema cannot hide — a foreign key into
// one, and a cleanup trigger that runs when one is deleted (which is how the
// polymorphic tables, item_reviews and work_reads among them, are tied on: they
// have no foreign key) — and fails on any that nobody has classified.
func TestEveryTableThatPointsAtASyncedRowIsDecided(t *testing.T) {
	s := openMigrated(t)
	found := map[string]bool{}

	tables, err := s.DB.Query(`SELECT name FROM sqlite_master WHERE type = 'table'
		AND name NOT LIKE 'sqlite_%' AND name NOT LIKE '%fts%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for tables.Next() {
		var n string
		if err := tables.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	tables.Close()
	for _, n := range names {
		fks, err := s.DB.Query(`SELECT "table" FROM pragma_foreign_key_list(?)`, n)
		if err != nil {
			t.Fatal(err)
		}
		for fks.Next() {
			var parent string
			if err := fks.Scan(&parent); err != nil {
				t.Fatal(err)
			}
			if _, ok := syncedTables[parent]; ok {
				found[n] = true
			}
		}
		fks.Close()
	}

	trig, err := s.DB.Query(`SELECT tbl_name, sql FROM sqlite_master WHERE type = 'trigger'`)
	if err != nil {
		t.Fatal(err)
	}
	for trig.Next() {
		var tbl, sql string
		if err := trig.Scan(&tbl, &sql); err != nil {
			t.Fatal(err)
		}
		if _, ok := syncedTables[tbl]; !ok {
			continue
		}
		up := strings.ToUpper(sql)
		for _, n := range names {
			if strings.Contains(up, "DELETE FROM "+strings.ToUpper(n)+" ") {
				found[n] = true
			}
		}
	}
	trig.Close()

	for _, must := range []string{"annotation_tags", "item_reviews", "work_reads", "work_cast", "book_genres"} {
		if !found[must] {
			t.Fatalf("the sweep no longer finds %s, so it has stopped seeing what it exists to see: %v", must, found)
		}
	}
	var undecided []string
	for n := range found {
		if _, synced := syncedTables[n]; synced {
			continue // annotations -> books is a synced table pointing at another
		}
		if _, ok := syncFeeders[n]; ok {
			continue
		}
		if _, ok := syncNotFeeders[n]; ok {
			continue
		}
		undecided = append(undecided, n)
	}
	sort.Strings(undecided)
	if len(undecided) > 0 {
		t.Fatalf("these tables point at a synced row and are in neither syncFeeders nor syncNotFeeders: %v.\n"+
			"If a list row shows anything from one, give it 0098-style triggers and add it to syncFeeders; "+
			"otherwise add it to syncNotFeeders with the reason.", undecided)
	}
}

type logEntry struct {
	user    int64
	kind    string
	id      int64
	deleted bool
}

func logOf(t *testing.T, s *Store) map[string]logEntry {
	t.Helper()
	rows, err := s.DB.Query(`SELECT user_id, kind, item_id, deleted FROM sync_changes`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]logEntry{}
	for rows.Next() {
		var e logEntry
		if err := rows.Scan(&e.user, &e.kind, &e.id, &e.deleted); err != nil {
			t.Fatal(err)
		}
		out[e.kind+":"+strconv.FormatInt(e.id, 10)] = e
	}
	return out
}

// The ORDER SQLite runs a cascade in is the whole difficulty (0098's header), so it
// is pinned here: a book deleted with its highlight, their tags and their review
// state leaves a tombstone for BOTH, and nothing a cleanup trigger did on the way
// out turned either back into a "changed" entry.
func TestADeletedBookLeavesTombstonesForItselfAndEveryQuoteUnderIt(t *testing.T) {
	s := openMigrated(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`)
	exec(`INSERT INTO books (id, user_id, title) VALUES (10, 1, 'Dune')`)
	exec(`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash) VALUES (20, 10, 'Fear', 'manual', 'h1')`)
	exec(`INSERT INTO tags (id, user_id, name) VALUES (30, 1, 'litany')`)
	exec(`INSERT INTO annotation_tags (annotation_id, tag_id) VALUES (20, 30)`)
	exec(`INSERT INTO item_reviews (kind, item_id, last_touched_at) VALUES ('book', 20, '2026-01-01')`)
	exec(`INSERT INTO work_reads (user_id, kind, work_id) VALUES (1, 'book', 10)`)
	exec(`INSERT INTO work_cast (user_id, kind, work_id, character) VALUES (1, 'book', 10, 'Paul')`)

	exec(`DELETE FROM books WHERE id = 10`)
	log := logOf(t, s)
	for _, k := range []string{"book:10", "annotation:20"} {
		e, ok := log[k]
		if !ok || !e.deleted || e.user != 1 {
			t.Errorf("%s after the book's delete: %+v (present %v), want a tombstone of user 1", k, e, ok)
		}
	}
}

// An account's deletion leaves nothing of it in the log: its tombstones are for a
// reader who no longer exists, and its cursors' state goes with the account.
func TestADeletedAccountLeavesNothingInTheLog(t *testing.T) {
	s := openMigrated(t)
	for _, q := range []string{
		`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1), (2, 'bob', 'x', 0)`,
		`INSERT INTO books (id, user_id, title) VALUES (10, 1, 'Dune'), (11, 2, 'Emma')`,
		`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash) VALUES (20, 11, 'Badness', 'manual', 'h1')`,
		`INSERT INTO sync_state (user_id, epoch) VALUES (2, 'e')`,
		`DELETE FROM users WHERE id = 2`,
	} {
		if _, err := s.DB.Exec(q); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	for k, e := range logOf(t, s) {
		if e.user == 2 {
			t.Errorf("bob's %s outlived his account: %+v", k, e)
		}
	}
	if _, ok := logOf(t, s)["book:10"]; !ok {
		t.Error("alice's book lost its entry when bob was deleted")
	}
	var n int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM sync_state WHERE user_id = 2`).Scan(&n); err != nil || n != 0 {
		t.Errorf("bob's sync state outlived him: %d %v", n, err)
	}
}

// 0098 gives every row that already exists an entry, works and boards before the
// quotes under them, so a phone bootstrapping from an old library meets a work
// before its quotes.
func TestMigration0098GivesEveryExistingRowAnEntryWorksFirst(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	migrateThrough(t, s, 97)
	for _, q := range []string{
		`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`,
		`INSERT INTO books (id, user_id, title) VALUES (1, 1, 'Dune')`,
		`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash) VALUES (1, 1, 'Fear', 'manual', 'h1')`,
		`INSERT INTO movies (id, user_id, title) VALUES (1, 1, 'Casablanca')`,
		`INSERT INTO dialogues (id, movie_id, quote, dedupe_hash) VALUES (1, 1, 'Here''s looking at you', 'h2')`,
		`INSERT INTO boards (id, user_id, name) VALUES (5, 1, 'Proverbs')`,
		`INSERT INTO utterances (id, user_id, quote, dedupe_hash, board_id) VALUES (1, 1, 'Waste not', 'h3', 5)`,
	} {
		if _, err := s.DB.Exec(q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	rows, err := s.DB.Query(`SELECT kind, item_id, deleted, user_id FROM sync_changes ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var kind string
		var id, user int64
		var deleted bool
		if err := rows.Scan(&kind, &id, &deleted, &user); err != nil {
			t.Fatal(err)
		}
		if deleted || user != 1 {
			t.Errorf("%s %d backfilled as deleted=%v user=%d", kind, id, deleted, user)
		}
		got = append(got, kind+":"+strconv.FormatInt(id, 10))
	}
	want := []string{"board:5", "book:1", "movie:1", "annotation:1", "dialogue:1", "utterance:1"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("backfill = %v, want %v", got, want)
	}
}

// A recovery rebuilds the file by copying every table, with foreign keys off and
// in alphabetical order — so the copy's own triggers write a log that is missing
// every highlight copied before its book. The old file's log, tombstones included,
// must be what the recovered file holds.
func TestARecoveryKeepsTheSyncLogWhole(t *testing.T) {
	s := openMigrated(t)
	for _, q := range []string{
		`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`,
		// Several books first, so the numbers the copy's own triggers hand out in
		// the new file (from 1) land on numbers the old log still holds.
		`INSERT INTO books (id, user_id, title) VALUES (1, 1, 'Dune'), (2, 1, 'Gone'), (3, 1, 'Emma'), (4, 1, 'Kim')`,
		`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash) VALUES (1, 1, 'Fear', 'manual', 'h1')`,
		`DELETE FROM books WHERE id = 2`,
	} {
		if _, err := s.DB.Exec(q); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	before := logOf(t, s)
	var maxBefore int64
	_ = s.DB.QueryRow(`SELECT MAX(seq) FROM sync_changes`).Scan(&maxBefore)
	if err := s.Recover(); err != nil {
		t.Fatal(err)
	}
	after := logOf(t, s)
	var rows int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM sync_changes`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != len(after) {
		t.Errorf("the recovered log holds %d rows for %d items: an item has two entries", rows, len(after))
	}
	if len(after) != len(before) {
		t.Fatalf("recovered log %v, want %v", after, before)
	}
	for k, e := range before {
		if after[k] != e {
			t.Errorf("%s: recovered %+v, want %+v", k, after[k], e)
		}
	}
	if _, err := s.DB.Exec(`INSERT INTO books (id, user_id, title) VALUES (5, 1, 'New')`); err != nil {
		t.Fatal(err)
	}
	var seq int64
	_ = s.DB.QueryRow(`SELECT seq FROM sync_changes WHERE kind = 'book' AND item_id = 5`).Scan(&seq)
	if seq <= maxBefore {
		t.Fatalf("a change after the recovery got seq %d, not above the old file's %d: a phone would never ask for it", seq, maxBefore)
	}
}

// THE FIRST DRAFT OF 0098 LOST CHANGES HERE. Inside a trigger SQLite swaps the
// trigger's own conflict clause for the one on the statement that fired it, so an
// INSERT OR REPLACE bump fired by an INSERT OR IGNORE kept the item's old seq, and
// one fired by a foreign key's SET NULL aborted the delete that fired it. Each of
// those is pressed here, and each must move the item's one entry forward.
func TestABumpFiredUnderAnotherConflictPolicyStillLands(t *testing.T) {
	s := openMigrated(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	seqOf := func(kind string, id int64) (seq int64, n int) {
		t.Helper()
		if err := s.DB.QueryRow(`SELECT COALESCE(MAX(seq), 0), COUNT(*) FROM sync_changes WHERE kind = ? AND item_id = ?`,
			kind, id).Scan(&seq, &n); err != nil {
			t.Fatal(err)
		}
		return seq, n
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`)
	exec(`INSERT INTO books (id, user_id, title) VALUES (10, 1, 'Dune')`)
	exec(`INSERT INTO stickers (id, user_id, path) VALUES (40, 1, 's.png')`)
	exec(`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash, sticker_id) VALUES (20, 10, 'Fear', 'manual', 'h1', 40)`)
	exec(`INSERT INTO tags (id, user_id, name) VALUES (30, 1, 'litany')`)

	before, _ := seqOf("annotation", 20)
	exec(`INSERT OR IGNORE INTO annotation_tags (annotation_id, tag_id) VALUES (20, 30)`)
	after, n := seqOf("annotation", 20)
	if after <= before || n != 1 {
		t.Errorf("a tag added by INSERT OR IGNORE: seq %d -> %d with %d entries; want it moved, one entry", before, after, n)
	}

	before = after
	exec(`DELETE FROM stickers WHERE id = 40`) // ON DELETE SET NULL into annotations
	after, n = seqOf("annotation", 20)
	if after <= before || n != 1 {
		t.Errorf("a sticker deleted off the quote: seq %d -> %d with %d entries; want it moved, one entry", before, after, n)
	}
}

func TestTheLogKeepsOneEntryPerItem(t *testing.T) {
	s := openMigrated(t)
	have := triggerEvents(t, s)
	if !have["sync_changes"]["INSERT"] {
		t.Fatal("sync_changes has no AFTER INSERT trigger superseding an item's older entry: the log would grow with every edit")
	}
}

// A cast row is not a synced row, but a quote's chips are drawn from its work's
// cast, so adding or removing one changes every quote under that work. Pinned here
// rather than over HTTP because the read that draws a chip adopts a missing cast
// row on its own (cast_images.go), which hides a missing insert bump from any
// journey: the list reads it back fresh either way, and the phone does not.
func TestACastRowAddedOrRemovedResendsTheQuotesUnderItsWork(t *testing.T) {
	s := openMigrated(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	seqOf := func(kind string, id int64) int64 {
		t.Helper()
		var seq int64
		if err := s.DB.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM sync_changes WHERE kind = ? AND item_id = ?`,
			kind, id).Scan(&seq); err != nil {
			t.Fatal(err)
		}
		return seq
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`)
	exec(`INSERT INTO books (id, user_id, title) VALUES (10, 1, 'Dune')`)
	exec(`INSERT INTO annotations (id, book_id, quote, source, dedupe_hash, character) VALUES (20, 10, 'Fear', 'manual', 'h1', 'Paul')`)
	exec(`INSERT INTO movies (id, user_id, title) VALUES (11, 1, 'Casablanca')`)
	exec(`INSERT INTO dialogues (id, movie_id, quote, source, dedupe_hash, character) VALUES (21, 11, 'Kid', 'manual', 'h2', 'Rick')`)

	for _, step := range []struct {
		name, sql, kind string
		id              int64
	}{
		{"a book's cast row added", `INSERT INTO work_cast (id, user_id, kind, work_id, character) VALUES (50, 1, 'book', 10, 'Paul')`, "annotation", 20},
		{"a film's cast row added", `INSERT INTO work_cast (id, user_id, kind, work_id, character) VALUES (51, 1, 'movie', 11, 'Rick')`, "dialogue", 21},
		{"a book's cast row removed", `DELETE FROM work_cast WHERE id = 50`, "annotation", 20},
		{"a film's cast row removed", `DELETE FROM work_cast WHERE id = 51`, "dialogue", 21},
	} {
		before := seqOf(step.kind, step.id)
		exec(step.sql)
		if after := seqOf(step.kind, step.id); after <= before {
			t.Errorf("%s: the %s under it stayed at seq %d", step.name, step.kind, after)
		}
	}
}
