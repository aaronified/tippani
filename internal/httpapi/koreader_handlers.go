package httpapi

// THE KOREADER DEVICE API (ADR-0953). /api/koreader/v1/ is what Tippani's own KOReader
// plugin talks to, signed by a credential that opens this and nothing else (a token of
// scope "koreader", minted by pairing: POST /auth/devices/pair {"scope":"koreader"}, then
// POST /auth/devices/claim). Alpha: it checks the credential, keeps a book's furthest
// position, and takes a book's notes into the import queue. Books and OPDS are later.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"tippani/internal/auth"
	"tippani/internal/buildinfo"
	"tippani/internal/importer"
	"tippani/internal/olog"
)

// koreaderSource is the import queue's source slug for a batch a KOReader sent.
const koreaderSource = "koreader"

// koDoc is KOReader's partial MD5 of a book file: 32 hex characters. Anything else is
// not a document id, and nothing opaque is stored under a name a client made up.
var koDoc = regexp.MustCompile(`^[0-9a-f]{32}$`)

const (
	koMaxPosition = 512     // a KOReader position string (an xpointer or a page) is far shorter
	koMaxNotes    = 5000    // one book's notes in one request
	koMaxBody     = 8 << 20 // and the whole request
)

type ctxKODevice struct{}

// requireKOReader is requireAuth for the device API: a bearer credential of scope
// "koreader", the same gate for a password somebody else chose, and nothing from a
// cookie. A phone's token and a browser session are refused here, as a KOReader's is
// refused everywhere else (auth.DeviceTokens.Validate).
func (s *Server) requireKOReader(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, present := bearerToken(r)
		if !present {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		uid, uname, admin, device, err := s.Devices.ValidateScoped(token, auth.ScopeKOReader)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}
		noteRequestUser(r, uname)
		if mustChangePassword(s.Store.DB, uid) {
			writeErr(w, http.StatusForbidden, "choose your own password first")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserID, uid)
		ctx = context.WithValue(ctx, ctxUsername, uname)
		ctx = context.WithValue(ctx, ctxIsAdmin, admin)
		ctx = context.WithValue(ctx, ctxKODevice{}, device)
		next(w, r.WithContext(ctx))
	})
}

func koDevice(r *http.Request) int64 { v, _ := r.Context().Value(ctxKODevice{}).(int64); return v }

// handleKOPing is what the plugin's "Test connection" asks: who this credential is.
func (s *Server) handleKOPing(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"username": username(r),
		"version":  buildinfo.Version,
		"api":      1,
	})
}

func koDocOf(w http.ResponseWriter, r *http.Request) (string, bool) {
	doc := strings.ToLower(r.PathValue("doc"))
	if !koDoc.MatchString(doc) {
		writeErr(w, http.StatusBadRequest, "not a document id (32 hex characters)")
		return "", false
	}
	return doc, true
}

type koProgress struct {
	Position   string  `json:"position"`
	Percentage float64 `json:"percentage"`
	Device     string  `json:"device,omitempty"`
	UpdatedAt  string  `json:"updated_at,omitempty"`
}

