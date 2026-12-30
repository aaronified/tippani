package httpapi

// ATTACHING A LOOSE QUOTE TO A WORK (ADR-0996).
//
// A line is often captured before anybody knows, or cares, which book or film it
// is from. Saying so later is a MOVE, not a copy: the standalone quote goes and a
// highlight or a screen line arrives, in one transaction, with everything that was
// attached to the old row by (kind, id) re-pointed at the new one. Nothing goes to
// the bin, because nothing was thrown away — a bin row beside the new quote would
// be an invitation to restore the same line twice.
//
// NOTHING THE READER TYPED IS LOST. The work-bound tables have no column for an
// occasion, a place or a recipient, so whatever the new row cannot hold is put on
// the end of its note, space separated. attachPlan below is that whole mapping and
// the phone applies the same one offline, so a change here is a change to the
// Android app too.

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/store"
)

// attachColumns says what becomes of every column of a standalone quote. It is
// DATA RATHER THAN COMMENT because TestAttachAccountsForEveryQuoteColumn reads the
// schema and fails on a column that is not here: a column added to utterances and
// not to this list would be silently dropped by the next attach.
var attachColumns = map[string]string{
	// The row's own identity, replaced by the new row's.
	"id": "replaced", "user_id": "replaced", "dedupe_hash": "replaced", "updated_at": "replaced",
	// Copied as they stand.
	"quote": "carried", "color": "carried", "favorite": "carried", "translation": "carried",
	"language": "carried", "noted_at": "carried", "created_at": "carried", "source": "carried",
	"sticker_id": "carried", "sticker_x": "carried", "sticker_y": "carried", "review_excluded": "carried",
	// Given a field where the work has one, the note where it does not.
	"note": "carried", "locator": "placed or note", "speaker": "placed or note",
	"speaker_id": "carried with a film's actor",
	// Put on the end of the note.
	"occasion": "note", "occasion_date": "note", "occasion_circa": "note", "place": "note",
	"medium": "note", "recipient": "note", "region": "note", "work_title": "note",
	"source_author": "note", "kind": "note", "board_id": "note", "category": "note",
}

// attachMove is one table that names a quote by (kind, id) rather than by a
// foreign key, and what each of its kind words becomes.
type attachMove struct {
	table   string
	kindCol string
	idCol   string
	from    string
	book    string
	screen  string
	owned   bool // the table carries user_id, so the statement scopes by it
}

// attachMoves is every such table. attachTagTables is the one that hangs by a
// foreign key instead. TestAttachMovesEveryTableKeyedByAQuote reads the schema and
// fails on a table that names a quote and is in neither.
var attachMoves = []attachMove{
	{table: "item_reviews", kindCol: "kind", idCol: "item_id", from: "utterance", book: "book", screen: "screen"},
	{table: "item_recalls", kindCol: "kind", idCol: "item_id", from: "utterance", book: "book", screen: "screen", owned: true},
	{table: "anthology_entries", kindCol: "kind", idCol: "item_id", from: "utterance", book: "book", screen: "screen"},
	{table: "anthology_removed", kindCol: "kind", idCol: "item_id", from: "utterance", book: "book", screen: "screen"},
	{table: "source_context", kindCol: "subject", idCol: "item_id", from: "utterance", book: "annotation", screen: "dialogue", owned: true},
	// The cleanup screens call a standalone quote "quote", not "utterance".
	{table: "cleanup_ignores", kindCol: "kind", idCol: "item_id", from: "quote", book: "book", screen: "screen", owned: true},
}

// attachTagTables are copied by tag id and then removed by the quote's own cascade.
var attachTagTables = []string{"utterance_tags"}

// attachClockRe is what "reads as a time" means for a locator going onto a film or a
// show: 12:04, 1:02:33, with or without a fraction.
var attachClockRe = regexp.MustCompile(`^(?:\d+:)?\d{1,2}:\d{2}(?:[.,]\d+)?$`)

// attachWork is the work the quote is going to, as the reader knows it.
type attachWork struct {
	Kind      string `json:"kind"` // "book" | "movie"
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	MediaType string `json:"media_type,omitempty"` // movie | show | game
	// Who the work is by: a book's author, a film's director, a game's studio.
	by string
}

