package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/store"
)

type bookReq struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	// The other two people a book is by (0034). Verbatim credit strings like
	// `author`, so "Richard Pevear, Larissa Volokhonsky" splits into two people
	// through the same separator preference the author line uses.
	Translator string `json:"translator"`
	Editor     string `json:"editor"`
	// 0061 — the three the design pack's form names and this record could not
	// hold. Both suppliers have returned all three on every lookup since the
	// beginning and the app dropped them on the floor.
	//
	// Subtitle is its own field rather than part of the title because the two
	// answer different questions: a title identifies the WORK and is what the
	// dedupe, the lookup match and every export key on; a subtitle belongs to the
	// EDITION and changes between printings. Folding it in would make "The Master
	// and Margarita" and "The Master and Margarita: A Novel" two works.
	Subtitle  string `json:"subtitle"`
	Publisher string `json:"publisher"`
	// 0062. Whitespace-separated URLs, the same column and the same format a
	// person and a character already carry, read by the one parser the client
	// has: each is filed under the provider whose host it matches and the rest
	// are kept whole.
	Links string `json:"links"`
	// The extent of the work, not the denominator of a read — see 0061 and
	// `position`. 0 means unknown, the same encoding published_year uses.
	Pages int    `json:"pages"`
	ISBN  string `json:"isbn"`
	ASIN  string `json:"asin"`
	// CheckDuplicates asks for the same-title check below. OPT-IN, because POST /books has always
	// created what it was given and clients and tests rely on that; the web UI, where a person types
	// the title, asks for it.
	CheckDuplicates bool `json:"check_duplicates"`
	// ConfirmNew adds the book despite a same-title look-alike, as it does for a film: a second
	// copy of a title is legitimate (another edition), but it is a decision, not a side effect.
	ConfirmNew bool `json:"confirm_new"`

	TextOrder      string `json:"text_order"`
	Description    string `json:"description"`
	PublishedYear  int    `json:"published_year"`
	PublishedCirca bool   `json:"published_circa"`
	// PublishedMD is the month and day of PublishedYear: "", "MM" or "MM-DD"
	// (0113). A pointer on the supplier ids' contract below: nil means the body
	// did not mention it, and it is then kept while the year is the same year.
	PublishedMD *string  `json:"published_md"`
	Genres      []string `json:"genres"`
	Series      string   `json:"series"`
	SeriesIndex float64  `json:"series_index"`
	Favorite    bool     `json:"favorite"`
	CoverURL    string   `json:"cover_url"`
	ClearCover  bool     `json:"clear_cover"` // update: drop the current cover
	Source      string   `json:"source"`
	SourceID    string   `json:"source_id"`
	// Sources credits fields to the supplier they were taken from, field by
	// field (a merge can take two suppliers' fields at once): the wire the
	// re-verify apply carries. Validated per field; only a field this save
	// changes is credited, and every other changed field is the reader's.
	// Source and SourceID keep their own meaning, which is to pin an id.
	Sources map[string]string `json:"sources"`
	// Both provider ids, for a candidate assembled from both of them. Source and
	// SourceID still carry the primary, so a client that sends only those keeps
	// working exactly as before.
	//
	// AND THEY ARE POINTERS, on the contract movieReq's TMDBID/TVDBID states and
	// for its reason: nil means "the body did not mention it, leave the column
	// alone" and a present empty string clears it. PUT is full-state for every
	// other field here, but a supplier id is not one a reader retypes each save —
	// it is what a re-sync pulls from, so a client that has never heard of it must
	// not be able to wipe it by omission. That is the trap this file's own comment
	// named as the reason the two columns had no writer at all: making them
	// full-state would have handed every other client of this endpoint the power
	// to clear them, and there are several. A pointer costs nobody anything.
	GoogleID      *string `json:"google_id"`
	OpenLibraryID *string `json:"openlibrary_id"`
	// 0047 — the two languages a book has and, oddly, has never carried. A
	// standalone quote has had one since 1.14 and the shelf it sits on has a whole
	// LIST of them, while the book of a translated novel could not say which
	// language it was read in.
	//
	// Language is the edition in hand; OrigLanguage is what it was written in. Two
	// columns rather than one plus a flag, because "read in English, written in
	// Bengali" is the ordinary case in this library and neither value is derivable
	// from the other. Free text with suggestions, not BCP-47: the set of languages
	// is the reader's, which is the same argument utteranceReq.Language makes.
	Language     string `json:"language"`
	OrigLanguage string `json:"orig_language"`
}

// validate trims the shared create/update fields and normalizes the ISBN
// (PLAN §3: everything stored as ISBN-13). Returns an error message, "" if ok.
func (b *bookReq) validate() string {
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)
	b.Translator = strings.TrimSpace(b.Translator)
	b.Editor = strings.TrimSpace(b.Editor)
	b.ASIN = strings.TrimSpace(b.ASIN)
	b.Description = strings.TrimSpace(b.Description)
	b.Series = strings.TrimSpace(b.Series)
	b.Subtitle = strings.TrimSpace(b.Subtitle)
	b.Publisher = strings.TrimSpace(b.Publisher)
	if b.Title == "" {
		return "title is required"
	}
	// 0073, and the same call a film and a board make — one whitelist for all five
	// containers rather than a copy each.
	if norm, ok := normalizeTextOrderScope(b.TextOrder); ok {
		b.TextOrder = norm
	} else {
		return "text_order must be empty or one of " + textOrderList()
	}
	if raw := strings.TrimSpace(b.ISBN); raw == "" {
		b.ISBN = ""
	} else if why := metadata.ISBNProblem(raw); why != "" {
		// The reason, not "invalid isbn". A refusal that does not say which of four
		// mistakes you made is a refusal you argue with — and the commonest of the
		// four, a wrong number of digits, was completely invisible.
		return why
	} else {
		b.ISBN = metadata.NormalizeISBN(raw)
	}
	if !validYear(b.PublishedYear) {
		return "published_year must be between 4000 BCE and 3000 CE"
	}
	if b.PublishedMD != nil {
		if msg := normalizeWorkMD("published_md", b.PublishedYear, b.PublishedMD); msg != "" {
			return msg
		}
	}
	// 100 each, the cap utteranceReq.Language already uses — same kind of value,
	// same box, and long enough for "Scottish Gaelic" twice over.
	var ok bool
	if b.Language, ok = trimCap(b.Language, 100); !ok {
		return "language is too long"
	}
	if b.OrigLanguage, ok = trimCap(b.OrigLanguage, 100); !ok {
		return "original language is too long"
	}
	// Capped where the title is not, and that asymmetry is deliberate: a title is
	// what the reader typed and the app has never second-guessed its length, while
	// a subtitle is what a SUPPLIER sends — and Amazon's routinely carries the
	// edition, the series and the imprint in one string. 500 is longer than any
	// real subtitle and shorter than a description arriving in the wrong field.
	if b.Subtitle, ok = trimCap(b.Subtitle, 500); !ok {
		return "that subtitle is too long"
	}
	if b.Publisher, ok = trimCap(b.Publisher, 200); !ok {
		return "that publisher's name is too long"
	}
	// NEGATIVE IS THE ONLY REFUSAL. A ceiling would be a guess about what a long
	// book is, and the longest thing anybody shelves — a collected works, an
	// omnibus scan — is exactly the row that would hit it. Zero is "not known".
	if b.Pages < 0 {
		return "a page count cannot be negative"
	}
	// CAPPED, unlike a person's, and the difference is where the value comes
	// from: a person's links are assembled by the app from a fetch, and a work's
	// are pasted into a box. 4000 is about forty addresses — more than any record
	// wants and small enough that the column cannot become somewhere to keep a
	// document.
	if b.Links, ok = trimCap(b.Links, 4000); !ok {
		return "that is too many links"
	}
	return ""
}

