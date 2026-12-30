package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/store"
)

// people: per-name metadata (bio/photo/links) for the people referenced as free
// text across the library — books.author, dialogues.actor, movies.director
// (migration 0012). Keyed by (user_id, NAME) since 0027, with the roles a
// person plays held in person_kinds beside the row rather than folded into its
// key. Matched to a work by exact name; no link tables — this is pure
// enrichment layered over the existing strings.

type personRow struct {
	ID int64 `json:"id"`
	// Kind echoes the role that was ASKED for, not one stored on the row — since
	// 0027 a person has a set of them. Kinds carries the whole set, so a chip can
	// read "author · speaker" rather than appearing twice on one page.
	Kind      string   `json:"kind"`
	Kinds     []string `json:"kinds,omitempty"`
	Name      string   `json:"name"`
	Bio       string   `json:"bio"`
	ImagePath string   `json:"image_path"`
	Born      string   `json:"born"`
	Died      string   `json:"died"`
	Links     string   `json:"links"`
	Source    string   `json:"source"`
	SourceID  string   `json:"source_id"`
	// The stored signature file (0082), for a share card to draw under the quote.
	SignaturePath string `json:"signature_path"`
}

// personCols is p.-prefixed because every read joins person_kinds now — see
// personKindJoin. `kind` is NOT among them: it left the row in 0027.
const personCols = `p.id, p.name, p.bio, p.image_path, p.born, p.died, p.links, p.source, p.source_id, p.signature_path`

func scanPerson(sc interface{ Scan(...any) error }) (personRow, error) {
	var p personRow
	err := sc.Scan(&p.ID, &p.Name, &p.Bio, &p.ImagePath, &p.Born, &p.Died, &p.Links, &p.Source, &p.SourceID, &p.SignaturePath)
	return p, err
}

// ---- roles (0027) ---------------------------------------------------------
//
// Until 0027 a role was part of a person's identity: the row was keyed
// (user_id, kind, name), so one human who both writes and acts was two rows
// with two bios and two portraits, and enriching one left the other blank. Now
// the row IS the person and the roles are a set beside it.
//
// Two consequences run through everything below. A read FILTERS BY A JOIN
// rather than by a column. And a write has to file the role separately, which
// is two statements where there was one — so they live in helpers rather than
// being spelled out at each of the three call sites that upsert a person
// (here, portrait_handlers, reverify_handlers), because three hand-written
// copies of a two-statement write is how one of them ends up doing only the
// first half.

// personKindJoin scopes a people query to one role. Its `?` binds AFTER the
// user id at every call site, so the argument order reads (uid, kind).
const personKindJoin = ` JOIN person_kinds pk ON pk.person_id = p.id AND pk.kind = ?`

// dbOrTx is the library pool or a transaction on it: the person helpers below
// run on either, so a writer that must change a record in one transaction
// (applyReverifyPerson, saveFetchedPerson) uses the same statements as the ones
// that need none.
type dbOrTx interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

// recordPersonKind files an existing person under a role. Idempotent: the
// primary key makes a repeat a no-op, so callers never have to check first.
func (s *Server) recordPersonKind(personID int64, kind string) error {
	return recordPersonKindOn(s.Store.DB, personID, kind)
}

func recordPersonKindOn(db dbOrTx, personID int64, kind string) error {
	_, err := db.Exec(
		`INSERT OR IGNORE INTO person_kinds (person_id, kind) VALUES (?, ?)`, personID, kind)
	return err
}

// personIDByName resolves a person row for this account. Returns 0 when there
// is none, which callers read as "the upsert inserted nothing to file a role
// against" — an impossible state that is still worth not crashing on.
func (s *Server) personIDByName(uid int64, name string) (int64, error) {
	return personIDByNameOn(s.Store.DB, uid, name)
}

func personIDByNameOn(db dbOrTx, uid int64, name string) (int64, error) {
	var id int64
	// LOWEST ID, STATED. Two people may share a name since 0056, so without an
	// ORDER BY this returns whichever row SQLite's scan reached first — which is
	// stable in practice and not guaranteed, and "the same request enriched a
	// different person this time" is a bug nobody can reproduce. Same rule as
	// store.ResolvePerson, deliberately.
	err := db.QueryRow(
		`SELECT id FROM people WHERE user_id = ? AND name = ? ORDER BY id LIMIT 1`, uid, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// personRowByName returns the id of the person of that name, creating a bare
// row if there is none.
//
// THE FIND-OR-CREATE HALF OF THREE UPSERTS. All three were
// `INSERT … ON CONFLICT(user_id, name) DO UPDATE`, and 0056 dropped that
// constraint on purpose: two people may share a name, and uniqueness on a
// DISPLAY string is what the migration exists to undo.
//
// Only the find-or-create is shared. Each caller's UPDATE stays where it is,
// because the three differ in exactly the part that matters — the portrait
// handler fills bio/born/died only when empty, re-verify overwrites them, and
// the person editor takes whatever was submitted. Folding those into one
// function would mean a mode flag, which is three behaviours behind one name.
func (s *Server) personRowByName(uid int64, name string) (int64, error) {
	return personRowByNameOn(s.Store.DB, uid, name)
}

func personRowByNameOn(db dbOrTx, uid int64, name string) (int64, error) {
	id, err := personIDByNameOn(db, uid, name)
	if err != nil || id != 0 {
		return id, err
	}
	res, err := db.Exec(`INSERT INTO people (user_id, name) VALUES (?, ?)`, uid, name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// personKindsTx is personKindsOf inside a caller's transaction. The rename holds
// one, and reading roles on a SECOND connection while it holds the write lock is
// the self-deadlock this four-connection pool makes survivable rather than
// impossible — so the read goes through the transaction that is already open.
func personKindsTx(tx *sql.Tx, personID int64) []string {
	rows, err := tx.Query(`SELECT kind FROM person_kinds WHERE person_id = ? ORDER BY kind`, personID)
	if err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] roles select (tx) failed: %v", err)
		return nil
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] role row scan (tx) failed: %v", err)
			continue
		}
		out = append(out, k)
	}
	return out
}

// personKindsOf lists every role a person plays, so the client can say "author
// · speaker" on one chip instead of showing the same face twice.
func (s *Server) personKindsOf(personID int64) []string {
	rows, err := s.Store.DB.Query(
		`SELECT kind FROM person_kinds WHERE person_id = ? ORDER BY kind`, personID)
	if err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] roles select failed: %v", err)
		return nil
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] role row scan failed: %v", err)
			continue
		}
		out = append(out, k)
	}
	return out
}

// personKinds is the accepted vocabulary, in the order the 400 messages list it.
// Directors (and TV "creators") are sourced from movies.director, the way authors
// come from books.author, actors from dialogues.actor and speakers from
// utterances.speaker.
//
// "studio" is the odd one and earns its place by having BEHAVIOUR rather than a
// label (the bar 0037 set): a logo, a click target, and its own slot on a game's
// overview page where a film shows its director. It shares movies.director with
// directors, split by media_type — which is exactly why every query keyed on this
// vocabulary has to name the media type rather than just the column.
//
// "publisher" is the eighth, and it is here on the terms 0042 wrote for it: "If a
// publisher ever gets a logo and a page, it can become a kind then; the column is
// what a plain fact costs." It has both now — the IGDB company lookup that
// resolves a studio's logo resolves a publisher's, and the name on a game's header
// is a chip with a record behind it rather than a caption.
//
// IT NEEDS NO MEDIA-TYPE FILTER, and that is the difference from the studio above
// rather than an omission. movies.director holds TWO facts split by media type —
// a film's director and a game's studio — so a query that forgets to say which is
// answering the wrong question. movies.publisher holds ONE: the company that put
// the work out, which 0042 deliberately left open to every media type because a
// film's distributor and a show's network are the same fact. Filtering it to games
// would strand a publisher the day the UI shows the column on anything else.
//
// A SLICE RATHER THAN A CHAIN OF ||, so the vocabulary can be ENUMERATED. The
// invariant tests in people_gc_test.go assert that every accepted kind has a
// reference query and a rename pair, and their comment claimed they were "kept
// in step with validPersonKind by construction" while actually carrying a
// hand-written list — so adding this seventh kind would have passed them
// vacuously, which is the exact shape of the parity test that skipped embedded
// structs. Ranging over this makes the claim true.
var personKinds = []string{"author", "actor", "director", "speaker", "translator", "editor", "studio", "publisher"}

