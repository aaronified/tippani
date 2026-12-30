package httpapi

// Attaching a standalone quote to a work (ADR-0996), used as a client uses it.
//
// WHAT THIS FILE KNOWS, AND WHY. The API is what a client sees, so the routes and
// JSON field names are used throughout. Declared exceptions:
//
//   - Two tests read the SCHEMA: "every column of a standalone quote is accounted
//     for" and "every table that names a quote is moved" are claims about tables,
//     and no request can enumerate them. Both fail when a migration adds one.
//   - The move test reads and writes the side tables directly where no route does:
//     a source_context row comes from a parsed file and a cleanup_ignores row from
//     a sweep, and what a moved row looks like in item_recalls has no endpoint.
//   - Three things are set on the loose quote in the database because no request
//     sets them on a quote that has a history: an old created_at, exclusion from
//     the quiz, and which of two namesakes its speaker is. dialogues.actor_id,
//     which no answer carries, is read back there too.

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type attachResp struct {
	Kind       string          `json:"kind"`
	ID         int64           `json:"id"`
	Work       attachWork      `json:"work"`
	Annotation *annotationRow  `json:"annotation"`
	Dialogue   *dialogueRow    `json:"dialogue"`
	Error      string          `json:"error"`
	Existing   *map[string]any `json:"existing"`
}

func attach(t *testing.T, c *testClient, quote int64, body map[string]any) attachResp {
	t.Helper()
	return decode[attachResp](t, c.mustDo("POST", "/quotes/"+itoa(quote)+"/attach", body, http.StatusOK))
}

func newBook(t *testing.T, c *testClient, title, author string) int64 {
	t.Helper()
	return decode[bookDetail](t, c.mustDo("POST", "/books",
		map[string]any{"title": title, "author": author}, http.StatusCreated)).ID
}

func newScreen(t *testing.T, c *testClient, title, media, director string) int64 {
	t.Helper()
	return decode[movieDetail](t, c.mustDo("POST", "/movies",
		map[string]any{"title": title, "media_type": media, "director": director}, http.StatusCreated)).ID
}

func quoteCount(t *testing.T, c *testClient) int {
	t.Helper()
	return len(decode[utterancesResp](t, c.mustDo("GET", "/quotes", nil, http.StatusOK)).Utterances)
}

