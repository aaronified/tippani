package httpapi

// The Audiobookshelf routes (ADR-0937), all under /api/integrations/abs and all the signed-in reader's own:
//
//	GET    /integrations/abs            what is connected and what the last sync did
//	PUT    /integrations/abs            connect: {address, username, password}; the password is used once and not kept
//	DELETE /integrations/abs            disconnect: the connection goes, the books and their editions stay
//	GET    /integrations/abs/libraries  the libraries on ABS, each with whether it is chosen
//	PUT    /integrations/abs/libraries  {libraries: [id, ...]} the ones to mirror
//	POST   /integrations/abs/sync       run a sync now, as a job
//
// A failure answers {error} in plain words, as every route does. A refusal from ABS is never a 401: the web app reads a
// 401 as "you are signed out of Tippani", which is not what happened.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"tippani/internal/abs"
	"tippani/internal/jobs"
	"tippani/internal/outbound"
	"tippani/internal/store"
)

// absStatus is GET /integrations/abs.
type absStatus struct {
	Connected   bool     `json:"connected"`
	Offline     bool     `json:"offline"`
	Address     string   `json:"address,omitempty"`
	Username    string   `json:"username,omitempty"`
	NeedsLogin  bool     `json:"needs_login,omitempty"`
	Libraries   []string `json:"libraries"`
	LastRunAt   string   `json:"last_run_at,omitempty"`
	LastOutcome string   `json:"last_outcome,omitempty"`
	LastMessage string   `json:"last_message,omitempty"`
	Linked      int      `json:"linked"`
	Missing     int      `json:"missing"`
	Syncing     bool     `json:"syncing"`
	JobID       int64    `json:"job_id,omitempty"`
}

// absFailure answers an error from ABS in the status a client can act on, with words a reader can.
func absFailure(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch abs.KindOf(err) {
	case abs.Unauthorised:
		// Wrong username or password: the reader's input, not a signed-out Tippani session.
		status = http.StatusBadRequest
	case abs.RateLimited:
		status = http.StatusTooManyRequests
	case abs.Offline:
		status = http.StatusServiceUnavailable
	}
	writeErr(w, status, absWords(err))
}

// liveABSJob is this reader's queued or running sync, if any.
func (s *Server) liveABSJob(uid int64) int64 {
	var id int64
	err := s.Store.DB.QueryRow(heldCTE+`SELECT id FROM jobs WHERE kind = ? AND user_id = ? AND queued = 1
		AND `+shownState+` IN ('queued', 'running') ORDER BY id DESC LIMIT 1`, jobs.HeldJSON(s.heldStops()), absSyncKind, uid).Scan(&id)
	if err != nil {
		return 0
	}
	return id
}

func (s *Server) handleABSStatus(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	st := absStatus{Offline: outbound.Off(), Libraries: []string{}}
	c, err := s.absConnOf(uid)
	if err != nil {
		internalError(w, r, "abs status", err)
		return
	}
	if c == nil {
		writeJSON(w, http.StatusOK, st)
		return
	}
	st.Connected, st.Address, st.Username, st.NeedsLogin = true, c.Address, c.Username, c.NeedsLogin
	if c.Libraries != nil {
		st.Libraries = c.Libraries
	}
	st.LastRunAt, st.LastOutcome, st.LastMessage = c.LastRunAt, c.LastOutcome, c.LastMessage
	if err := s.Store.DB.QueryRow(`SELECT
		COALESCE(SUM(state = 'linked'), 0), COALESCE(SUM(state = 'missing'), 0) FROM abs_editions WHERE user_id = ?`, uid).
		Scan(&st.Linked, &st.Missing); err != nil {
		internalError(w, r, "abs status counts", err)
		return
	}
	if id := s.liveABSJob(uid); id != 0 {
		st.Syncing, st.JobID = true, id
	}
	writeJSON(w, http.StatusOK, st)
}

