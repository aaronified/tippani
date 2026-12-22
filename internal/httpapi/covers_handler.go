package httpapi

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/store"
)

// maxUploadBytes bounds the whole multipart envelope; the image itself is
// re-capped at 10 MB by metadata.StoreImage after decoding, so the envelope
// leaves headroom for multipart framing around a cap-sized image.
const maxUploadBytes = 12 << 20

// coverFile matches server-generated cover/poster/sticker names
// (metadata.FetchImage / StoreImage: 16 lowercase hex chars + a sniffed image
// extension). Anything else 404s — no path traversal, nothing served that we
// didn't store ourselves. svg is included for uploaded stickers.
var coverFile = regexp.MustCompile(`^[0-9a-f]{16}\.(jpg|png|webp|gif|svg)$`)

// coversDir: all downloaded metadata images (covers + posters) live in
// <DataDir>/MediaCover — *arr-style (§9). serve() migrates a legacy covers/
// directory on startup.
func (s *Server) coversDir() string { return filepath.Join(s.DataDir, "MediaCover") }

// CleanupDownloads removes the temp files of picture downloads a crash cut short
// (metadata.SweepDownloads). Called from serve() at boot, beside the backup
// staging sweep, before anything could be downloading.
func CleanupDownloads(dataDir string) {
	metadata.SweepDownloads(filepath.Join(dataDir, "MediaCover"))
	sweepThumbTemps(dataDir) // and the thumbnails a crash cut short
}

func (s *Server) handleCover(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	olog.Tracef("[cover] handleCover name=%v", name)
	if !coverFile.MatchString(name) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	// Only the reader's own pictures (ADR-0952): another reader's is a 404, as every
	// other read of another reader's row is.
	if !s.requirePictureOwner(w, r, name) {
		return
	}
	path := filepath.Join(s.coversDir(), name)
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		writeErr(w, http.StatusNotFound, "not found") // JSON 404, not ServeFile's plain text
		return
	}
	// ?w= asks for a small copy (cover_thumbs.go). The name has passed the same
	// check and the original exists, so a thumbnail is never reachable where the
	// original is not; anything that cannot be shrunk falls through to the
	// original, answered exactly as without ?w=.
	if width := thumbWidth(r.URL.Query().Get("w")); width > 0 && s.serveThumb(w, r, name, st, width) {
		return
	}
	// Names are random and never reused: cache forever (PLAN §6).
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	// Uploaded SVG stickers are served with a hard sandbox so that even a direct
	// navigation to the file can't execute embedded script (upload also rejects
	// <script>, but this is the authoritative barrier). Fix the type explicitly
	// rather than trust the platform mime table.
	if strings.HasSuffix(name, ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeFile(w, r, path)
}

// handleUploadBookCover / handleUploadMoviePoster: POST /{books|movies}/{id}/cover
// multipart form (field "file") — the "upload from disk" cover source. Both
// funnel into uploadCover with the owning table/column.
func (s *Server) handleUploadBookCover(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[cover] handleUploadBookCover")
	s.uploadCover(w, r, "books", "cover_path")
}
func (s *Server) handleUploadMoviePoster(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[cover] handleUploadMoviePoster")
	s.uploadCover(w, r, "movies", "poster_path")
}

// A board's picture (0036). Nothing FETCHES one — no supplier has a photograph
// of a shelf somebody invented — so upload is the only way in, and this is the
// same three lines the other two are because uploadCover was already generic.
func (s *Server) handleUploadBoardImage(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[cover] handleUploadBoardImage")
	s.uploadCover(w, r, "boards", "image_path")
}

// An anthology's cover (0090): the picture its page shows and the EPUB's cover. Nothing fetches one.
func (s *Server) handleUploadAnthologyCover(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[cover] handleUploadAnthologyCover")
	s.uploadCover(w, r, "anthologies", "cover_path")
}

// An anthology's poster (0092): the landscape picture its page and its list row show. Nothing fetches one.
func (s *Server) handleUploadAnthologyPoster(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[cover] handleUploadAnthologyPoster")
	s.uploadCover(w, r, "anthologies", "poster_path")
}