func validPersonKind(k string) bool {
	return slices.Contains(personKinds, k)
}

// personKindsList renders personKinds for a 400 message ("a, b or c"), so the
// message cannot fall behind the vocabulary the way the literal it replaced did.
var personKindsList = func() string {
	if len(personKinds) < 2 {
		return strings.Join(personKinds, "")
	}
	return strings.Join(personKinds[:len(personKinds)-1], ", ") + " or " + personKinds[len(personKinds)-1]
}()

// creditSeps loads the caller's separator configuration for multi-author
// splitting (the creditSeparators preference). Best-effort: a prefs load
// failure falls back to the default separator set.
//
// IT READS THROUGH THE CONNECTION IT IS HANDED, and inside a transaction that is
// the transaction. It read through s.Store.DB at every call, and 32 of its 51
// callers were inside an open transaction, so each took a second pool connection
// while holding the first. Four such requests at once hold all four connections
// and each waits for a fifth, with no timeout: issue #40's state. The argument
// is not optional, so a new caller has to choose.
func (s *Server) creditSeps(q store.Queryer, uid int64) metadata.CreditSeps {
	pf, err := s.loadPrefsFrom(q, uid)
	if err != nil {
		return metadata.DefaultCreditSeps
	}
	return metadata.ParseCreditSeps(pf.CreditSeparators)
}

// orphanRefQuery names the column that decides whether a saved person of this
// kind is still referenced by the library: authors come from books.author,
// actors from dialogues.actor, directors from movies.director. Each query takes
// one argument, the user id, and returns the referenced names.
//
// An unrecognised kind returns "", and gcOrphanPeople sweeps nothing for it.
// That empty case is the entire point of this function existing separately.
//
// It used to be written inline as a default plus two overrides — ref started as
// the books.author query and a switch replaced it for actor and director. With
// exactly three valid kinds that is correct, and it is correct ONLY for that
// reason. gcOrphanPeople's guard is `if !validPersonKind(kind) { return }`, so
// it stops protecting the moment a fourth kind becomes valid, and that kind
// would silently inherit the books.author query: every person of it whose name
// is not also one of your book authors would be deleted and its portrait file
// unlinked, by a best-effort sweep that logs at Warn and still answers 200.
//
// Failing to sweep leaves clutter. Sweeping wrongly loses a bio and a portrait.
// So a missing case does nothing, and adding a kind without adding its query
// here is now a visible gap rather than a deletion.
func orphanRefQuery(kind string) string {
	switch kind {
	case "author":
		return `SELECT TRIM(author) FROM books
		        WHERE user_id = ? AND author IS NOT NULL AND TRIM(author) <> ''`
	case "actor":
		return `SELECT TRIM(d.actor) FROM dialogues d JOIN movies m ON m.id = d.movie_id
		        WHERE m.user_id = ? AND d.actor IS NOT NULL AND TRIM(d.actor) <> ''`
	case "director":
		// media_type <> 'game' IS LOAD-BEARING, not tidiness. 0040 puts a game's
		// STUDIO in this same column, so an unfiltered query answers "who are my
		// directors" with every studio in the library — and the orphan sweep then
		// deletes a director whose name happens to match no film but does match a
		// game studio. This is the third appearance of the hazard the header above
		// describes; the first two were fixed and the third was missed.
		return `SELECT TRIM(director) FROM movies
		        WHERE user_id = ? AND media_type <> 'game'
		          AND director IS NOT NULL AND TRIM(director) <> ''`
	case "studio":
		// The mirror image: the same column, the other side of the split.
		return `SELECT TRIM(director) FROM movies
		        WHERE user_id = ? AND media_type = 'game'
		          AND director IS NOT NULL AND TRIM(director) <> ''`
	case "publisher":
		// NOT NULL DEFAULT '' (0042), hence no IS NOT NULL term — and no media_type
		// filter, for the reason personKinds gives: this column holds one fact for
		// every medium, where movies.director holds two.
		//
		// books.publisher (0061) is NOT read here even though it holds the same
		// kind of fact. A publisher named only on books would then be swept away
		// by this query, which is the precise failure this function's header is
		// written about — so the omission is safe in the direction that matters:
		// it keeps rows alive rather than deleting them. Reading both columns is
		// the change that makes a book's publisher a credit, and it is not this
		// one; see internal/store/credits.go's creditColumn for the cost.
		return `SELECT TRIM(publisher) FROM movies
		        WHERE user_id = ? AND TRIM(publisher) <> ''`
	case "speaker":
		// No parent join: an utterance carries its own user_id (0026).
		return `SELECT TRIM(speaker) FROM utterances
		        WHERE user_id = ? AND TRIM(speaker) <> ''`
	case "translator":
		// NOT NULL DEFAULT '' (0034), so no IS NOT NULL term — but the TRIM(...)
		// <> '' one still matters, because '' is the overwhelmingly common value.
		return `SELECT TRIM(translator) FROM books
		        WHERE user_id = ? AND TRIM(translator) <> ''`
	case "editor":
		return `SELECT TRIM(editor) FROM books
		        WHERE user_id = ? AND TRIM(editor) <> ''`
	}
	return ""
}

