package httpapi

// A KOREADER'S SHELF, ITS BOOKS AND ITS NOTES COMING DOWN, AND THE PAGE THAT SETS ONE UP (ADR-0972).
//
// Two doors. The reader's (the app and the web, the ordinary credential, under /api): which books sit
// on which device's shelf, and the setup page's state. The device's (/api/koreader/v1/, the KOReader
// credential and nothing else): the shelf it was given, a book's file streamed from the read-only
// library folder, and the notes Tippani holds that it lacks.
//
// A device is named by what it was paired as. Its shelf is kept under that name, so a device paired
// again (credentials are not restored with an account) finds its shelf where it left it.
//
// The file route reads through internal/mount: no write, no copy, a path that resolves outside the
// folder refused, and only a book on THIS device's shelf answers at all, so a credential typed onto a
// lost e-reader opens a handful of books and not the library.

import (
	"database/sql"
	"errors"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tippani/internal/olog"
)

// ---- the reader's door ------------------------------------------------------------------------

// koDeviceInfo is one paired KOReader as the reader sees it.
type koDeviceInfo struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"created_at"`
	LastSeenAt string `json:"last_seen_at"`
	ProgressAt string `json:"progress_at"` // when it first sent a place; "" until it has
	NotesAt    string `json:"notes_at"`    // when it first sent notes; "" until it has
	ShelfCount int    `json:"shelf_count"`
}

func (s *Server) koDevices(uid int64) ([]koDeviceInfo, error) {
	rows, err := s.Store.DB.Query(`
		SELECT t.id, t.name, t.created_at, COALESCE(t.last_seen_at, ''), t.ko_progress_at, t.ko_notes_at,
		       (SELECT COUNT(*) FROM koreader_shelf k WHERE k.user_id = t.user_id AND k.device_name = t.name)
		FROM device_tokens t WHERE t.user_id = ? AND t.scope = 'koreader'
		ORDER BY t.created_at DESC, t.id DESC`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []koDeviceInfo{}
	for rows.Next() {
		var d koDeviceInfo
		if err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt, &d.LastSeenAt, &d.ProgressAt, &d.NotesAt, &d.ShelfCount); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// koDeviceOf resolves the {id} of a KOReader credential of the signed-in reader to its name. Another
// reader's device, a phone's token and an id that is nothing are all the same 404.
func (s *Server) koDeviceOf(w http.ResponseWriter, r *http.Request) (name string, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.Store.DB.QueryRow(`SELECT name FROM device_tokens WHERE id = ? AND user_id = ? AND scope = 'koreader'`,
			id, userID(r)).Scan(&name)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, strconv.ErrSyntax) || errors.Is(err, strconv.ErrRange) {
			writeErr(w, http.StatusNotFound, "no such KOReader")
		} else {
			internalError(w, r, "koreader device", err)
		}
		return "", false
	}
	return name, true
}

// handleKODevices: GET /koreader/devices.
func (s *Server) handleKODevices(w http.ResponseWriter, r *http.Request) {
	devs, err := s.koDevices(userID(r))
	if err != nil {
		internalError(w, r, "koreader devices", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devs})
}

// koShelfBook is one book on a shelf as the reader sees it. Available is false while the file is not
// where it was (the folder is unplugged, the file moved): the book keeps its place on the shelf and
// the device is simply not told of it until the file is back.
type koShelfBook struct {
	BookID    int64  `json:"book_id"`
	Title     string `json:"title"`
	Authors   string `json:"authors"`
	Format    string `json:"format"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size"`
	MD5       string `json:"md5"`
	AddedAt   string `json:"added_at"`
	Available bool   `json:"available"`
}

func (s *Server) koShelf(uid int64, device string) ([]koShelfBook, error) {
	rows, err := s.Store.DB.Query(`
		SELECT `+koFileCols+`, k.added_at
		FROM koreader_shelf k
		JOIN books b ON b.id = k.book_id AND b.user_id = k.user_id
		JOIN work_sources ws ON ws.user_id = k.user_id AND ws.subject = 'book' AND ws.subject_id = b.id AND ws.role = 'text'
		  AND ws.origin = 'mount' AND ws.path != '' AND ws.format IN ('epub', 'pdf', 'mobi')
		WHERE k.user_id = ? AND k.device_name = ?
		ORDER BY b.title COLLATE NOCASE, b.id`, uid, device)
	if err != nil {
		return nil, err
	}
	type entry struct {
		f     koFile
		added string
	}
	var found []entry
	for rows.Next() {
		var f koFile
		var added string
		if err := rows.Scan(&f.SourceID, &f.BookID, &f.Title, &f.Authors, &f.Format, &f.Mount, &f.Rel, &f.MD5, &f.MD5Size, &f.MD5Mtime, &added); err != nil {
			rows.Close()
			return nil, err
		}
		found = append(found, entry{f, added})
	}
	rows.Close()
	out := []koShelfBook{}
	for _, e := range found {
		md5, size, ok := s.koEnsure(uid, e.f)
		out = append(out, koShelfBook{
			BookID: e.f.BookID, Title: e.f.Title, Authors: e.f.Authors, Format: e.f.Format,
			Filename: koFilename(e.f.Rel), Size: size, MD5: md5, AddedAt: e.added, Available: ok,
		})
	}
	return out, nil
}

