package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"tippani/internal/auth"
	"tippani/internal/olog"
)

type userRow struct {
	ID         int64  `json:"id"`
	Username   string `json:"username"`
	IsAdmin    bool   `json:"is_admin"`
	CreatedAt  string `json:"created_at"`
	AvatarPath string `json:"avatar_path"`
}

// handleListUsers returns all users (admin only) for the management UI.
func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	olog.Tracef("[admin] handleListUsers")
	rows, err := s.Store.DB.Query(
		`SELECT id, username, is_admin, created_at, avatar_path FROM users ORDER BY id`,
	)
	if err != nil {
		internalError(w, r, "list users", err)
		return
	}
	defer rows.Close()
	users := []userRow{}
	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.ID, &u.Username, &u.IsAdmin, &u.CreatedAt, &u.AvatarPath); err != nil {
			olog.Warnf(olog.CodeAdminRowScan, "[admin] list users row scan failed: %v", err)
			continue
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeAdminRowScan, "[admin] list users row iteration failed: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// handleCreateUser lets the admin add a regular (non-admin) user in-app.
func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "username and password required")
		return
	}
	uname, ok := normalizeUsername(req.Username)
	if !ok {
		writeErr(w, http.StatusBadRequest, "username required")
		return
	}
	olog.Tracef("[admin] handleCreateUser username=%q", uname)
	if msg := passwordProblem(req.Password); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		internalError(w, r, "hash password", err)
		return
	}
	res, err := s.Store.DB.Exec(
		// must_change_password: the admin chose this password, so it is temporary
		// and the new reader picks their own at first sign-in.
		`INSERT INTO users (username, password_hash, is_admin, must_change_password) VALUES (?, ?, 0, 1)
		 ON CONFLICT(username) DO NOTHING`, uname, hash,
	)
	if err != nil {
		internalError(w, r, "insert user", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, http.StatusConflict, "username already taken")
		return
	}
	id, _ := res.LastInsertId()
	if s.SeedNewUsers {
		seedDefaultTags(s.Store.DB, id) // starter tag vocabulary (v3)
		s.seedDefaultStickers(id)       // and the starter seals (see seed_stickers.go)
	}
	writeJSON(w, http.StatusCreated, userRow{ID: id, Username: uname, IsAdmin: false})
}

