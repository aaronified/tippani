package httpapi

// Bring your own font.
//
// Settings → Type offers three bundled faces per role; this is the fourth
// option. One multipart upload, one row, one file beside the covers.
//
// THE SERVER STORES BYTES AND NEVER PARSES THEM. It checks the first four bytes
// against the four font-container magics and writes the rest verbatim. Font
// parsers are a famously bad attack surface and the dependency budget here is
// three direct Go modules; the only thing that needs to read this file is the
// browser that asked for it, which has a hardened parser and is going to run it
// whatever this package concludes.
//
// FORMAT BY MAGIC BYTES, NOT BY EXTENSION, which is the whole reason the check
// exists at all. A .woff2 that is really a ZIP is exactly the case an extension
// test misses, and the browser would refuse it later with nothing on screen to
// say why.
//
// THE SCRIPT CHECK IS NOT HERE. "A verifier will verify if the language / script
// is the same" was asked for, and it runs in the BROWSER, by measurement — see
// fontVerify in fonts.js. Doing it here would mean reaching the cmap table, and
// woff2 is Brotli-compressed, so that means a font parser and a decompressor for
// a check whose answer is advisory either way.

import (
	"bytes"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"crypto/rand"
	"crypto/sha256"
	"unicode"
	"unicode/utf8"

	"tippani/internal/olog"
)

// maxFontUpload — generous, on purpose. A CJK font with a full glyph set is
// genuinely several megabytes, and refusing somebody's Devanagari face because
// it is bigger than a sticker would be the cap doing the opposite of its job.
// It is still a cap: this is one row and one file per press of a button.
const maxFontUpload = 12 << 20

// fontMagics maps the four container signatures to the format name and the
// media type the file is later served with. TrueType's is a version number
// rather than a word, which is why this is a table of bytes and not of strings.
var fontMagics = []struct {
	magic  []byte
	format string
	mime   string
}{
	{[]byte("wOF2"), "woff2", "font/woff2"},
	{[]byte("wOFF"), "woff", "font/woff"},
	{[]byte("OTTO"), "otf", "font/otf"},
	{[]byte{0x00, 0x01, 0x00, 0x00}, "ttf", "font/ttf"},
	{[]byte("true"), "ttf", "font/ttf"}, // the older Apple TrueType tag
	{[]byte("ttcf"), "ttf", "font/collection"},
}

func fontFormat(data []byte) (format, mime string, ok bool) {
	if len(data) < 4 {
		return "", "", false
	}
	for _, m := range fontMagics {
		if bytes.HasPrefix(data, m.magic) {
			return m.format, m.mime, true
		}
	}
	return "", "", false
}

// fontMime answers what to serve a stored format as. Unknown formats cannot
// exist — the upload refused them — but a row written by a future version
// should not be served as something the browser will execute.
func fontMime(format string) string {
	for _, m := range fontMagics {
		if m.format == format {
			return m.mime
		}
	}
	return "application/octet-stream"
}

// fontName cleans the name shown in the picker. It comes from the FILENAME,
// because a font's real family name lives inside the file and reading it would
// mean parsing one.
func fontName(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.NewReplacer("-", " ", "_", " ").Replace(base)
	base = strings.Join(strings.Fields(base), " ")
	if base == "" {
		return "Uploaded font"
	}
	if r := []rune(base); len(r) > 48 {
		base = string(r[:48])
	}
	return base
}

type fontRow struct {
	ID int64 `json:"id"`
	// Name is the family again, kept because the web picker has always read it.
	Name      string `json:"name"`
	Family    string `json:"family"`
	Style     string `json:"style"`
	Weight    int    `json:"weight"`
	Format    string `json:"format"`
	Size      int64  `json:"size"`
	Sha256    string `json:"sha256"`
	CreatedAt string `json:"created_at"`
	// Token is what a preference stores, composed here so no client has to know
	// how the two halves are joined. `upload:12`.
	Token string `json:"token"`
}

const fontCols = `id, family, style, weight, format, COALESCE(size, 0), COALESCE(sha256, ''), created_at, path`

// scanFont reads fontCols. The stored path is returned beside the row and never serialised.
func scanFont(sc interface{ Scan(...any) error }) (fontRow, string, error) {
	var f fontRow
	var path string
	err := sc.Scan(&f.ID, &f.Family, &f.Style, &f.Weight, &f.Format, &f.Size, &f.Sha256, &f.CreatedAt, &path)
	f.Name = f.Family
	f.Token = fontToken(f.ID)
	return f, path, err
}

