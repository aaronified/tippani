package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tippani/internal/grimmory"
)

// GET /books/{id}/grimmory-file?format=EPUB: where the phone fetches one of a book's files from, and with what. The answer is
// {url, access_token, expires_at, file_name, size_kb, format}; the phone GETs the url with `Authorization: Bearer <token>`,
// so the bytes go from Grimmory to the phone and never through this server (ADR-0968, as Audiobookshelf's are, ADR-0937).
// Another reader's book, a book that is not held in Grimmory, and a format the book does not have are all 404.
func (s *Server) handleGrimmoryFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid book id")
		return
	}
	want := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if want == "" || want == "audiobook" {
		writeErr(w, http.StatusBadRequest, "name one of the book's file types, such as format=EPUB")
		return
	}
	uid := userID(r)
	var item, format, ext string
	var sizeKB sql.NullInt64
	// The edition and the file are looked up by the reader's id together, so another reader's book is not found.
	err := s.Store.DB.QueryRow(`SELECT e.item_id, f.format, f.extension, f.size_kb
		FROM grimmory_formats f JOIN grimmory_editions e ON e.id = f.edition_id
		WHERE f.user_id = ? AND f.book_id = ? AND lower(f.format) = ? ORDER BY f.id LIMIT 1`, uid, id, want).
		Scan(&item, &format, &ext, &sizeKB)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "that book has no such file")
		return
	}
	if err != nil {
		internalError(w, r, "grimmory file", err)
		return
	}
	c, cl, ok := s.grimmoryLive(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	tok, exp, err := cl.AccessToken(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		if grimmory.KindOf(err) == grimmory.Unauthorised {
			s.grimNeedsLogin(c.UserID)
		}
		grimmoryFailure(w, err)
		return
	}
	q := url.Values{"bookType": {strings.ToUpper(format)}}
	out := map[string]any{
		"url":          strings.TrimRight(c.Address, "/") + "/api/v1/books/" + url.PathEscape(item) + "/content?" + q.Encode(),
		"access_token": tok,
		"format":       strings.ToUpper(format),
		"extension":    ext,
		"size_kb":      sizeKB.Int64,
	}
	if !exp.IsZero() {
		out["expires_at"] = exp.UTC().Format(time.RFC3339)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}