// handleKOGetShelf: GET /koreader/devices/{id}/shelf.
func (s *Server) handleKOGetShelf(w http.ResponseWriter, r *http.Request) {
	name, ok := s.koDeviceOf(w, r)
	if !ok {
		return
	}
	books, err := s.koShelf(userID(r), name)
	if err != nil {
		internalError(w, r, "koreader shelf", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": map[string]any{"id": r.PathValue("id"), "name": name}, "books": books})
}

func koBookOf(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("book"), 10, 64)
	return id, err == nil && id > 0
}

// handleKOAssign: PUT /koreader/devices/{id}/shelf/{book}. Idempotent. A book that is not the reader's
// is a 404; a book with no ebook in a library folder is a 409, because there is nothing to serve.
func (s *Server) handleKOAssign(w http.ResponseWriter, r *http.Request) {
	name, ok := s.koDeviceOf(w, r)
	if !ok {
		return
	}
	uid := userID(r)
	book, ok := koBookOf(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "book not found")
		return
	}
	var one int
	if err := s.Store.DB.QueryRow(`SELECT 1 FROM books WHERE id = ? AND user_id = ?`, book, uid).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "book not found")
		} else {
			internalError(w, r, "koreader assign book", err)
		}
		return
	}
	if _, ok := s.koFileFor(uid, book); !ok {
		writeErr(w, http.StatusConflict, "this book has no ebook in a library folder, so there is nothing to send to a KOReader")
		return
	}
	if _, err := s.Store.DB.Exec(
		`INSERT OR IGNORE INTO koreader_shelf (user_id, device_name, book_id) VALUES (?, ?, ?)`, uid, name, book); err != nil {
		internalError(w, r, "koreader assign", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": name, "book_id": book, "on_shelf": true})
}

// handleKOUnassign: DELETE /koreader/devices/{id}/shelf/{book}. Idempotent: a book that was not on the
// shelf is as removed as one that was.
func (s *Server) handleKOUnassign(w http.ResponseWriter, r *http.Request) {
	name, ok := s.koDeviceOf(w, r)
	if !ok {
		return
	}
	book, ok := koBookOf(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "book not found")
		return
	}
	if _, err := s.Store.DB.Exec(
		`DELETE FROM koreader_shelf WHERE user_id = ? AND device_name = ? AND book_id = ?`, userID(r), name, book); err != nil {
		internalError(w, r, "koreader unassign", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": name, "book_id": book, "on_shelf": false})
}

// ---- the setup page ----------------------------------------------------------------------------

// koSetup is what the "Set up a KOReader" page draws: where the device should point, and how far each
// step has got across the reader's KOReaders. Steps are ticked from what Tippani has HEARD, never
// from what the reader says they did.
func (s *Server) koSetup(r *http.Request) (map[string]any, error) {
	devs, err := s.koDevices(userID(r))
	if err != nil {
		return nil, err
	}
	steps := map[string]bool{"paired": len(devs) > 0, "connected": false, "progress_sent": false, "notes_sent": false}
	for _, d := range devs {
		steps["connected"] = steps["connected"] || d.LastSeenAt != ""
		steps["progress_sent"] = steps["progress_sent"] || d.ProgressAt != ""
		steps["notes_sent"] = steps["notes_sent"] || d.NotesAt != ""
	}
	origin := s.requestOrigin(r)
	return map[string]any{
		"server_address": origin,
		"api_base":       origin + "/api/koreader/v1/",
		"devices":        devs,
		"steps":          steps,
	}, nil
}

// handleKOSetup: GET /koreader/setup.
func (s *Server) handleKOSetup(w http.ResponseWriter, r *http.Request) {
	out, err := s.koSetup(r)
	if err != nil {
		internalError(w, r, "koreader setup", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handleKOSetupCode: POST /koreader/setup. Mints a pairing code for a KOReader and answers the same
// state GET does with the code in it. The code is spent when the plugin claims it, as a phone's is.
func (s *Server) handleKOSetupCode(w http.ResponseWriter, r *http.Request) {
	code, expires, err := s.mintPairingCode(userID(r), "koreader")
	if err != nil {
		internalError(w, r, "generate pairing code", err)
		return
	}
	out, err := s.koSetup(r)
	if err != nil {
		internalError(w, r, "koreader setup", err)
		return
	}
	out["code"] = code
	out["expires_at"] = expires.UTC().Format(time.RFC3339)
	writeJSON(w, http.StatusCreated, out)
}

// ---- the device's door ---------------------------------------------------------------------------

// koDeviceName is the name this request's credential was paired under.
func (s *Server) koDeviceName(r *http.Request) (string, error) {
	var name string
	err := s.Store.DB.QueryRow(`SELECT name FROM device_tokens WHERE id = ?`, koDevice(r)).Scan(&name)
	return name, err
}

// koHeard records the first time this credential did a thing the setup page ticks. column is one of
// two constants, never anything a client chose.
func (s *Server) koHeard(r *http.Request, column string) {
	if column != "ko_progress_at" && column != "ko_notes_at" {
		return
	}
	if _, err := s.Store.DB.Exec(`UPDATE device_tokens SET `+column+` = datetime('now') WHERE id = ? AND `+column+` = ''`, koDevice(r)); err != nil {
		olog.Printf("[koreader] could not note that a device was heard: %v", err)
	}
}

// koDeviceBook is one entry of the shelf a device is given. The device needs nothing the reader's
// list carries beyond these: what to call it, what it is, how to ask for it and what hash to expect.
type koDeviceBook struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Authors  string `json:"authors"`
	Format   string `json:"format"`
	Size     int64  `json:"size"`
	MD5      string `json:"md5"`
	Filename string `json:"filename"`
}

// handleKOShelf: GET /koreader/v1/shelf.
func (s *Server) handleKOShelf(w http.ResponseWriter, r *http.Request) {
	name, err := s.koDeviceName(r)
	if err != nil {
		internalError(w, r, "koreader device name", err)
		return
	}
	books, err := s.koShelf(userID(r), name)
	if err != nil {
		internalError(w, r, "koreader shelf", err)
		return
	}
	out := []koDeviceBook{}
	for _, b := range books {
		if !b.Available || b.MD5 == "" {
			continue // not served: a book the device cannot fetch is not offered
		}
		out = append(out, koDeviceBook{ID: b.BookID, Title: b.Title, Authors: b.Authors, Format: b.Format, Size: b.Size, MD5: b.MD5, Filename: b.Filename})
	}
	writeJSON(w, http.StatusOK, map[string]any{"books": out})
}

// handleKOFile: GET /koreader/v1/books/{id}/file. The bytes on the NAS, streamed with Range (a
// resume is a Range request), the way http.ServeContent does it: no copy, no conversion, nothing
// written. The partial MD5 is in a header so the device can check what it received.
func (s *Server) handleKOFile(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusNotFound, "no such book on this shelf")
		return
	}
	name, err := s.koDeviceName(r)
	if err != nil {
		internalError(w, r, "koreader device name", err)
		return
	}
	var onShelf int
	if err := s.Store.DB.QueryRow(`SELECT 1 FROM koreader_shelf WHERE user_id = ? AND device_name = ? AND book_id = ?`, uid, name, id).Scan(&onShelf); err != nil {
		writeErr(w, http.StatusNotFound, "no such book on this shelf")
		return
	}
	s.serveKOFile(w, r, uid, id)
}

// serveKOFile streams reader uid's ebook of book id, whichever door asked: the device API (after its
// shelf check) and the OPDS catalogue (which has none). The book is looked up by reader, so another
// reader's book is the same 404 as one with no file.
func (s *Server) serveKOFile(w http.ResponseWriter, r *http.Request, uid, id int64) {
	f, ok := s.koFileFor(uid, id)
	if !ok {
		writeErr(w, http.StatusNotFound, "no such book on this shelf")
		return
	}
	md5, _, ok := s.koEnsure(uid, f)
	root, _, rerr := s.mountByID(f.Mount)
	if !ok || rerr != nil {
		writeErr(w, http.StatusNotFound, "the file is not in its library folder right now")
		return
	}
	file, size, err := root.OpenReader(f.Rel)
	if err != nil {
		writeErr(w, http.StatusNotFound, "the file is not in its library folder right now")
		return
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		internalError(w, r, "koreader file stat", err)
		return
	}
	// A long download outlives the server's WriteTimeout; the deadline is cleared for this response only.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	h := w.Header()
	h.Set("Content-Type", koFormats[f.Format])
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": koFilename(f.Rel)}))
	h.Set("X-Tippani-MD5", md5)
	h.Set("ETag", `"`+md5+"-"+strconv.FormatInt(size, 10)+"-"+strconv.FormatInt(st.ModTime().UnixMilli(), 10)+`"`)
	h.Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, "", st.ModTime(), file)
}

// ---- notes coming down ------------------------------------------------------------------------

// koColorsOut is koColors the other way: the app's six as KOReader names them. The app's "pink" is
// KOReader's "red", the one the upload maps the other way.
var koColorsOut = map[string]string{
	"yellow": "yellow", "orange": "orange", "pink": "red", "purple": "purple", "blue": "blue", "green": "green",
}

// koNoteOut is one note Tippani holds, in the shape a KOReader's own annotation has the words in.
// ID is the library row's, stable for the life of the note, so a plugin that has added it already
// knows it by that.
type koNoteOut struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Note      string `json:"note"`
	Chapter   string `json:"chapter"`
	Color     string `json:"color"`
	Datetime  string `json:"datetime"`
	UpdatedAt string `json:"updated_at"`
}

