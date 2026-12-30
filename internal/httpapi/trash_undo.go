package httpapi

// What a delete takes besides the item's own rows, and what has to be true before it goes back.
//
// THREE KINDS OF KEY IN A SNAPSHOT. A table's own name holds rows the restore walk inserts again.
// "link:<table>" holds what a row that SURVIVES the delete pointed at, or what a row in the
// snapshot points at, so the restore can set the pointer back or tell whether the number still
// means the same thing. "kept:<table>" holds what the delete's own cleanup removed afterwards
// (keepPeopleForUndo). The walk reads table names only, so the other two never reach it.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"tippani/internal/olog"
	"tippani/internal/store"
)

// bookSideRows are the tables holding what a reader, a reading app or a connected server kept of a
// BOOK, with the column naming it. A cascade or a trigger empties each when the book goes.
var bookSideRows = []struct{ table, col string }{
	{"bookmarks", "work_id"},
	{"reading_progress", "work_id"},
	{"koreader_shelf", "book_id"},
	{"grimmory_formats", "book_id"},
	{"grimmory_pushed", "book_id"},
	{"provider_ratings", "book_id"},
}

// bookLinks are the rows that outlive their book and lose its number (SET NULL).
var bookLinks = []struct{ table, key, col string }{
	{"saved_words", "id", "work_id"},
	{"koreader_progress", "doc", "book_id"},
}

// editionTables are the connected servers' books. A delete marks them dismissed rather than
// removing them, so a sync does not make the book again. Each names its connection, because the
// server's own book numbers mean something only on the server that issued them.
var editionTables = []struct{ table, connections string }{
	{"abs_editions", "abs_connections"},
	{"grimmory_editions", "grimmory_connections"},
}

// itemTables are the rows an entry is FOR. Every other row in a snapshot is something about one of
// them, and is left out rather than allowed to fail the restore.
var itemTables = map[string]bool{"books": true, "movies": true, "annotations": true, "dialogues": true, "utterances": true}