// bookDetail is the single-book response shape (POST/GET/PUT /books).
//
// status / progress / reads are read-only here: they are owned by
// PUT /books/:id/status, which is the only path that keeps the status and the
// read log consistent with each other. A full-state PUT that carried them would
// let an ordinary Edit-form save silently rewrite reading history.
type bookDetail struct {
	// WHERE EACH FIELD CAME FROM (0054) — same shape and same omitempty rule as
	// movieDetail: nothing is backfilled, so a book that predates the table stays
	// silent until something next writes to it.
	FieldSources []store.FieldSource `json:"field_sources,omitempty"`
	ID           int64               `json:"id"`
	Title        string              `json:"title"`
	Author       string              `json:"author"`
	// Present HERE and absent from the list row on purpose — see the list
	// handler's own note. This is the shape the work's own page reads.
	Translator string `json:"translator"`
	Editor     string `json:"editor"`
	Subtitle   string `json:"subtitle"`
	Publisher  string `json:"publisher"`
	Pages      int    `json:"pages"`
	Links      string `json:"links"`
	ISBN       string `json:"isbn"`
	ASIN       string `json:"asin"`
	// TextOrder (0073) is this book's own answer to "which text leads", and it
	// OUTRANKS the reader's per-language table and their master slider — the
	// owner's spec: "the work controls will supercede the metadata controls."
	// '' is inherit rather than a fifth state; see resolveTextOrder in
	// web/frontend/src/textOrder.js for the ladder it sits at the top of.
	TextOrder      string `json:"text_order"`
	Description    string `json:"description"`
	PublishedYear  int    `json:"published_year"`
	PublishedCirca bool   `json:"published_circa"`
	// "MM" or "MM-DD" of the year above, "" when only the year is known (0113).
	PublishedMD string `json:"published_md"`
	// DETAIL ONLY, and absent from the list row on purpose — the same call
	// Translator and Editor made above, for the same reason: the library board draws
	// a cover, a title and a progress bar, and a language on every row would be a
	// column the shelf never renders and every list response would carry.
	Language     string `json:"language"`
	OrigLanguage string `json:"orig_language"`
	// THE TWO SUPPLIER IDS, DETAIL ONLY, and served at last. They have been
	// storable since 0001 and no response has ever carried them, which is why the
	// Ids strip could not draw an OL pill for a book that has one — the client
	// never saw the id. They are also what makes the strip's editor safe: PUT
	// re-states the record, so a field the form can edit and the GET cannot return
	// is a field the next save writes back as empty.
	GoogleID      string   `json:"google_id"`
	OpenLibraryID string   `json:"openlibrary_id"`
	CoverPath     string   `json:"cover_path"`
	Genres        []string `json:"genres"`
	Series        string   `json:"series"`
	SeriesIndex   float64  `json:"series_index"`
	Favorite      bool     `json:"favorite"`
	Status        string   `json:"status"`   // "" | reading | paused | abandoned | completed
	Progress      int      `json:"progress"` // 0-100, derived from the position when one is set
	position               // pos_unit ('' | page) · pos · pos_total
	// The audiobook's own state (0095), same vocabulary as status/progress and
	// owned by the same endpoint (PUT /books/:id/status with format "audio").
	AudioStatus   string    `json:"audio_status"`
	AudioProgress int       `json:"audio_progress"`
	Reads         []readRow `json:"reads"` // oldest first; each carries its format
	CreatedAt     string    `json:"created_at"`
	// The file types a source holds this book in (0101), as on the list row.
	Formats []bookFormat `json:"formats"`
	// The reader's own ratings and the ones inherited, as on the list row (0102, ADR-0956).
	Ratings bookRatings `json:"ratings"`
	// What the sites a source looks the book up on rate it, as on the list row (0104, ADR-0963).
	ProviderRatings []bookProviderRating `json:"provider_ratings"`
	// The fields Grimmory holds only in a nearest form, while this book keeps the true value (0111, ADR-0978). Empty, never null.
	GrimmoryLimited []grimmoryLimit `json:"grimmory_limited"`
	// How many quotes this book holds and how many of them are favourites, counted as on
	// the list row. The Details sheet is opened with the id alone, so without these it
	// read "0 quotes" over a book full of them (#158).
	AnnotationCount int `json:"annotation_count"`
	FavouriteCount  int `json:"favourite_count"`
}