// uploadCover stores an uploaded image, points the row's cover column at it,
// and deletes the previously stored file. table/column are package constants,
// never client input, so the SQL interpolation is safe.
func (s *Server) uploadCover(w http.ResponseWriter, r *http.Request, table, column string) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	uid := userID(r)
	var old sql.NullString
	err := s.Store.DB.QueryRow(
		`SELECT `+column+` FROM `+table+` WHERE id = ? AND user_id = ?`, id, uid).Scan(&old)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "not found")
		return
	case err != nil:
		internalError(w, r, "load cover path", err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	f, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "expected a multipart form with a 'file' field (max 10 MB image)")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "upload too large or malformed")
		return
	}
	name, err := metadata.StoreImage(data, s.coversDir())
	if err != nil {
		writeErr(w, http.StatusBadRequest, "that file isn't an accepted image (JPG/PNG/WebP/GIF, under 10 MB)")
		return
	}
	// AN UPLOADED PICTURE IS THE READER'S, so a work's cover or poster is credited
	// to them in the same transaction: without it a cover taken from Google and
	// then replaced by an upload went on saying Google.
	credit, isWork := map[string][2]string{"books": {"book", "cover"}, "movies": {"movie", "poster"}}[table]
	tx, err := s.Store.DB.Begin()
	if err == nil {
		_, err = tx.Exec(`UPDATE `+table+` SET `+column+` = ? WHERE id = ? AND user_id = ?`, name, id, uid)
		if err == nil && isWork {
			err = store.RecordFieldSources(tx, uid, credit[0], id, store.SourceManual, "", []string{credit[1]})
		}
		// A portrait or a character's picture says who supplied it in a column
		// beside the picture (0081); an upload is the reader's.
		if col := map[string]string{"people": "image_source", "characters": "image_source", "work_cast": "character_image_source"}[table]; err == nil && col != "" {
			_, err = tx.Exec(`UPDATE `+table+` SET `+col+` = ? WHERE id = ? AND user_id = ?`, store.SourceManual, id, uid)
		}
		if err == nil {
			err = tx.Commit()
		} else {
			tx.Rollback()
		}
	}
	if err != nil {
		s.removeCoverFile(name)
		internalError(w, r, "update cover", err)
		return
	}
	if old.String != name {
		s.removeCoverFile(old.String)
	}
	// THE REPLY IS THE ROW THE UPLOAD CHANGED, and the default branch is why this
	// is a switch and not an `if books else movies`. The two-branch form answered
	// every non-book table with `fetchMovie(uid, id)` — so a board's picture came
	// back as whatever MOVIE happened to share the board's id, and as a 500 when
	// no movie did. The reader saw "upload failed" for an upload that had
	// succeeded, and the picture they had just chosen did not appear until a
	// reload, because `boards.jsx` reads `image_path` off a reply that carried
	// `poster_path`. Every table added here since would have inherited that.
	//
	// The default answers with the stored name under the column that now holds it
	// and under a plain `path`, which is what a caller that only wants to redraw
	// the picture needs — and it cannot go stale the way naming a fetch per table
	// does.
	switch table {
	case "books":
		s.pushToABS(uid, id, nil, name)
		b, err := s.fetchBook(uid, id)
		if err != nil {
			codedError(w, r, olog.CodeCoverFetch, "refetch cover", err)
			return
		}
		writeJSON(w, http.StatusOK, b)
	case "movies":
		m, err := s.fetchMovie(uid, id)
		if err != nil {
			codedError(w, r, olog.CodeCoverFetch, "refetch cover", err)
			return
		}
		writeJSON(w, http.StatusOK, m)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"id": id, column: name, "path": name})
	}
}

// removeCoverFile best-effort deletes a stored cover/poster (row delete, or
// cleanup when an insert loses to a duplicate). The name is validated first so
// a bad DB value can never point outside the MediaCover directory.
func (s *Server) removeCoverFile(name string) {
	if coverFile.MatchString(name) {
		_ = os.Remove(filepath.Join(s.coversDir(), name))
		s.removeCoverThumbs(name)
	}
}