// attachQuote is what the mapping reads off the standalone quote.
type attachQuote struct {
	Text, Note, Speaker, Occasion, OccasionDate, Place, Medium, Recipient, Region string
	WorkTitle, SourceAuthor, Locator, Kind, Category, Board                       string
	Circa                                                                         bool
	SpeakerID                                                                     sql.NullInt64
}

// attachCastRow is one live line of the work's cast, in billing order.
type attachCastRow struct{ character, actor string }

// attachPlan is where each part of the quote lands on the new row.
type attachPlan struct {
	note      string
	location  string // a book's page
	timestamp string // a film's or a show's time
	character string
	actor     string
	actorID   sql.NullInt64
}

// planAttach is the mapping, with no database in it.
//
// authors is who the work is by, folded; authorIDs the person records credited as
// its author.
func planAttach(q attachQuote, work attachWork, cast []attachCastRow, seps metadata.CreditSeps,
	authors map[string]bool, authorIDs map[int64]bool) attachPlan {
	var p attachPlan
	var extra []string
	add := func(v string) {
		if v = strings.TrimSpace(v); v != "" {
			extra = append(extra, v)
		}
	}
	// madeBy: every name in the string is one the work is by.
	madeBy := func(s string) bool {
		names := metadata.SplitCredits(s, seps)
		for _, n := range names {
			if !authors[store.CastKey(n)] {
				return false
			}
		}
		return len(names) > 0
	}

	// ---- the locator ----
	if loc := strings.TrimSpace(q.Locator); loc != "" {
		switch {
		case work.Kind == "book":
			p.location = loc
		case work.MediaType != "game" && attachClockRe.MatchString(loc):
			p.timestamp = loc
		default:
			add(loc)
		}
	}

	// ---- the speaker ----
	if speaker := strings.TrimSpace(q.Speaker); speaker != "" {
		isAuthor := work.Kind == "book" &&
			((q.SpeakerID.Valid && authorIDs[q.SpeakerID.Int64]) || madeBy(speaker))
		if !isAuthor {
			names := metadata.SplitCredits(speaker, seps)
			if c, ok := attachCharacters(cast, names); ok {
				p.character = c
			} else if a, c, ok := attachActors(cast, names); ok && work.Kind == "movie" {
				p.actor, p.character = a, c
				if len(names) == 1 {
					p.actorID = q.SpeakerID
				}
			} else {
				add(speaker)
			}
		}
	}

	// ---- everything with no field of its own ----
	add(q.Occasion)
	add(attachDate(q.OccasionDate, q.Circa))
	add(q.Place)
	add(q.Medium)
	add(q.Recipient)
	add(q.Region)
	if store.CastKey(q.WorkTitle) != store.CastKey(work.Title) {
		add(q.WorkTitle)
	}
	if !madeBy(q.SourceAuthor) {
		add(q.SourceAuthor)
	}
	kind := q.Kind
	if kind == "other" {
		kind = ""
	}
	add(kind)
	add(q.Board) // "" for the default board
	if q.Category != "other" && q.Category != kind {
		add(q.Category)
	}

	p.note = q.Note
	if len(extra) > 0 {
		p.note = strings.TrimSpace(q.Note + " " + strings.Join(extra, " "))
	}
	return p
}

// attachCharacters answers with the cast's own spelling when EVERY name is a
// character of the work, and fits the field.
func attachCharacters(cast []attachCastRow, names []string) (string, bool) {
	var out []string
	for _, n := range names {
		key, found := store.CastKey(n), ""
		for _, c := range cast {
			if key != "" && store.CastKey(c.character) == key {
				found = c.character
				break
			}
		}
		if found == "" {
			return "", false
		}
		out = append(out, found)
	}
	joined := strings.Join(out, ", ")
	return joined, len(out) > 0 && len([]rune(joined)) <= 128
}

