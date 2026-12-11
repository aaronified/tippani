package httpapi

// What the Android app's ebook reader keeps, synced with the server (ADR-0970): saved dictionary words, bookmarks, and
// the place reached in each file of a book. The owner's rule is that there is no difference between a thing added on the
// server and one added in the app, so every list here is the reader's own on both sides and a write from either is the
// other's on its next sync.
//
// Ownership is the usual one: every statement carries user_id, another reader's row is 404, and a work named in a body
// that is not the reader's is 400 (the body is wrong, no row was addressed).

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"tippani/internal/olog"
)

const (
	maxSavedLanguage = 16
	maxSavedWord     = 200
	maxSavedNote     = 2000
	maxSavedEntry    = 64 << 10
	// The entry is a body field of up to 64 KiB, so the request is allowed more than maxCRUDBody.
	maxSavedWordBody = 80 << 10

	maxBookmarkLocation = 512
	maxBookmarkLabel    = 200
	maxBookmarkPin      = 32
	maxBookmarkExcerpt  = 300
	maxBookmarkChapter  = 200

	maxProgressFormat   = 16
	maxProgressLocation = 512
	maxProgressDevice   = 64
)

func runeLen(s string) int { return utf8.RuneCountInString(s) }

func hasControl(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// workOwned says whether the book is the reader's. A missing and a foreign book answer alike.
func (s *Server) workOwned(uid, workID int64) (bool, error) {
	var one int
	err := s.Store.DB.QueryRow(`SELECT 1 FROM books WHERE id = ? AND user_id = ?`, workID, uid).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ---- saved words ----

type savedWord struct {
	ID        int64  `json:"id"`
	Language  string `json:"language"`
	Word      string `json:"word"`
	Note      string `json:"note"`
	Entry     string `json:"entry"`
	WorkID    *int64 `json:"work_id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

const savedWordCols = `id, language, word, note, entry, work_id, created_at, updated_at`

func scanSavedWord(sc interface{ Scan(...any) error }) (savedWord, error) {
	var w savedWord
	var work sql.NullInt64
	err := sc.Scan(&w.ID, &w.Language, &w.Word, &w.Note, &w.Entry, &work, &w.CreatedAt, &w.UpdatedAt)
	if work.Valid {
		v := work.Int64
		w.WorkID = &v
	}
	return w, err
}

// handleListSavedWords: GET /saved-words[?language=], newest first. The whole list, entries included: the phone keeps the
// entry for offline use, so a list without it would send the phone back for each word.
func (s *Server) handleListSavedWords(w http.ResponseWriter, r *http.Request) {
	q := `SELECT ` + savedWordCols + ` FROM saved_words WHERE user_id = ?`
	args := []any{userID(r)}
	if lang := strings.TrimSpace(r.URL.Query().Get("language")); lang != "" {
		q += ` AND language = ?`
		args = append(args, lang)
	}
	rows, err := s.Store.DB.Query(q+` ORDER BY created_at DESC, id DESC`, args...)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "list saved words", err)
		return
	}
	defer rows.Close()
	out := []savedWord{}
	for rows.Next() {
		sw, err := scanSavedWord(rows)
		if err != nil {
			codedError(w, r, olog.CodeReaderSync, "read saved word", err)
			return
		}
		out = append(out, sw)
	}
	if err := rows.Err(); err != nil {
		codedError(w, r, olog.CodeReaderSync, "list saved words", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved_words": out})
}

// handleSaveWord: POST /saved-words. Saving a word already saved (same language, any case) is the same row: 200 with the
// row after the write, 201 for a new one. A field the body leaves out keeps what the row holds.
func (s *Server) handleSaveWord(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Language string  `json:"language"`
		Word     string  `json:"word"`
		Note     *string `json:"note"`
		Entry    *string `json:"entry"`
		WorkID   *int64  `json:"work_id"`
	}
	if !decodeBodyMax(w, r, &in, maxSavedWordBody) {
		return
	}
	lang, word := strings.TrimSpace(in.Language), strings.TrimSpace(in.Word)
	switch {
	case lang == "" || runeLen(lang) > maxSavedLanguage || hasControl(lang):
		writeErr(w, http.StatusBadRequest, "language must be 1 to 16 characters")
		return
	case word == "" || runeLen(word) > maxSavedWord || hasControl(word):
		writeErr(w, http.StatusBadRequest, "word must be 1 to 200 characters")
		return
	case in.Note != nil && runeLen(*in.Note) > maxSavedNote:
		writeErr(w, http.StatusBadRequest, "note is at most 2000 characters")
		return
	case in.Entry != nil && len(*in.Entry) > maxSavedEntry:
		writeErr(w, http.StatusBadRequest, "entry is at most 64 KiB")
		return
	case in.Entry != nil && *in.Entry != "" && !json.Valid([]byte(*in.Entry)):
		writeErr(w, http.StatusBadRequest, "entry must be JSON text")
		return
	}
	uid := userID(r)
	if in.WorkID != nil {
		ok, err := s.workOwned(uid, *in.WorkID)
		if err != nil {
			codedError(w, r, olog.CodeReaderSync, "check work", err)
			return
		}
		if !ok {
			writeErr(w, http.StatusBadRequest, "work_id is not one of your works")
			return
		}
	}
	tx, err := s.Store.DB.BeginTx(r.Context(), nil)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "begin", err)
		return
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRow(`SELECT id FROM saved_words WHERE user_id = ? AND language = ? AND lower(word) = lower(?)`,
		uid, lang, word).Scan(&id)
	created := errors.Is(err, sql.ErrNoRows)
	switch {
	case created:
		note, entry := "", ""
		if in.Note != nil {
			note = *in.Note
		}
		if in.Entry != nil {
			entry = *in.Entry
		}
		err = tx.QueryRow(`INSERT INTO saved_words (user_id, language, word, note, entry, work_id)
			VALUES (?, ?, ?, ?, ?, ?)`+` RETURNING id`, uid, lang, word, note, entry, in.WorkID).Scan(&id)
	case err == nil:
		_, err = tx.Exec(`UPDATE saved_words SET note = COALESCE(?, note), entry = COALESCE(?, entry),
			work_id = COALESCE(?, work_id), updated_at = datetime('now') WHERE id = ? AND user_id = ?`,
			in.Note, in.Entry, in.WorkID, id, uid)
	}
	var out savedWord
	if err == nil {
		out, err = scanSavedWord(tx.QueryRow(`SELECT `+savedWordCols+` FROM saved_words WHERE id = ? AND user_id = ?`, id, uid))
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "save word", err)
		return
	}
	if created {
		writeJSON(w, http.StatusCreated, out)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePatchSavedWord: PATCH /saved-words/{id}. The note only; the word and its entry are what was saved.
func (s *Server) handlePatchSavedWord(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Note *string `json:"note"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Note == nil || runeLen(*in.Note) > maxSavedNote {
		writeErr(w, http.StatusBadRequest, "note is required and at most 2000 characters")
		return
	}
	out, err := scanSavedWord(s.Store.DB.QueryRow(`UPDATE saved_words SET note = ?, updated_at = datetime('now')
		WHERE id = ? AND user_id = ? RETURNING `+savedWordCols, *in.Note, id, userID(r)))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "saved word not found")
	case err != nil:
		codedError(w, r, olog.CodeReaderSync, "patch saved word", err)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

// handleDeleteSavedWord: DELETE /saved-words/{id}.
func (s *Server) handleDeleteSavedWord(w http.ResponseWriter, r *http.Request) {
	s.deleteOwnedRow(w, r, "saved_words", "saved word")
}

// deleteOwnedRow is the one DELETE of a reader's row by id: 204, or 404 for a row that is not theirs.
func (s *Server) deleteOwnedRow(w http.ResponseWriter, r *http.Request, table, what string) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	res, err := s.Store.DB.Exec(`DELETE FROM `+table+` WHERE id = ? AND user_id = ?`, id, userID(r))
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "delete "+what, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, http.StatusNotFound, what+" not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- bookmarks ----

type bookmark struct {
	ID        int64   `json:"id"`
	WorkID    int64   `json:"work_id"`
	Location  string  `json:"location"`
	Label     string  `json:"label"`
	Pin       string  `json:"pin"`
	Excerpt   string  `json:"excerpt"`
	Chapter   string  `json:"chapter"`
	Fraction  float64 `json:"fraction"`
	CreatedAt string  `json:"created_at"`
}

const bookmarkCols = `id, work_id, location, label, pin, excerpt, chapter, fraction, created_at`

func scanBookmark(sc interface{ Scan(...any) error }) (bookmark, error) {
	var b bookmark
	err := sc.Scan(&b.ID, &b.WorkID, &b.Location, &b.Label, &b.Pin, &b.Excerpt, &b.Chapter, &b.Fraction, &b.CreatedAt)
	return b, err
}

// handleListBookmarks: GET /bookmarks[?work_id=], in reading order within a work.
func (s *Server) handleListBookmarks(w http.ResponseWriter, r *http.Request) {
	q := `SELECT ` + bookmarkCols + ` FROM bookmarks WHERE user_id = ?`
	args := []any{userID(r)}
	if v := strings.TrimSpace(r.URL.Query().Get("work_id")); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, http.StatusBadRequest, "invalid work_id")
			return
		}
		q += ` AND work_id = ?`
		args = append(args, id)
	}
	rows, err := s.Store.DB.Query(q+` ORDER BY work_id, fraction, id`, args...)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "list bookmarks", err)
		return
	}
	defer rows.Close()
	out := []bookmark{}
	for rows.Next() {
		b, err := scanBookmark(rows)
		if err != nil {
			codedError(w, r, olog.CodeReaderSync, "read bookmark", err)
			return
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		codedError(w, r, olog.CodeReaderSync, "list bookmarks", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookmarks": out})
}

// handleAddBookmark: POST /bookmarks. The same location in the same work is the same bookmark: 200, with the fields the
// body names updated; 201 for a new one.
func (s *Server) handleAddBookmark(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WorkID   int64    `json:"work_id"`
		Location string   `json:"location"`
		Label    *string  `json:"label"`
		Pin      *string  `json:"pin"`
		Excerpt  *string  `json:"excerpt"`
		Chapter  *string  `json:"chapter"`
		Fraction *float64 `json:"fraction"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	loc := strings.TrimSpace(in.Location)
	switch {
	case in.WorkID <= 0:
		writeErr(w, http.StatusBadRequest, "work_id is required")
		return
	case loc == "" || runeLen(loc) > maxBookmarkLocation:
		writeErr(w, http.StatusBadRequest, "location must be 1 to 512 characters")
		return
	case !fieldOK(in.Label, maxBookmarkLabel) || !fieldOK(in.Excerpt, maxBookmarkExcerpt) || !fieldOK(in.Chapter, maxBookmarkChapter):
		writeErr(w, http.StatusBadRequest, "label and chapter are at most 200 characters, excerpt at most 300")
		return
	case in.Pin != nil && (runeLen(*in.Pin) > maxBookmarkPin || hasControl(*in.Pin)):
		writeErr(w, http.StatusBadRequest, "pin is at most 32 characters")
		return
	case in.Fraction != nil && !fractionOK(*in.Fraction):
		writeErr(w, http.StatusBadRequest, "fraction is a share from 0 to 1")
		return
	}
	uid := userID(r)
	ok, err := s.workOwned(uid, in.WorkID)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "check work", err)
		return
	}
	if !ok {
		writeErr(w, http.StatusBadRequest, "work_id is not one of your works")
		return
	}
	tx, err := s.Store.DB.BeginTx(r.Context(), nil)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "begin", err)
		return
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRow(`SELECT id FROM bookmarks WHERE user_id = ? AND work_id = ? AND location = ?`, uid, in.WorkID, loc).Scan(&id)
	created := errors.Is(err, sql.ErrNoRows)
	switch {
	case created:
		str := func(p *string) string {
			if p == nil {
				return ""
			}
			return *p
		}
		frac := 0.0
		if in.Fraction != nil {
			frac = *in.Fraction
		}
		err = tx.QueryRow(`INSERT INTO bookmarks (user_id, work_id, location, label, pin, excerpt, chapter, fraction)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`+` RETURNING id`,
			uid, in.WorkID, loc, str(in.Label), str(in.Pin), str(in.Excerpt), str(in.Chapter), frac).Scan(&id)
	case err == nil:
		_, err = tx.Exec(`UPDATE bookmarks SET label = COALESCE(?, label), pin = COALESCE(?, pin),
			excerpt = COALESCE(?, excerpt), chapter = COALESCE(?, chapter), fraction = COALESCE(?, fraction)
			WHERE id = ? AND user_id = ?`, in.Label, in.Pin, in.Excerpt, in.Chapter, in.Fraction, id, uid)
	}
	var out bookmark
	if err == nil {
		out, err = scanBookmark(tx.QueryRow(`SELECT `+bookmarkCols+` FROM bookmarks WHERE id = ? AND user_id = ?`, id, uid))
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "save bookmark", err)
		return
	}
	if created {
		writeJSON(w, http.StatusCreated, out)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePatchBookmark: PATCH /bookmarks/{id}. Label and pin; where the bookmark is does not change.
func (s *Server) handlePatchBookmark(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Label *string `json:"label"`
		Pin   *string `json:"pin"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if (in.Label == nil && in.Pin == nil) || !fieldOK(in.Label, maxBookmarkLabel) ||
		(in.Pin != nil && (runeLen(*in.Pin) > maxBookmarkPin || hasControl(*in.Pin))) {
		writeErr(w, http.StatusBadRequest, "send a label (at most 200 characters) and/or a pin (at most 32)")
		return
	}
	out, err := scanBookmark(s.Store.DB.QueryRow(`UPDATE bookmarks SET label = COALESCE(?, label), pin = COALESCE(?, pin)
		WHERE id = ? AND user_id = ? RETURNING `+bookmarkCols, in.Label, in.Pin, id, userID(r)))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "bookmark not found")
	case err != nil:
		codedError(w, r, olog.CodeReaderSync, "patch bookmark", err)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

// handleDeleteBookmark: DELETE /bookmarks/{id}.
func (s *Server) handleDeleteBookmark(w http.ResponseWriter, r *http.Request) {
	s.deleteOwnedRow(w, r, "bookmarks", "bookmark")
}

func fieldOK(p *string, max int) bool { return p == nil || runeLen(*p) <= max }

func fractionOK(f float64) bool { return f >= 0 && f <= 1 }

// ---- reading progress ----

type readingProgress struct {
	WorkID    int64   `json:"work_id"`
	Format    string  `json:"format"`
	Location  string  `json:"location"`
	Fraction  float64 `json:"fraction"`
	Device    string  `json:"device"`
	UpdatedAt string  `json:"updated_at"`
}

// progressStamp is the one spelling of a time in this table: UTC, millisecond, fixed width, so comparing two as text is
// comparing them as times.
const progressStamp = "2006-01-02T15:04:05.000Z"

const progressCols = `work_id, format, location, fraction, device, updated_at`

func scanProgress(sc interface{ Scan(...any) error }) (readingProgress, error) {
	var p readingProgress
	err := sc.Scan(&p.WorkID, &p.Format, &p.Location, &p.Fraction, &p.Device, &p.UpdatedAt)
	return p, err
}

func progressWork(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("work_id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid work id")
		return 0, false
	}
	return id, true
}

// progressFormat upper-cases and checks a format: letters and digits, 1 to 16.
func progressFormat(raw string) (string, bool) {
	f := strings.ToUpper(strings.TrimSpace(raw))
	if f == "" || len(f) > maxProgressFormat {
		return "", false
	}
	for _, c := range f {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return "", false
		}
	}
	return f, true
}