func (s *Server) fetchBook(uid, id int64) (*bookDetail, error) {
	var b bookDetail
	err := s.Store.DB.QueryRow(`
		SELECT id, title, COALESCE(author, ''), translator, editor, COALESCE(isbn, ''), COALESCE(asin, ''),
		       COALESCE(description, ''), COALESCE(published_year, 0), published_circa,
		       language, orig_language, subtitle, publisher, pages, links,
		       COALESCE(google_id, ''), COALESCE(openlibrary_id, ''), COALESCE(cover_path, ''),
		       COALESCE(series, ''), COALESCE(series_index, 0), favorite, status, progress,
		       pos_unit, pos, pos_total, created_at, text_order, audio_status, audio_progress,
		       (SELECT count(*) FROM annotations a WHERE a.book_id = books.id),
		       (SELECT count(*) FROM annotations a WHERE a.book_id = books.id AND a.favorite = 1),
		       published_md
		FROM books WHERE id = ? AND user_id = ?`, id, uid).
		Scan(&b.ID, &b.Title, &b.Author, &b.Translator, &b.Editor, &b.ISBN, &b.ASIN,
			&b.Description, &b.PublishedYear, &b.PublishedCirca,
			// No COALESCE on any of these: NOT NULL DEFAULT (0047, 0061).
			&b.Language, &b.OrigLanguage, &b.Subtitle, &b.Publisher, &b.Pages, &b.Links,
			&b.GoogleID, &b.OpenLibraryID, &b.CoverPath,
			&b.Series, &b.SeriesIndex, &b.Favorite, &b.Status, &b.Progress,
			&b.Unit, &b.Pos, &b.PosTotal, &b.CreatedAt, &b.TextOrder, &b.AudioStatus, &b.AudioProgress,
			&b.AnnotationCount, &b.FavouriteCount, &b.PublishedMD)
	if err != nil {
		return nil, err
	}
	if b.Reads, err = loadReads(s.Store.DB, uid, "book", id); err != nil {
		return nil, err
	}
	b.Formats = []bookFormat{}
	if fm, ferr := s.bookFormats(uid, []int64{id}); ferr != nil {
		return nil, ferr
	} else if fs := fm[id]; fs != nil {
		b.Formats = fs
	}
	if rm, rerr := s.bookRatings(uid, []int64{id}); rerr != nil {
		return nil, rerr
	} else {
		b.Ratings = rm[id]
	}
	b.ProviderRatings = []bookProviderRating{}
	if pm, perr := s.bookProviderRatings(uid, []int64{id}); perr != nil {
		return nil, perr
	} else if ps := pm[id]; ps != nil {
		b.ProviderRatings = ps
	}
	b.GrimmoryLimited = []grimmoryLimit{}
	if lm, lerr := s.bookGrimmoryLimits(uid, []int64{id}); lerr != nil {
		return nil, lerr
	} else if ls := lm[id]; ls != nil {
		b.GrimmoryLimited = ls
	}
	b.Genres = []string{}
	rows, err := s.Store.DB.Query(`
		SELECT g.name FROM book_genres bg JOIN genres g ON g.id = bg.genre_id
		WHERE bg.book_id = ? ORDER BY g.name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] genre row scan failed: %v", err)
			continue
		}
		b.Genres = append(b.Genres, n)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeBookRowScan, "[book] genre row iteration failed: %v", err)
	}
	// Best-effort, like the movie side: provenance is a note on a page, and
	// failing the detail response because the note could not be read would take
	// the page with it.
	if fs, ferr := s.Store.FieldSourcesFor(uid, "book", id); ferr != nil {
		olog.Warnf(olog.CodeMetaLookupFailed, "[book] field sources for %d: %v", id, ferr)
	} else {
		b.FieldSources = fs
	}
	return &b, nil
}

func (s *Server) handleCreateBook(w http.ResponseWriter, r *http.Request) {
	// The raw body is kept because source_metadata caches it verbatim for
	// API-sourced books (PLAN §6).
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCRUDBody))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	var req bookReq
	if err := json.Unmarshal(raw, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if msg := req.validate(); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}

	// A SAME-TITLE LOOK-ALIKE IS ASKED ABOUT, AS IT IS FOR A FILM. The only other guard is the
	// (user_id, isbn) / (user_id, asin) unique index, which cannot fire for a book entered without
	// either, which is most hand-entered ones, so a title typed twice made two rows with nothing said.
	// 409 + needs_confirm + the look-alikes lets the client offer "add it anyway"; confirm_new says yes.
	// Only when the client set check_duplicates.
	if req.CheckDuplicates && !req.ConfirmNew {
		existing, err := findSimilarBooks(s.Store.DB, userID(r), req.Title, 0)
		if err != nil {
			internalError(w, r, "create book: scan look-alikes", err)
			return
		}
		if len(existing) > 0 {
			olog.Tracef("[book] add %q needs confirm: %d same-title look-alike(s)", req.Title, len(existing))
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":         "you already have a book with this title",
				"needs_confirm": true,
				"existing":      existing,
			})
			return
		}
	}

	uid := userID(r)
	id, err := s.insertBook(r.Context(), uid, &req, raw)
	switch {
	case errors.Is(err, errBookExists):
		writeErr(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		internalError(w, r, "create book", err)
		return
	}
	b, err := s.fetchBook(uid, id)
	if err != nil {
		internalError(w, r, "reload book", err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

// errBookExists is a (user_id, isbn) or (user_id, asin) collision on insert.
var errBookExists = errors.New("book already in your library")

// insertBook is the write half of POST /books: the cover fetch, the row, its credits, where each field came from and
// its genres, as one transaction after the cover. The Audiobookshelf sync makes books through it as well, so a book
// made there is exactly a book made by hand. raw is the request body, kept as source_metadata for a book with a source.
func (s *Server) insertBook(ctx context.Context, uid int64, req *bookReq, raw []byte) (int64, error) {
	// Cover fetch runs before the write tx (it can take up to 10 s) and is
	// non-fatal: on failure the book is saved without a cover.
	var coverPath string
	if req.CoverURL != "" {
		if name, err := s.fetchImage(ctx, req.CoverURL, s.coversDir()); err != nil {
			olog.Warnf(olog.CodeBookCover, "[book] cover fetch failed: %v", err)
		} else {
			coverPath = name
		}
	}
	var sourceMeta, googleID, openlibraryID any
	if req.Source != "" {
		sourceMeta = string(raw)
	}
	switch req.Source {
	case "google":
		googleID = nullable(req.SourceID)
	case "openlibrary":
		openlibraryID = nullable(req.SourceID)
	}
	// A candidate assembled from both providers has two identities, and the
	// switch above can only record one of them. Keeping both is what lets
	// re-verify re-check either supplier later; pinning only the primary would
	// half-orphan a record the moment it was created.
	if strOrEmpty(req.GoogleID) != "" {
		googleID = strOrEmpty(req.GoogleID)
	}
	if strOrEmpty(req.OpenLibraryID) != "" {
		openlibraryID = strOrEmpty(req.OpenLibraryID)
	}

	olog.Tracef("[book] insertBook uid=%v title=%q", uid, req.Title)
	tx, err := s.Store.DB.Begin()
	if err != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()
	// Allocated, not left to SQLite: a deleted book's id must never be reused
	// while its bin entry still holds it (id_floor.go).
	id, err := nextID(tx, "books")
	if err != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("reserve book id: %w", err)
	}
	res, err := tx.Exec(`
		INSERT INTO books (id, updated_at, user_id, title, author, translator, editor, isbn, asin, cover_path,
		                   description, published_year, published_circa, language, orig_language,
		                   google_id, openlibrary_id, source_metadata,
		                   series, series_index, favorite, subtitle, publisher, pages, links, text_order, published_md)
		VALUES (?, datetime('now'), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		id, uid, req.Title, nullable(req.Author), req.Translator, req.Editor, nullable(req.ISBN), nullable(req.ASIN),
		nullable(coverPath), nullable(req.Description), nullableInt(req.PublishedYear), req.PublishedCirca,
		// Plain strings — NOT NULL DEFAULT '' (0047), so nullable("") would be the
		// violation rather than the empty value. Same trap on every 0047 column.
		req.Language, req.OrigLanguage,
		googleID, openlibraryID, sourceMeta,
		nullable(req.Series), nullableFloat(req.SeriesIndex), req.Favorite,
		// 0061's three, plain values on NOT NULL DEFAULT columns like the languages
		// above them.
		req.Subtitle, req.Publisher, req.Pages, req.Links, req.TextOrder, strOrEmpty(req.PublishedMD))
	if err != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("insert book: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 { // (user_id, isbn) or (user_id, asin) collision
		s.removeCoverFile(coverPath)
		return 0, errBookExists
	}
	// WHO THE CREDITS ARE (0056), in this transaction for the same reason: link
	// rows that outlived a rolled-back insert would credit a book nobody has.
	if cerr := s.syncBookCredits(tx, uid, id, req.Author, req.Translator, req.Editor); cerr != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("create book: credits: %w", cerr)
	}
	// WHERE EACH FIELD CAME FROM (0054), in this transaction: provenance that
	// outlived a rolled-back insert would describe a row that does not exist.
	// A merged candidate names, per field, a supplier other than its primary
	// (`sources`); those fields are credited to it, the rest to the primary.
	if src, srcID := bookCreateSource(req); true {
		var own []string
		taken := map[string][]string{}
		for _, f := range bookFieldsFrom(req, coverPath) {
			if o := fieldSupplier("book", f, req.Sources[f]); o != "" && o != src {
				taken[o] = append(taken[o], f)
			} else {
				own = append(own, f)
			}
		}
		perr := store.RecordFieldSources(tx, uid, "book", id, src, srcID, own)
		for o, fields := range taken {
			if perr == nil {
				perr = store.RecordFieldSources(tx, uid, "book", id, o, "", fields)
			}
		}
		if perr != nil {
			s.removeCoverFile(coverPath)
			return 0, fmt.Errorf("create book: record field sources: %w", perr)
		}
	}
	// A month and day typed by hand is the reader's. One that came with a supplier's match is not, though one the reader
	// took out of it before adding is.
	fromMatch := strings.TrimSpace(req.Source) != "" && strOrEmpty(req.PublishedMD) != "" &&
		req.Sources["published_md"] != store.SourceManual
	if !fromMatch {
		if err := markDayEdit(tx, uid, "book", id, 0, "", req.PublishedYear, strOrEmpty(req.PublishedMD), req.PublishedMD, req.Sources); err != nil {
			s.removeCoverFile(coverPath)
			return 0, fmt.Errorf("create book: date mark: %w", err)
		}
	}
	if err := setGenres(tx, "book", uid, id, req.Genres); err != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("set genres: %w", err)
	}
	if err := tx.Commit(); err != nil {
		s.removeCoverFile(coverPath)
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return id, nil
}