// collectLinks adds everything collect's own readers do not: the side tables of a work, and the
// identity of each record a collected row points at.
func collectLinks(tx *sql.Tx, uid int64, kind string, id int64, out *collected) error {
	add := func(key, query string, args ...any) error {
		rows, err := queryMaps(tx, query, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if len(rows) > 0 {
			out.Payload[key] = append(out.Payload[key], rows...)
		}
		return nil
	}
	if kind == "book" || kind == "movie" {
		if err := add("work_person", `SELECT * FROM work_person WHERE user_id = ? AND kind = ? AND work_id = ?`, uid, kind, id); err != nil {
			return err
		}
	}
	if kind == "book" {
		for _, t := range bookSideRows {
			if err := add(t.table, `SELECT * FROM `+t.table+` WHERE user_id = ? AND `+t.col+` = ?`, uid, id); err != nil {
				return err
			}
		}
		for _, l := range bookLinks {
			if err := add("link:"+l.table, `SELECT `+l.key+`, `+l.col+` FROM `+l.table+` WHERE user_id = ? AND `+l.col+` = ?`, uid, id); err != nil {
				return err
			}
		}
		for _, e := range editionTables {
			if err := add("link:"+e.table, `SELECT id, book_id, state,
				COALESCE((SELECT address FROM `+e.connections+` WHERE user_id = ?1), '') AS connected_to
				FROM `+e.table+` WHERE user_id = ?1 AND book_id = ?2`, uid, id); err != nil {
				return err
			}
		}
	}
	// WHO AND WHAT THE ROWS POINT AT. Plain rowids are reissued, so a number alone cannot say on
	// the way back whether it is still the same record.
	for _, ref := range []struct {
		key, query string
		from       []struct{ table, col string }
	}{
		{"link:people", `SELECT id, name, created_at FROM people WHERE user_id = ? AND id IN `,
			[]struct{ table, col string }{{"work_person", "person_id"}, {"work_cast", "actor_id"}, {"dialogues", "actor_id"}, {"utterances", "speaker_id"}}},
		{"link:characters", `SELECT id, name, created_at FROM characters WHERE user_id = ? AND id IN `,
			[]struct{ table, col string }{{"work_cast", "character_id"}}},
		{"link:stickers", `SELECT id, path FROM stickers WHERE user_id = ? AND id IN `,
			[]struct{ table, col string }{{"annotations", "sticker_id"}, {"dialogues", "sticker_id"}, {"utterances", "sticker_id"}}},
		{"link:boards", `SELECT id, name, created_at FROM boards WHERE user_id = ? AND id IN `,
			[]struct{ table, col string }{{"utterances", "board_id"}}},
		// Which FILE each passage was cut from: replacing a source keeps its id.
		{"link:sources", `SELECT id, sha256 FROM work_sources WHERE user_id = ? AND id IN `,
			[]struct{ table, col string }{{"source_context", "source_id"}}},
	} {
		var named []int64
		for _, f := range ref.from {
			named = append(named, ids(out.Payload[f.table], f.col)...)
		}
		marks, args, ok := inList(named)
		if !ok {
			continue
		}
		if err := add(ref.key, ref.query+marks, append([]any{uid}, args...)...); err != nil {
			return err
		}
	}
	return nil
}

// rowByID is the first row of a set carrying this id.
func rowByID(rows []map[string]any, id int64) map[string]any {
	for _, r := range rows {
		if n, ok := intOf(r["id"]); ok && n == id {
			return r
		}
	}
	return nil
}

// restoreRefused is a restore the reader can act on: its words are the answer (409).
type restoreRefused struct{ words string }

func (e restoreRefused) Error() string { return e.words }

// parentsAreThere refuses a quote whose work is not in the library and not in this entry, saying
// which of the two ways it is missing.
func parentsAreThere(tx *sql.Tx, uid int64, snap snapshot) error {
	for _, c := range []struct{ quotes, fk, works, noun string }{
		{"annotations", "book_id", "books", "book"},
		{"dialogues", "movie_id", "movies", "film or show"},
	} {
		asked := map[int64]bool{}
		for _, row := range snap[c.quotes] {
			id, ok := intOf(row[c.fk])
			if !ok || asked[id] || rowByID(snap[c.works], id) != nil {
				continue
			}
			asked[id] = true
			var there bool
			if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM `+c.works+` WHERE id = ? AND user_id = ?)`, id, uid).Scan(&there); err != nil {
				return err
			}
			if there {
				continue
			}
			title, err := binnedWorkTitle(tx, uid, c.works, id)
			if err != nil {
				return err
			}
			if title != "" {
				return restoreRefused{"restore \u00ab" + title + "\u00bb from the bin first: this quote belongs to it"}
			}
			return restoreRefused{"the " + c.noun + " this quote belongs to has been deleted for good, so it cannot be restored"}
		}
	}
	return nil
}

// binnedWorkTitle is the title of a work waiting in this reader's bin, "" when none holds it.
func binnedWorkTitle(tx *sql.Tx, uid int64, table string, id int64) (string, error) {
	entries, err := queryMaps(tx, `SELECT payload FROM trash WHERE user_id = ? AND kind IN ('book', 'movie', 'selection') ORDER BY id DESC`, uid)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		var snap snapshot
		if json.Unmarshal([]byte(stringOf(e["payload"])), &snap) != nil {
			continue
		}
		if row := rowByID(snap[table], id); row != nil {
			return stringOf(row["title"]), nil
		}
	}
	return "", nil
}

// restoring is one single-item or selection restore in progress. An account restore does not use
// it: everything it points at travels in its own payload, under its own ids.
type restoring struct {
	tx    *sql.Tx
	uid   int64
	snap  snapshot
	found map[int64]int64 // a binned person id -> the record that is them now
	stale map[int64]bool  // grimmory editions that belong to another server than the one connected
	there func(string) bool
	used  []map[string]any // the copies of removed people this restore has spent
	spent spentFiles       // what only those copies listed in other entries
}

// prepareRestore does what has to happen before the walk: the people a cleanup removed come back,
// and the connected servers' books are linked again.
func prepareRestore(tx *sql.Tx, uid int64, snap snapshot, there func(string) bool) (*restoring, error) {
	r := &restoring{tx: tx, uid: uid, snap: snap, there: there, found: map[int64]int64{}, stale: map[int64]bool{}}
	for _, stamp := range snap["link:people"] {
		if err := r.person(stamp); err != nil {
			return nil, fmt.Errorf("people: %w", err)
		}
	}
	for _, e := range editionTables {
		for _, row := range snap["link:"+e.table] {
			id, _ := intOf(row["id"])
			book, _ := intOf(row["book_id"])
			state := stringOf(row["state"])
			var now string
			err := tx.QueryRow(`SELECT address FROM `+e.connections+` WHERE user_id = ?`, uid).Scan(&now)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
			// ANOTHER SERVER'S NUMBERS. Connecting a different address marks linked books
			// missing and forgets what the old server said of them; a dismissed row was
			// passed over then, and gets the same here.
			if was := stringOf(row["connected_to"]); was != "" && now != "" && was != now {
				state = "missing"
				if e.table == "grimmory_editions" {
					r.stale[id] = true
				}
			}
			// Only from 'dismissed', and only while it still names this book: a row linked
			// elsewhere since is the later word.
			if _, err := tx.Exec(`UPDATE `+e.table+` SET state = ? WHERE id = ? AND user_id = ? AND book_id = ? AND state = 'dismissed'`,
				state, id, uid, book); err != nil {
				return nil, fmt.Errorf("%s: %w", e.table, err)
			}
		}
	}
	return r, nil
}

// finish sets back the pointers on rows that outlived their book. It runs after the walk, because
// they are foreign keys to it. A row pointed somewhere else since is left there. Then the copies
// this restore used are taken out of the other entries: a person is brought back once.
func (r *restoring) finish() error {
	for _, l := range bookLinks {
		for _, row := range r.snap["link:"+l.table] {
			if _, err := r.tx.Exec(`UPDATE `+l.table+` SET `+l.col+` = ? WHERE user_id = ? AND `+l.key+` = ? AND `+l.col+` IS NULL
				AND EXISTS(SELECT 1 FROM books WHERE id = ? AND user_id = ?)`,
				row[l.col], r.uid, row[l.key], row[l.col], r.uid); err != nil {
				return fmt.Errorf("%s: %w", l.table, err)
			}
		}
	}
	if len(r.used) == 0 {
		return nil
	}
	spent, err := spendKept(r.tx, r.uid, func(k map[string]any) bool {
		return slices.ContainsFunc(r.used, func(u map[string]any) bool { return sameRemoved(k, u) })
	})
	r.spent = spent
	return err
}

// sameRemoved is whether two kept copies are of one record. Entries can file it under different
// numbers ("id" is the one the entry's rows point at, "record" the one the cleanup removed).
func sameRemoved(a, b map[string]any) bool {
	if !strings.EqualFold(stringOf(a["name"]), stringOf(b["name"])) {
		return false
	}
	for _, col := range []string{"id", "record"} {
		x, ok := intOf(a[col])
		if y, also := intOf(b[col]); ok && also && x == y {
			return true
		}
	}
	return false
}

// fit repairs a row's pointers to records that may have gone while it waited, and answers false
// for a row that has nowhere to go.
func (r *restoring) fit(table string, row map[string]any) (bool, error) {
	switch table {
	case "source_context":
		return contextHasAHome(r.tx, r.uid, r.snap, row), nil
	case "grimmory_formats", "grimmory_pushed", "provider_ratings":
		edition, _ := intOf(row["edition_id"])
		return !r.stale[edition], nil
	case "work_person":
		id, _ := intOf(row["person_id"])
		now := r.found[id]
		row["person_id"] = now
		return now != 0, nil
	case "work_cast":
		if id, ok := intOf(row["actor_id"]); ok {
			row["actor_id"] = nil
			if now := r.personNow(id); now != 0 {
				row["actor_id"] = now
			}
		}
		return true, r.character(row)
	case "annotations", "dialogues", "utterances":
		if err := r.sticker(row); err != nil {
			return false, err
		}
		if table == "utterances" {
			return true, r.board(row)
		}
	}
	return true, nil
}

func (r *restoring) has(query string, args ...any) (bool, error) {
	var there bool
	err := r.tx.QueryRow(`SELECT EXISTS(`+query+`)`, args...).Scan(&there)
	return there, err
}

// first is the id the query finds, 0 for none.
func (r *restoring) first(query string, args ...any) (int64, error) {
	var id int64
	err := r.tx.QueryRow(query, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// personNow is who a binned person id means today. An entry from before stamps were written keeps
// an id that is still this reader's.
func (r *restoring) personNow(id int64) int64 {
	if rowByID(r.snap["link:people"], id) != nil {
		return r.found[id]
	}
	now, err := r.first(`SELECT id FROM people WHERE id = ? AND user_id = ?`, id, r.uid)
	if err != nil {
		olog.Warnf(olog.CodeTrashRestore, "[trash] person %d: %v", id, err)
	}
	return now
}

// person finds or remakes one record an entry's rows point at, and notes it in r.found.
//
// ONLY WHAT A CLEANUP REMOVED IS MADE AGAIN ("kept:people"). A record the reader deleted or merged
// by hand is theirs to have done: the name or an alias finds the merged one, and otherwise the row
// comes back without a record.
//
// AND THE COPY IS WRITTEN ONLY ONTO A RECORD THAT IS NEW: one Undo makes here, or one made again
// under the name since the cleanup. A record that was there all along is somebody else or already
// has what it had, and one reached by an alias is the record the reader folded this one into. What
// the reader has removed or deleted since is not in a copy any more (spendKept).
func (r *restoring) person(stamp map[string]any) error {
	old, ok := intOf(stamp["id"])
	if !ok || r.found[old] != 0 {
		return nil
	}
	name, made := stringOf(stamp["name"]), stringOf(stamp["created_at"])
	was := rowByID(r.snap["kept:people"], old)
	// People can share a name. A record this restore has already given to another of them is
	// not this one.
	var taken []any
	for _, id := range r.found {
		taken = append(taken, id)
	}
	var now int64
	var err error
	if was == nil {
		if now, err = r.first(`SELECT id FROM people WHERE id = ? AND user_id = ? AND (name = ? OR created_at = ?)`, old, r.uid, name, made); err != nil {
			return err
		}
	} else {
		// The record itself is gone, so only the name can say who has been made again, and
		// those who shared it at the time are not them.
		name = stringOf(was["name"])
		others, _ := was["namesakes"].([]any)
		for _, o := range others {
			if id, ok := intOf(o); ok {
				taken = append(taken, id)
			}
		}
	}
	if now == 0 {
		args := append(append([]any{r.uid, name}, taken...), old, made)
		if now, err = r.first(`SELECT id FROM people WHERE user_id = ? AND name = ? COLLATE NOCASE AND id NOT IN (0`+
			strings.Repeat(",?", len(taken))+`) ORDER BY id = ? DESC, created_at = ? DESC, id LIMIT 1`, args...); err != nil {
			return err
		}
	}
	isNew := was != nil && now != 0
	if now == 0 {
		if now, err = r.first(`SELECT person_id FROM person_alias WHERE user_id = ? AND alias_key = ?`, r.uid, store.CastKey(name)); err != nil {
			return err
		}
	}
	if was != nil {
		cols, err := tableColumns(r.tx, "people")
		if err != nil {
			return err
		}
		row := r.copyOf(was)
		if now == 0 {
			row["user_id"] = r.uid
			inUse, err := r.has(`SELECT 1 FROM people WHERE id = ?`, old)
			if err != nil {
				return err
			}
			if inUse {
				delete(row, "id")
			}
			if err := insertRow(r.tx, "people", cols, row); err != nil {
				return err
			}
			if now, err = r.first(`SELECT last_insert_rowid()`); err != nil {
				return err
			}
			isNew = true
		} else if isNew {
			if err := r.fill(now, cols, row); err != nil {
				return err
			}
		}
		if isNew {
			if err := r.aliases(old, now); err != nil {
				return err
			}
		}
		if err := r.hangOn(old, now); err != nil {
			return err
		}
	}
	if now == 0 {
		return nil
	}
	if was != nil {
		r.used = append(r.used, was)
	}
	r.found[old] = now
	for _, k := range r.snap["kept:person_kinds"] {
		if id, ok := intOf(k["person_id"]); ok && id == old {
			if _, err := r.tx.Exec(`INSERT OR IGNORE INTO person_kinds (person_id, kind) VALUES (?, ?)`, now, k["kind"]); err != nil {
				return err
			}
		}
	}
	return nil
}

// copyOf is a kept record as it can go back: a picture whose file has gone is not named.
func (r *restoring) copyOf(was map[string]any) map[string]any {
	row := maps.Clone(was)
	for path, source := range map[string]string{"image_path": "image_source", "signature_path": "signature_source"} {
		if name := stringOf(row[path]); name != "" && !r.there(name) {
			row[path], row[source] = "", ""
		}
	}
	return row
}

// fill gives a record made again what it lacks and keeps what it was given. A picture and the links
// go with where they came from, and a signature removed from either stays removed.
func (r *restoring) fill(now int64, cols []string, was map[string]any) error {
	goesWith := map[string]string{"image_path": "image_source", "signature_path": "signature_source", "links": "link_sources"}
	for _, c := range cols {
		v, ok := was[c]
		switch c {
		case "id", "user_id", "name", "created_at", "image_source", "signature_source", "link_sources":
			continue
		}
		if !ok {
			continue
		}
		set, args := c+" = ?", []any{v}
		if with := goesWith[c]; with != "" {
			set, args = set+", "+with+" = ?", append(args, stringOf(was[with]))
		}
		where := c + ` IN ('', 0)`
		switch c {
		case "signature_path":
			where += ` AND signature_removed = 0`
		case "signature_removed":
			where += ` AND signature_path = ''`
		}
		if _, err := r.tx.Exec(`UPDATE people SET `+set+` WHERE id = ? AND user_id = ? AND `+where,
			append(args, now, r.uid)...); err != nil {
			return err
		}
	}
	return nil
}

// aliases gives a record that is new its other names.
func (r *restoring) aliases(old, now int64) error {
	cols, err := tableColumns(r.tx, "person_alias")
	if err != nil {
		return err
	}
	for _, a := range r.snap["kept:person_alias"] {
		if id, ok := intOf(a["person_id"]); !ok || id != old {
			continue
		}
		row := maps.Clone(a)
		row["person_id"], row["user_id"] = now, r.uid
		if err := insertRow(r.tx, "person_alias", cols, row); err != nil && !store.IsConstraint(err) {
			return err
		}
	}
	return nil
}

// hangOn gives a returned record its place on the rows of other works and the waiting questions
// that lost it.
func (r *restoring) hangOn(old, now int64) error {
	for _, c := range r.snap["kept:person_cast"] {
		if id, ok := intOf(c["actor_id"]); ok && id == old {
			if _, err := r.tx.Exec(`UPDATE work_cast SET actor_id = ? WHERE id = ? AND user_id = ? AND actor_id IS NULL AND actor = ?`,
				now, c["id"], r.uid, c["actor"]); err != nil {
				return err
			}
		}
	}
	for _, c := range r.snap["kept:person_choices"] {
		if id, ok := intOf(c["person_id"]); ok && id == old {
			if _, err := r.tx.Exec(`UPDATE person_choices SET person_id = ? WHERE id = ? AND user_id = ? AND person_id IS NULL AND name_key = ?`,
				now, c["id"], r.uid, c["name_key"]); err != nil {
				return err
			}
		}
	}
	return nil
}

// character keeps a cast row's record if it is still the same one, follows a merge by the alias it
// left, and otherwise clears it: a deleted character is not made again, and its name on another
// work can be somebody else.
func (r *restoring) character(row map[string]any) error {
	id, ok := intOf(row["character_id"])
	if !ok {
		return nil
	}
	stamp := rowByID(r.snap["link:characters"], id)
	var now int64
	var err error
	if stamp == nil {
		now, err = r.first(`SELECT id FROM characters WHERE id = ? AND user_id = ?`, id, r.uid)
	} else {
		now, err = r.first(`SELECT id FROM characters WHERE id = ? AND user_id = ? AND (name = ? OR created_at = ?)`,
			id, r.uid, stamp["name"], stamp["created_at"])
		if err == nil && now == 0 {
			now, err = r.first(`SELECT character_id FROM character_alias WHERE user_id = ? AND alias_key = ?`,
				r.uid, store.CastKey(stringOf(stamp["name"])))
		}
	}
	row["character_id"] = nil
	if now != 0 {
		row["character_id"] = now
	}
	return err
}

// sticker takes off a seal that has gone. Sticker numbers are reissued, so the file says whether
// it is the same one.
func (r *restoring) sticker(row map[string]any) error {
	id, ok := intOf(row["sticker_id"])
	if !ok {
		return nil
	}
	query, args := `SELECT 1 FROM stickers WHERE id = ? AND user_id = ?`, []any{id, r.uid}
	if stamp := rowByID(r.snap["link:stickers"], id); stamp != nil {
		query, args = query+` AND path = ?`, append(args, stamp["path"])
	}
	there, err := r.has(query, args...)
	if !there {
		row["sticker_id"] = nil
	}
	return err
}

// board puts a standalone quote back on its own board, on one of the same name, or on the default
// one: the board was deleted while the quote waited, which moves the quotes it held there.
func (r *restoring) board(row map[string]any) error {
	id, ok := intOf(row["board_id"])
	if !ok {
		return nil
	}
	stamp := rowByID(r.snap["link:boards"], id)
	var now int64
	var err error
	if stamp == nil {
		now, err = r.first(`SELECT id FROM boards WHERE id = ? AND user_id = ?`, id, r.uid)
	} else {
		now, err = r.first(`SELECT id FROM boards WHERE id = ? AND user_id = ? AND (name = ? OR created_at = ?)`,
			id, r.uid, stamp["name"], stamp["created_at"])
		if err == nil && now == 0 {
			now, err = r.first(`SELECT id FROM boards WHERE user_id = ? AND name = ?`, r.uid, stamp["name"])
		}
	}
	if err == nil && now == 0 {
		now, err = defaultBoardID(r.tx, r.uid)
	}
	if err != nil {
		return err
	}
	row["board_id"] = now
	return nil
}

// keepPeopleForUndo writes what the orphan cleanup is about to remove (the role of every id, and
// the record of each that has no other role) into the bin entries whose rows point at it. It
// answers the pictures those entries now list, which the caller parks instead of deleting.
//
// BY THE CLEANUP AND NOT BY THE DELETE, because the record is still in use when the delete reads
// it, can be edited while the entry waits, and goes with a later cleanup as often as with its own.
//
// ONE COPY AN ENTRY: the record as the first cleanup after its delete took it. One made again and
// removed again is not what that delete took.
func (s *Server) keepPeopleForUndo(uid int64, kind string, personIDs []any) (images, signatures map[string]bool, err error) {
	images, signatures = map[string]bool{}, map[string]bool{}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	entries, err := queryMaps(tx, `SELECT id, payload, files FROM trash WHERE user_id = ? AND kind <> 'account'
		AND instr(payload, '"link:people"') > 0`, uid)
	if err != nil || len(entries) == 0 {
		return images, signatures, err
	}
	marks := `(?` + strings.Repeat(",?", len(personIDs)-1) + `)`
	people, err := queryMaps(tx, `SELECT p.*, EXISTS(SELECT 1 FROM person_kinds k WHERE k.person_id = p.id AND k.kind <> ?) AS stays
		FROM people p WHERE p.user_id = ? AND p.id IN `+marks, append([]any{kind, uid}, personIDs...)...)
	if err != nil {
		return nil, nil, err
	}
	going := map[int64]bool{}
	for _, p := range people {
		if stays, _ := intOf(p["stays"]); stays == 0 {
			id, _ := intOf(p["id"])
			going[id] = true
		}
	}
	for _, e := range entries {
		var snap snapshot
		if json.Unmarshal([]byte(stringOf(e["payload"])), &snap) != nil {
			continue
		}
		files := fileList(stringOf(e["files"]))
		changed := false
		for _, p := range people {
			id, _ := intOf(p["id"])
			as, err := pointedAtAs(tx, snap, p)
			if err != nil {
				return nil, nil, err
			}
			if as == 0 {
				continue
			}
			changed = true
			snap["kept:person_kinds"] = append(snap["kept:person_kinds"], map[string]any{"person_id": as, "kind": kind})
			if !going[id] || rowByID(snap["kept:people"], as) != nil {
				continue
			}
			row := maps.Clone(p)
			delete(row, "stays")
			row["id"], row["record"] = as, id
			same, err := queryMaps(tx, `SELECT id FROM people WHERE user_id = ? AND name = ? COLLATE NOCASE`, uid, p["name"])
			if err != nil {
				return nil, nil, err
			}
			var namesakes []int64
			for _, o := range ids(same, "id") {
				if !going[o] {
					namesakes = append(namesakes, o)
				}
			}
			row["namesakes"] = namesakes
			snap["kept:people"] = append(snap["kept:people"], row)
			for _, t := range []struct{ key, col, query string }{
				{"kept:person_alias", "person_id", `SELECT * FROM person_alias WHERE user_id = ? AND person_id = ?`},
				{"kept:person_cast", "actor_id", `SELECT id, actor_id, actor FROM work_cast WHERE user_id = ? AND actor_id = ?`},
				{"kept:person_choices", "person_id", `SELECT id, person_id, name_key FROM person_choices WHERE user_id = ? AND person_id = ?`},
			} {
				rows, err := queryMaps(tx, t.query, uid, id)
				if err != nil {
					return nil, nil, err
				}
				for _, r := range rows {
					r[t.col] = as
				}
				snap[t.key] = append(snap[t.key], rows...)
			}
			if img := stringOf(p["image_path"]); coverFile.MatchString(img) {
				images[img], files = true, append(files, img)
			}
			if sig := binnedSignature(p); sig != "" {
				signatures[sig], files = true, append(files, sig)
			}
		}
		if !changed {
			continue
		}
		if err := writeEntry(tx, uid, e["id"], snap, files); err != nil {
			return nil, nil, err
		}
	}
	return images, signatures, tx.Commit()
}

// pointedAtAs is the number an entry's rows know a person by, 0 when they do not point at them.
// A number is reissued and a date is only to the second, so the name comes first.
func pointedAtAs(tx *sql.Tx, snap snapshot, p map[string]any) (int64, error) {
	id, _ := intOf(p["id"])
	name, made := stringOf(p["name"]), stringOf(p["created_at"])
	has := func(query string, args ...any) (there bool, err error) {
		err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM people WHERE `+query+`)`, args...).Scan(&there)
		return there, err
	}
	if stamp := rowByID(snap["link:people"], id); stamp != nil {
		if stringOf(stamp["name"]) == name {
			return id, nil
		}
		// Renamed since, unless somebody still goes by that name and was made then.
		if stringOf(stamp["created_at"]) == made {
			other, err := has(`name = ? AND created_at = ?`, stamp["name"], made)
			if err != nil || !other {
				return id, err
			}
		}
	}
	// An earlier Undo can have brought the record back under another number, its old one taken.
	for _, stamp := range snap["link:people"] {
		was, ok := intOf(stamp["id"])
		if !ok || stringOf(stamp["name"]) != name || stringOf(stamp["created_at"]) != made {
			continue
		}
		held, err := has(`id = ? AND name = ?`, was, name)
		if err != nil || !held {
			return was, err
		}
	}
	return 0, nil
}