// attachActors is the same for performers. The character comes with them only
// where each plays exactly one part in this work; two parts is a choice the reader
// did not make.
func attachActors(cast []attachCastRow, names []string) (actor, character string, ok bool) {
	var actors, parts []string
	sure := true
	for _, n := range names {
		key, found := store.CastKey(n), ""
		played := map[string]string{}
		for _, c := range cast {
			if key == "" || store.CastKey(c.actor) != key {
				continue
			}
			if found == "" {
				found = c.actor
			}
			if c.character != "" {
				played[store.CastKey(c.character)] = c.character
			}
		}
		if found == "" {
			return "", "", false
		}
		actors = append(actors, found)
		if len(played) != 1 {
			sure = false
		}
		for _, v := range played {
			parts = append(parts, v)
		}
	}
	actor = strings.Join(actors, ", ")
	if len(actors) == 0 || len([]rune(actor)) > 128 {
		return "", "", false
	}
	if character = strings.Join(parts, ", "); !sure || len([]rune(character)) > 128 {
		character = ""
	}
	return actor, character, true
}

// attachDate writes a stored partial date into a note: "1944", "1944-03-04",
// "c. 399 BCE". The stored shape is YYYY[-MM[-DD]] with a leading "-" for BCE.
func attachDate(d string, circa bool) string {
	if d == "" {
		return ""
	}
	bce := strings.HasPrefix(d, "-")
	d = strings.TrimLeft(strings.TrimPrefix(d, "-"), "0")
	if bce {
		d += " BCE"
	}
	if circa {
		d = "c. " + d
	}
	return d
}

type attachReq struct {
	BookID  *int64 `json:"book_id"`
	MovieID *int64 `json:"movie_id"`
}