// handleSetUserAdmin grants or revokes a user's admin rights (PATCH is_admin).
//
// GRANTING IS SOMETHING YOU DO TO OTHERS; REVOKING IS SOMETHING YOU DO TO
// YOURSELF. An admin may promote any member, and may step down, and that is all
// — nobody can take another admin's rights away.
//
// Otherwise admin is not a role, it is a race. Two admins, and whichever opens
// this page first is the only one left; there is no seniority here to appeal
// to, no founder flag, no audit trail, and nothing to undo it with once your own
// rights are gone. Handing over is still one action each: I make you an admin,
// you step down or I do. What is removed is doing the second half TO somebody.
//
// The last remaining admin can never step down either — the count and the update
// are one atomic statement — so an instance always keeps at least one admin.
func (s *Server) handleSetUserAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid user id")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBody)
	var req struct {
		IsAdmin *bool `json:"is_admin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IsAdmin == nil {
		writeErr(w, http.StatusBadRequest, "is_admin (bool) required")
		return
	}
	olog.Tracef("[admin] handleSetUserAdmin id=%d is_admin=%v", id, *req.IsAdmin)
	if *req.IsAdmin {
		res, err := s.Store.DB.Exec(`UPDATE users SET is_admin = 1 WHERE id = ?`, id)
		if err != nil {
			internalError(w, r, "grant admin", err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			writeErr(w, http.StatusNotFound, "no such user")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	// 403 rather than the 409 its neighbours use, and the distinction is real:
	// this is refused because of WHO IS ASKING, and the identical request from
	// the target themselves succeeds. A 409 would say the instance is in a state
	// that forbids it, which is not true of any state it could be in.
	if id != userID(r) {
		writeErr(w, http.StatusForbidden, "an admin can only step down themselves")
		return
	}
	// Revoke, unless it would remove the last admin (guard in SQL, atomic).
	res, err := s.Store.DB.Exec(
		`UPDATE users SET is_admin = 0 WHERE id = ? AND is_admin = 1
		 AND (SELECT count(*) FROM users WHERE is_admin = 1) > 1`, id)
	if err != nil {
		internalError(w, r, "revoke admin", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Distinguish no-such-user / already-regular / last-admin.
		var isAdm bool
		switch err := s.Store.DB.QueryRow(`SELECT is_admin FROM users WHERE id = ?`, id).Scan(&isAdm); {
		case errors.Is(err, sql.ErrNoRows):
			writeErr(w, http.StatusNotFound, "no such user")
			return
		case err != nil:
			internalError(w, r, "load user admin status", err)
			return
		case isAdm:
			writeErr(w, http.StatusConflict, "cannot remove the last admin")
			return
		}
		// already a regular user — idempotent success
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ownerJobWait is how long deleting an account waits for its running job, once
// stopped, to let go. A variable so the test of a job that will not stop waits a
// moment instead of ten seconds.
var ownerJobWait = 10 * time.Second

// handleDeleteUser removes a user (their books/annotations cascade). The admin
// cannot delete their own account, and the last remaining admin can never be
// removed — so an instance always keeps at least one admin.
func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid user id")
		return
	}
	olog.Tracef("[admin] handleDeleteUser id=%d uid=%d", id, userID(r))
	if id == userID(r) {
		writeErr(w, http.StatusConflict, "cannot delete your own account")
		return
	}
	// AND NOT ANOTHER ADMIN, which is the same rule as handleSetUserAdmin's and
	// has to be here or that one is decorative. Refusing to let an admin take
	// another admin's rights away, while letting them delete the account those
	// rights belong to, protects nothing: the bypass is louder and strictly
	// worse, because it takes that person's whole library with it.
	//
	// The consequence, stated plainly: an admin account can only be removed
	// after it steps down, and only its own holder can do that. Getting rid of
	// an uncooperative admin is a database operation, not a UI one — which is
	// the correct place for it to be, on an instance where the alternative is
	// that any admin can quietly delete any other.
	var targetAdmin bool
	switch err := s.Store.DB.QueryRow(`SELECT is_admin FROM users WHERE id = ?`, id).Scan(&targetAdmin); {
	case errors.Is(err, sql.ErrNoRows):
		writeErr(w, http.StatusNotFound, "no such user")
		return
	case err != nil:
		internalError(w, r, "load user admin status", err)
		return
	case targetAdmin:
		writeErr(w, http.StatusForbidden, "an admin must step down before being removed")
		return
	}
	// Their jobs stop first, at once: the waiting ones before they start, the
	// running one cancelled, its item in hand left untouched (job_stop.go). A job
	// left to run on would go on writing into rows scoped by an id that users.id
	// hands to the next account made. The history stays, the admin's to see
	// (0079's trigger clears the owner as the account goes). A queue that cannot
	// say it stopped them refuses the delete rather than risk it.
	//
	// AND THE DELETE WAITS FOR THE JOB TO LET GO, for ownerJobWait at most.
	// Stopping it is not enough: until its run has returned it still runs as this
	// id — out of a database write it had begun, which finishes whole — and a
	// signup that lands before then gets the id (the highest one is reused) and
	// that write with it. A job still running when the wait is up refuses the
	// delete, which the admin can press again in a moment; it has been stopped.
	//
	// AND FROM THE STOP UNTIL THIS HANDLER RETURNS, THE ACCOUNT STARTS NOTHING.
	// It exists until the delete commits, so a session of theirs could otherwise
	// queue a job after the stop, for the worker to run under the dead id; the
	// queue refuses it instead (StopOwner). Released on the way out, deleted or
	// not: a refused delete leaves a reader who can start jobs again.
	if s.Jobs != nil {
		release, err := s.Jobs.StopOwner(id)
		defer release()
		if err != nil {
			codedError(w, r, olog.CodeJobRecord, "delete user: stop their jobs", err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), ownerJobWait)
		err = s.Jobs.WaitOwnerIdle(ctx, id)
		cancel()
		if err != nil {
			writeErr(w, http.StatusConflict, "Their running job has been stopped and is still finishing a write it had begun. Delete the account again in a moment.")
			return
		}
	}
	// Collect the user's cover/poster/sticker filenames before the DB rows cascade
	// away: the cascade frees rows, not on-disk images. They are PARKED rather than
	// removed now, because the account goes to the bin like everything else.
	covers := s.userCoverFiles(id)
	// Source files are parked with the account entry, like its covers: an admin's delete is
	// something the bin can take back, and a restored library without its files would not be one.
	sources := s.userSourceFiles(id)
	// THEIR PEOPLE'S SIGNATURES TOO, parked like the covers except where another reader
	// holds the same file (parkSignature). Listed in the entry either way, so a restore
	// finds them and a purge knows to release them.
	signatures := s.userSignatureFiles(id)
	// What their questions about people offered goes for good: the options are not
	// binned (accountSkipTables), so nothing would name these files again.
	choiceImages, choiceSignatures := s.userChoiceFiles(id)
	var username string
	if err := s.Store.DB.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&username); err != nil {
		internalError(w, r, "load username", err)
		return
	}

	tx, err := s.Store.DB.Begin()
	if err != nil {
		internalError(w, r, "delete user: begin tx", err)
		return
	}
	defer tx.Rollback()
	// The snapshot goes in the DELETING ADMIN's bin, not the deleted user's: a row
	// in their own bin would cascade away with them, in the same statement that
	// made it worth keeping. See migration 0031.
	trashID, err := s.binAccount(tx, userID(r), id, username, append(append(append([]string{}, covers...), signatures...), taggedSources(sources)...))
	if err != nil {
		olog.Warnf(olog.CodeTrashWrite, "[trash] could not bin account %d: %v", id, err)
		internalError(w, r, "delete user: bin it first", err)
		return
	}
	// The quotes go BEFORE the user, and this is not tidiness.
	//
	// utterances.board_id is ON DELETE RESTRICT (0036) — the rule that no quote is
	// ever orphaned by a board being removed. Deleting the user cascades into
	// boards AND into utterances, and SQLite does not promise which order, so the
	// board cascade can reach a board whose quotes are still there and be refused
	// — turning an account deletion into a 500.
	//
	// RESTRICT is about a BOARD going while quotes point at it. When the whole
	// account goes there is nothing left to orphan, so clearing the quotes first
	// says exactly that, and the snapshot above already holds them for a restore.
	if _, err := tx.Exec(`DELETE FROM utterances WHERE user_id = ?`, id); err != nil {
		internalError(w, r, "delete user: clear quotes", err)
		return
	}
	// Delete unless it would remove the last admin. The guard is in SQL so the
	// count and delete are one atomic statement.
	res, err := tx.Exec(
		`DELETE FROM users WHERE id = ?
		 AND (is_admin = 0 OR (SELECT count(*) FROM users WHERE is_admin = 1) > 1)`, id)
	if err != nil {
		internalError(w, r, "delete user", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Distinguish "no such user" from "blocked as the last admin". The rollback
		// takes the bin entry with it, so a refused delete leaves nothing behind.
		var isLastAdmin bool
		switch err := tx.QueryRow(`SELECT is_admin FROM users WHERE id = ?`, id).Scan(&isLastAdmin); {
		case errors.Is(err, sql.ErrNoRows):
			writeErr(w, http.StatusNotFound, "no such user")
		case err != nil:
			internalError(w, r, "load user admin status", err)
		default:
			writeErr(w, http.StatusConflict, "cannot remove the last admin")
		}
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, "delete user: commit", err)
		return
	}
	for _, f := range choiceImages {
		s.removeCoverFile(f)
	}
	for _, f := range choiceSignatures {
		s.removeSignatureFile(f)
	}
	s.parkFiles(covers)
	s.parkSourceFiles(sources)
	for _, sig := range signatures {
		s.parkSignature(sig)
	}
	// Their imports' uploads go too, now that the account is: 0079's trigger has
	// cleared the owner of every job they had, and nobody can run those again.
	s.sweepSpool()
	// And a safety copy of theirs still waiting for its download: its token names
	// the account by id, and the next account made can be given that id.
	s.safetyCopies.forget(func(c safetyCopy) bool { return c.uid == id })
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "trash_id": trashID})
}

// userCoverFiles returns the stored image filenames owned by a user (book
// covers + movie posters + uploaded stickers), for cleanup when the user is
// deleted — the row cascade frees DB rows, not the on-disk files.
func (s *Server) userCoverFiles(id int64) []string {
	rows, err := s.Store.DB.Query(`
		SELECT cover_path FROM books  WHERE user_id = ? AND cover_path  IS NOT NULL
		UNION ALL
		SELECT poster_path FROM movies WHERE user_id = ? AND poster_path IS NOT NULL
		UNION ALL
		SELECT path FROM stickers WHERE user_id = ?
		UNION ALL
		-- An uploaded font lives beside the covers and is parked the same way. The
		-- cascade frees the ROW; the bytes on disk are this function's job.
		SELECT path FROM user_fonts WHERE user_id = ?
		UNION ALL
		-- An anthology's cover (0090) is the reader's image like the rest.
		SELECT cover_path FROM anthologies WHERE user_id = ? AND cover_path IS NOT NULL
		UNION ALL
		-- ...and so is its landscape poster (0092).
		SELECT poster_path FROM anthologies WHERE user_id = ? AND poster_path IS NOT NULL`, id, id, id, id, id, id)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			olog.Warnf(olog.CodeAdminRowScan, "[admin] user cover files row scan failed: %v", err)
			continue
		}
		if n != "" {
			names = append(names, n)
		}
	}
	if err := rows.Err(); err != nil {
		olog.Warnf(olog.CodeAdminRowScan, "[admin] user cover files row iteration failed: %v", err)
	}
	return names
}

// normalizeUsername trims surrounding space and validates: 1–64 characters,
// no whitespace or control characters. Returns the cleaned name and whether
// it is acceptable.
func normalizeUsername(s string) (string, bool) {
	name := strings.TrimSpace(s)
	if name == "" || len([]rune(name)) > 64 {
		return "", false
	}
	for _, r := range name {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", false
		}
	}
	return name, true
}

// mustChangePassword reports whether uid's password was set by somebody else.
// A read error answers true: a gate that fails open is not a gate.
func mustChangePassword(db *sql.DB, uid int64) bool {
	var must bool
	if err := db.QueryRow(`SELECT must_change_password FROM users WHERE id = ?`, uid).Scan(&must); err != nil {
		return !errors.Is(err, sql.ErrNoRows)
	}
	return must
}