func schemaNames(t *testing.T, s *Server, query string, args ...any) []string {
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

func TestAttachAccountsForEveryQuoteColumn(t *testing.T) {
	s := newTestServer(t)
	cols := schemaNames(t, s, `SELECT name FROM pragma_table_info('utterances')`)
	for _, c := range cols {
		if attachColumns[c] == "" {
			t.Errorf("utterances.%s has no place in attachColumns: attaching a quote would drop it", c)
		}
	}
	for c := range attachColumns {
		if !slices.Contains(cols, c) {
			t.Errorf("attachColumns names %q, which utterances does not have", c)
		}
	}
}

func TestAttachMovesEveryTableKeyedByAQuote(t *testing.T) {
	s := newTestServer(t)
	keyed := map[string]string{} // table -> how the schema says it names a quote

	// A table the schema clears when a standalone quote is deleted.
	cleared := regexp.MustCompile(`(?i)DELETE\s+FROM\s+(\w+)`)
	for _, body := range schemaNames(t, s,
		`SELECT sql FROM sqlite_master WHERE type = 'trigger' AND tbl_name = 'utterances' AND sql LIKE '%AFTER DELETE%'`) {
		for _, m := range cleared.FindAllStringSubmatch(body, -1) {
			if !strings.HasSuffix(m[1], "_fts") {
				keyed[m[1]] = "a delete trigger"
			}
		}
	}
	for _, table := range schemaNames(t, s,
		`SELECT name FROM sqlite_master WHERE type = 'table' AND sql NOT LIKE 'CREATE VIRTUAL%'`) {
		// A foreign key onto the quote.
		if len(schemaNames(t, s, `SELECT "from" FROM pragma_foreign_key_list(?) WHERE "table" = 'utterances'`, table)) > 0 {
			keyed[table] = "a foreign key"
		}
		// A column that names a row by id without saying so to SQLite.
		for _, col := range schemaNames(t, s, `SELECT name FROM pragma_table_info(?)`, table) {
			if col == "item_id" || col == "utterance_id" || col == "quote_id" {
				keyed[table] = "a " + col + " column"
			}
		}
	}

	excused := map[string]string{
		"abs_editions":      "item_id is Audiobookshelf's own id",
		"grimmory_editions": "item_id is Grimmory's",
		"sync_changes":      "the sync log, written by the triggers on both rows",
	}
	handled := slices.Clone(attachTagTables)
	for _, m := range attachMoves {
		handled = append(handled, m.table)
	}
	for table, how := range keyed {
		if !slices.Contains(handled, table) && excused[table] == "" {
			t.Errorf("%s names a quote by %s and attaching one does not move it: add it to attachMoves", table, how)
		}
	}
	for _, table := range handled {
		if keyed[table] == "" {
			t.Errorf("attach moves %s, which the schema no longer ties to a quote", table)
		}
	}
}

func TestAttachToABookMovesEverything(t *testing.T) {
	s := newTestServer(t)
	h := s.Handler()
	c := signupAdmin(t, h)
	book := newBook(t, c, "The Demon-Haunted World", "Carl Sagan")
	seal := uploadSticker(t, c, "seal.png", "Seal", tinyPNG(t))

	u := newUtterance(t, c, map[string]any{
		"quote": "Science is a candle in the dark.", "note": "Read this aloud.",
		"speaker": "Carl Sagan", "work_title": "the demon-haunted world", "source_author": "Carl Sagan",
		"occasion": "Preface", "occasion_date": "1995-03", "occasion_circa": true, "place": "Ithaca",
		"medium": "print", "recipient": "Ann", "region": "New York", "locator": "p. 26",
		"kind": "essay", "category": "speech", "color": "blue", "favorite": true,
		"tags": []string{"science", "light"}, "translation": "La ciencia es una vela.", "language": "English",
		"noted_at": "2024-02-03", "source": "ocr", "sticker_id": seal.ID, "sticker_x": 0.25, "sticker_y": 0.5,
	})

	// Its history: a review, a recall, a place in an anthology, a removal from
	// another, what the file said around it and a cleanup the reader waved off.
	c.mustDo("POST", "/review/answer", map[string]any{"kind": kindUtterance, "id": u.ID, "result": "got", "mode": "daily"}, http.StatusOK)
	kept := newAnthology(t, c, "Kept")
	dropped := newAnthology(t, c, "Dropped")
	addEntries(t, c, kept.ID, []map[string]any{{"kind": "utterance", "item_id": u.ID}})
	addEntries(t, c, dropped.ID, []map[string]any{{"kind": "utterance", "item_id": u.ID}})
	c.mustDo("DELETE", "/anthologies/"+itoa(dropped.ID)+"/entries/utterance/"+itoa(u.ID), nil, http.StatusNoContent)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.Store.DB.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO work_sources (id, user_id, subject, role, format, path) VALUES (1, 1, 'utterance', 'text', 'txt', 'x')`)
	exec(`INSERT INTO source_context (user_id, source_id, subject, item_id, body, unit, stored_before, stored_after)
	      VALUES (1, 1, 'utterance', ?, 'around it', 'paragraph', 0, 0)`, u.ID)
	exec(`INSERT INTO cleanup_ignores (user_id, kind, item_id, field, rule, match_hash) VALUES (1, 'quote', ?, 'quote', 'r', 'h')`, u.ID)
	// Dated long ago and kept out of the quiz, so that a move which forgot either shows.
	const noted = "2020-01-02 03:04:05"
	exec(`UPDATE utterances SET created_at = ?, review_excluded = 1 WHERE id = ?`, noted, u.ID)
	u.CreatedAt = noted

	got := attach(t, c, u.ID, map[string]any{"book_id": book})
	if got.Kind != "annotation" || got.Annotation == nil || got.Annotation.ID != got.ID || got.Work.Kind != "book" ||
		got.Work.Title != "The Demon-Haunted World" {
		t.Fatalf("answer: %+v", got)
	}
	a := got.Annotation
	// The speaker is the book's author and the typed title and author repeat the
	// book, so none of the three is in the note.
	const note = "Read this aloud. Preface c. 1995-03 Ithaca print Ann New York essay speech"
	if a.Note != note {
		t.Errorf("note = %q, want %q", a.Note, note)
	}
	if a.Quote != u.Quote || a.Location != "p. 26" || a.Character != "" || a.Color != "blue" || !a.Favorite ||
		a.Translation != u.Translation || a.Language != "English" || a.NotedAt != u.NotedAt || a.BookID != book {
		t.Errorf("carried fields: %+v", a)
	}
	if a.StickerID == nil || *a.StickerID != seal.ID || a.StickerX == nil || *a.StickerX != 0.25 {
		t.Errorf("sticker: %v %v", a.StickerID, a.StickerX)
	}
	if a.StickerY == nil || *a.StickerY != 0.5 || !a.ReviewExcluded || a.CreatedAt != noted {
		t.Errorf("sticker y %v, excluded %v, created %q", a.StickerY, a.ReviewExcluded, a.CreatedAt)
	}
	if !slices.Equal(a.Tags, []string{"light", "science"}) && !slices.Equal(a.Tags, []string{"science", "light"}) {
		t.Errorf("tags: %v", a.Tags)
	}
	var source, created, before string
	if err := s.Store.DB.QueryRow(`SELECT source, created_at FROM annotations WHERE id = ?`, got.ID).Scan(&source, &created); err != nil {
		t.Fatal(err)
	}
	before = u.CreatedAt
	if source != "ocr" || (before != "" && created != before) {
		t.Errorf("source %q, created %q (was %q)", source, created, before)
	}

	// The loose one is gone, and not to the bin.
	if quoteCount(t, c) != 0 {
		t.Error("the standalone quote is still there")
	}
	if n := len(binOf(t, c).Trash); n != 0 {
		t.Errorf("%d in the bin: a move throws nothing away", n)
	}

	count := func(q string, args ...any) (n int) {
		t.Helper()
		if err := s.Store.DB.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, m := range attachMoves {
		word := m.book
		if n := count(fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s = ? AND %s = ?`, m.table, m.kindCol, m.idCol), word, got.ID); n == 0 {
			t.Errorf("%s: nothing moved to %s %d", m.table, word, got.ID)
		}
		if n := count(fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s = ?`, m.table, m.kindCol), m.from); n != 0 {
			t.Errorf("%s: %d rows still under %q", m.table, n, m.from)
		}
	}
	entries := getAnthology(t, c, kept.ID).Entries
	if len(entries) != 1 || entries[0].Kind != "book" || entries[0].ItemID != got.ID {
		t.Errorf("anthology entries: %+v", entries)
	}
}

func TestAttachWhereTheSpeakerGoes(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	c.mustDo("POST", "/books/"+itoa(book)+"/cast", map[string]any{"character": "Mr Knightley"}, http.StatusCreated)
	film := newScreen(t, c, "Sholay", "movie", "Ramesh Sippy")
	cast := "/movies/" + itoa(film) + "/cast"
	c.mustDo("POST", cast, map[string]any{"character": "Gabbar", "actor": "Amjad Khan"}, http.StatusCreated)
	c.mustDo("POST", cast, map[string]any{"character": "Veeru", "actor": "Dharmendra"}, http.StatusCreated)
	c.mustDo("POST", cast, map[string]any{"character": "Jai", "actor": "Amitabh Bachchan"}, http.StatusCreated)
	c.mustDo("POST", cast, map[string]any{"character": "Narrator", "actor": "Amitabh Bachchan"}, http.StatusCreated)
	game := newScreen(t, c, "Portal", "game", "Valve")
	n := 0
	loose := func(extra map[string]any) int64 {
		n++
		body := map[string]any{"quote": fmt.Sprintf("line %d", n)}
		for k, v := range extra {
			body[k] = v
		}
		return newUtterance(t, c, body).ID
	}

	// A character of the book, spelled the cast's way.
	a := attach(t, c, loose(map[string]any{"speaker": "mr knightley"}), map[string]any{"book_id": book}).Annotation
	if a.Character != "Mr Knightley" || a.Note != "" {
		t.Errorf("book character: %+v", a)
	}
	// Anybody else goes into the note, and so does a title of some other book.
	a = attach(t, c, loose(map[string]any{"speaker": "A reviewer", "work_title": "Persuasion", "source_author": "R. W."}),
		map[string]any{"book_id": book}).Annotation
	if a.Character != "" || a.Note != "A reviewer Persuasion R. W." {
		t.Errorf("a stranger: %q %q", a.Character, a.Note)
	}

	// A character of the film brings who played them, and a time reads as one.
	d := attach(t, c, loose(map[string]any{"speaker": "Gabbar", "locator": "1:02:33"}), map[string]any{"movie_id": film}).Dialogue
	if d.Character != "Gabbar" || d.Actor != "Amjad Khan" || d.Timestamp != "1:02:33" || d.Note != "" {
		t.Errorf("film character: %+v", d)
	}
	// A performer with one part brings the part; a locator that is not a time is a note.
	d = attach(t, c, loose(map[string]any{"speaker": "Dharmendra", "locator": "the water tank"}), map[string]any{"movie_id": film}).Dialogue
	if d.Actor != "Dharmendra" || d.Character != "Veeru" || d.Timestamp != "" || d.Note != "the water tank" {
		t.Errorf("performer: %+v", d)
	}
	// With two parts the reader did not say which.
	d = attach(t, c, loose(map[string]any{"speaker": "Amitabh Bachchan"}), map[string]any{"movie_id": film}).Dialogue
	if d.Actor != "Amitabh Bachchan" || d.Character != "" {
		t.Errorf("performer of two parts: %+v", d)
	}
	// One stranger among the names sends the whole credit to the note.
	d = attach(t, c, loose(map[string]any{"speaker": "Gabbar & Sambha"}), map[string]any{"movie_id": film}).Dialogue
	if d.Character != "" || d.Note != "Gabbar & Sambha" {
		t.Errorf("half a credit: %+v", d)
	}
	// A game has no time, and an old date keeps its era.
	got := attach(t, c, loose(map[string]any{"locator": "12:00", "occasion_date": "-0399", "occasion_circa": true, "work_title": "Portal", "source_author": "Valve"}),
		map[string]any{"movie_id": game})
	if got.Dialogue.Timestamp != "" || got.Dialogue.Note != "12:00 c. 399 BCE" || got.Work.MediaType != "game" {
		t.Errorf("game: %+v %+v", got.Work, got.Dialogue)
	}
}

func TestAttachNamesABoardOnlyWhenTheReaderChoseIt(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	// The first quote makes the default board.
	usual := newUtterance(t, c, map[string]any{"quote": "one"})
	board := decode[boardRow](t, c.mustDo("POST", "/boards", map[string]any{"name": "Toasts"}, http.StatusCreated))
	other := newUtterance(t, c, map[string]any{"quote": "two", "board_id": board.ID})
	if n := attach(t, c, usual.ID, map[string]any{"book_id": book}).Annotation.Note; n != "" {
		t.Errorf("default board and empty values were written down: %q", n)
	}
	if n := attach(t, c, other.ID, map[string]any{"book_id": book}).Annotation.Note; n != "Toasts" {
		t.Errorf("note = %q, want the board's name", n)
	}
}

func TestAttachRefusesAQuoteTheWorkAlreadyHolds(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	ann := decode[annotationRow](t, c.mustDo("POST", "/annotations",
		map[string]any{"book_id": book, "quote": "Badly done, Emma!"}, http.StatusCreated))
	u := newUtterance(t, c, map[string]any{"quote": "badly   done, emma!", "tags": []string{"sting"}, "occasion": "Box Hill"})

	rec := c.mustDo("POST", "/quotes/"+itoa(u.ID)+"/attach", map[string]any{"book_id": book}, http.StatusConflict)
	got := decode[attachResp](t, rec)
	if got.Work.Title != "Emma" || got.Work.ID != book || got.Existing == nil || !strings.Contains(got.Error, "Emma") ||
		int64((*got.Existing)["id"].(float64)) != ann.ID {
		t.Fatalf("the refusal does not name the work and its copy: %s", rec.Body)
	}
	still := decode[utterancesResp](t, c.mustDo("GET", "/quotes", nil, http.StatusOK)).Utterances
	if len(still) != 1 || still[0].Occasion != "Box Hill" || len(still[0].Tags) != 1 {
		t.Fatalf("the loose quote was changed: %+v", still)
	}
}

func TestAttachIsTheReadersOwn(t *testing.T) {
	s := newTestServer(t)
	h := s.Handler()
	alice := signupAdmin(t, h)
	bob := addUser(t, h, alice, "bob")
	book := newBook(t, alice, "Emma", "Jane Austen")
	film := newScreen(t, alice, "Sholay", "movie", "")
	mine := newUtterance(t, alice, map[string]any{"quote": "hers"})
	bobs := newUtterance(t, bob, map[string]any{"quote": "his"})
	bobBook := newBook(t, bob, "Emma", "Jane Austen")

	// Another reader's quote, then another reader's book and film.
	bob.mustDo("POST", "/quotes/"+itoa(mine.ID)+"/attach", map[string]any{"book_id": bobBook}, http.StatusNotFound)
	bob.mustDo("POST", "/quotes/"+itoa(bobs.ID)+"/attach", map[string]any{"book_id": book}, http.StatusNotFound)
	bob.mustDo("POST", "/quotes/"+itoa(bobs.ID)+"/attach", map[string]any{"movie_id": film}, http.StatusNotFound)
	if quoteCount(t, alice) != 1 || quoteCount(t, bob) != 1 {
		t.Fatal("a refused attach moved something")
	}
	for _, body := range []map[string]any{{}, {"book_id": book, "movie_id": film}} {
		alice.mustDo("POST", "/quotes/"+itoa(mine.ID)+"/attach", body, http.StatusBadRequest)
	}
	alice.mustDo("POST", "/quotes/0/attach", map[string]any{"book_id": book}, http.StatusBadRequest)
	(&testClient{t: t, h: h}).mustDo("POST", "/quotes/"+itoa(mine.ID)+"/attach", map[string]any{"book_id": book}, http.StatusUnauthorized)
}

func TestAttachAnswersARetryWithTheFirstAnswer(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	u := newUtterance(t, c, map[string]any{"quote": "once"})
	path, body := "/quotes/"+itoa(u.ID)+"/attach", map[string]any{"book_id": book}

	first := postKeyed(t, c, "POST", path, body, "attach-1")
	again := postKeyed(t, c, "POST", path, body, "attach-1")
	if first.Code != http.StatusOK || again.Code != http.StatusOK || !bytes.Equal(first.Body.Bytes(), again.Body.Bytes()) {
		t.Fatalf("retry: %d %s then %d %s", first.Code, first.Body, again.Code, again.Body)
	}
}

func TestAttachReachesThePhone(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	u := newUtterance(t, c, map[string]any{"quote": "seen twice"})
	p := &phone{t: t, c: c, rows: emptyMirror()}
	p.sync()

	got := attach(t, c, u.ID, map[string]any{"book_id": book})
	p.sync()
	if _, still := p.rows["utterances"][u.ID]; still {
		t.Error("the phone still holds the loose quote")
	}
	if !strings.Contains(p.rows["annotations"][got.ID], "seen twice") {
		t.Errorf("the phone never got the highlight: %v", p.rows["annotations"])
	}
}

// THE SAME MOVE ONTO A FILM, with every destination written out here: read from
// attachMoves, a wrong kind word there would be asked for and found.
func TestAttachToAFilmMovesEverything(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	film := newScreen(t, c, "Sholay", "movie", "Ramesh Sippy")
	c.mustDo("POST", "/movies/"+itoa(film)+"/cast", map[string]any{"character": "Gabbar", "actor": "Amjad Khan"}, http.StatusCreated)
	seal := uploadSticker(t, c, "seal.png", "Seal", tinyPNG(t))
	u := newUtterance(t, c, map[string]any{
		"quote": "Kitne aadmi the?", "note": "The cave.", "speaker": "Amjad Khan", "locator": "0:41:10",
		"color": "blue", "favorite": true, "tags": []string{"menace"}, "translation": "How many men were there?",
		"language": "Hindi", "noted_at": "2024-02-03", "source": "ocr",
		"sticker_id": seal.ID, "sticker_x": 0.25, "sticker_y": 0.5,
	})

	c.mustDo("POST", "/review/answer", map[string]any{"kind": kindUtterance, "id": u.ID, "result": "got", "mode": "daily"}, http.StatusOK)
	kept := newAnthology(t, c, "Kept")
	dropped := newAnthology(t, c, "Dropped")
	addEntries(t, c, kept.ID, []map[string]any{{"kind": "utterance", "item_id": u.ID}})
	addEntries(t, c, dropped.ID, []map[string]any{{"kind": "utterance", "item_id": u.ID}})
	c.mustDo("DELETE", "/anthologies/"+itoa(dropped.ID)+"/entries/utterance/"+itoa(u.ID), nil, http.StatusNoContent)
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := s.Store.DB.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	exec(`INSERT INTO work_sources (id, user_id, subject, role, format, path) VALUES (1, 1, 'utterance', 'text', 'txt', 'x')`)
	exec(`INSERT INTO source_context (user_id, source_id, subject, item_id, body, unit, stored_before, stored_after)
	      VALUES (1, 1, 'utterance', ?, 'around it', 'paragraph', 0, 0)`, u.ID)
	exec(`INSERT INTO cleanup_ignores (user_id, kind, item_id, field, rule, match_hash) VALUES (1, 'quote', ?, 'quote', 'r', 'h')`, u.ID)
	const noted = "2020-01-02 03:04:05"
	exec(`UPDATE utterances SET created_at = ?, review_excluded = 1 WHERE id = ?`, noted, u.ID)
	// Two records under one name, and the reader meant the second: resolving the
	// name again would take the first.
	meant := exec(`INSERT INTO people (user_id, name) VALUES (1, 'Amjad Khan')`)
	exec(`UPDATE utterances SET speaker_id = ? WHERE id = ?`, meant, u.ID)

	got := attach(t, c, u.ID, map[string]any{"movie_id": film})
	d := got.Dialogue
	if got.Kind != "dialogue" || d == nil || d.ID != got.ID || got.Work.Kind != "movie" || got.Work.MediaType != "movie" {
		t.Fatalf("answer: %+v", got)
	}
	if d.Quote != u.Quote || d.Note != "The cave." || d.Timestamp != "0:41:10" || d.Actor != "Amjad Khan" ||
		d.Character != "Gabbar" || d.Color != "blue" || !d.Favorite || d.Translation != u.Translation ||
		d.Language != "Hindi" || d.NotedAt != u.NotedAt || d.MovieID != film || d.CreatedAt != noted || !d.ReviewExcluded {
		t.Errorf("carried fields: %+v", d)
	}
	if d.StickerID == nil || *d.StickerID != seal.ID || d.StickerX == nil || *d.StickerX != 0.25 ||
		d.StickerY == nil || *d.StickerY != 0.5 {
		t.Errorf("sticker: %v %v %v", d.StickerID, d.StickerX, d.StickerY)
	}
	if !slices.Equal(d.Tags, []string{"menace"}) {
		t.Errorf("tags: %v", d.Tags)
	}
	var source string
	var actorID int64
	if err := s.Store.DB.QueryRow(`SELECT source, COALESCE(actor_id, 0) FROM dialogues WHERE id = ?`, got.ID).
		Scan(&source, &actorID); err != nil {
		t.Fatal(err)
	}
	if source != "ocr" || actorID != meant {
		t.Errorf("source %q, actor_id %d, want the person the quote named, %d", source, actorID, meant)
	}

	for _, m := range []struct{ table, kindCol, was, is string }{
		{"item_reviews", "kind", "utterance", "screen"},
		{"item_recalls", "kind", "utterance", "screen"},
		{"anthology_entries", "kind", "utterance", "screen"},
		{"anthology_removed", "kind", "utterance", "screen"},
		{"source_context", "subject", "utterance", "dialogue"},
		{"cleanup_ignores", "kind", "quote", "screen"},
	} {
		var arrived, left int
		if err := s.Store.DB.QueryRow(`SELECT COUNT(*) FROM `+m.table+` WHERE `+m.kindCol+` = ? AND item_id = ?`,
			m.is, got.ID).Scan(&arrived); err != nil {
			t.Fatal(err)
		}
		if err := s.Store.DB.QueryRow(`SELECT COUNT(*) FROM `+m.table+` WHERE `+m.kindCol+` = ?`, m.was).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if arrived == 0 || left != 0 {
			t.Errorf("%s: %d rows at %s %d, %d left under %q", m.table, arrived, m.is, got.ID, left, m.was)
		}
	}
	entries := getAnthology(t, c, kept.ID).Entries
	if len(entries) != 1 || entries[0].Kind != "screen" || entries[0].ItemID != got.ID {
		t.Errorf("anthology entries: %+v", entries)
	}
	if quoteCount(t, c) != 0 || len(binOf(t, c).Trash) != 0 {
		t.Error("the loose quote should be gone, and not to the bin")
	}
}

// Named by the character, the quote brought no person with it: the line's actor
// comes from the cast, and has to be linked to a record like any other.
func TestAttachLinksThePerformerOfACharacter(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	film := newScreen(t, c, "Sholay", "movie", "")
	c.mustDo("POST", "/movies/"+itoa(film)+"/cast", map[string]any{"character": "Gabbar", "actor": "Amjad Khan"}, http.StatusCreated)
	u := newUtterance(t, c, map[string]any{"quote": "Holi kab hai?", "speaker": "Gabbar"})

	got := attach(t, c, u.ID, map[string]any{"movie_id": film})
	var name string
	if err := s.Store.DB.QueryRow(`SELECT p.name FROM dialogues d JOIN people p ON p.id = d.actor_id WHERE d.id = ?`,
		got.ID).Scan(&name); err != nil || name != "Amjad Khan" {
		t.Errorf("the line's actor link: %q, %v", name, err)
	}
	// And the role on this film, which the character's picture hangs off.
	var cast int64
	if err := s.Store.DB.QueryRow(`SELECT COALESCE(speaker_cast_id, 0) FROM dialogues WHERE id = ?`,
		got.ID).Scan(&cast); err != nil || cast == 0 {
		t.Errorf("the line's cast link: %d, %v", cast, err)
	}
}

// A field the quote did not have is absent on the new row, so a file that holds
// the same line later still fills it in.
func TestAnImportFillsWhatAnAttachedQuoteLacked(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	book := newBook(t, c, "Emma", "Jane Austen")
	film := newScreen(t, c, "Sholay", "movie", "")
	a := attach(t, c, newUtterance(t, c, map[string]any{"quote": "Badly done, Emma!"}).ID, map[string]any{"book_id": book})
	d := attach(t, c, newUtterance(t, c, map[string]any{"quote": "Kitne aadmi the?"}).ID, map[string]any{"movie_id": film})

	for name, md := range map[string]string{
		"emma.md":   "---\ntitle: Emma\nauthor: Jane Austen\ntype: book\n---\n\n> Badly done, Emma!\n- page: 26\n- note: From the file.\n",
		"sholay.md": "---\ntitle: Sholay\ntype: movie\n---\n\n> Kitne aadmi the?\n- time: 0:41:10\n- character: Gabbar\n- actor: Amjad Khan\n- note: From the file.\n",
	} {
		if rec := c.importApprove("/import/markdown", name, []byte(md)); rec.Code != http.StatusOK {
			t.Fatalf("import %s: %d %s", name, rec.Code, rec.Body)
		}
	}

	anns := annotationsOf(t, c)
	if len(anns) != 1 || anns[0].ID != a.ID || anns[0].Location != "26" || anns[0].Note != "From the file." {
		t.Errorf("the highlight was not filled: %+v", anns)
	}
	lines := decode[struct {
		Dialogues []dialogueRow `json:"dialogues"`
	}](t, c.mustDo("GET", "/dialogues?movie_id="+itoa(film), nil, http.StatusOK)).Dialogues
	if len(lines) != 1 || lines[0].ID != d.ID || lines[0].Timestamp != "0:41:10" || lines[0].Character != "Gabbar" ||
		lines[0].Actor != "Amjad Khan" || lines[0].Note != "From the file." {
		t.Errorf("the screen line was not filled: %+v", lines)
	}
}

func TestAnAttachedLineWithNoTimeSortsAfterTheTimedOnes(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	film := newScreen(t, c, "Sholay", "movie", "")
	c.mustDo("POST", "/dialogues", map[string]any{"movie_id": film, "quote": "timed", "timestamp": "0:10:00"}, http.StatusCreated)
	attach(t, c, newUtterance(t, c, map[string]any{"quote": "untimed"}).ID, map[string]any{"movie_id": film})

	lines := decode[struct {
		Dialogues []dialogueRow `json:"dialogues"`
	}](t, c.mustDo("GET", "/dialogues?movie_id="+itoa(film), nil, http.StatusOK)).Dialogues
	if len(lines) != 2 || lines[0].Quote != "timed" || lines[1].Quote != "untimed" {
		t.Errorf("film order: %+v", lines)
	}
}

// A loose quote has no episode and no quest, so the words are what the work is
// asked for: a line filed under one still counts as holding them.
func TestAttachSeesALineFiledUnderAnEpisodeOrAQuest(t *testing.T) {
	s := newTestServer(t)
	c := signupAdmin(t, s.Handler())
	for _, w := range []struct {
		title, media string
		at           map[string]any
	}{
		{"Friends", "show", map[string]any{"season": 2, "episode": 3}},
		{"Portal", "game", map[string]any{"act": "I", "quest": "Cake"}},
	} {
		id := newScreen(t, c, w.title, w.media, "")
		line := map[string]any{"movie_id": id, "quote": "We were on a break!"}
		for k, v := range w.at {
			line[k] = v
		}
		held := decode[dialogueRow](t, c.mustDo("POST", "/dialogues", line, http.StatusCreated))
		u := newUtterance(t, c, map[string]any{"quote": "we were  on a break!", "occasion": w.media})

		rec := c.mustDo("POST", "/quotes/"+itoa(u.ID)+"/attach", map[string]any{"movie_id": id}, http.StatusConflict)
		got := decode[attachResp](t, rec)
		if got.Work.ID != id || got.Existing == nil || int64((*got.Existing)["id"].(float64)) != held.ID {
			t.Fatalf("%s: the refusal does not name the copy: %s", w.media, rec.Body)
		}
	}
	if n := quoteCount(t, c); n != 2 {
		t.Errorf("%d loose quotes, want both still there", n)
	}
}
