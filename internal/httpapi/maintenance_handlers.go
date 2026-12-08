package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"tippani/internal/jobs"
	"tippani/internal/olog"
	"tippani/internal/store"
)

// handleReindexFTS force-rebuilds every full-text search index from its content
// table (POST /admin/search/reindex, admin). Non-destructive: no library data is
// touched, only the derived search indexes — the recommended fix when search
// returns "internal error" from a corrupt index. Returns {ok, failed:[…]}; a
// non-empty `failed` means those indexes were too damaged to rebuild in place
// and a full reset is the remaining option.
//
// With the queue held (withQueueHeld): the rebuild can escalate to a whole-file
// recovery, which swaps the database under whatever job is running.
func (s *Server) handleReindexFTS(w http.ResponseWriter, r *http.Request) {
	s.withQueueHeld(w, func() {
		olog.Printf("[admin] search reindex requested by user %d (%s)", userID(r), username(r))
		failed := s.Store.ReindexFTS()
		// ReindexFTS may escalate to a whole-database Recover, which swaps the DB
		// handle — repoint every store that captured the old one (rebindDB: the
		// sessions AND the device tokens; this used to repoint the sessions alone).
		s.rebindDB()
		if failed == nil {
			failed = []string{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": len(failed) == 0, "failed": failed})
	})
}

// handleResetDatabase is the factory reset behind Profile → "Reset all data"
// (POST /admin/reset, admin). It requires {"confirm":"RESET"} so a stray POST
// can't wipe everything, then deletes the database files and re-initialises an
// empty schema (see store.Reset) — every user, session, setting, preference and
// all library content is gone and the app returns to first-run onboarding. It
// also clears the orphaned cover/poster/avatar files and expires the caller's
// session cookie.
func (s *Server) handleResetDatabase(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Confirm string `json:"confirm"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Confirm != "RESET" {
		writeErr(w, http.StatusBadRequest, `confirmation required: send {"confirm":"RESET"}`)
		return
	}
	// With the queue held (withQueueHeld): the reset deletes the file a running
	// job is writing its rows into.
	s.withQueueHeld(w, func() { s.resetDatabase(w, r) })
}

// resetDatabase is the reset itself, with the queue held.
func (s *Server) resetDatabase(w http.ResponseWriter, r *http.Request) {
	// Under backupMu, like a restore: the note is checked and spent inside the
	// lock, so a reset and a restore — or two resets — cannot both pass one copy.
	if !s.backupMu.TryLock() {
		writeErr(w, http.StatusConflict, "a backup or restore is already running")
		return
	}
	defer s.backupMu.Unlock()
	if !s.safety.fresh(userID(r)) {
		writeErr(w, http.StatusPreconditionRequired, errNoSafetyBackup)
		return
	}
	olog.Alertf("[admin] FACTORY RESET requested by user %d (%s) — deleting ALL data and settings", userID(r), username(r))
	// Kept as a job, and the only thing kept from before: its row is written
	// when the request ends, into the empty file, with no owner (the account
	// that pressed it is gone with the rest), so the next admin finds it.
	jobs.Begin(r.Context(), "reset", "")

	err := s.Store.Reset()
	// The session and device-token stores captured the OLD *sql.DB at
	// construction; repoint both at the store's handle so auth works against it.
	// ON EVERY EXIT, not only success: Reset closes the old handle before
	// anything can fail. A failed delete reopens the existing file, and a failed
	// migrate leaves the fresh one open, so a reset that failed partway would
	// otherwise leave every sign-in on a closed handle. (A failed reopen leaves no
	// open handle, and the rebind then changes nothing.) This repointed the
	// sessions alone, and only after a success.
	s.rebindDB()
	// And every pairing code and pending sign-on link issued before it, on every
	// exit too: a failed migrate has emptied the accounts as surely as a success.
	// Every exit but a refusal (store.ErrNotSwapped): a reset that could not first
	// write a waiting job's Stop into the file touched nothing, and the accounts
	// the grants were issued to are all still there.
	if !errors.Is(err, store.ErrNotSwapped) {
		s.forgetAccountGrants()
	}
	if err != nil {
		internalError(w, r, "reset database", err)
		return
	}
	s.safety.clear() // the copy covered what this reset removed; it is spent

	// Drop orphaned media (covers/posters/avatars) — the rows that referenced
	// them are gone, so a true reset clears them too. Best-effort.
	mediaDir := filepath.Join(s.DataDir, "MediaCover")
	if err := os.RemoveAll(mediaDir); err != nil {
		olog.Alertf("[reset] could not remove media dir %s: %v (orphaned image files remain)", mediaDir, err)
	} else {
		olog.Printf("[reset] cleared media directory %s", mediaDir)
	}
	// And every small copy made from them (cover_thumbs.go): derived data.
	_ = os.RemoveAll(s.thumbsDir()) // best-effort: an orphaned thumbnail is unreachable
	// Source files go with the rows that named them (sources.go).
	if err := os.RemoveAll(s.sourcesDir()); err != nil {
		olog.Alertf("[reset] could not remove sources dir %s: %v (orphaned source files remain)", s.sourcesDir(), err)
	}
	// And the uploads waiting for their imports (3.1.0): somebody's highlights,
	// kept for jobs this reset has just deleted with everything else. The empty
	// file names none of them, so the sweep takes them all.
	s.sweepSpool()

	// Expire the caller's cookie; their session no longer exists and the app
	// will show first-run onboarding (users table is empty).
	http.SetCookie(w, s.sessionCookie("", -1))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