// fillFontDigest gives a row older than migration 0107 its size and sha256, from the file, once. A missing
// file leaves them empty: the serve path answers that 404 and the list should not fail over it.
func (s *Server) fillFontDigest(f *fontRow, path string) {
	if f.Sha256 != "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(s.fontsDir(), filepath.Base(path)))
	if err != nil {
		return
	}
	sum := sha256.Sum256(data)
	f.Sha256, f.Size = hex.EncodeToString(sum[:]), int64(len(data))
	if _, err := s.Store.DB.Exec(`UPDATE user_fonts SET sha256 = ?, size = ? WHERE id = ?`, f.Sha256, f.Size, f.ID); err != nil {
		olog.Warnf(olog.CodeFontStore, "[font] could not record the digest of font %d: %v", f.ID, err)
	}
}

// fontFamilyOK: 1..80 runes after trimming, no control characters.
func fontFamilyOK(family string) bool {
	n := utf8.RuneCountInString(family)
	if n < 1 || n > 80 {
		return false
	}
	for _, r := range family {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func (s *Server) fontsDir() string { return s.coversDir() }

// storeFontFile writes the bytes under a random name, the same shape covers and
// stickers use. The name carries the format so the file is self-describing on
// disk, which matters the one time somebody is looking at a backup by hand.
func (s *Server) storeFontFile(data []byte, format string) (string, error) {
	if err := os.MkdirAll(s.fontsDir(), 0o755); err != nil {
		return "", err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	name := "font-" + hex.EncodeToString(b[:]) + "." + format
	if err := os.WriteFile(filepath.Join(s.fontsDir(), name), data, 0o644); err != nil {
		return "", err
	}
	return name, nil
}

// handleUploadFont: POST /fonts, multipart with a "file".
func (s *Server) handleUploadFont(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	olog.Tracef("[font] handleUploadFont uid=%v", uid)
	r.Body = http.MaxBytesReader(w, r.Body, maxFontUpload)
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "expected a multipart form with a 'file' field (max 12 MB font)")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "upload too large or malformed")
		return
	}
	format, _, ok := fontFormat(data)
	if !ok {
		// Names the four containers rather than the four extensions, because the
		// check is on the bytes and a renamed file is the case it exists for.
		writeErr(w, http.StatusBadRequest, "that file isn't a font (expected WOFF2, WOFF, OpenType or TrueType)")
		return
	}
	family := strings.TrimSpace(r.FormValue("family"))
	if family == "" {
		family = fontName(hdr.Filename)
	}
	if !fontFamilyOK(family) {
		writeErr(w, http.StatusBadRequest, "the family name must be 1 to 80 characters with no control characters")
		return
	}
	style := strings.TrimSpace(r.FormValue("style"))
	if style == "" {
		style = "normal"
	}
	if style != "normal" && style != "italic" {
		writeErr(w, http.StatusBadRequest, "style must be normal or italic")
		return
	}
	weight := 400
	if v := strings.TrimSpace(r.FormValue("weight")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 100 || n > 900 {
			writeErr(w, http.StatusBadRequest, "weight must be a number from 100 to 900")
			return
		}
		weight = n
	}
	stored, err := s.storeFontFile(data, format)
	if err != nil {
		codedError(w, r, olog.CodeFontStore, "store font", err)
		return
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])

	// The same family, style and weight is the same face: replace it, and keep its id so a preference naming it
	// still resolves. The old file is removed only after the row points at the new one.
	var oldPath string
	err = s.Store.DB.QueryRow(
		`SELECT path FROM user_fonts WHERE user_id = ? AND family = ? AND style = ? AND weight = ?`,
		uid, family, style, weight).Scan(&oldPath)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		_ = os.Remove(filepath.Join(s.fontsDir(), stored))
		codedError(w, r, olog.CodeFontStore, "look up font", err)
		return
	}
	var id int64
	if err == nil {
		err = s.Store.DB.QueryRow(
			`UPDATE user_fonts SET name = ?, path = ?, format = ?, size = ?, sha256 = ?, created_at = datetime('now')
			  WHERE user_id = ? AND family = ? AND style = ? AND weight = ? RETURNING id`,
			family, stored, format, len(data), digest, uid, family, style, weight).Scan(&id)
	} else {
		err = s.Store.DB.QueryRow(
			`INSERT INTO user_fonts (user_id, name, family, style, weight, path, format, size, sha256)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			uid, family, family, style, weight, stored, format, len(data), digest).Scan(&id)
	}
	if err != nil {
		_ = os.Remove(filepath.Join(s.fontsDir(), stored))
		codedError(w, r, olog.CodeFontStore, "save font", err)
		return
	}
	if oldPath != "" && oldPath != stored {
		_ = os.Remove(filepath.Join(s.fontsDir(), filepath.Base(oldPath)))
	}
	made, _, err := scanFont(s.Store.DB.QueryRow(`SELECT `+fontCols+` FROM user_fonts WHERE id = ? AND user_id = ?`, id, uid))
	if err != nil {
		codedError(w, r, olog.CodeFontStore, "reload font", err)
		return
	}
	writeJSON(w, http.StatusCreated, made)
}

func fontToken(id int64) string { return "upload:" + strconv.FormatInt(id, 10) }

// handleListFonts: GET /fonts, ordered by family, weight, style. Never carries the bytes.
func (s *Server) handleListFonts(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	rows, err := s.Store.DB.Query(
		`SELECT `+fontCols+` FROM user_fonts WHERE user_id = ? ORDER BY family, weight, style`, uid)
	if err != nil {
		codedError(w, r, olog.CodeFontStore, "list fonts", err)
		return
	}
	type held struct {
		f    fontRow
		path string
	}
	var got []held
	for rows.Next() {
		f, path, err := scanFont(rows)
		if err != nil {
			olog.Warnf(olog.CodeFontStore, "[font] skipped an unreadable font row: %v", err)
			continue
		}
		got = append(got, held{f, path})
	}
	rows.Close()
	out := []fontRow{}
	for _, h := range got {
		s.fillFontDigest(&h.f, h.path)
		out = append(out, h.f)
	}
	writeJSON(w, http.StatusOK, map[string]any{"fonts": out})
}

// handleFontFile: GET /fonts/{id}/file — the bytes, for @font-face.
//
// AUTHENTICATED like every other route, and scoped to the owner: a font is a
// file somebody uploaded to their own account, and serving it to anyone with the
// id would make this the one endpoint that leaks across accounts.
func (s *Server) handleFontFile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid font id")
		return
	}
	uid := userID(r)
	f, path, err := scanFont(s.Store.DB.QueryRow(
		`SELECT `+fontCols+` FROM user_fonts WHERE id = ? AND user_id = ?`, id, uid))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "font not found")
		return
	case err != nil:
		codedError(w, r, olog.CodeFontStore, "load font", err)
		return
	}
	full := filepath.Join(s.fontsDir(), filepath.Base(path))
	data, err := os.ReadFile(full)
	if err != nil {
		writeErr(w, http.StatusNotFound, "font not found")
		return
	}
	if f.Sha256 == "" {
		s.fillFontDigest(&f, path)
	}
	// NOT immutable any more: a second upload of the same family, style and weight keeps the id and changes the
	// bytes, so the id no longer names fixed content. The ETag is the digest and a revalidation costs a 304.
	etag := `"` + f.Sha256 + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("Content-Type", fontMime(f.Format))
	if inm := r.Header.Get("If-None-Match"); inm != "" {
		for _, tag := range strings.Split(inm, ",") {
			if strings.TrimPrefix(strings.TrimSpace(tag), "W/") == etag {
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}
	// The one header that matters here. A font is served to be parsed by the
	// browser's font engine and by nothing else; without this a crafted file
	// could be re-interpreted as something a sniffer likes better.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}

// handleDeleteFont: DELETE /fonts/{id}.
//
// A PREFERENCE STILL POINTING AT IT IS NOT AN ERROR, and nothing is rewritten.
// The client falls back to the built-in for any token it cannot resolve — the
// same rule that covers a typo, an older client and a newer one — so a deleted
// font shows as the default rather than as nothing. Chasing twelve preference
// fields across every user would be a write to fix a case the read already
// handles.
func (s *Server) handleDeleteFont(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid font id")
		return
	}
	uid := userID(r)
	var path string
	err := s.Store.DB.QueryRow(
		`SELECT path FROM user_fonts WHERE id = ? AND user_id = ?`, id, uid).Scan(&path)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "font not found")
		return
	case err != nil:
		codedError(w, r, olog.CodeFontStore, "load font", err)
		return
	}
	if _, err := s.Store.DB.Exec(`DELETE FROM user_fonts WHERE id = ? AND user_id = ?`, id, uid); err != nil {
		codedError(w, r, olog.CodeFontStore, "delete font", err)
		return
	}
	// The row is gone; a leftover file is untidy, not broken.
	_ = os.Remove(filepath.Join(s.fontsDir(), filepath.Base(path)))
	w.WriteHeader(http.StatusNoContent)
}
