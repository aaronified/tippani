package httpapi

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tippani/internal/olog"
)

// GET /sync/changes — what changed for this reader since a cursor (ADR-0950).
//
// The Android app used to sync by reading every list and treating a row's absence
// as its deletion. This answers the same question from the change log migration
// 0098 keeps: the rows of every synced kind that changed after the cursor, each in
// EXACTLY the shape its list endpoint sends (it is built by the same function), the
// ids deleted after it, and the cursor to ask with next time. With no cursor it
// pages through the whole library, so a new phone bootstraps through the same door.
//
// The list endpoints are untouched: an app that has not heard of this keeps working.

// syncDefaultLimit is a page when the request names none. The ceiling is the list
// endpoints' own (maxListLimit), so a client that pages one pages the other alike.
const syncDefaultLimit = 500

// syncDefaultRetention is how long a deletion is kept for a phone that has not
// asked. A phone that comes back after longer, with deletions it missed, is told
// to start again (reset) rather than left holding rows that are gone.
const syncDefaultRetention = 90 * 24 * time.Hour

// syncDeletion is one row the reader no longer has: deleted, binned, merged away,
// or gone with the work it belonged to.
type syncDeletion struct {
	Kind string `json:"kind"`
	ID   int64  `json:"id"`
}

// syncCursor is what `next` and `since` carry, opaque to the client:
// "1.<epoch>.<seq>.<floor>".
//
//   - epoch is the reader's sync_state epoch when it was issued; a different one
//     means the log it counted in is not this one (a restore, an account brought
//     back), and the answer is reset.
//   - seq is the last log entry the client has been given.
//   - floor is how far tombstones had been pruned when it was issued. A prune past
//     max(seq, floor) removed a deletion this client may not have seen, and the
//     answer is reset. A prune at or below it removed only deletions the client
//     either received or never held the row for — which is what lets a brand-new
//     phone page from seq 0 of a library whose old tombstones are long gone.
type syncCursor struct {
	epoch      string
	seq, floor int64
}

func (c syncCursor) String() string {
	return "1." + c.epoch + "." + strconv.FormatInt(c.seq, 10) + "." + strconv.FormatInt(c.floor, 10)
}

func parseSyncCursor(raw string) (syncCursor, bool) {
	parts := strings.Split(raw, ".")
	if len(parts) != 4 || parts[0] != "1" || parts[1] == "" {
		return syncCursor{}, false
	}
	seq, err1 := strconv.ParseInt(parts[2], 10, 64)
	floor, err2 := strconv.ParseInt(parts[3], 10, 64)
	if err1 != nil || err2 != nil || seq < 0 || floor < 0 {
		return syncCursor{}, false
	}
	return syncCursor{epoch: parts[1], seq: seq, floor: floor}, true
}

// syncState is a reader's sync_state row.
type syncState struct {
	epoch  string
	pruned int64
}

// loadSyncState reads the reader's state, making it on their first sync. The epoch
// is new whenever the row is: the migration made none, an account deletion takes it
// with the account, and a swap of the database files clears them all (store's
// forgetSyncCursors) — and in each case a cursor issued before belongs to a log
// that is not this one.
func (s *Server) loadSyncState(uid int64) (syncState, error) {
	var st syncState
	err := s.Store.DB.QueryRow(`SELECT epoch, pruned_seq FROM sync_state WHERE user_id = ?`, uid).Scan(&st.epoch, &st.pruned)
	if err == nil {
		return st, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return st, err
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return st, err
	}
	// OR IGNORE: two first syncs at once make one row, and both read the winner.
	if _, err := s.Store.DB.Exec(`INSERT OR IGNORE INTO sync_state (user_id, epoch) VALUES (?, ?)`,
		uid, hex.EncodeToString(b)); err != nil {
		return st, err
	}
	err = s.Store.DB.QueryRow(`SELECT epoch, pruned_seq FROM sync_state WHERE user_id = ?`, uid).Scan(&st.epoch, &st.pruned)
	return st, err
}

func (s *Server) syncRetentionWindow() time.Duration {
	if s.syncRetention > 0 {
		return s.syncRetention
	}
	return syncDefaultRetention
}