// personCreditSQL returns the pair of statements a rename needs for one kind:
// the scan that finds every credit string mentioning the person, and the update
// that writes a rewritten credit back. ok is false for a kind with no credit
// column, and the caller must not rename.
//
// They are returned TOGETHER, from one switch, on purpose. They were previously
// two separate switches — each a default-plus-overrides over books — sitting
// forty lines apart in handleRenamePerson, which is two ways to get the same
// thing wrong. Independently, either could inherit the books arm for a kind it
// does not know. Jointly, they could also disagree: scan one table and write to
// another, which reads every book's author and stamps the rewritten strings
// onto dialogue rows by matching id.
//
// The blast radius here is larger than the orphan sweep's. metadata.ReplaceCredit
// matches a name as a COMPONENT inside a joined credit, so a speaker renamed
// from "Bose" would rewrite the author line of every book credited to anyone
// called Bose, in place, across the whole library — and rename is one of the few
// operations with no undo.
func personCreditSQL(kind string) (scan, update string, ok bool) {
	switch kind {
	case "author":
		return `SELECT id, TRIM(author) FROM books
		        WHERE user_id = ? AND author IS NOT NULL AND TRIM(author) <> ''`,
			`UPDATE books SET author = ?, updated_at = datetime('now') WHERE id = ?`, true
	case "actor":
		return `SELECT d.id, TRIM(d.actor) FROM dialogues d JOIN movies m ON m.id = d.movie_id
		        WHERE m.user_id = ? AND d.actor IS NOT NULL AND TRIM(d.actor) <> ''`,
			`UPDATE dialogues SET actor = ?, updated_at = datetime('now') WHERE id = ?`, true
	case "director":
		// Scoped to non-games for the reason orphanRefQuery's director arm gives,
		// and the blast radius is the larger one described in this function's own
		// header: rename matches a name as a COMPONENT of a joined credit, so an
		// unfiltered rename of "Bethesda" as a director would rewrite the studio
		// of every Bethesda game in place, with no undo.
		//
		// The UPDATE is keyed by the id the SELECT returned, so narrowing the scan
		// is sufficient — but both arms name the media type anyway, because these
		// two are returned together precisely so they cannot disagree.
		return `SELECT id, TRIM(director) FROM movies
		        WHERE user_id = ? AND media_type <> 'game'
		          AND director IS NOT NULL AND TRIM(director) <> ''`,
			// The movies_fts triggers re-index the director column automatically.
			`UPDATE movies SET director = ?, updated_at = datetime('now')
			 WHERE id = ? AND media_type <> 'game'`, true
	case "studio":
		return `SELECT id, TRIM(director) FROM movies
		        WHERE user_id = ? AND media_type = 'game'
		          AND director IS NOT NULL AND TRIM(director) <> ''`,
			`UPDATE movies SET director = ?, updated_at = datetime('now')
			 WHERE id = ? AND media_type = 'game'`, true
	case "publisher":
		// One column, every medium, and no FTS index to re-sync: 0042 left
		// movies.publisher out of movies_fts on purpose and said why.
		return `SELECT id, TRIM(publisher) FROM movies
		        WHERE user_id = ? AND TRIM(publisher) <> ''`,
			`UPDATE movies SET publisher = ?, updated_at = datetime('now') WHERE id = ?`, true
	case "speaker":
		// The utterances_fts triggers re-index the speaker column automatically.
		// The DEDUPE HASH does not follow, and cannot: it is a SHA over
		// normalised fields, which SQL cannot compute. rehashRenamedQuotes runs
		// after the rewrite — see handleRenamePerson.
		return `SELECT id, TRIM(speaker) FROM utterances
		        WHERE user_id = ? AND TRIM(speaker) <> ''`,
			`UPDATE utterances SET speaker = ?, updated_at = datetime('now') WHERE id = ?`, true
	case "translator":
		// books.translator is NOT NULL DEFAULT '' (0034), hence no IS NOT NULL
		// term. It is NOT in books_fts — see 0034's header for why — so unlike
		// the director and speaker arms there is no index to re-sync here.
		return `SELECT id, TRIM(translator) FROM books
		        WHERE user_id = ? AND TRIM(translator) <> ''`,
			`UPDATE books SET translator = ?, updated_at = datetime('now') WHERE id = ?`, true
	case "editor":
		return `SELECT id, TRIM(editor) FROM books
		        WHERE user_id = ? AND TRIM(editor) <> ''`,
			`UPDATE books SET editor = ?, updated_at = datetime('now') WHERE id = ?`, true
	}
	return "", "", false
}

// rehashRenamedQuotes recomputes dedupe_hash for one account's standalone
// quotes after a speaker rename.
//
// WHY IT IS NEEDED. UtteranceDedupeHash folds the speaker in, because §24
// inverts the usual rule: the occasion is a locator and it DISCRIMINATES. So
// renaming a speaker changes what those quotes ARE, and a hash still computed
// from the old spelling would fail to recognise a re-import of the same line
// under the new one — quietly producing a duplicate months later.
//
// WHY A COLLISION IS SKIPPED RATHER THAN MERGED OR FAILED. Two quotes that
// differed only by the spelling of a name become the same quote under the new
// one, and UNIQUE (user_id, dedupe_hash) then refuses the second. Failing the
// whole rename over it would strand the library half-renamed; deleting the
// loser would destroy a row the user never asked to lose. Leaving that ONE row
// on its old hash costs nothing today and is visible as an ordinary duplicate
// pair, which the user can resolve. This is the same hazard the dialogue
// backfill defers, handled per row instead of per migration.
func rehashRenamedQuotes(tx *sql.Tx, uid int64) error {
	rows, err := tx.Query(
		`SELECT id, quote, COALESCE(note,''), COALESCE(speaker,''), COALESCE(occasion,''),
		        COALESCE(occasion_date,'')
		 FROM utterances WHERE user_id = ?`, uid)
	if err != nil {
		return err
	}
	type row struct {
		id   int64
		hash string
	}
	var want []row
	for rows.Next() {
		var id int64
		var quote, note, speaker, occasion, occDate string
		if err := rows.Scan(&id, &quote, &note, &speaker, &occasion, &occDate); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] rehash row scan failed: %v", err)
			continue
		}
		text := quote
		if text == "" {
			text = note
		}
		want = append(want, row{id, store.UtteranceDedupeHash(text, speaker, occasion, occDate)})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, r := range want {
		if _, err := tx.Exec(
			`UPDATE utterances SET dedupe_hash = ? WHERE id = ?`, r.hash, r.id); err != nil {
			// Almost certainly the UNIQUE. Leave this row on its old hash and
			// carry on — see the note above on why that beats failing.
			olog.Warnf(olog.CodePeopleOrphanGC,
				"[people] quote %d kept its previous dedupe hash after a rename: %v", r.id, err)
		}
	}
	return nil
}

// gcOrphanPeople un-files a role from saved people whose name is no longer
// referenced by the library — e.g. after a book's author is renamed, the old
// author's metadata would otherwise linger and clutter the Metadata console.
// Called from the write paths that can change a reference (never from a read).
//
// SINCE 0027 THIS UN-FILES A ROLE RATHER THAN DELETING A PERSON, and only
// deletes the row once no role is left. That is not a refinement, it is the
// difference between right and wrong under the new schema: a person who is both
// an author and a speaker is ONE row, so deleting them because their last book
// went would take a portrait and a bio that the speaker side is still using.
//
// Multi-author aware: the keep-set holds every verbatim credit AND its split
// components under BOTH the user's current separator config and the default
// one — splitting only ever adds names, and the superset means flipping the
// creditSeparators setting can never turn saved bios/portraits into "orphans"
// and delete them. Best-effort: a failure here never fails the request.
func (s *Server) gcOrphanPeople(uid int64, kind string) {
	if !validPersonKind(kind) {
		return
	}
	seps := s.creditSeps(s.Store.DB, uid)
	ref := orphanRefQuery(kind)
	if ref == "" {
		olog.Warnf(olog.CodePeopleOrphanGC, "[people] orphan GC has no reference query for kind %q; skipping", kind)
		return
	}
	rows, err := s.Store.DB.Query(ref, uid)
	if err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC referenced select failed: %v", err)
		return
	}
	keep := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] orphan GC referenced row scan failed: %v", err)
			continue
		}
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		keep[strings.ToLower(n)] = true
		for _, c := range metadata.SplitCredits(n, seps) {
			keep[strings.ToLower(c)] = true
		}
		for _, c := range metadata.SplitCredits(n, metadata.DefaultCreditSeps) {
			keep[strings.ToLower(c)] = true
		}
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] orphan GC referenced row iteration failed: %v", err)
	}
	rows.Close()

	prows, err := s.Store.DB.Query(
		`SELECT p.id, p.name FROM people p`+personKindJoin+`
		 WHERE p.user_id = ?`, kind, uid)
	if err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC saved select failed: %v", err)
		return
	}
	var ids []any
	for prows.Next() {
		var id int64
		var name string
		if err := prows.Scan(&id, &name); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] orphan GC saved row scan failed: %v", err)
			continue
		}
		if keep[strings.ToLower(strings.TrimSpace(name))] {
			continue
		}
		ids = append(ids, id)
	}
	if err := prows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] orphan GC saved row iteration failed: %v", err)
	}
	prows.Close()
	if len(ids) == 0 {
		return
	}
	placeholders := `(?` + strings.Repeat(",?", len(ids)-1) + `)`

	// What a bin entry points at is written into it first: Undo of the delete that
	// orphaned these names gives them back.
	heldImages, heldSignatures, err := s.keepPeopleForUndo(uid, kind, ids)
	if err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC could not keep them for Undo, so kept them: %v", err)
		return
	}

	// Drop the role first. Everything after this is about the rows that role was
	// the last reason to keep.
	if _, err := s.Store.DB.Exec(
		`DELETE FROM person_kinds WHERE kind = ? AND person_id IN `+placeholders,
		append([]any{kind}, ids...)...); err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC role delete failed: %v", err)
		return
	}

	// Portraits are read BEFORE the delete and unlinked after, and only for rows
	// that really went — a person still playing another role keeps their file.
	var images []string
	irows, err := s.Store.DB.Query(
		`SELECT image_path FROM people WHERE id IN `+placeholders+`
		 AND image_path <> ''
		 AND NOT EXISTS (SELECT 1 FROM person_kinds pk WHERE pk.person_id = people.id)`, ids...)
	if err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC portrait select failed: %v", err)
		return
	}
	for irows.Next() {
		var img string
		if err := irows.Scan(&img); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] orphan GC portrait row scan failed: %v", err)
			continue
		}
		images = append(images, img)
	}
	irows.Close()

	if _, err := s.Store.DB.Exec(
		`DELETE FROM people WHERE id IN `+placeholders+`
		 AND NOT EXISTS (SELECT 1 FROM person_kinds pk WHERE pk.person_id = people.id)`, ids...); err != nil {
		olog.Errorf(olog.CodePeopleOrphanGC, "[people] orphan GC delete failed: %v", err)
		return
	}
	for _, img := range images {
		if heldImages[img] {
			s.parkFiles([]string{img})
			continue
		}
		s.removeCoverFile(img)
	}
	for sig := range heldSignatures {
		s.parkSignature(sig)
	}
}