func writeEntry(tx *sql.Tx, uid int64, id any, snap snapshot, files []string) error {
	payload, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	list, err := json.Marshal(files)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE trash SET payload = ?, files = ? WHERE id = ? AND user_id = ?`,
		string(payload), string(list), id, uid)
	return err
}

// ---- spending a kept copy ---------------------------------------------------

// spentFiles are the pictures bin entries listed only for copies that have just been dropped.
type spentFiles struct{ images, signatures []string }

// dropSpent removes them where nothing else names them. After the commit, and after a restore has
// taken its own files back out of the bin.
func (s *Server) dropSpent(f spentFiles) {
	// Only what is still in the bin's corner: a restore has put its own back, small copies and all.
	s.removeParked(slices.DeleteFunc(append(f.images, f.signatures...), func(n string) bool {
		_, err := os.Stat(filepath.Join(s.trashDir(), n))
		return err != nil
	}))
	s.releaseSignatures(f.signatures)
}

// spendKept takes the copy of a removed person out of every entry of this reader's that holds one
// spent answers true for: once it has been brought back, or the reader has since removed something
// from that person or deleted them, no entry may write the old copy again.
func spendKept(tx *sql.Tx, uid int64, spent func(map[string]any) bool) (spentFiles, error) {
	var out spentFiles
	entries, err := queryMaps(tx, `SELECT id, payload, files FROM trash WHERE user_id = ? AND kind <> 'account'
		AND instr(payload, '"kept:people"') > 0`, uid)
	if err != nil {
		return out, err
	}
	for _, e := range entries {
		var snap snapshot
		if json.Unmarshal([]byte(stringOf(e["payload"])), &snap) != nil {
			continue
		}
		var keep []map[string]any
		gone := map[int64]bool{}
		names := map[string]bool{}
		for _, row := range snap["kept:people"] {
			if !spent(row) {
				keep = append(keep, row)
				continue
			}
			id, _ := intOf(row["id"])
			gone[id] = true
			if img := stringOf(row["image_path"]); img != "" {
				names[img], out.images = true, append(out.images, img)
			}
			if sig := binnedSignature(row); sig != "" {
				names[sig], out.signatures = true, append(out.signatures, sig)
			}
		}
		if len(gone) == 0 {
			continue
		}
		snap["kept:people"] = keep
		for key, col := range map[string]string{"kept:person_alias": "person_id", "kept:person_cast": "actor_id", "kept:person_choices": "person_id"} {
			snap[key] = slices.DeleteFunc(snap[key], func(r map[string]any) bool {
				id, ok := intOf(r[col])
				return ok && gone[id]
			})
		}
		files := slices.DeleteFunc(fileList(stringOf(e["files"])), func(n string) bool { return names[n] })
		if err := writeEntry(tx, uid, e["id"], snap, files); err != nil {
			return out, err
		}
	}
	return out, nil
}

// watchClears reads what a person's record holds before a write of the reader's, and answers what
// to run after it: if the write took something off the record, or the record itself, the bin's
// copies of that person are spent, so no later Undo puts it back.
func (s *Server) watchClears(uid, id int64) func() {
	before, err := s.personHolds(uid, id)
	return func() {
		if err != nil || before == nil {
			return
		}
		after, aerr := s.personHolds(uid, id)
		if aerr != nil || !tookOff(before, after) {
			return
		}
		s.spendKeptOf(uid, before)
	}
}

// spendKeptOf spends the copies that would have been written onto this record: of its name, made
// before it was.
func (s *Server) spendKeptOf(uid int64, record map[string]any) {
	tx, err := s.Store.DB.Begin()
	if err == nil {
		defer tx.Rollback()
		id, _ := intOf(record["id"])
		var files spentFiles
		files, err = spendKept(tx, uid, func(k map[string]any) bool {
			others, _ := k["namesakes"].([]any)
			return strings.EqualFold(stringOf(k["name"]), stringOf(record["name"])) &&
				!slices.ContainsFunc(others, func(o any) bool { n, ok := intOf(o); return ok && n == id })
		})
		if err == nil {
			if err = tx.Commit(); err == nil {
				s.dropSpent(files)
				return
			}
		}
	}
	olog.Warnf(olog.CodeTrashWrite, "[trash] could not drop the bin's copy of a person of user %d: %v", uid, err)
}

// personHolds is a person's row with their other names under "aliases", nil for no such record.
func (s *Server) personHolds(uid, id int64) (map[string]any, error) {
	rows, err := queryMaps(s.Store.DB, `SELECT p.*, (SELECT json_group_array(alias_key) FROM person_alias a
		WHERE a.person_id = p.id) AS aliases FROM people p WHERE p.id = ? AND p.user_id = ?`, id, uid)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0], nil
}

// tookOff is whether a record lost something a reader can see between two reads.
func tookOff(before, after map[string]any) bool {
	if after == nil {
		return true
	}
	for _, c := range []string{"bio", "image_path", "signature_path", "born", "died", "links", "sort_name", "note"} {
		if stringOf(before[c]) != "" && stringOf(after[c]) == "" {
			return true
		}
	}
	var had, has []string
	_ = json.Unmarshal([]byte(stringOf(before["aliases"])), &had)
	_ = json.Unmarshal([]byte(stringOf(after["aliases"])), &has)
	return slices.ContainsFunc(had, func(a string) bool { return !slices.Contains(has, a) })
}