// bookListItem is one row of GET /books. It is a named type, and its query is one
// function (bookListRows), because GET /sync/changes sends the same row for a book
// that changed (ADR-0950): two copies of a list row are two shapes that drift.
type bookListItem struct {
	ID             int64  `json:"id"`
	Title          string `json:"title"`
	Author         string `json:"author"`
	ISBN           string `json:"isbn"`
	PublishedYear  int    `json:"published_year"`
	PublishedCirca bool   `json:"published_circa"`
	// "MM" or "MM-DD" of the year above, "" when only the year is known (0113).
	PublishedMD string   `json:"published_md"`
	CoverPath   string   `json:"cover_path"`
	Genres      []string `json:"genres"`
	Series      string   `json:"series"`
	SeriesIndex float64  `json:"series_index"`
	Favorite    bool     `json:"favorite"`
	Status      string   `json:"status"`   // "" | reading | paused | abandoned | completed
	Progress    int      `json:"progress"` // 0-100; fills the status bar under the cover
	// The audiobook's state (0095). read_count and last_read_at below stay the
	// text form's.
	AudioStatus   string `json:"audio_status"`
	AudioProgress int    `json:"audio_progress"`
	ReadCount     int    `json:"read_count"` // finished TEXT reads, for the "×2" chip
	// The most recent date this was read, for the "Last read" sort. Empty
	// when it has never been read or the reads carry no dates — which is a
	// real and common state, and the reason the sort has to say where those
	// go rather than leaving them wherever a comparator drops them.
	LastReadAt      string `json:"last_read_at"`
	AnnotationCount int    `json:"annotation_count"`
	// FAVOURITED, beside the total, because the details sheet prints the pair
	// the identity sheets print — the owner's "for all. people, character,
	// details, all pages those two boxes are". A subquery beside the count it
	// sits next to rather than a second endpoint: the two numbers have to be
	// over the same rows or the pair says nothing.
	FavouriteCount int `json:"favourite_count"`
	// Books carry no tags of their own — annotation_tags joins ANNOTATIONS to
	// tags — so "tagged" on a book row means "has at least one tagged quote".
	// Counts rather than bools: same cost, and the list page can say how many.
	//
	// The "Wishlist" state needs nothing here either: annotation_count == 0 IS
	// the wishlist, so the board derives it from the count it already draws.
	TaggedCount int `json:"tagged_count"`
	NotedCount  int `json:"noted_count"`
	// 0033. Whether the quiz draws on this work's quotes at all. On the WORK
	// rather than only on its quotes, so a highlight added tomorrow inherits it.
	ReviewExcluded bool `json:"review_excluded"`
	// The file types a source holds this book in (0101, ADR-0955). Empty for a book no source holds a file of, which is
	// what annotation-only means; it is NOT an empty promise that no file exists anywhere, only that none is known.
	Formats []bookFormat `json:"formats"`
	// The reader's own ratings, one for the book and one for the audiobook, in half stars, and the ones inherited from a
	// source where there is none of their own (0102, ADR-0956). Null where there is none; see ratings.go.
	Ratings bookRatings `json:"ratings"`
	// What the sites a source looks the book up on (Goodreads, Hardcover, ...) rate it (0104, ADR-0963). Empty for a book no
	// source has a rating of. They are the provider's opinion and are never the reader's own rating or a stand-in for it.
	ProviderRatings []bookProviderRating `json:"provider_ratings"`
	// The fields Grimmory holds only in a nearest form, while this book keeps the true value (0111, ADR-0978). Empty, never null.
	GrimmoryLimited []grimmoryLimit `json:"grimmory_limited"`
}