// handlePeople: GET /people?kind=author|actor[&name=X].
// With a name → the single row ({exists,person}); without → all of that kind
// ({people}), used to paint group-by portraits and manage saved entries.
func (s *Server) handlePeople(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	kind := r.URL.Query().Get("kind")
	if !validPersonKind(kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	olog.Tracef("[people] handlePeople uid=%d kind=%s name=%q", uid, kind, r.URL.Query().Get("name"))
	if name := strings.TrimSpace(r.URL.Query().Get("name")); name != "" {
		p, err := scanPerson(s.Store.DB.QueryRow(
			`SELECT `+personCols+` FROM people p`+personKindJoin+`
			 WHERE p.user_id = ? AND p.name = ?`, kind, uid, name))
		if errors.Is(err, sql.ErrNoRows) {
			// Not saved yet: a shell so the UI can offer fetch / manual entry.
			writeJSON(w, http.StatusOK, map[string]any{"exists": false, "kind": kind, "name": name})
			return
		}
		if err != nil {
			internalError(w, r, "load person", err)
			return
		}
		p.Kind, p.Kinds = kind, s.personKindsOf(p.ID)
		writeJSON(w, http.StatusOK, map[string]any{"exists": true, "person": p})
		return
	}
	rows, err := s.Store.DB.Query(
		`SELECT `+personCols+` FROM people p`+personKindJoin+`
		 WHERE p.user_id = ? ORDER BY p.name`, kind, uid)
	if err != nil {
		internalError(w, r, "list people", err)
		return
	}
	defer rows.Close()
	people := []personRow{}
	for rows.Next() {
		p, err := scanPerson(rows)
		if err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] people list row scan failed: %v", err)
			continue
		}
		p.Kind = kind
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] people list row iteration failed: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"people": people})
}

// handleEnsurePerson: POST /people/ensure {kind, name} — the record for a credit
// that has never had one, created if it is missing and RETURNED EITHER WAY.
//
// WHY THIS EXISTS: THE OLD PANEL WAS STILL REACHABLE, AND ONLY BECAUSE OF THIS
// GAP. `usePersonOpener` sends a credit to the pack's screen by ID and falls back
// to the legacy modal when there is no id — and the legacy modal was the ONLY
// thing in the app that could create a `people` row for a credited name, so the
// fallback was load-bearing. A name typed onto a quote is stored as text in
// `utterances.speaker` and nothing files a person for it: the three writers that
// call recordPersonKind are all triggered by an explicit person write (the
// editor, the portrait fetch, re-verify). So the FIRST press on any manually
// entered credit landed on the retired screen, whatever the reader's library had
// — reported as "the people screen that shows up is the old one", and the
// diagnosis with it: "i am assuming because the people had no kind".
//
// It is exactly that. The row may not exist, and where it does, `person_kinds`
// may not carry the role the credit is asking under — GET /people?kind= filters
// by a join since 0027, so a person the reader has as an author is invisible to a
// speaker chip. Both halves are filed here.
//
// IT IS NOT handleUpsertPerson AND MUST NOT BE. That one UPDATEs bio, portrait,
// dates, links and source from the request, so calling it with the empty fields a
// scaffold has would blank the record of every name that already had one. This
// creates or finds, files the role, and touches nothing else.
//
// A WRITE ON A PRESS, said out loud: opening a credit now files a person for it.
// That is what the legacy modal already did on open, and more — it fetched a
// portrait and a bio as well. A bare row is the smaller version of a thing the
// app has always done here.
func (s *Server) handleEnsurePerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Kind, req.Name = strings.TrimSpace(req.Kind), strings.TrimSpace(req.Name)
	if !validPersonKind(req.Kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	uid := userID(r)
	olog.Tracef("[people] handleEnsurePerson uid=%d kind=%s name=%q", uid, req.Kind, req.Name)
	id, err := s.personRowByName(uid, req.Name)
	if err != nil {
		internalError(w, r, "ensure person", err)
		return
	}
	if err := s.recordPersonKind(id, req.Kind); err != nil {
		internalError(w, r, "record person role", err)
		return
	}
	p, err := scanPerson(s.Store.DB.QueryRow(
		`SELECT `+personCols+` FROM people p WHERE p.id = ? AND p.user_id = ?`, id, uid))
	if err != nil {
		internalError(w, r, "reload person", err)
		return
	}
	p.Kind, p.Kinds = req.Kind, s.personKindsOf(p.ID)
	writeJSON(w, http.StatusOK, p)
}