// pruneSyncTombstones drops this reader's deletions older than the retention
// window and raises their pruned_seq past them. It runs at the start of the
// reader's own sync — the one moment anybody needs the log tidy — and never on a
// clock: nothing in this app wakes by itself. A reader who never syncs keeps their
// tombstones, which cost a row each.
//
// Best effort: a prune that fails leaves the log a little larger and is tried
// again next time; it never fails the sync.
func (s *Server) pruneSyncTombstones(uid int64, st *syncState) {
	window := fmt.Sprintf("-%d seconds", int64(s.syncRetentionWindow()/time.Second))
	var top sql.NullInt64
	if err := s.Store.DB.QueryRow(`SELECT MAX(seq) FROM sync_changes
		 WHERE user_id = ? AND deleted = 1 AND changed_at < datetime('now', ?)`, uid, window).Scan(&top); err != nil {
		olog.Warnf(olog.CodeSyncPrune, "[sync] reading old tombstones for uid=%d: %v", uid, err)
		return
	}
	if !top.Valid || top.Int64 <= st.pruned {
		return
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		olog.Warnf(olog.CodeSyncPrune, "[sync] pruning tombstones for uid=%d: %v", uid, err)
		return
	}
	defer tx.Rollback()
	// Every tombstone at or below the watermark goes, not only the old ones: the
	// watermark is what tells a client it may have missed one, so a younger
	// tombstone under it has nothing left to protect.
	if _, err := tx.Exec(`DELETE FROM sync_changes WHERE user_id = ? AND deleted = 1 AND seq <= ?`, uid, top.Int64); err != nil {
		olog.Warnf(olog.CodeSyncPrune, "[sync] pruning tombstones for uid=%d: %v", uid, err)
		return
	}
	if _, err := tx.Exec(`UPDATE sync_state SET pruned_seq = MAX(pruned_seq, ?) WHERE user_id = ?`, top.Int64, uid); err != nil {
		olog.Warnf(olog.CodeSyncPrune, "[sync] recording the prune for uid=%d: %v", uid, err)
		return
	}
	if err := tx.Commit(); err != nil {
		olog.Warnf(olog.CodeSyncPrune, "[sync] committing the prune for uid=%d: %v", uid, err)
		return
	}
	olog.Tracef("[sync] pruned tombstones for uid=%d up to seq %d", uid, top.Int64)
	st.pruned = top.Int64
}