// bookProviderRating is what one provider rates a book: `value` out of `scale` (5 or 10), the mean of `count` ratings (0 when
// the source does not say), and who told Tippani (`grimmory`).
type bookProviderRating struct {
	Provider string  `json:"provider"`
	Value    float64 `json:"value"`
	Scale    int     `json:"scale"`
	Count    int     `json:"count"`
	Source   string  `json:"source"`
}

// providerOrder keeps one book's provider ratings in a fixed order, the one the client reads them in, so a list row does
// not reshuffle between two answers.
var providerOrder = []string{"goodreads", "hardcover", "amazon", "audible", "applebooks", "douban", "lubimyczytac", "ranobedb"}

// bookProviderRatings maps book id -> its provider ratings, for the reader's books or the ones named, in one query.
func (s *Server) bookProviderRatings(uid int64, only []int64) (map[int64][]bookProviderRating, error) {
	onlyClause, onlyArgs := onlyIDs("book_id", only)
	rows, err := s.Store.DB.Query(`SELECT book_id, provider, value, scale, rating_count, source FROM provider_ratings
		WHERE user_id = ?`+onlyClause+` ORDER BY book_id, provider, source`, append([]any{uid}, onlyArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]bookProviderRating{}
	for rows.Next() {
		var id int64
		var p bookProviderRating
		if err := rows.Scan(&id, &p.Provider, &p.Value, &p.Scale, &p.Count, &p.Source); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] provider rating row scan failed: %v", err)
			continue
		}
		out[id] = append(out[id], p)
	}
	for id, l := range out {
		rank := func(p string) int {
			for i, n := range providerOrder {
				if n == p {
					return i
				}
			}
			return len(providerOrder)
		}
		sort.SliceStable(l, func(i, j int) bool { return rank(l[i].Provider) < rank(l[j].Provider) })
		out[id] = l
	}
	return out, rows.Err()
}

// bookFormat is one file type a book is held in: Grimmory's own `bookType` in lower case (pdf, epub, cbx, fb2, mobi,
// azw3, audiobook), the file's extension when it has one (epub, cbz, m4b), and who said so (`grimmory`).
type bookFormat struct {
	Format    string `json:"format"`
	Extension string `json:"extension"`
	Source    string `json:"source"`
}

// bookFormats maps book id -> the file types it is held in, for the reader's books or the ones named, in one query.
func (s *Server) bookFormats(uid int64, only []int64) (map[int64][]bookFormat, error) {
	onlyClause, onlyArgs := onlyIDs("book_id", only)
	rows, err := s.Store.DB.Query(`SELECT book_id, format, extension, source FROM grimmory_formats
		WHERE user_id = ?`+onlyClause+` ORDER BY format, extension, id`, append([]any{uid}, onlyArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]bookFormat{}
	for rows.Next() {
		var id int64
		var f bookFormat
		if err := rows.Scan(&id, &f.Format, &f.Extension, &f.Source); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] format row scan failed: %v", err)
			continue
		}
		out[id] = append(out[id], f)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeBookRowScan, "[book] format row iteration failed: %v", err)
	}
	return out, nil
}