// POST /quotes/{id}/attach — move a standalone quote onto a book, film, show or game.
func (s *Server) handleAttachUtterance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid quote id")
		return
	}
	var req attachReq
	if !decodeBody(w, r, &req) {
		return
	}
	if (req.BookID == nil) == (req.MovieID == nil) {
		writeErr(w, http.StatusBadRequest, "send one of book_id or movie_id")
		return
	}
	uid := userID(r)

	tx, err := s.Store.DB.Begin()
	if err != nil {
		internalError(w, r, "attach quote: begin", err)
		return
	}
	defer tx.Rollback()

	var q attachQuote
	var boardID int64
	var date, board sql.NullString
	err = tx.QueryRow(`
		SELECT u.quote, COALESCE(u.note, ''), u.speaker, COALESCE(u.occasion, ''), u.occasion_date,
		       COALESCE(u.place, ''), COALESCE(u.medium, ''), u.recipient, u.region, u.work_title,
		       u.source_author, u.locator, u.kind, u.category, u.occasion_circa, u.speaker_id,
		       u.board_id, b.name
		  FROM utterances u LEFT JOIN boards b ON b.id = u.board_id AND b.user_id = u.user_id
		 WHERE u.id = ? AND u.user_id = ?`, id, uid).
		Scan(&q.Text, &q.Note, &q.Speaker, &q.Occasion, &date, &q.Place, &q.Medium, &q.Recipient,
			&q.Region, &q.WorkTitle, &q.SourceAuthor, &q.Locator, &q.Kind, &q.Category, &q.Circa,
			&q.SpeakerID, &boardID, &board)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "quote not found")
		return
	}
	if err != nil {
		internalError(w, r, "attach quote: read quote", err)
		return
	}
	q.OccasionDate = date.String
	if boardID != usualBoardID(tx, uid) {
		q.Board = board.String
	}

	// The work, scoped by owner in the statement that reads it.
	work := attachWork{Kind: "book"}
	target := "annotation"
	if req.BookID != nil {
		work.ID = *req.BookID
		err = tx.QueryRow(`SELECT title, COALESCE(author, '') FROM books WHERE id = ? AND user_id = ?`,
			work.ID, uid).Scan(&work.Title, &work.by)
	} else {
		work.Kind, work.ID, target = "movie", *req.MovieID, "dialogue"
		err = tx.QueryRow(`SELECT title, COALESCE(director, ''), media_type FROM movies WHERE id = ? AND user_id = ?`,
			work.ID, uid).Scan(&work.Title, &work.by, &work.MediaType)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, work.Kind+" not found")
		return
	}
	if err != nil {
		internalError(w, r, "attach quote: read work", err)
		return
	}
	table, column := "annotations", "book_id"
	if work.Kind == "movie" {
		table, column = "dialogues", "movie_id"
	}

	// A work that already holds the line keeps its copy and the loose one stays.
	hash := store.DedupeHash(q.Text)
	existing, err := lineOnWork(tx, table, column, work.ID, hash)
	if err != nil {
		internalError(w, r, "attach quote: duplicate check", err)
		return
	}
	if existing != 0 {
		// Released before reading it back: the pool is small and this handler
		// still holds one of its connections.
		tx.Rollback()
		s.writeAttachDuplicate(w, r, uid, work, existing)
		return
	}

	seps := s.creditSeps(tx, uid)
	cast, authors, authorIDs, err := attachNames(tx, uid, work, seps)
	if err != nil {
		internalError(w, r, "attach quote: read work names", err)
		return
	}
	p := planAttach(q, work, cast, seps, authors, authorIDs)

	newID, err := nextID(tx, table)
	if err != nil {
		internalError(w, r, "attach quote: id", err)
		return
	}
	// COPIED BY THE DATABASE, column for column, so a sticker's position or the
	// moment a line was noted cannot be lost on the way through a Go struct.
	const carried = `quote, color, favorite, translation, language, noted_at, created_at, source,
		sticker_id, sticker_x, sticker_y, review_excluded`
	if work.Kind == "book" {
		_, err = tx.Exec(`INSERT INTO annotations
			(id, book_id, dedupe_hash, note, location, character, updated_at, `+carried+`)
			SELECT ?, ?, ?, ?, ?, ?, datetime('now'), `+carried+`
			  FROM utterances WHERE id = ? AND user_id = ?`,
			// NOTHING IS NULL, NOT '': a later import fills what is missing with
			// COALESCE, and '' is a value to it. `character` here is NOT NULL.
			newID, work.ID, hash, nullable(p.note), nullable(p.location), p.character, id, uid)
	} else {
		if p.actor == "" {
			p.actor = autofillActor(tx, "movie", work.ID, p.character, "")
			if len([]rune(p.actor)) > 128 {
				p.actor = ""
			}
		}
		_, err = tx.Exec(`INSERT INTO dialogues
			(id, movie_id, dedupe_hash, note, timestamp, character, actor, actor_id, updated_at, `+carried+`)
			SELECT ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), `+carried+`
			  FROM utterances WHERE id = ? AND user_id = ?`,
			// NULL for the same reason, and a line with no time sorts after the timed ones.
			newID, work.ID, hash, nullable(p.note), nullable(p.timestamp), nullable(p.character), nullable(p.actor),
			p.actorID, id, uid)
	}
	if err != nil {
		internalError(w, r, "attach quote: insert", err)
		return
	}
	if err := moveQuoteRows(tx, uid, id, newID, target, work.Kind); err != nil {
		internalError(w, r, "attach quote: move", err)
		return
	}
	// Last, and only now: the triggers on this delete clear every table above, so
	// anything not re-pointed by here is gone.
	if _, err := tx.Exec(`DELETE FROM utterances WHERE id = ? AND user_id = ?`, id, uid); err != nil {
		internalError(w, r, "attach quote: remove the loose one", err)
		return
	}
	castKind := "book"
	if work.Kind == "movie" {
		castKind = "movie"
		if err := store.SyncQuotePerson(tx, uid, store.KindScreen, newID, seps); err != nil {
			internalError(w, r, "attach quote: speaker link", err)
			return
		}
	}
	if err := store.SyncQuoteCast(tx, uid, castKind, newID, seps); err != nil {
		internalError(w, r, "attach quote: cast link", err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, "attach quote: commit", err)
		return
	}
	olog.Tracef("[quotes] attach uid=%d quote=%d -> %s %d on %s %d", uid, id, target, newID, work.Kind, work.ID)

	body := map[string]any{"kind": target, "id": newID, "work": work}
	row, err := s.fetchAttached(uid, target, newID)
	if err != nil {
		internalError(w, r, "attach quote: read back", err)
		return
	}
	body[target] = row
	writeJSON(w, http.StatusOK, body)
}

// lineOnWork answers with the work's own row holding these words, or 0.
//
// THE WORDS ARE COMPARED, NOT ONLY THE STORED HASH: a show's or a game's line is
// hashed with its episode or quest (store.DialogueDedupeHash), and a standalone
// quote has neither to match it with.
func lineOnWork(tx *sql.Tx, table, column string, workID int64, hash string) (int64, error) {
	rows, err := tx.Query(`SELECT id, COALESCE(quote, ''), dedupe_hash FROM `+table+
		` WHERE `+column+` = ? ORDER BY id`, workID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var text, stored string
		if err := rows.Scan(&id, &text, &stored); err != nil {
			return 0, err
		}
		if stored == hash || store.DedupeHash(text) == hash {
			return id, nil
		}
	}
	return 0, rows.Err()
}