// handleGetReadingProgress: GET /reading-progress/{work_id}[?format=]. With a format, that file's place; without one, the
// most recently updated of the work's. 404 when there is none, and for a work that is not the reader's.
func (s *Server) handleGetReadingProgress(w http.ResponseWriter, r *http.Request) {
	work, ok := progressWork(w, r)
	if !ok {
		return
	}
	q := `SELECT ` + progressCols + ` FROM reading_progress WHERE user_id = ? AND work_id = ?`
	args := []any{userID(r), work}
	if raw := r.URL.Query().Get("format"); strings.TrimSpace(raw) != "" {
		f, ok := progressFormat(raw)
		if !ok {
			writeErr(w, http.StatusBadRequest, "invalid format")
			return
		}
		q += ` AND format = ?`
		args = append(args, f)
	}
	p, err := scanProgress(s.Store.DB.QueryRow(q+` ORDER BY updated_at DESC LIMIT 1`, args...))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "no reading progress kept")
	case err != nil:
		codedError(w, r, olog.CodeReaderSync, "read progress", err)
	default:
		writeJSON(w, http.StatusOK, p)
	}
}

// handlePutReadingProgress: PUT /reading-progress/{work_id}. Stored only when newer than what is held, by the device's
// own stamp (a phone knows when the reader turned the page, a request arriving late does not); always answers 200 with
// the row that won, so a device that lost learns where the winner is. A stamp more than five minutes ahead of this
// server is taken as a clock gone wrong and replaced by now, which stops one such device freezing the place for everyone.
func (s *Server) handlePutReadingProgress(w http.ResponseWriter, r *http.Request) {
	work, ok := progressWork(w, r)
	if !ok {
		return
	}
	var in struct {
		Format    string  `json:"format"`
		Location  string  `json:"location"`
		Fraction  float64 `json:"fraction"`
		Device    string  `json:"device"`
		UpdatedAt string  `json:"updated_at"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	format, fok := progressFormat(in.Format)
	switch {
	case !fok:
		writeErr(w, http.StatusBadRequest, "format is required: letters and digits, at most 16")
		return
	case runeLen(in.Location) > maxProgressLocation:
		writeErr(w, http.StatusBadRequest, "location is at most 512 characters")
		return
	case !fractionOK(in.Fraction):
		writeErr(w, http.StatusBadRequest, "fraction is a share from 0 to 1")
		return
	case runeLen(in.Device) > maxProgressDevice || hasControl(in.Device):
		writeErr(w, http.StatusBadRequest, "device is at most 64 characters")
		return
	}
	now := time.Now().UTC()
	stamp := now
	if strings.TrimSpace(in.UpdatedAt) != "" {
		t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(in.UpdatedAt))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "updated_at must be an RFC 3339 time")
			return
		}
		stamp = t.UTC()
		if stamp.After(now.Add(5 * time.Minute)) {
			stamp = now
		}
	}
	uid := userID(r)
	owned, err := s.workOwned(uid, work)
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "check work", err)
		return
	}
	if !owned {
		writeErr(w, http.StatusNotFound, "work not found")
		return
	}
	// One statement decides "newer": the conflict branch runs only when the new stamp is later.
	if _, err := s.Store.DB.Exec(`INSERT INTO reading_progress (user_id, work_id, format, location, fraction, device, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, work_id, format) DO UPDATE SET location = excluded.location, fraction = excluded.fraction,
		  device = excluded.device, updated_at = excluded.updated_at
		WHERE excluded.updated_at > reading_progress.updated_at`,
		uid, work, format, in.Location, in.Fraction, strings.TrimSpace(in.Device), stamp.Format(progressStamp)); err != nil {
		codedError(w, r, olog.CodeReaderSync, "write progress", err)
		return
	}
	p, err := scanProgress(s.Store.DB.QueryRow(`SELECT `+progressCols+` FROM reading_progress
		WHERE user_id = ? AND work_id = ? AND format = ?`, uid, work, format))
	if err != nil {
		codedError(w, r, olog.CodeReaderSync, "read progress", err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