func (s *Server) handleListBooks(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	olog.Tracef("[book] handleListBooks uid=%v", uid)
	tail := ` ORDER BY b.created_at DESC, b.id DESC`
	var targs []any
	// Optional paging for clients that mirror the library (mobile/); the SPA
	// sends neither parameter and still gets the whole list.
	if !applyPaging(w, r, &tail, &targs) {
		return
	}
	items, err := s.bookListRows(uid, nil, tail, targs)
	if err != nil {
		internalError(w, r, "list books", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": items})
}

// bookListRows builds GET /books's rows. only == nil is the whole library; a set
// narrows it to those ids (the sync feed), and every decoration below is narrowed
// with it, so a page of ten changed books costs ten books and not the library.
func (s *Server) bookListRows(uid int64, only []int64, tail string, targs []any) ([]bookListItem, error) {
	onlyClause, onlyArgs := onlyIDs("b.id", only)
	q := `
		SELECT b.id, b.title, COALESCE(b.author, ''), COALESCE(b.isbn, ''),
		       COALESCE(b.published_year, 0), b.published_circa, COALESCE(b.cover_path, ''),
		       COALESCE(b.series, ''), COALESCE(b.series_index, 0), b.favorite, b.status, b.progress,
		       b.audio_status, b.audio_progress,
		       (SELECT count(*) FROM annotations a WHERE a.book_id = b.id),
		       (SELECT count(*) FROM annotations a WHERE a.book_id = b.id AND a.favorite = 1),
		       (SELECT count(*) FROM annotations a WHERE a.book_id = b.id
		          AND EXISTS (SELECT 1 FROM annotation_tags at WHERE at.annotation_id = a.id)),
		       (SELECT count(*) FROM annotations a WHERE a.book_id = b.id
		          AND a.note IS NOT NULL AND TRIM(a.note) <> ''),
		       b.review_excluded, b.published_md
		FROM books b WHERE b.user_id = ?` + onlyClause + tail
	args := append(append([]any{uid}, onlyArgs...), targs...)
	rows, err := s.Store.DB.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	items := []bookListItem{}
	for rows.Next() {
		it := bookListItem{Genres: []string{}}
		if err := rows.Scan(&it.ID, &it.Title, &it.Author, &it.ISBN,
			&it.PublishedYear, &it.PublishedCirca, &it.CoverPath, &it.Series, &it.SeriesIndex,
			&it.Favorite, &it.Status, &it.Progress, &it.AudioStatus, &it.AudioProgress, &it.AnnotationCount, &it.FavouriteCount,
			&it.TaggedCount, &it.NotedCount,
			&it.ReviewExcluded, &it.PublishedMD); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] list book row scan failed: %v", err)
			continue
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeBookRowScan, "[book] list book row iteration failed: %v", err)
	}
	byBook, err := s.genreNames(uid, "book", only)
	if err != nil {
		return nil, fmt.Errorf("genres: %w", err)
	}
	reads, err := s.readCounts(uid, "book", only)
	if err != nil {
		return nil, fmt.Errorf("read counts: %w", err)
	}
	lastRead, err := s.lastReadAt(uid, "book", only)
	if err != nil {
		return nil, fmt.Errorf("last read: %w", err)
	}
	formats, err := s.bookFormats(uid, only)
	if err != nil {
		return nil, fmt.Errorf("formats: %w", err)
	}
	ratings, err := s.bookRatings(uid, only)
	if err != nil {
		return nil, fmt.Errorf("ratings: %w", err)
	}
	providers, err := s.bookProviderRatings(uid, only)
	if err != nil {
		return nil, fmt.Errorf("provider ratings: %w", err)
	}
	limits, err := s.bookGrimmoryLimits(uid, only)
	if err != nil {
		return nil, fmt.Errorf("grimmory limits: %w", err)
	}
	for i := range items {
		items[i].Ratings = ratings[items[i].ID]
		items[i].GrimmoryLimited = []grimmoryLimit{}
		if ls := limits[items[i].ID]; ls != nil {
			items[i].GrimmoryLimited = ls
		}
		items[i].ProviderRatings = []bookProviderRating{}
		if ps := providers[items[i].ID]; ps != nil {
			items[i].ProviderRatings = ps
		}
		if gs := byBook[items[i].ID]; gs != nil {
			items[i].Genres = gs
		}
		items[i].Formats = []bookFormat{}
		if fs := formats[items[i].ID]; fs != nil {
			items[i].Formats = fs
		}
		items[i].ReadCount = reads[items[i].ID]
		items[i].LastReadAt = lastRead[items[i].ID]
	}
	return items, nil
}

// genreNames maps owner id -> sorted genre names for all the user's books or
// movies in one query (avoids N+1 on list endpoints).
//
// only narrows it to those works, as bookListRows describes; nil is all of them.
func (s *Server) genreNames(uid int64, kind string, only []int64) (map[int64][]string, error) {
	onlyClause, onlyArgs := onlyIDs("j."+kind+"_id", only)
	rows, err := s.Store.DB.Query(`
		SELECT j.`+kind+`_id, g.name FROM `+kind+`_genres j
		JOIN genres g ON g.id = j.genre_id
		WHERE g.user_id = ?`+onlyClause+` ORDER BY g.name`, append([]any{uid}, onlyArgs...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]string{}
	for rows.Next() {
		var id int64
		var n string
		if err := rows.Scan(&id, &n); err != nil {
			olog.Warnf(olog.CodeBookRowScan, "[book] genre names row scan failed: %v", err)
			continue
		}
		out[id] = append(out[id], n)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeBookRowScan, "[book] genre names row iteration failed: %v", err)
	}
	return out, nil
}

func (s *Server) handleGetBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid book id")
		return
	}
	olog.Tracef("[book] handleGetBook uid=%v id=%v", userID(r), id)
	b, err := s.fetchBook(userID(r), id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "book not found")
	case err != nil:
		internalError(w, r, "get book", err)
	default:
		writeJSON(w, http.StatusOK, b)
	}
}