// handleKOPutProgress keeps the newest write: by this server's clock, because an
// e-reader's own is often wrong, and unconditionally, because the plugin sends a
// position only when the reader has moved it.
func (s *Server) handleKOPutProgress(w http.ResponseWriter, r *http.Request) {
	doc, ok := koDocOf(w, r)
	if !ok {
		return
	}
	var req koProgress
	if !decodeBody(w, r, &req) {
		return
	}
	if len(req.Position) > koMaxPosition {
		writeErr(w, http.StatusBadRequest, "position too long")
		return
	}
	if req.Percentage < 0 || req.Percentage > 1 {
		writeErr(w, http.StatusBadRequest, "percentage is a share from 0 to 1")
		return
	}
	var device string
	if err := s.Store.DB.QueryRow(`SELECT name FROM device_tokens WHERE id = ?`, koDevice(r)).Scan(&device); err != nil {
		internalError(w, r, "koreader device name", err)
		return
	}
	var out koProgress
	err := s.Store.DB.QueryRow(`
		INSERT INTO koreader_progress (user_id, doc, position, percentage, device_name, updated_at)
		VALUES (?, ?, ?, ?, ?, datetime('now'))
		ON CONFLICT(user_id, doc) DO UPDATE SET position = excluded.position, percentage = excluded.percentage,
		  device_name = excluded.device_name, updated_at = excluded.updated_at
		RETURNING position, percentage, device_name, updated_at`,
		userID(r), doc, req.Position, req.Percentage, device).Scan(&out.Position, &out.Percentage, &out.Device, &out.UpdatedAt)
	if err != nil {
		internalError(w, r, "koreader progress write", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handleKOGetProgress answers the furthest position kept for the book, or a 404 when
// no device has sent one.
func (s *Server) handleKOGetProgress(w http.ResponseWriter, r *http.Request) {
	doc, ok := koDocOf(w, r)
	if !ok {
		return
	}
	var out koProgress
	err := s.Store.DB.QueryRow(`
		SELECT position, percentage, device_name, updated_at FROM koreader_progress WHERE user_id = ? AND doc = ?`,
		userID(r), doc).Scan(&out.Position, &out.Percentage, &out.Device, &out.UpdatedAt)
	switch {
	case err == sql.ErrNoRows:
		writeErr(w, http.StatusNotFound, "no position kept for this book")
	case err != nil:
		internalError(w, r, "koreader progress read", err)
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

type koNote struct {
	Text     string `json:"text"`
	Note     string `json:"note"`
	Chapter  string `json:"chapter"`
	Page     int    `json:"pageno"`
	Datetime string `json:"datetime"`
	Color    string `json:"color"`
}

type koNotes struct {
	Title   string   `json:"title"`
	Authors string   `json:"authors"`
	Notes   []koNote `json:"annotations"`
}

// koColors maps KOReader's highlight colours onto the six the app has. Anything else
// (gray, or a colour a newer KOReader adds) arrives as the default rather than being
// refused, because a note with an odd colour is still a note.
var koColors = map[string]string{
	"yellow": "yellow", "orange": "orange", "red": "pink", "purple": "purple",
	"blue": "blue", "cyan": "blue", "green": "green", "olive": "green",
}

func koNoteHash(n koNote) string {
	sum := sha256.Sum256([]byte(n.Text + "\x00" + n.Note))
	return hex.EncodeToString(sum[:8])
}

// handleKOPutNotes takes a book's notes as KOReader holds them and stages the ones not
// sent before into the import queue, where the reader approves them like any other
// import. It is idempotent: sending a book's whole set again stages nothing new.
func (s *Server) handleKOPutNotes(w http.ResponseWriter, r *http.Request) {
	doc, ok := koDocOf(w, r)
	if !ok {
		return
	}
	var req koNotes
	if !decodeBodyMax(w, r, &req, koMaxBody) {
		return
	}
	if len(req.Notes) > koMaxNotes {
		writeErr(w, http.StatusBadRequest, "too many notes in one request")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeErr(w, http.StatusBadRequest, "the book has no title; Tippani cannot file its notes")
		return
	}
	uid := userID(r)
	seen, err := s.koSent(uid, doc)
	if err != nil {
		internalError(w, r, "koreader sent hashes", err)
		return
	}
	res := &importer.Result{Book: importer.Book{Title: title, Author: strings.TrimSpace(req.Authors)}}
	var fresh []string
	skipped := 0
	for _, n := range req.Notes {
		n.Text, n.Note = strings.TrimSpace(n.Text), strings.TrimSpace(n.Note)
		if n.Text == "" && n.Note == "" {
			skipped++ // a bookmark: a place, with nothing written
			continue
		}
		h := koNoteHash(n)
		if seen[h] {
			continue
		}
		seen[h] = true // two equal notes in one request stage once
		a := importer.Annotation{Quote: n.Text, Note: n.Note, Chapter: n.Chapter, Color: koColors[strings.ToLower(n.Color)], NotedAt: n.Datetime}
		if a.Quote == "" { // a note with no highlighted words: the note is what there is
			a.Quote, a.Note = n.Note, ""
		}
		if n.Page > 0 {
			a.Location = "page " + strconv.Itoa(n.Page)
		}
		res.Annotations = append(res.Annotations, a)
		fresh = append(fresh, h)
	}
	if len(res.Annotations) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"staged": 0, "skipped": skipped, "unchanged": true})
		return
	}
	ans := s.stageBooks(r.Context(), uid, koreaderSource, title, []*importer.Result{res}, nil)
	if ans.Status >= 300 {
		writeJSON(w, ans.Status, ans.Body)
		return
	}
	// Remembered only once the queue has them: a failed stage leaves the notes to be sent again.
	if err := s.koRemember(uid, doc, fresh); err != nil {
		olog.Warnf(olog.CodeKOReader, "[koreader] could not record %d sent notes for %s: %v", len(fresh), doc, err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"staged": len(fresh), "skipped": skipped, "batch_id": ans.Body["batch_id"]})
}

func (s *Server) koSent(uid int64, doc string) (map[string]bool, error) {
	rows, err := s.Store.DB.Query(`SELECT hash FROM koreader_sent WHERE user_id = ? AND doc = ?`, uid, doc)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		seen[h] = true
	}
	return seen, rows.Err()
}

func (s *Server) koRemember(uid int64, doc string, hashes []string) error {
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, h := range hashes {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO koreader_sent (user_id, doc, hash) VALUES (?, ?, ?)`, uid, doc, h); err != nil {
			return err
		}
	}
	return tx.Commit()
}