// koTime is the timestamp layout this API gives (next_since) and takes (since); RFC 3339 is taken too.
const koTime = "2006-01-02 15:04:05"

// handleKONotesDown: GET /koreader/v1/books/{doc}/annotations?since=. The reader's library
// annotations of the book whose file has this hash that the device does not already hold, which is
// the ones that did not come from this book's own KOReader uploads. since is inclusive, so a note
// edited in the same second as the last answer is not missed; the id is what tells a repeat.
func (s *Server) handleKONotesDown(w http.ResponseWriter, r *http.Request) {
	doc, ok := koDocOf(w, r)
	if !ok {
		return
	}
	since := ""
	if q := strings.TrimSpace(r.URL.Query().Get("since")); q != "" {
		t, err := time.Parse(koTime, q)
		if err != nil {
			t, err = time.Parse(time.RFC3339, q)
		}
		if err != nil {
			writeErr(w, http.StatusBadRequest, "since is a time, as next_since gave it or RFC 3339")
			return
		}
		since = t.UTC().Format(koTime)
	}
	uid := userID(r)
	book, ok := s.koBookForDoc(uid, doc, false)
	if !ok {
		writeErr(w, http.StatusNotFound, "no book in Tippani has this file's hash")
		return
	}
	title, authors, err := s.koBookRow(uid, book)
	if err != nil {
		writeErr(w, http.StatusNotFound, "no book in Tippani has this file's hash")
		return
	}
	sent, err := s.koSent(uid, doc)
	if err != nil {
		internalError(w, r, "koreader sent hashes", err)
		return
	}
	now := time.Now().UTC().Format(koTime)
	rows, err := s.Store.DB.Query(`
		SELECT a.id, COALESCE(a.quote, ''), COALESCE(a.note, ''), COALESCE(a.chapter, ''), a.color,
		       COALESCE(NULLIF(a.noted_at, ''), a.created_at), a.updated_at
		FROM annotations a JOIN books b ON b.id = a.book_id
		WHERE b.id = ? AND b.user_id = ? AND (? = '' OR a.updated_at >= ?)
		ORDER BY a.updated_at, a.id LIMIT ?`, book, uid, since, since, koMaxNotes+1)
	if err != nil {
		internalError(w, r, "koreader notes down", err)
		return
	}
	defer rows.Close()
	out := []koNoteOut{}
	more := false
	next := now
	for rows.Next() {
		var n koNoteOut
		var color string
		if err := rows.Scan(&n.ID, &n.Text, &n.Note, &n.Chapter, &color, &n.Datetime, &n.UpdatedAt); err != nil {
			internalError(w, r, "koreader notes down", err)
			return
		}
		if len(out) == koMaxNotes {
			more = true
			break
		}
		next = n.UpdatedAt
		if koDeviceHas(sent, n.Text, n.Note) {
			continue
		}
		if n.Color = koColorsOut[color]; n.Color == "" {
			n.Color = "yellow"
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		internalError(w, r, "koreader notes down", err)
		return
	}
	if !more {
		next = now
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"book":        map[string]any{"id": book, "title": title, "authors": authors},
		"annotations": out,
		"next_since":  next,
		"more":        more,
	})
}

// koDeviceHas says whether a note was sent up from a KOReader, by the hash upload keeps. A note with
// no highlighted words was staged as its note under the quote, so that spelling is checked too.
func koDeviceHas(sent map[string]bool, text, note string) bool {
	if sent[koNoteHash(koNote{Text: text, Note: note})] {
		return true
	}
	return text != "" && note == "" && sent[koNoteHash(koNote{Note: text})]
}