// handleUpsertPerson: PUT /people — upsert by (kind, name). image_url is fetched
// (any host; SSRF-guarded, private IPs blocked) and stored; clear_image drops it.
func (s *Server) handleUpsertPerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind       string `json:"kind"`
		Name       string `json:"name"`
		Bio        string `json:"bio"`
		Born       string `json:"born"`
		Died       string `json:"died"`
		Links      string `json:"links"`
		Source     string `json:"source"`
		SourceID   string `json:"source_id"`
		ImageURL   string `json:"image_url"`
		ClearImage bool   `json:"clear_image"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Kind = strings.TrimSpace(req.Kind)
	req.Name = strings.TrimSpace(req.Name)
	if !validPersonKind(req.Kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	uid := userID(r)
	olog.Tracef("[people] handleUpsertPerson uid=%d kind=%s name=%q", uid, req.Kind, req.Name)

	// The current image, so a replace/clear can GC the old file after commit.
	var oldImage string
	_ = s.Store.DB.QueryRow(
		`SELECT image_path FROM people WHERE user_id = ? AND name = ?`,
		uid, req.Name).Scan(&oldImage)

	newImage := oldImage
	if req.ClearImage {
		newImage = ""
	} else if req.ImageURL != "" {
		name, ferr := s.fetchUserImage(r.Context(), req.ImageURL, s.coversDir())
		if ferr != nil {
			logOutwardFailure(olog.CodePeopleImageFetch, ferr, "[people] upsert kind=%s name=%q image fetch failed: %v",
				req.Kind, req.Name, ferr)
			writeErr(w, http.StatusBadGateway,
				"couldn't fetch that image — check the URL points directly at a JPG/PNG/WebP/GIF under 2 MB")
			return
		}
		newImage = name
	}

	// FIND-THEN-WRITE, NOT ON CONFLICT (0056). This was
	// `ON CONFLICT(user_id, name) DO UPDATE`, and that constraint is gone: two
	// people may genuinely share a name now, so uniqueness on a DISPLAY string is
	// the thing the migration exists to undo.
	//
	// The behaviour a reader sees is unchanged for the case that is nearly always
	// true — one person of that name, whose metadata this updates. Where there
	// are two, the LOWEST ID wins, which is ResolvePerson's rule and is stated
	// here rather than left to SQLite's scan order. Enriching the wrong one of
	// two same-named people is a visible mistake with an obvious remedy; picking
	// a different one on each request is a bug nobody can reproduce.
	existing, err := s.personIDByName(uid, req.Name)
	if err != nil {
		s.removeCoverFile(newImage)
		internalError(w, r, "find person", err)
		return
	}
	if existing != 0 {
		defer s.watchClears(uid, existing)()
		_, err = s.Store.DB.Exec(`
			UPDATE people SET bio = ?, image_path = ?, born = ?, died = ?,
			                  links = ?, source = ?, source_id = ?
			WHERE id = ? AND user_id = ?`,
			strings.TrimSpace(req.Bio), newImage, strings.TrimSpace(req.Born),
			strings.TrimSpace(req.Died), strings.TrimSpace(req.Links),
			strings.TrimSpace(req.Source), strings.TrimSpace(req.SourceID), existing, uid)
	} else {
		_, err = s.Store.DB.Exec(`
			INSERT INTO people (user_id, name, bio, image_path, born, died, links, source, source_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			uid, req.Name, strings.TrimSpace(req.Bio), newImage, strings.TrimSpace(req.Born),
			strings.TrimSpace(req.Died), strings.TrimSpace(req.Links),
			strings.TrimSpace(req.Source), strings.TrimSpace(req.SourceID))
	}
	if err != nil {
		s.removeCoverFile(newImage) // roll back a just-fetched file on write failure
		internalError(w, r, "upsert person", err)
		return
	}
	if oldImage != "" && oldImage != newImage {
		s.removeCoverFile(oldImage) // best-effort; new row is committed
	}
	// File the role. Saving someone as a speaker who is already an author adds a
	// role to the person you have; it does not make a second one.
	id, err := s.personIDByName(uid, req.Name)
	if err != nil {
		internalError(w, r, "reload person", err)
		return
	}
	if id != 0 {
		if err := s.recordPersonKind(id, req.Kind); err != nil {
			internalError(w, r, "record person role", err)
			return
		}
	}
	p, err := scanPerson(s.Store.DB.QueryRow(
		`SELECT `+personCols+` FROM people p WHERE p.user_id = ? AND p.name = ?`, uid, req.Name))
	if err != nil {
		internalError(w, r, "reload person", err)
		return
	}
	p.Kind, p.Kinds = req.Kind, s.personKindsOf(p.ID)
	writeJSON(w, http.StatusOK, p)
}