func (s *Server) handleSyncChanges(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	limit, hasLimit, ok := intParam(w, r, "limit", 1, maxListLimit)
	if !ok {
		return
	}
	if !hasLimit {
		limit = syncDefaultLimit
	}
	raw := strings.TrimSpace(r.URL.Query().Get("since"))
	bootstrap := raw == ""
	var since syncCursor
	if !bootstrap {
		if since, ok = parseSyncCursor(raw); !ok {
			writeErr(w, http.StatusBadRequest, "since is not a cursor this server gave out")
			return
		}
	}
	olog.Tracef("[sync] handleSyncChanges uid=%d since=%q limit=%d", uid, raw, limit)

	st, err := s.loadSyncState(uid)
	if err != nil {
		codedError(w, r, olog.CodeSyncChanges, "sync state", err)
		return
	}
	s.pruneSyncTombstones(uid, &st)

	if !bootstrap {
		reason := ""
		switch {
		case since.epoch != st.epoch:
			reason = "this cursor is from before the library was restored or replaced"
		case st.pruned > max(since.seq, since.floor):
			reason = "this cursor is older than the deletions the server still keeps"
		}
		if reason != "" {
			writeJSON(w, http.StatusOK, map[string]any{"reset": true, "reason": reason})
			return
		}
	}

	// One more than a page, so `more` is a fact rather than a guess from a full
	// page. The (user_id, seq) index makes this a range read of the changes alone.
	rows, err := s.Store.DB.Query(`SELECT seq, kind, item_id, deleted FROM sync_changes
		 WHERE user_id = ? AND seq > ? ORDER BY seq LIMIT ?`, uid, since.seq, limit+1)
	if err != nil {
		codedError(w, r, olog.CodeSyncChanges, "read the change log", err)
		return
	}
	live := map[string][]int64{}
	deleted := []syncDeletion{}
	next := since.seq
	n := 0
	more := false
	for rows.Next() {
		var seq, id int64
		var kind string
		var gone bool
		if err := rows.Scan(&seq, &kind, &id, &gone); err != nil {
			rows.Close()
			codedError(w, r, olog.CodeSyncChanges, "scan the change log", err)
			return
		}
		if n == limit {
			more = true
			break
		}
		n++
		next = seq
		switch {
		case gone && bootstrap:
			// A phone starting from nothing has nothing to delete. The entry is
			// still counted and passed, so the cursor moves over it.
		case gone:
			deleted = append(deleted, syncDeletion{Kind: kind, ID: id})
		default:
			live[kind] = append(live[kind], id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		codedError(w, r, olog.CodeSyncChanges, "read the change log", err)
		return
	}

	out, err := s.syncRows(uid, live)
	if err != nil {
		codedError(w, r, olog.CodeSyncChanges, "build the changed rows", err)
		return
	}
	out["deleted"] = deleted
	out["next"] = syncCursor{epoch: st.epoch, seq: next, floor: st.pruned}.String()
	out["more"] = more
	out["reset"] = false
	writeJSON(w, http.StatusOK, out)
}

// syncRows builds the changed rows of one page, each kind through its list
// endpoint's own function, narrowed to the ids that changed.
//
// A QUOTE BRINGS ITS WORK, AND A STANDALONE QUOTE ITS BOARD. A page is cut by seq,
// and seq is the order things last changed, so a highlight saved years ago can
// fall on page one while its book, edited last week, falls on page nine. The
// parent rides along on the quote's page (it may then arrive twice, which an
// upsert does not notice), so a client can apply every page as it comes instead
// of holding quotes back until their work turns up.
func (s *Server) syncRows(uid int64, live map[string][]int64) (map[string]any, error) {
	out := map[string]any{}
	annotations := []annotationRow{}
	if ids := live["annotation"]; len(ids) > 0 {
		c, a := onlyIDs("a.id", ids)
		rows, err := s.annotationListRows(uid, annotationListSelect+c+` ORDER BY a.id`, append([]any{uid}, a...), ids)
		if err != nil {
			return nil, fmt.Errorf("annotations: %w", err)
		}
		annotations = rows
	}
	dialogues := []dialogueRow{}
	if ids := live["dialogue"]; len(ids) > 0 {
		c, a := onlyIDs("d.id", ids)
		rows, err := s.dialogueListRows(uid, dialogueListSelect+c+` ORDER BY d.id`, append([]any{uid}, a...), ids)
		if err != nil {
			return nil, fmt.Errorf("dialogues: %w", err)
		}
		dialogues = rows
	}
	utterances := []utteranceRow{}
	if ids := live["utterance"]; len(ids) > 0 {
		c, a := onlyIDs("u.id", ids)
		rows, err := s.utteranceListRows(uid, utteranceListSelect+c+` ORDER BY u.id`, append([]any{uid}, a...), ids)
		if err != nil {
			return nil, fmt.Errorf("utterances: %w", err)
		}
		utterances = rows
	}

	bookIDs := withParents(live["book"], len(annotations), func(i int) int64 { return annotations[i].BookID })
	movieIDs := withParents(live["movie"], len(dialogues), func(i int) int64 { return dialogues[i].MovieID })
	boardIDs := withParents(live["board"], len(utterances), func(i int) int64 { return utterances[i].BoardID })

	books := []bookListItem{}
	if len(bookIDs) > 0 {
		rows, err := s.bookListRows(uid, bookIDs, ` ORDER BY b.id`, nil)
		if err != nil {
			return nil, fmt.Errorf("books: %w", err)
		}
		books = rows
	}
	movies := []movieListItem{}
	if len(movieIDs) > 0 {
		rows, err := s.movieListRows(uid, movieIDs, ` ORDER BY m.id`, nil)
		if err != nil {
			return nil, fmt.Errorf("movies: %w", err)
		}
		movies = rows
	}
	boards := []boardRow{}
	if len(boardIDs) > 0 {
		rows, err := s.boardListRows(uid, boardIDs)
		if err != nil {
			return nil, fmt.Errorf("boards: %w", err)
		}
		boards = rows
	}
	out["books"] = books
	out["movies"] = movies
	out["annotations"] = annotations
	out["dialogues"] = dialogues
	out["utterances"] = utterances
	out["boards"] = boards
	return out, nil
}

// withParents is ids plus every non-zero parent id of n child rows, each once.
func withParents(ids []int64, n int, parent func(int) int64) []int64 {
	seen := make(map[int64]bool, len(ids)+n)
	out := make([]int64, 0, len(ids)+n)
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for i := 0; i < n; i++ {
		if p := parent(i); p != 0 && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