// handleABSConnect signs in to ABS with the typed password. ONE attempt: ABS counts failed logins in one bucket for every
// client and answers 429 to all of them past a handful, so nothing here retries.
func (s *Server) handleABSConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Address  string `json:"address"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		writeErr(w, http.StatusBadRequest, "Enter the Audiobookshelf username and password.")
		return
	}
	addr, err := abs.CheckAddress(req.Address, abs.AllowPlainHTTP())
	switch {
	case errors.Is(err, abs.ErrBadAddress):
		writeErr(w, http.StatusBadRequest, "That is not a server address. Use something like https://abs.example.org or http://192.168.1.20:13378.")
		return
	case err != nil:
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if outbound.Off() {
		absFailure(w, &abs.Error{Kind: abs.Offline})
		return
	}
	uid := userID(r)
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	cl := abs.New(addr, s.absHTTP, nil)
	status, err := cl.Status(ctx)
	if err != nil {
		absFailure(w, err)
		return
	}
	if !status.HasPassword() {
		writeErr(w, http.StatusBadRequest, "That Audiobookshelf does not take a username and password sign-in.")
		return
	}
	tokens, err := cl.Login(ctx, req.Username, req.Password)
	if err != nil {
		absFailure(w, err)
		return
	}
	// The libraries chosen on a server mean nothing on another, so they are kept only for the same address.
	prev, err := s.absConnOf(uid)
	if err != nil {
		internalError(w, r, "abs connect: read", err)
		return
	}
	libs := "[]"
	if prev != nil && prev.Address == addr {
		b, _ := json.Marshal(prev.Libraries)
		libs = string(b)
		if prev.Libraries == nil {
			libs = "[]"
		}
	}
	if _, err := s.Store.DB.Exec(`INSERT INTO abs_connections (user_id, address, username, abs_user_id, access_token, refresh_token, libraries)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET address = excluded.address, username = excluded.username,
		  abs_user_id = excluded.abs_user_id, access_token = excluded.access_token, refresh_token = excluded.refresh_token,
		  libraries = excluded.libraries, needs_login = 0, last_run_at = '', last_outcome = '', last_message = ''`,
		uid, addr, req.Username, tokens.UserID, tokens.Access, tokens.Refresh, libs); err != nil {
		internalError(w, r, "abs connect: save", err)
		return
	}
	// Another server's item ids mean nothing here: what was linked to the old one is missing until the new one lists it.
	if prev != nil && prev.Address != addr {
		if _, err := s.Store.DB.Exec(`UPDATE abs_editions SET state = 'missing' WHERE user_id = ? AND state = 'linked'`, uid); err != nil {
			internalError(w, r, "abs connect: unlink", err)
			return
		}
	}
	s.absForget(uid)
	s.handleABSStatus(w, r)
}

func (s *Server) handleABSDisconnect(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	if _, err := s.Store.DB.Exec(`DELETE FROM abs_connections WHERE user_id = ?`, uid); err != nil {
		internalError(w, r, "abs disconnect", err)
		return
	}
	s.absForget(uid)
	writeJSON(w, http.StatusOK, absStatus{Libraries: []string{}, Offline: outbound.Off()})
}

// absLive loads the connection and its client for a route that talks to ABS, or answers why it cannot.
func (s *Server) absLive(w http.ResponseWriter, r *http.Request) (*absConn, *abs.Client, bool) {
	c, err := s.absConnOf(userID(r))
	switch {
	case err != nil:
		internalError(w, r, "abs connection", err)
		return nil, nil, false
	case c == nil:
		writeErr(w, http.StatusConflict, "Audiobookshelf is not connected.")
		return nil, nil, false
	case c.NeedsLogin:
		writeErr(w, http.StatusConflict, abs.Words(&abs.Error{Kind: abs.Unauthorised}))
		return nil, nil, false
	}
	return c, s.absClientFor(c), true
}

type absLibraryView struct {
	abs.Library
	Chosen bool `json:"chosen"`
}

// absBookLibraries asks ABS for its libraries, as the reader's own client does, and keeps the book ones.
func (s *Server) absBookLibraries(ctx context.Context, w http.ResponseWriter, uid int64, cl *abs.Client) ([]abs.Library, bool) {
	libs, err := cl.Libraries(ctx)
	if err != nil {
		if abs.KindOf(err) == abs.Unauthorised {
			s.absNeedsLogin(uid)
		}
		absFailure(w, err)
		return nil, false
	}
	var books []abs.Library
	for _, l := range libs {
		if l.IsBooks() {
			books = append(books, l)
		}
	}
	return books, true
}

func (s *Server) handleABSLibraries(w http.ResponseWriter, r *http.Request) {
	c, cl, ok := s.absLive(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	libs, ok := s.absBookLibraries(ctx, w, c.UserID, cl)
	if !ok {
		return
	}
	out := []absLibraryView{}
	for _, l := range libs {
		out = append(out, absLibraryView{l, slices.Contains(c.Libraries, l.ID)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"libraries": out})
}

func (s *Server) handleABSChooseLibraries(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Libraries []string `json:"libraries"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	c, cl, ok := s.absLive(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	libs, ok := s.absBookLibraries(ctx, w, c.UserID, cl)
	if !ok {
		return
	}
	chosen := []string{}
	for _, id := range req.Libraries {
		if slices.Contains(chosen, id) {
			continue
		}
		if !slices.ContainsFunc(libs, func(l abs.Library) bool { return l.ID == id }) {
			writeErr(w, http.StatusBadRequest, "Audiobookshelf has no library of books with that id.")
			return
		}
		chosen = append(chosen, id)
	}
	b, _ := json.Marshal(chosen)
	if _, err := s.Store.DB.Exec(`UPDATE abs_connections SET libraries = ? WHERE user_id = ?`, string(b), c.UserID); err != nil {
		internalError(w, r, "abs choose libraries", err)
		return
	}
	s.handleABSStatus(w, r)
}

// handleABSSync queues a sync as a job: in Settings > Jobs with a log line, one at a time per reader. A press while one is
// queued or running is answered with that job.
func (s *Server) handleABSSync(w http.ResponseWriter, r *http.Request) {
	if s.Jobs == nil {
		noQueue(w)
		return
	}
	c, _, ok := s.absLive(w, r)
	if !ok {
		return
	}
	if len(c.Libraries) == 0 {
		writeErr(w, http.StatusConflict, "Choose at least one Audiobookshelf library first.")
		return
	}
	if outbound.Off() {
		absFailure(w, &abs.Error{Kind: abs.Offline})
		return
	}
	id, err := s.Jobs.EnqueueContext(r.Context(), viewer(r), absSyncKind, "Audiobookshelf", struct{}{}, 0, nil)
	var dup *jobs.ErrDuplicate
	switch {
	case errors.As(err, &dup):
		writeJSON(w, http.StatusOK, map[string]any{"job_id": dup.ID, "running": true})
	case store.IsBusy(err):
		writeErr(w, http.StatusServiceUnavailable, "The server is busy and could not start the sync. Try again in a minute.")
	case err != nil:
		s.writeJobRefusal(w, r, err)
	default:
		writeJSON(w, http.StatusAccepted, map[string]any{"job_id": id, "running": false})
	}
}