// writeAttachDuplicate is the refusal: nothing was changed, and the answer names
// the work that already holds the line.
func (s *Server) writeAttachDuplicate(w http.ResponseWriter, r *http.Request, uid int64, work attachWork, existing int64) {
	target := "annotation"
	if work.Kind == "movie" {
		target = "dialogue"
	}
	row, err := s.fetchAttached(uid, target, existing)
	if err != nil {
		internalError(w, r, "attach quote: read the duplicate", err)
		return
	}
	writeJSON(w, http.StatusConflict, map[string]any{
		"error": work.Title + " already has this quote", "work": work, "existing": row,
	})
}

func (s *Server) fetchAttached(uid int64, target string, id int64) (any, error) {
	if target == "dialogue" {
		return s.fetchDialogue(uid, id)
	}
	return s.fetchAnnotation(uid, id)
}

// moveQuoteRows re-points everything hanging off the standalone quote at the new
// row. It must run before the quote is deleted.
func moveQuoteRows(tx *sql.Tx, uid, from, to int64, target, workKind string) error {
	for _, m := range attachMoves {
		word := m.book
		if workKind == "movie" {
			word = m.screen
		}
		stmt := `UPDATE ` + m.table + ` SET ` + m.kindCol + ` = ?, ` + m.idCol + ` = ? WHERE ` +
			m.kindCol + ` = ? AND ` + m.idCol + ` = ?`
		args := []any{word, to, m.from, from}
		if m.owned {
			stmt += ` AND user_id = ?`
			args = append(args, uid)
		}
		if _, err := tx.Exec(stmt, args...); err != nil {
			return err
		}
	}
	for _, t := range attachTagTables {
		if _, err := tx.Exec(`INSERT INTO `+target+`_tags (`+target+`_id, tag_id)
			SELECT ?, tag_id FROM `+t+` WHERE utterance_id = ?`, to, from); err != nil {
			return err
		}
	}
	return nil
}

// attachNames reads who the work is by and who is on its cast.
func attachNames(tx *sql.Tx, uid int64, work attachWork, seps metadata.CreditSeps) (
	cast []attachCastRow, authors map[string]bool, authorIDs map[int64]bool, err error) {
	authors, authorIDs = map[string]bool{}, map[int64]bool{}
	for _, n := range metadata.SplitCredits(work.by, seps) {
		authors[store.CastKey(n)] = true
	}
	if work.Kind == "book" {
		rows, err := tx.Query(`SELECT person_id FROM work_person
			WHERE user_id = ? AND kind = 'book' AND work_id = ? AND role = 'author'`, uid, work.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return nil, nil, nil, err
			}
			authorIDs[id] = true
		}
		if err := rows.Err(); err != nil {
			return nil, nil, nil, err
		}
	}
	rows, err := tx.Query(`SELECT character, actor FROM work_cast
		WHERE user_id = ? AND kind = ? AND work_id = ? AND origin <> ? ORDER BY billing, id`,
		uid, work.Kind, work.ID, castRemoved)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c attachCastRow
		if err := rows.Scan(&c.character, &c.actor); err != nil {
			return nil, nil, nil, err
		}
		cast = append(cast, c)
	}
	return cast, authors, authorIDs, rows.Err()
}

// usualBoardID is the board a quote lands on when nobody names one, read without
// making it: defaultBoardID creates and remembers, and a read has no business
// doing either.
func usualBoardID(tx *sql.Tx, uid int64) int64 {
	var id int64
	err := tx.QueryRow(`SELECT b.id FROM users u JOIN boards b
		ON b.user_id = u.id AND b.id = CAST(json_extract(u.preferences, '$.defaultBoardId') AS INTEGER)
		WHERE u.id = ? AND COALESCE(u.preferences, '') <> ''`, uid).Scan(&id)
	if err == nil {
		return id
	}
	_ = tx.QueryRow(`SELECT id FROM boards WHERE user_id = ? ORDER BY pos, id LIMIT 1`, uid).Scan(&id)
	return id
}