func (s *Server) handleUpdateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid book id")
		return
	}
	var req bookReq
	if !decodeBody(w, r, &req) {
		return
	}
	if msg := req.validate(); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	uid := userID(r)
	olog.Tracef("[book] handleUpdateBook uid=%v id=%v", uid, id)
	// Surface an isbn/asin collision with another of the user's books as a 409
	// instead of a constraint error.
	var clash bool
	if err := s.Store.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM books WHERE user_id = ? AND id <> ?
		              AND ((isbn IS NOT NULL AND isbn = ?) OR (asin IS NOT NULL AND asin = ?)))`,
		uid, id, req.ISBN, req.ASIN).Scan(&clash); err != nil {
		internalError(w, r, "check isbn clash", err)
		return
	}
	if clash {
		writeErr(w, http.StatusConflict, "book already in your library")
		return
	}

	// Cover: an explicit clear wins; otherwise a provided cover_url is fetched
	// (user-typed, so any host — private IPs are still blocked) and replaces the
	// stored file. With neither field the cover is left untouched. The old file
	// is deleted only after the row commits to the new one.
	var oldCover sql.NullString
	if err := s.Store.DB.QueryRow(
		`SELECT cover_path FROM books WHERE id = ? AND user_id = ?`, id, uid).Scan(&oldCover); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "book not found")
		} else {
			internalError(w, r, "load book cover", err)
		}
		return
	}
	changeCover, newCover := false, ""
	if req.ClearCover {
		changeCover = true
	} else if req.CoverURL != "" {
		name, ferr := s.fetchUserImage(r.Context(), req.CoverURL, s.coversDir())
		if ferr != nil {
			olog.Errorf(olog.CodeBookCoverUpdate, "[book] update id=%d cover fetch failed: %v", id, ferr)
			writeErr(w, http.StatusBadGateway,
				"couldn't fetch that cover image — check the URL points directly at a JPG/PNG/WebP/GIF under 10 MB")
			return
		}
		newCover, changeCover = name, true
	}
	fail := func(code int, msg string) { // roll back the just-fetched file too
		s.removeCoverFile(newCover)
		writeErr(w, code, msg)
	}
	// failErr is fail for the 500 path: it logs the real cause (visible in the
	// server / docker logs) instead of swallowing it behind a bare "internal
	// error", so a save that fails is diagnosable.
	failErr := func(context string, err error) {
		s.removeCoverFile(newCover)
		internalError(w, r, context, err)
	}

	tx, err := s.Store.DB.Begin()
	if err != nil {
		failErr("update book", err)
		return
	}
	defer tx.Rollback()
	// WHAT THE READER IS ABOUT TO CHANGE, read before the write overwrites it.
	//
	// TYPING OVER A VALUE RE-SOURCES THAT FIELD TO YOU, which is what makes a source
	// tag honest: without this you correct a page count by hand and the row goes on
	// saying Google Books wrote it, for ever. The store already has `manual` as a real
	// answer meaning "somebody looked at this and decided" — only this path never
	// wrote it.
	//
	// A READ RATHER THAN A DIFF FROM THE CLIENT, because the client's idea of what it
	// changed is not evidence: a form that re-posts every field would re-source the
	// whole record on any edit, which is the same lie in the other direction.
	// One row, by primary key, inside the transaction that is about to write it.
	var was struct {
		title, author, description, isbn, series sql.NullString
		publishedYear                            sql.NullInt64
		publishedMD                              string
		// Plain, not Null: 0061's three are NOT NULL DEFAULT, so a pointer here
		// would be describing a state the column cannot be in.
		subtitle, publisher, links string
		pages                      int
		seriesIndex                sql.NullFloat64
	}
	if err := tx.QueryRow(`
		SELECT title, author, description, isbn, series, published_year, subtitle, publisher, pages, links, series_index,
		       published_md
		  FROM books WHERE id = ? AND user_id = ?`, id, uid).
		Scan(&was.title, &was.author, &was.description, &was.isbn, &was.series, &was.publishedYear,
			&was.subtitle, &was.publisher, &was.pages, &was.links, &was.seriesIndex, &was.publishedMD); err != nil && err != sql.ErrNoRows {
		failErr("update book", err)
		return
	}
	wasGenres, err := storedGenres(tx, "book", uid, id)
	if err != nil {
		failErr("update book", err)
		return
	}
	// The month and day a body says nothing of stay while the year is the same
	// year, and go with it when it changes.
	md := strOrEmpty(req.PublishedMD)
	if req.PublishedMD == nil && int(was.publishedYear.Int64) == req.PublishedYear {
		md = was.publishedMD
	}
	res, err := tx.Exec(`
		UPDATE books SET title = ?, author = ?, translator = ?, editor = ?, isbn = ?, asin = ?,
		                 description = ?, published_year = ?, published_circa = ?,
		                 language = ?, orig_language = ?,
		                 subtitle = ?, publisher = ?, pages = ?, links = ?,
		                 series = ?, series_index = ?, favorite = ?, text_order = ?, published_md = ?, updated_at = datetime('now')
		WHERE id = ? AND user_id = ?`,
		req.Title, nullable(req.Author), req.Translator, req.Editor, nullable(req.ISBN), nullable(req.ASIN),
		nullable(req.Description), nullableInt(req.PublishedYear), req.PublishedCirca,
		req.Language, req.OrigLanguage, // plain strings, see the create path
		req.Subtitle, req.Publisher, req.Pages, req.Links,
		nullable(req.Series), nullableFloat(req.SeriesIndex), req.Favorite, req.TextOrder, md, id, uid)
	if err != nil {
		failErr("update book", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		fail(http.StatusNotFound, "book not found")
		return
	}
	if err := markDayEdit(tx, uid, "book", id, int(was.publishedYear.Int64), was.publishedMD, req.PublishedYear, md,
		req.PublishedMD, req.Sources); err != nil {
		failErr("update book: date mark", err)
		return
	}
	if changeCover {
		if _, err := tx.Exec(`UPDATE books SET cover_path = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`,
			nullable(newCover), id, uid); err != nil {
			failErr("update book", err)
			return
		}
	}
	if err := setGenres(tx, "book", uid, id, req.Genres); err != nil {
		failErr("update book", err)
		return
	}
	// 0056: the columns above are the reader's input; the link rows are what the
	// library holds. This turns one into the other and recomposes the columns
	// from the result, so an edit that renames a co-author re-points a credit
	// rather than rewriting a string that four other places also parse.
	if err := s.syncBookCredits(tx, uid, id, req.Author, req.Translator, req.Editor); err != nil {
		failErr("update book: credits", err)
		return
	}
	// Every field the reader actually moved is now theirs. Fields they left alone keep
	// whichever supplier last wrote them, so Refetch can still update its neighbours
	// without touching what you corrected.
	//
	// COMPARED, NOT ASSUMED. Re-posting the same string is not an edit, and marking it
	// `manual` would quietly opt the field out of every future refetch — the opposite
	// of what the reader did, which was nothing.
	wasYear := ""
	if was.publishedYear.Valid {
		wasYear = strconv.FormatInt(was.publishedYear.Int64, 10)
	}
	nowYear := ""
	if req.PublishedYear != 0 {
		nowYear = strconv.Itoa(req.PublishedYear)
	}
	var edited []string
	for _, f := range []struct{ name, was, now string }{
		{"title", was.title.String, req.Title},
		{"author", was.author.String, req.Author},
		{"description", was.description.String, req.Description},
		{"isbn", was.isbn.String, req.ISBN},
		{"series", was.series.String, req.Series},
		// The month and day are part of the one publication date, so changing
		// them is an edit of it.
		{"published_year", wasYear + " " + was.publishedMD, nowYear + " " + md},
		{"subtitle", was.subtitle, req.Subtitle},
		{"publisher", was.publisher, req.Publisher},
		{"pages", itoaZeroBlank(was.pages), itoaZeroBlank(req.Pages)},
		{"links", was.links, req.Links},
		{"series_index", floatBlank(was.seriesIndex.Float64), floatBlank(req.SeriesIndex)},
		{"genres", wasGenres, genreKey(req.Genres)},
	} {
		if strings.TrimSpace(f.was) != strings.TrimSpace(f.now) {
			edited = append(edited, f.name)
		}
	}
	if changeCover {
		edited = append(edited, "cover")
	}
	if len(edited) > 0 {
		if err := recordEdits(tx, uid, "book", id, edited, req.Sources); err != nil {
			failErr("update book", err)
			return
		}
	}
	// THE TWO SUPPLIER IDS WRITE ON THEIR OWN rather than joining the SET above,
	// exactly as the movie handler's do and for the same reason: they are the only
	// columns here a body is allowed to stay silent about, so a nil pointer has to
	// mean "no statement" and that cannot be expressed inside a statement that
	// writes every column it names.
	//
	// AN ADOPTED CANDIDATE STILL WINS. `source`/`source_id` name the provider a
	// lookup was taken from, and applying them last means adopting a match
	// re-pins the id even when the body also carried the stale one it is
	// replacing — which is the order the create path uses and the order the merge
	// screen needs, since its body is assembled from the record and the candidate
	// both.
	bookIDCols := []struct {
		column string
		value  *string
	}{{"google_id", req.GoogleID}, {"openlibrary_id", req.OpenLibraryID}}
	switch req.Source {
	case "google":
		if req.SourceID != "" {
			bookIDCols[0].value = &req.SourceID
		}
	case "openlibrary":
		if req.SourceID != "" {
			bookIDCols[1].value = &req.SourceID
		}
	}
	for _, c := range bookIDCols {
		if c.value == nil {
			continue
		}
		if _, err := tx.Exec(`UPDATE books SET `+c.column+` = ?, updated_at = datetime('now')
			WHERE id = ? AND user_id = ?`, strings.TrimSpace(*c.value), id, uid); err != nil {
			failErr("update book: set "+c.column, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		failErr("update book", err)
		return
	}
	if changeCover && oldCover.String != newCover {
		s.removeCoverFile(oldCover.String) // best-effort; new cover is committed
	}
	s.gcOrphanPeople(uid, "author") // a renamed author's stale metadata shouldn't linger
	pushed := ""
	if changeCover {
		pushed = newCover // a cleared cover has nothing to send
	}
	s.pushToABS(uid, id, edited, pushed)
	b, err := s.fetchBook(uid, id)
	if err != nil {
		internalError(w, r, "update book: reload", err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleDeleteBook bins the book and everything under it — its quotes, their tag
// joins, their review schedule, its genre joins and its read log — then deletes it
// (see trash.go). The cover is PARKED rather than removed, so a restore brings the
// picture back too.
//
// Annotations still cascade with the book and the genres they held are still
// garbage-collected; both happen after the snapshot, so the restore can put the
// genre rows back by name.
func (s *Server) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	s.binDelete(w, r, "book", "book not found",
		func(tx *sql.Tx) error { return gcGenres(tx, uid) },
		func() { s.gcOrphanPeople(uid, "author") }) // last book by an author gone → drop its metadata
}

// bookFieldsFrom names the fields this request actually filled, for the
// provenance table (0054). Only the ones with a value: a candidate that carried
// no publication year did not supply one, and recording it would attribute an
// empty column to whoever the reader adopted.
func bookFieldsFrom(req *bookReq, coverPath string) []string {
	f := []string{"title"}
	add := func(cond bool, name string) {
		if cond {
			f = append(f, name)
		}
	}
	add(strings.TrimSpace(req.Author) != "", "author")
	add(strings.TrimSpace(req.Description) != "", "description")
	add(req.PublishedYear != 0, "published_year")
	add(strings.TrimSpace(req.Series) != "", "series")
	add(req.SeriesIndex != 0, "series_index")
	add(strings.TrimSpace(req.ISBN) != "", "isbn")
	add(strings.TrimSpace(req.Subtitle) != "", "subtitle")
	add(strings.TrimSpace(req.Publisher) != "", "publisher")
	add(req.Pages != 0, "pages")
	add(strings.TrimSpace(req.Links) != "", "links")
	add(len(req.Genres) > 0, "genres")
	add(strings.TrimSpace(coverPath) != "", "cover")
	return f
}

// bookCreateSource is who to credit for a newly added book.
//
// A BOOK WITH NO SOURCE IS THE READER'S OWN, and saying so is the point rather
// than a fallback. This route serves two arrivals: adopting a candidate from a
// lookup, which names its supplier, and typing a book in by hand, which names
// nobody. Recording the second as manual is what makes an ABSENT row mean "we do
// not know" — a library that predates the table, or a field nothing has written
// since — rather than collapsing the reader's own work into the same silence.
//
// A NAMED SOURCE THE VOCABULARY DOES NOT KNOW RECORDS NOTHING ("" here): the raw
// string used to be written as the field's supplier, which is a claim nothing
// checked.
func bookCreateSource(req *bookReq) (source, sourceID string) {
	if s := strings.TrimSpace(req.Source); s != "" {
		return knownBookSource(s), strings.TrimSpace(req.SourceID)
	}
	return store.SourceManual, ""
}

// floatBlank is a series number as text, blank for zero (no number).
func floatBlank(f float64) string {
	if f == 0 {
		return ""
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// itoaZeroBlank prints a count for the edit comparison above, with 0 as the empty
// string: the comparison is between "what was there" and "what is there now", and
// on a column whose unset value IS zero, "0" and "" are the same answer. Printing
// the digit would make clearing a page count read as an edit from 480 to 0 rather
// than to nothing — true, but it would then also make an untouched blank compare
// equal to itself only by luck of formatting.
func itoaZeroBlank(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}
