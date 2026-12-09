package httpapi

// The Grimmory routes (ADR-0954, ADR-0955), all under /api/integrations/grimmory and all the signed-in reader's own:
//
//	GET    /integrations/grimmory            what is connected and what the last sync did
//	PUT    /integrations/grimmory            connect: {address, username, password}; the password is used once and not kept
//	DELETE /integrations/grimmory            disconnect: the connection goes, the books and their editions stay
//	GET    /integrations/grimmory/libraries  the libraries on Grimmory, each with whether it is chosen
//	PUT    /integrations/grimmory/libraries  {libraries: [id, ...]} the ones to mirror
//	POST   /integrations/grimmory/sync       run a sync now, as a job
//	PATCH  /integrations/grimmory            {rating_scale?: 0|5|10, push?: bool} how Grimmory counts stars, and whether to send
//
// The same shape as the Audiobookshelf routes (abs_handlers.go), so a screen for one is a screen for the other. A failure
// answers {error} in plain words, as every route does. A refusal from Grimmory is never a 401: the web app reads a 401 as
// "you are signed out of Tippani", which is not what happened.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"tippani/internal/abs"
	"tippani/internal/grimmory"
	"tippani/internal/jobs"
	"tippani/internal/outbound"
	"tippani/internal/store"
)

// grimmoryStatus is GET /integrations/grimmory.
type grimmoryStatus struct {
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
	// RatingScale is how many stars Grimmory's own rating counts to (5 or 10), 0 until the reader says. RatingWords says in
	// plain words which rating a book inherits meanwhile. Push is the reader's switch for sending Tippani's changes to
	// Grimmory; PushWords says what it will and will not send (ADR-0957).
	RatingScale int    `json:"rating_scale"`
	RatingWords string `json:"rating_words,omitempty"`
	Push        bool   `json:"push"`
	PushWords   string `json:"push_words,omitempty"`
	// The database setup (ADR-0964): DBState is not_set_up, ready or failed; DBWords says in plain words what it is and, after a
	// failure, why and that it can be tried again. They stay until the reader retries or dismisses them. No field carries a
	// password. On the answer to a disconnect, DBWords says what became of the database user Tippani made.
	DBState string `json:"db_state,omitempty"`
	DBWords string `json:"db_words,omitempty"`
	DBHost  string `json:"db_host,omitempty"`
	DBPort  int    `json:"db_port,omitempty"`
	DBName  string `json:"db_name,omitempty"`
	DBUser  string `json:"db_user,omitempty"`
}

// grimmoryFailure answers an error from Grimmory in the status a client can act on, with words a reader can.
func grimmoryFailure(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch grimmory.KindOf(err) {
	case grimmory.Unauthorised:
		// Wrong username or password: the reader's input, not a signed-out Tippani session.
		status = http.StatusBadRequest
	case grimmory.Rejected:
		status = http.StatusBadRequest
	case grimmory.RateLimited:
		status = http.StatusTooManyRequests
	case grimmory.Offline:
		status = http.StatusServiceUnavailable
	}
	writeErr(w, status, grimWords(err))
}

// liveGrimmoryJob is this reader's queued or running sync, if any.
func (s *Server) liveGrimmoryJob(uid int64) int64 {
	var id int64
	err := s.Store.DB.QueryRow(heldCTE+`SELECT id FROM jobs WHERE kind = ? AND user_id = ? AND queued = 1
		AND `+shownState+` IN ('queued', 'running') ORDER BY id DESC LIMIT 1`, jobs.HeldJSON(s.heldStops()), grimSyncKind, uid).Scan(&id)
	if err != nil {
		return 0
	}
	return id
}