// handlePeopleNames: GET /people/names?kind=author|actor — every distinct name
// of that kind referenced in the caller's library (books.author for authors,
// dialogues.actor joined through the caller's movies for actors), merged with
// saved people rows so the Metadata console can show link/photo status per name.
func (s *Server) handlePeopleNames(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	kind := r.URL.Query().Get("kind")
	if !validPersonKind(kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	olog.Tracef("[people] handlePeopleNames uid=%d kind=%s", uid, kind)
	// Sweep dangling metadata on load — the hook that keeps orphaned rows (a
	// renamed/removed author whose old spelling no longer appears on any book)
	// from lingering in the console, without a background job. Best-effort.
	s.gcOrphanPeople(uid, kind)
	// Each credit row carries its work count (books for authors, distinct
	// titles for actors) so the console can show per-person tallies.
	//
	// AN EXPLICIT CASE PER KIND, WITH NO DEFAULT. This was `q :=` the books.author
	// query followed by a switch that overrode it for the other three — the exact
	// default-plus-overrides shape orphanRefQuery's header warns about, still live
	// here because nobody had added a kind since. 0034 added two, and under the old
	// shape `?kind=translator` would have answered with every book AUTHOR, tallied,
	// named as translators, and offered for renaming. Silent, plausible, and wrong.
	//
	// An unmapped kind now leaves `q` empty and is refused below rather than
	// inheriting somebody else's query. validPersonKind has already run, so
	// reaching that line means the two lists disagree — which is a bug in this
	// file, and says so.
	q := ""
	switch kind {
	case "author":
		q = `SELECT TRIM(author), COUNT(*) FROM books
			WHERE user_id = ? AND author IS NOT NULL AND TRIM(author) != ''
			GROUP BY TRIM(author)`
	case "translator":
		// NOT NULL DEFAULT '' (0034) — no IS NOT NULL term, and the count is
		// books-they-translated, the same question the author arm answers.
		q = `SELECT TRIM(translator), COUNT(*) FROM books
			WHERE user_id = ? AND TRIM(translator) != ''
			GROUP BY TRIM(translator)`
	case "editor":
		q = `SELECT TRIM(editor), COUNT(*) FROM books
			WHERE user_id = ? AND TRIM(editor) != ''
			GROUP BY TRIM(editor)`
	case "actor":
		q = `SELECT TRIM(d.actor), COUNT(DISTINCT d.movie_id) FROM dialogues d
			JOIN movies m ON m.id = d.movie_id
			WHERE m.user_id = ? AND d.actor IS NOT NULL AND TRIM(d.actor) != ''
			GROUP BY TRIM(d.actor)`
	case "director":
		// One director string per movie row, so COUNT(*) grouped by director is
		// the number of the caller's films crediting them.
		//
		// media_type <> 'game' is the same load-bearing filter personCreditSQL and
		// orphanRefQuery carry, and this is the arm where its absence would be
		// VISIBLE rather than merely destructive: 0040 stores a game's studio in
		// movies.director, so without it the Metadata console's director list
		// answers with every studio in the library — tallied, named as directors,
		// and offered for renaming. That is the identical sentence this switch's
		// own header writes about translators and authors, one kind later.
		q = `SELECT TRIM(director), COUNT(*) FROM movies
			WHERE user_id = ? AND media_type <> 'game'
			  AND director IS NOT NULL AND TRIM(director) != ''
			GROUP BY TRIM(director)`
	case "studio":
		// The other side of the same column. COUNT(*) is the number of the
		// caller's games crediting that studio.
		q = `SELECT TRIM(director), COUNT(*) FROM movies
			WHERE user_id = ? AND media_type = 'game'
			  AND director IS NOT NULL AND TRIM(director) != ''
			GROUP BY TRIM(director)`
	case "publisher":
		// COUNT(*) is the number of works this company put out. No media_type
		// term, for the reason personKinds gives — one column, one fact.
		q = `SELECT TRIM(publisher), COUNT(*) FROM movies
			WHERE user_id = ? AND TRIM(publisher) != ''
			GROUP BY TRIM(publisher)`
	case "speaker":
		// The count is QUOTES, not works: a speaker has no works, and two lines
		// from one speech are two quotes rather than one source. utterances
		// carries its own user_id, so there is no parent to join (0026).
		q = `SELECT TRIM(speaker), COUNT(*) FROM utterances
			WHERE user_id = ? AND TRIM(speaker) != ''
			GROUP BY TRIM(speaker)`
	}
	if q == "" {
		// Unreachable unless validPersonKind and this switch have drifted apart,
		// which is precisely the drift worth reporting rather than papering over.
		olog.Errorf(olog.CodePeopleLookupFailed, "[people] no names query for valid kind %q", kind)
		writeErr(w, http.StatusInternalServerError, "cannot list names for that kind")
		return
	}
	rows, err := s.Store.DB.Query(q, uid)
	if err != nil {
		internalError(w, r, "list referenced names", err)
		return
	}
	// Multi-author separation (ROADMAP §11): a joined credit ("Gaiman &
	// Pratchett") lists as its individual components, each fetchable and
	// resolvable on its own. The stored credit string stays verbatim — only
	// this people view splits. The byName map dedupes components shared
	// across works case-insensitively.
	seps := s.creditSeps(s.Store.DB, uid)
	// Tally on the SPLIT components: a co-authored book counts once for each
	// author, keyed case-insensitively like byName below. First spelling wins
	// for display.
	referenced := []string{}
	counts := map[string]int64{}
	for rows.Next() {
		var n string
		var c int64
		if err := rows.Scan(&n, &c); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] referenced names row scan failed: %v", err)
			continue
		}
		for _, comp := range metadata.SplitCredits(n, seps) {
			referenced = append(referenced, comp)
			counts[strings.ToLower(comp)] += c
		}
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] referenced names row iteration failed: %v", err)
	}
	rows.Close()

	type nameRow struct {
		Name  string `json:"name"`
		Saved bool   `json:"saved"`
		ID    int64  `json:"id,omitempty"`
		// PersonID is the RECORD this spelling resolves to, which is not the same
		// question `ID` answers. `ID` is "there is saved metadata filed under this
		// role", so it is empty for most names; since 0056 every credited name has
		// a record whether anybody saved anything about it or not, and this is it.
		//
		// IT IS WHAT LETS THE DUPLICATE CARD MERGE RECORDS RATHER THAN RENAME
		// STRINGS. A rename rewrites the spelling on every work; a merge keeps
		// each work printing what it printed and points them at one record — which
		// is what a reader means by "these two are the same person" and what
		// /people/merge does. Without an id per row the card had no record to name.
		PersonID int64  `json:"person_id,omitempty"`
		Links    string `json:"links"`
		HasImage bool   `json:"has_image"` // a portrait is stored — lets the console flag who still needs one
		Count    int64  `json:"count"`     // works referencing this name (books / distinct titles); 0 for saved-only rows
	}
	byName := map[string]*nameRow{}
	for _, n := range referenced {
		key := strings.ToLower(n)
		if _, ok := byName[key]; !ok {
			byName[key] = &nameRow{Name: n, Count: counts[key]}
		}
	}
	// Saved rows fold in (and appear even when no longer referenced, so stale
	// metadata stays visible and deletable from the console).
	prows, err := s.Store.DB.Query(
		`SELECT p.id, p.name, p.links, p.image_path FROM people p`+personKindJoin+`
		 WHERE p.user_id = ?`, kind, uid)
	if err != nil {
		internalError(w, r, "list saved people", err)
		return
	}
	for prows.Next() {
		var id int64
		var name, links, image string
		if err := prows.Scan(&id, &name, &links, &image); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] saved names row scan failed: %v", err)
			continue
		}
		key := strings.ToLower(name)
		if row, ok := byName[key]; ok {
			row.Saved, row.ID, row.Links, row.HasImage = true, id, links, image != ""
		} else {
			byName[key] = &nameRow{Name: name, Saved: true, ID: id, Links: links, HasImage: image != ""}
		}
	}
	if err := prows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] saved names row iteration failed: %v", err)
	}
	prows.Close()

	// ONE PASS OVER THE ACCOUNT'S RECORDS, not a resolve per row. This list is a
	// whole library's worth of names and the console redraws it on every kind
	// toggle; two statements beat two thousand.
	//
	// THE ALIAS ARM MATTERS MORE THAN THE NAME ARM HERE. A spelling that was
	// merged away still prints on its works — that is the faithful-column promise
	// — so it appears in this list under a name no `people` row carries, and
	// without the aliases it would come back with no record and the duplicate card
	// would offer to merge it a second time.
	resolved := map[string]int64{}
	if prows, err := s.Store.DB.Query(
		`SELECT id, name FROM people WHERE user_id = ? ORDER BY id DESC`, uid); err == nil {
		for prows.Next() {
			var id int64
			var name string
			if err := prows.Scan(&id, &name); err != nil {
				continue
			}
			// ORDER BY id DESC and an unconditional write, so the LOWEST id wins —
			// the same tie-break ResolvePerson makes, because two records may
			// legitimately share a name and the two must not disagree about which
			// one a bare spelling means.
			//
			// FILED UNDER BOTH FOLDS. byName keys on strings.ToLower, which is this
			// endpoint's own; store.CastKey also collapses whitespace, which is
			// what actually resolves a credit. A record called "Le  Guin" with two
			// spaces must be found under either, and neither fold is the wrong one
			// to have written — they answer different questions.
			resolved[strings.ToLower(strings.TrimSpace(name))] = id
			resolved[store.CastKey(name)] = id
		}
		prows.Close()
	} else {
		olog.Warnf(olog.CodePeopleRowScan, "[people] resolving names to records failed: %v", err)
	}
	if arows, err := s.Store.DB.Query(
		`SELECT person_id, alias FROM person_alias WHERE user_id = ?`, uid); err == nil {
		for arows.Next() {
			var id int64
			var alias string
			if err := arows.Scan(&id, &alias); err != nil {
				continue
			}
			// A NAME BEATS AN ALIAS, exactly as ResolvePerson orders them: a record
			// actually called this is a better answer than one that answers to it.
			for _, key := range []string{strings.ToLower(strings.TrimSpace(alias)), store.CastKey(alias)} {
				if _, taken := resolved[key]; !taken {
					resolved[key] = id
				}
			}
		}
		arows.Close()
	} else {
		olog.Warnf(olog.CodePeopleRowScan, "[people] resolving aliases to records failed: %v", err)
	}
	for key, row := range byName {
		if id := resolved[key]; id != 0 {
			row.PersonID = id
		} else {
			row.PersonID = resolved[store.CastKey(row.Name)]
		}
	}

	out := make([]nameRow, 0, len(byName))
	for _, row := range byName {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	writeJSON(w, http.StatusOK, map[string]any{"people": out})
}