func (s *Server) handleGrimmoryStatus(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	st := grimmoryStatus{Offline: outbound.Off(), Libraries: []string{}}
	c, err := s.grimConnOf(uid)
	if err != nil {
		internalError(w, r, "grimmory status", err)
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
	st.RatingScale, st.RatingWords, st.Push, st.PushWords = c.RatingScale, ratingScaleWords(c.RatingScale), c.Push, grimPushWords(c)
	grimDBFields(&st, c)
	if err := s.Store.DB.QueryRow(`SELECT
		COALESCE(SUM(state = 'linked'), 0), COALESCE(SUM(state = 'missing'), 0) FROM grimmory_editions WHERE user_id = ?`, uid).
		Scan(&st.Linked, &st.Missing); err != nil {
		internalError(w, r, "grimmory status counts", err)
		return
	}
	if id := s.liveGrimmoryJob(uid); id != 0 {
		st.Syncing, st.JobID = true, id
	}
	writeJSON(w, http.StatusOK, st)
}

// handleGrimmoryConnect signs in to Grimmory with the typed password. ONE attempt: a wrong password repeated is how a reader
// is locked out, so nothing here retries.
func (s *Server) handleGrimmoryConnect(w http.ResponseWriter, r *http.Request) {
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
		writeErr(w, http.StatusBadRequest, "Enter the Grimmory username and password.")
		return
	}
	addr, err := abs.CheckAddress(req.Address, grimmory.AllowPlainHTTP())
	switch {
	case errors.Is(err, abs.ErrBadAddress):
		writeErr(w, http.StatusBadRequest, "That is not a server address. Use something like https://grimmory.example.org or http://192.168.1.20:6060.")
		return
	case err != nil:
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if outbound.Off() {
		grimmoryFailure(w, &grimmory.Error{Kind: grimmory.Offline})
		return
	}
	uid := userID(r)
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	cl := grimmory.New(addr, s.grimHTTP, nil)
	if err := cl.Check(ctx); err != nil {
		grimmoryFailure(w, err)
		return
	}
	tokens, err := cl.Login(ctx, req.Username, req.Password)
	if err != nil {
		grimmoryFailure(w, err)
		return
	}
	// The libraries chosen on a server mean nothing on another, so they are kept only for the same address.
	prev, err := s.grimConnOf(uid)
	if err != nil {
		internalError(w, r, "grimmory connect: read", err)
		return
	}
	libs := "[]"
	if prev != nil && prev.Address == addr && prev.Libraries != nil {
		b, _ := json.Marshal(prev.Libraries)
		libs = string(b)
	}
	// A NEW connection counts Grimmory's own rating out of 10, which the owner confirmed Grimmory does (9 December 2026,
	// ADR-0959). A connection that already exists keeps what it has: the conflict branch does not name rating_scale.
	if _, err := s.Store.DB.Exec(`INSERT INTO grimmory_connections (user_id, address, username, access_token, refresh_token, libraries, rating_scale)
		VALUES (?, ?, ?, ?, ?, ?, 10)
		ON CONFLICT(user_id) DO UPDATE SET address = excluded.address, username = excluded.username,
		  access_token = excluded.access_token, refresh_token = excluded.refresh_token,
		  libraries = excluded.libraries, needs_login = 0, last_run_at = '', last_outcome = '', last_message = ''`,
		uid, addr, req.Username, tokens.Access, tokens.Refresh, libs); err != nil {
		internalError(w, r, "grimmory connect: save", err)
		return
	}
	// Another server's book ids mean nothing here: what was linked to the old one is missing until the new one lists it, and
	// the file types it gave go with them.
	if prev != nil && prev.Address != addr {
		if _, err := s.Store.DB.Exec(`DELETE FROM grimmory_formats WHERE user_id = ?`, uid); err != nil {
			internalError(w, r, "grimmory connect: clear formats", err)
			return
		}
		if _, err := s.Store.DB.Exec(`DELETE FROM provider_ratings WHERE user_id = ?`, uid); err != nil {
			internalError(w, r, "grimmory connect: clear provider ratings", err)
			return
		}
		if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET state = 'missing' WHERE user_id = ? AND state = 'linked'`, uid); err != nil {
			internalError(w, r, "grimmory connect: unlink", err)
			return
		}
		// The database login was made for the other Grimmory's database. It is forgotten (the user stays in that database).
		if _, err := s.Store.DB.Exec(grimForgetDBSQL, uid); err != nil {
			internalError(w, r, "grimmory connect: forget database", err)
			return
		}
	}
	s.grimForget(uid)
	s.handleGrimmoryStatus(w, r)
}

func (s *Server) handleGrimmoryDisconnect(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	// The database user Tippani made stays in the reader's database: the administrator login that made it is gone, so a
	// disconnect cannot drop it, and it says so plainly rather than leaving the reader to wonder (DELETE
	// /integrations/grimmory/database with the login drops it first).
	words := ""
	if c, err := s.grimConnOf(uid); err == nil && c != nil && c.DBUser != "" {
		words = s.dropOrLeave(r.Context(), c, grimDBRequest{})
	}
	if _, err := s.Store.DB.Exec(`DELETE FROM grimmory_connections WHERE user_id = ?`, uid); err != nil {
		internalError(w, r, "grimmory disconnect", err)
		return
	}
	s.grimForget(uid)
	writeJSON(w, http.StatusOK, grimmoryStatus{Libraries: []string{}, Offline: outbound.Off(), DBWords: words})
}

// grimmoryLive loads the connection and its client for a route that talks to Grimmory, or answers why it cannot.
func (s *Server) grimmoryLive(w http.ResponseWriter, r *http.Request) (*grimConn, *grimmory.Client, bool) {
	c, err := s.grimConnOf(userID(r))
	switch {
	case err != nil:
		internalError(w, r, "grimmory connection", err)
		return nil, nil, false
	case c == nil:
		writeErr(w, http.StatusConflict, "Grimmory is not connected.")
		return nil, nil, false
	case c.NeedsLogin:
		writeErr(w, http.StatusConflict, grimmory.Words(&grimmory.Error{Kind: grimmory.Unauthorised}))
		return nil, nil, false
	}
	return c, s.grimClientFor(c), true
}

type grimmoryLibraryView struct {
	grimmory.Library
	Chosen bool `json:"chosen"`
}

// grimmoryLibraries asks Grimmory for its libraries, as the reader's own client does.
func (s *Server) grimmoryLibraries(ctx context.Context, w http.ResponseWriter, uid int64, cl *grimmory.Client) ([]grimmory.Library, bool) {
	libs, err := cl.Libraries(ctx)
	if err != nil {
		if grimmory.KindOf(err) == grimmory.Unauthorised {
			s.grimNeedsLogin(uid)
		}
		grimmoryFailure(w, err)
		return nil, false
	}
	return libs, true
}

func (s *Server) handleGrimmoryLibraries(w http.ResponseWriter, r *http.Request) {
	c, cl, ok := s.grimmoryLive(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	libs, ok := s.grimmoryLibraries(ctx, w, c.UserID, cl)
	if !ok {
		return
	}
	out := []grimmoryLibraryView{}
	for _, l := range libs {
		out = append(out, grimmoryLibraryView{l, grimHas(c.Libraries, l.ID)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"libraries": out})
}

func (s *Server) handleGrimmoryChooseLibraries(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Libraries []string `json:"libraries"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	c, cl, ok := s.grimmoryLive(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	libs, ok := s.grimmoryLibraries(ctx, w, c.UserID, cl)
	if !ok {
		return
	}
	chosen := []string{}
	for _, id := range req.Libraries {
		if grimHas(chosen, id) {
			continue
		}
		found := false
		for _, l := range libs {
			found = found || l.ID == id
		}
		if !found {
			writeErr(w, http.StatusBadRequest, "Grimmory has no library with that id.")
			return
		}
		chosen = append(chosen, id)
	}
	b, _ := json.Marshal(chosen)
	if _, err := s.Store.DB.Exec(`UPDATE grimmory_connections SET libraries = ? WHERE user_id = ?`, string(b), c.UserID); err != nil {
		internalError(w, r, "grimmory choose libraries", err)
		return
	}
	s.handleGrimmoryStatus(w, r)
}

// handleGrimmorySync queues a sync as a job: in Settings > Jobs with a log line, one at a time per reader. A press while one
// is queued or running is answered with that job.
func (s *Server) handleGrimmorySync(w http.ResponseWriter, r *http.Request) {
	if s.Jobs == nil {
		noQueue(w)
		return
	}
	c, _, ok := s.grimmoryLive(w, r)
	if !ok {
		return
	}
	if len(c.Libraries) == 0 {
		writeErr(w, http.StatusConflict, "Choose at least one Grimmory library first.")
		return
	}
	if outbound.Off() {
		grimmoryFailure(w, &grimmory.Error{Kind: grimmory.Offline})
		return
	}
	id, err := s.Jobs.EnqueueContext(r.Context(), viewer(r), grimSyncKind, "Grimmory", struct{}{}, 0, nil)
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

// grimPushWords says what the push switch does, in the state it is in.
func grimPushWords(c *grimConn) string {
	switch {
	case !c.Push:
		return "Nothing is sent to Grimmory. Turn this on to send your reading state and ratings at each sync."
	case c.RatingScale == 0:
		return "Your reading state is sent to Grimmory at each sync. Your ratings are not, until you say how many stars Grimmory counts to."
	}
	return "Your reading state and your book ratings are sent to Grimmory at each sync."
}

// handleGrimmorySettings is PATCH /integrations/grimmory. A key that is absent keeps its setting. Saying how many stars
// Grimmory counts to changes what every linked book inherits; turning push on changes nothing until the next sync.
func (s *Server) handleGrimmorySettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RatingScale *int  `json:"rating_scale"`
		Push        *bool `json:"push"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if req.RatingScale == nil && req.Push == nil {
		writeErr(w, http.StatusBadRequest, "Send rating_scale (0, 5 or 10), push (true or false), or both.")
		return
	}
	if req.RatingScale != nil && *req.RatingScale != 0 && *req.RatingScale != 5 && *req.RatingScale != 10 {
		writeErr(w, http.StatusBadRequest, "Grimmory counts stars out of 5 or out of 10. Send 5, 10, or 0 for not said.")
		return
	}
	uid := userID(r)
	c, err := s.grimConnOf(uid)
	if err != nil {
		internalError(w, r, "grimmory settings: read", err)
		return
	}
	if c == nil {
		writeErr(w, http.StatusConflict, "Grimmory is not connected.")
		return
	}
	scale, push := c.RatingScale, c.Push
	if req.RatingScale != nil {
		scale = *req.RatingScale
	}
	if req.Push != nil {
		push = *req.Push
	}
	// A new scale means a rating already sent was counted by the old one: the next sync sends it again, by the new.
	if scale != c.RatingScale {
		if _, err := s.Store.DB.Exec(`UPDATE grimmory_editions SET rating_pushed = 0 WHERE user_id = ?`, uid); err != nil {
			internalError(w, r, "grimmory settings: reset sent ratings", err)
			return
		}
	}
	// Two statements, because SQLite fires an UPDATE OF rating_scale trigger for every statement that names the column, changed
	// or not, and that trigger marks every linked book as changed for the phone.
	if scale != c.RatingScale {
		if _, err := s.Store.DB.Exec(`UPDATE grimmory_connections SET rating_scale = ? WHERE user_id = ?`, scale, uid); err != nil {
			internalError(w, r, "grimmory settings: save the scale", err)
			return
		}
	}
	if push != c.Push {
		if _, err := s.Store.DB.Exec(`UPDATE grimmory_connections SET push = ? WHERE user_id = ?`, push, uid); err != nil {
			internalError(w, r, "grimmory settings: save push", err)
			return
		}
	}
	s.handleGrimmoryStatus(w, r)
}