// handlePersonLookup: POST /people/lookup {kind, name} — resolve the person's
// external reference pages (Open Library + Wikipedia for authors; TMDB, IMDb,
// TheTVDB + Wikipedia for actors). Read-only: the client merges the returned
// links into the saved row via the existing PUT /people.
func (s *Server) handlePersonLookup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Kind = strings.TrimSpace(req.Kind)
	req.Name = strings.TrimSpace(req.Name)
	if !validPersonKind(req.Kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	olog.Tracef("[people] handlePersonLookup kind=%s name=%q", req.Kind, req.Name)
	jobSubject(r.Context(), req.Name)
	links, choice, err := s.linksFor(r.Context(), userID(r), req.Kind, req.Name)
	if choice != nil {
		writeJSON(w, http.StatusOK, map[string]any{"links": map[string]string{}, "choice": choice})
		return
	}
	if err != nil {
		if ref, ok := asRefusal(err); ok {
			writeErr(w, ref.status, ref.msg)
			return
		}
		internalError(w, r, "person lookup", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": links})
}

// The two things a TMDB link lookup says about its key.
const (
	errNoTMDBForLinks  = "these links come from TMDB — add a TMDB key in Settings › Connections first"
	errTMDBKeyForLinks = "TMDB rejected the key — re-check it in Settings › Connections."
)

// lookupLinks resolves kind name's reference pages (slug → address), never nil.
// Its error is a *refusal carrying what the reader is told — no supplier for
// this kind is configured (503), or the supplier failed (502, the real cause
// logged here) — so POST /people/lookup and a record's Fetch say the same thing.
func (s *Server) lookupLinks(ctx context.Context, kind, name string) (map[string]string, error) {
	var links map[string]string
	var err error
	who := "" // the supplier asked, set once it actually is
	// WHICH PROVIDER IS A QUESTION ABOUT THE MEDIUM, NOT ABOUT THE ROLE, and
	// writing it as `author` vs everything-else was only correct while author was
	// the sole book-side kind. Translators and editors are book people (0034):
	// sent down the else-branch they would be looked up in a FILM database, which
	// does not fail — it either answers with an actor who happens to share the
	// name, or answers with nothing behind an error telling somebody chasing a
	// literary translator to go and add a TMDB key.
	switch kind {
	case "author", "translator", "editor":
		who = linkSupplierFor(kind)
		links, err = s.authorLinks(ctx, name)
	case "studio", "publisher":
		// A STUDIO IS NOT A PERSON, and neither of the other two branches can
		// say so. Sent to Open Library it comes back as an AUTHOR page —
		// "Electronic Arts" resolves to an openlibrary.org/authors/ record,
		// which is not wrong about the string and completely wrong about the
		// thing. Sent to TMDB it resolves to whatever human shares the name.
		//
		// Games are IGDB's from end to end (0040), and companies are one of its
		// endpoints, so this is the same key answering the same question about
		// the same catalogue.
		//
		// A PUBLISHER SHARES THIS ARM, and the day it became a kind it did not:
		// it fell through to `default` and told the reader to add a TMDB key for
		// a company TMDB has no person page for. IGDB's /companies endpoint does
		// not distinguish a developer from a publisher — one company record, and
		// which of the two it was is a fact about the credit — so one arm answers
		// both, exactly as resolvePersonPortrait does.
		igdb, _ := s.resolveIGDB()
		if igdb == nil {
			return nil, &refusal{http.StatusServiceUnavailable,
				"company links come from IGDB — add the IGDB client id and secret in Settings › Connections first"}
		}
		var logo string
		who = linkSupplierFor(kind)
		links, logo, _, err = igdb.CompanyLinks(ctx, name)
		if err == nil && logo != "" {
			// The logo rides back on the same call rather than needing a second
			// one: it is the portrait for this row, and the two are one fact.
			if links == nil {
				links = map[string]string{}
			}
			links["logo_url"] = metadata.IGDBCoverURL(logo)
		}
	case "speaker":
		// A SPEAKER ON TMDB IS FOUND BY THE PEOPLE SEARCH, by exact name and only
		// where one person has it (metadata.SearchPeople). This lookup would take
		// TMDB's first answer to the name, whoever that is, so it gives nothing.
		if tmdb, _ := s.resolveTMDB(); tmdb == nil {
			return nil, &refusal{http.StatusServiceUnavailable, errNoTMDBForLinks}
		}
		return map[string]string{}, nil
	default:
		// Actors and directors are TMDB people, resolved by name.
		tmdb, _ := s.resolveTMDB()
		if tmdb == nil {
			return nil, &refusal{http.StatusServiceUnavailable, errNoTMDBForLinks}
		}
		who = linkSupplierFor(kind)
		links, err = s.actorLinks(ctx, tmdb, name)
	}
	s.recordAsk(ctx, faultAreaPeople, who, len(links), "", err)
	if err != nil {
		// The client only ever sees a generic message, so log the real provider
		// cause here — otherwise "lookup failed" is invisible in the logs.
		logOutwardFailure(olog.CodePeopleLookupFailed, err, "[people] lookup kind=%s name=%q failed: %v", kind, name, err)
		if errors.Is(err, metadata.ErrTMDBAuth) {
			// A rejected key never fixes itself on retry — say so, don't tell the
			// user to "try again in a moment".
			return nil, &refusal{http.StatusBadGateway, errTMDBKeyForLinks}
		}
		return nil, &refusal{http.StatusBadGateway, "lookup failed — try again in a moment"}
	}
	if links == nil {
		links = map[string]string{}
	}
	return links, nil
}

// handleRenamePerson: POST /people/rename {kind, from, to} — rename an author or
// actor across the caller's whole library in one shot. Every book.author (for
// authors) or dialogue.actor (for actors) carrying `from` — as the whole credit
// OR as one component of a joined multi-author credit — is rewritten (the
// co-credits untouched), and the saved metadata is folded onto `to`: the `from`
// row is renamed when `to` has none yet, or dropped (its photo file cleaned)
// when `to` already carries its own. This is how two transliterations
// ("Dostoevsky" / "Dostoyevsky") collapse into one — and how a bad multi-author
// split is recombined. Returns how many books/dialogues were rewritten.
func (s *Server) handleRenamePerson(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Kind = strings.TrimSpace(req.Kind)
	req.From = strings.TrimSpace(req.From)
	req.To = strings.TrimSpace(req.To)
	if !validPersonKind(req.Kind) {
		writeErr(w, http.StatusBadRequest, "kind must be "+personKindsList)
		return
	}
	if req.From == "" || req.To == "" {
		writeErr(w, http.StatusBadRequest, "from and to are required")
		return
	}
	if req.From == req.To {
		writeErr(w, http.StatusBadRequest, "from and to are identical")
		return
	}
	uid := userID(r)
	olog.Tracef("[people] handleRenamePerson uid=%d kind=%s from=%q to=%q", uid, req.Kind, req.From, req.To)
	seps := s.creditSeps(s.Store.DB, uid)

	tx, err := s.Store.DB.Begin()
	if err != nil {
		internalError(w, r, "rename begin", err)
		return
	}
	defer tx.Rollback()

	// Scan-and-rewrite instead of a single UPDATE: `from` may be one component
	// inside a joined credit ("Neil Gaiman & Terry Pratchett"), which SQL string
	// equality can't rewrite without clobbering the co-credits. A full scan is
	// fine — libraries are hundreds of rows and rename is rare. Rewrites are
	// collected first, then applied (no exec while the cursor is open).
	type rewrite struct {
		id     int64
		credit string
	}

	// THE ROWS BEING RENAMED ARE FOUND FIRST, because since 0027 they decide
	// which credit columns get rewritten. A person is one row playing a set of
	// roles, so renaming Bose from the Authors console has to rewrite their
	// SPEAKER credits too — otherwise the row says one name, the library says
	// another, and the next orphan sweep un-files the role left behind.
	//
	// The lookup is by name alone. `kind` on this request now says only which
	// console the caller came from.
	rows, err := tx.Query(`SELECT id, image_path FROM people
	                       WHERE user_id = ? AND LOWER(name) = LOWER(?) AND name <> ?`,
		uid, req.From, req.To)
	if err != nil {
		internalError(w, r, "rename from-rows", err)
		return
	}
	type prow struct {
		id  int64
		img string
	}
	var froms []prow
	for rows.Next() {
		var p prow
		if err := rows.Scan(&p.id, &p.img); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] rename from-rows row scan failed: %v", err)
			continue
		}
		froms = append(froms, p)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodePeopleRowScan, "[people] rename from-rows row iteration failed: %v", err)
	}
	rows.Close()

	// Which credit columns to rewrite. An UNSAVED name has no roles to read, and
	// the console lists referenced names whether or not they carry metadata — so
	// fall back to the role the caller came from rather than rewriting nothing.
	roles := map[string]bool{}
	for _, p := range froms {
		for _, k := range personKindsTx(tx, p.id) {
			roles[k] = true
		}
	}
	if len(roles) == 0 {
		roles[req.Kind] = true
	}
	ordered := make([]string, 0, len(roles))
	for k := range roles {
		ordered = append(ordered, k)
	}
	sort.Strings(ordered) // deterministic, so a failure reproduces

	var rewrites []rewrite
	for _, role := range ordered {
		scanQ, updateQ, ok := personCreditSQL(role)
		if !ok {
			// A role with no credit column — a value the API would not write
			// today. Skipping beats guessing: a rename that picks the wrong table
			// rewrites credits across the library with no undo.
			olog.Warnf(olog.CodePeopleOrphanGC, "[people] rename: no credit column for role %q; skipping", role)
			continue
		}
		crows, qerr := tx.Query(scanQ, uid)
		if qerr != nil {
			internalError(w, r, "rename scan", qerr)
			return
		}
		var found []rewrite
		for crows.Next() {
			var id int64
			var credit string
			if err := crows.Scan(&id, &credit); err != nil {
				olog.Warnf(olog.CodePeopleRowScan, "[people] rename credit row scan failed: %v", err)
				continue
			}
			if next, ok := metadata.ReplaceCredit(credit, req.From, req.To, seps); ok {
				found = append(found, rewrite{id, next})
			}
		}
		if err := crows.Err(); err != nil {
			olog.Warnf(olog.CodePeopleRowScan, "[people] rename credit row iteration failed: %v", err)
		}
		crows.Close()

		// updateQ came from personCreditSQL alongside scanQ, so it cannot target a
		// different table than the one just scanned.
		for _, rw := range found {
			if _, e := tx.Exec(updateQ, rw.credit, rw.id); e != nil {
				internalError(w, r, "rename rewrite", e)
				return
			}
		}
		rewrites = append(rewrites, found...)
	}
	updated := int64(len(rewrites))

	// Fold the saved metadata onto `to`: the `from` rows either get renamed
	// (when `to` has no row yet) or are merged into it and deleted.
	var toID int64
	if err := tx.QueryRow(`SELECT COALESCE((SELECT id FROM people WHERE user_id = ? AND name = ?), 0)`,
		uid, req.To).Scan(&toID); err != nil {
		internalError(w, r, "rename to-check", err)
		return
	}
	if toID == 0 && len(froms) > 0 {
		// Rename the first from-row to `to` — keeps its bio/photo/links/id, and
		// its roles travel with the row.
		if _, e := tx.Exec(`UPDATE people SET name = ? WHERE id = ?`, req.To, froms[0].id); e != nil {
			internalError(w, r, "rename people", e)
			return
		}
		toID = froms[0].id
		froms = froms[1:] // the rest are now redundant duplicates
	}
	// 0056: THE LINK ROWS FOLLOW THE RENAME. The loop above rewrote credit
	// STRINGS — matching a name as a component inside a joined credit, which is
	// the one thing a link table cannot express and the reason this handler still
	// works the way it does. What it leaves behind is link rows still pointing at
	// the old spelling, so they are re-derived from the columns it just wrote.
	//
	// The whole account rather than the rows it touched: `rewrites` carries ids
	// without saying which table each came from, and reconstructing that mapping
	// would be a second chance to get wrong what this can simply read. Rename is
	// rare, and this loop is already a full scan.
	if err := store.SyncAllCredits(tx, uid, seps); err != nil {
		internalError(w, r, "rename: resync credits", err)
		return
	}
	// A speaker rename changes the quotes' identity, so their hashes follow.
	// Once for the account rather than per rewritten row: the hash depends on
	// fields the loop above does not carry, and a second pass over a personal
	// library is nothing.
	if roles["speaker"] {
		if err := rehashRenamedQuotes(tx, uid); err != nil {
			internalError(w, r, "rename rehash quotes", err)
			return
		}
	}
	var freed []string
	for _, p := range froms {
		// THE ROLES MOVE BEFORE THE ROW GOES. Deleting the row cascades its
		// person_kinds away, so a speaker folded into an existing author row would
		// otherwise quietly stop being a speaker.
		if toID != 0 {
			if _, e := tx.Exec(
				`INSERT OR IGNORE INTO person_kinds (person_id, kind)
				 SELECT ?, kind FROM person_kinds WHERE person_id = ?`, toID, p.id); e != nil {
				internalError(w, r, "rename role merge", e)
				return
			}
			// AND THE METADATA MOVES WITH THEM. This branch only moved roles, so
			// a rename onto a name that already had a row silently threw away the
			// bio, portrait, dates and links attached to the name being renamed
			// away — the one thing in this operation that exists nowhere else.
			//
			// IT WAS ALWAYS WRONG AND IS ONLY NOW ROUTINE. Before 0056, `to` had a
			// row only if somebody had saved metadata for it, so this branch was
			// the rare case where the destination was already enriched and
			// preferring it was defensible. Since 0056 every credited name has a
			// record, so `to` almost always has one — usually a bare row created
			// by a credit, with nothing in it at all.
			//
			// FILL-EMPTY-ONLY, in the survivor's favour: a field the destination
			// already holds is a fact about the person somebody chose to keep, and
			// this is a rename rather than an overwrite. Same rule 0027's merge
			// used, for the same reason.
			if _, e := tx.Exec(`
				UPDATE people SET
					bio        = CASE WHEN bio        = '' THEN (SELECT bio        FROM people WHERE id = ?) ELSE bio        END,
					image_path = CASE WHEN image_path = '' THEN (SELECT image_path FROM people WHERE id = ?) ELSE image_path END,
					born       = CASE WHEN born       = '' THEN (SELECT born       FROM people WHERE id = ?) ELSE born       END,
					died       = CASE WHEN died       = '' THEN (SELECT died       FROM people WHERE id = ?) ELSE died       END,
					links      = CASE WHEN links      = '' THEN (SELECT links      FROM people WHERE id = ?) ELSE links      END,
					sort_name  = CASE WHEN sort_name  = '' THEN (SELECT sort_name  FROM people WHERE id = ?) ELSE sort_name  END,
					note       = CASE WHEN note       = '' THEN (SELECT note       FROM people WHERE id = ?) ELSE note       END
				WHERE id = ?`,
				p.id, p.id, p.id, p.id, p.id, p.id, p.id, toID); e != nil {
				internalError(w, r, "rename metadata merge", e)
				return
			}
			// The portrait file is now referenced by the survivor, so it must not
			// be swept as a freed file below.
			var kept string
			if e := tx.QueryRow(`SELECT image_path FROM people WHERE id = ?`, toID).Scan(&kept); e == nil && kept == p.img {
				p.img = ""
			}
		}
		if _, e := tx.Exec(`DELETE FROM people WHERE id = ?`, p.id); e != nil {
			internalError(w, r, "rename dedupe", e)
			return
		}
		if p.img != "" {
			freed = append(freed, p.img)
		}
	}
	// 0059: THE QUOTE LINKS ARE RE-DERIVED LAST, AFTER THE DELETE LOOP ABOVE, and
	// the order is the whole point rather than tidiness.
	//
	// dialogues.actor_id and utterances.speaker_id are ON DELETE SET NULL, so
	// every `DELETE FROM people` a few lines up silently nulls the links of the
	// duplicate records this rename folded away. Re-deriving beside SyncAllCredits
	// — the obvious place, three statements earlier — would have those deletes
	// wipe the links it had just made, and nothing would error.
	//
	// The whole account for the same reason SyncAllCredits takes the whole
	// account: `rewrites` carries ids without saying which table each came from.
	if err := store.SyncAllQuotePeople(tx, uid, seps); err != nil {
		internalError(w, r, "rename: resync quote people", err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, "rename commit", err)
		return
	}
	for _, img := range freed {
		s.removeCoverFile(img) // best-effort; rows are committed
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "updated": updated})
}

// handleDeletePerson: DELETE /people/{id} — clears the metadata (the free-text
// author/actor on books/films is untouched).
func (s *Server) handleDeletePerson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid person id")
		return
	}
	uid := userID(r)
	olog.Tracef("[people] handleDeletePerson uid=%d id=%d", uid, id)
	var name string
	switch err := s.Store.DB.QueryRow(
		`SELECT name FROM people WHERE id = ? AND user_id = ?`, id, uid).Scan(&name); {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "not found")
		return
	case err != nil:
		internalError(w, r, "load person", err)
		return
	}
	defer s.watchClears(uid, id)()
	trashID, err := s.binRecord(w, r, "person", uid, id, name)
	if err != nil {
		return // binRecord has answered
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "trash_id": trashID})
}
