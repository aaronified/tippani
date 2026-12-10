package httpapi

// THE READ-ONLY DATABASE LOGIN (ADR-0964). Reading Grimmory straight from its own database wants a database user that can only
// read. The owner asked that Tippani make it itself when a reader connects Grimmory: "Tippani should create that automatically
// when connected with grimmory", and that a failure be said plainly: "tell the user that it failed and he can try again if he
// wants. Otherwise the grimmory api will be used".
//
//	PUT    /integrations/grimmory/database  {host, port?, name?, admin_user, admin_password}  set it up
//	DELETE /integrations/grimmory/database  {admin_user?, admin_password?}                    turn it off, and drop the user if the login is given
//
// THE ADMINISTRATOR LOGIN IS USED IN MEMORY FOR THIS ONE REQUEST. It is never stored, never logged, never in an answer or in a
// message, and nothing retries with it later, on a timer or at a sync: a retry is the reader giving it again. What is kept is
// the new read-only login, on the reader's Grimmory connection, which no API returns the password of.
//
// A setup that does not work leaves the sync reading through Grimmory's API, exactly as before, and the status says so in plain
// words (db_state "failed" and db_words) until the reader tries again or dismisses it with DELETE. The one change to a
// database that is not Tippani's is that user and its SELECT grant, in internal/grimmory/gdb/setup.go.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tippani/internal/grimmory"
	"tippani/internal/grimmory/gdb"
	"tippani/internal/outbound"
)

// The three states of the database setup, as the status says them.
const (
	grimDBNotSetUp = "not_set_up"
	grimDBReady    = "ready"
	grimDBFailed   = "failed"
)

type grimDBRequest struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	Name          string `json:"name"`
	AdminUser     string `json:"admin_user"`
	AdminPassword string `json:"admin_password"`
}

// grimDBFields fills the database part of the status. It never carries a password.
func grimDBFields(st *grimmoryStatus, c *grimConn) {
	switch c.DBState {
	case "ready":
		st.DBState = grimDBReady
		st.DBHost, st.DBPort, st.DBName, st.DBUser = c.DBHost, dbPortOf(c.DBPort), c.DBName, c.DBUser
		st.DBWords = fmt.Sprintf("Grimmory's database at %s is read as the read-only user %s. Anything sent back to Grimmory still goes through its API.",
			gdb.Config{Host: c.DBHost, Port: c.DBPort}.Where(), c.DBUser)
		if c.DBWords != "" {
			st.DBWords += " " + c.DBWords
		}
	case "failed":
		st.DBState = grimDBFailed
		st.DBWords = c.DBWords
	default:
		st.DBState = grimDBNotSetUp
		st.DBWords = "Syncs read Grimmory through its API. To read its database instead, which is faster and brings your reading state and notes in one pass, give a database administrator login once: Tippani makes a read-only user of its own with it and does not keep the login."
	}
}

func dbPortOf(p int) int {
	if p == 0 {
		return gdb.DefaultPort
	}
	return p
}

// grimDBFailedWords is what a failed setup says, in the reader's terms. reason is plain words with no secret in them.
func grimDBFailedWords(reason string) string {
	return "The database setup did not work: " + reason + ". Grimmory's API is being used instead. You can try the database setup again whenever you want; it needs the administrator login again."
}

// handleGrimmoryDBSetup makes the read-only user and keeps its login.
func (s *Server) handleGrimmoryDBSetup(w http.ResponseWriter, r *http.Request) {
	var req grimDBRequest
	if !decodeBody(w, r, &req) {
		return
	}
	uid := userID(r)
	c, err := s.grimConnOf(uid)
	switch {
	case err != nil:
		internalError(w, r, "grimmory database setup", err)
		return
	case c == nil:
		writeErr(w, http.StatusConflict, "Connect Grimmory first, then set up its database.")
		return
	}
	req.Host, req.Name, req.AdminUser = strings.TrimSpace(req.Host), strings.TrimSpace(req.Name), strings.TrimSpace(req.AdminUser)
	// A whole address typed as the host (http://192.168.0.75, db:3306/) is read as the host it names: a scheme, a path or a
	// user name is no part of a database host, and a port in it is used only when none was sent.
	host, inPort := cleanDBHost(req.Host)
	req.Host = host
	if req.Port == 0 && inPort > 0 {
		req.Port = inPort
	}
	switch {
	case req.Host == "":
		writeErr(w, http.StatusBadRequest, "Enter the database host, for example mariadb or 192.168.1.20.")
		return
	case req.AdminUser == "":
		writeErr(w, http.StatusBadRequest, "Enter a database administrator login: it is used once to make a read-only user and is not kept.")
		return
	case req.Port < 0 || req.Port > 65535:
		writeErr(w, http.StatusBadRequest, "That is not a port number.")
		return
	}
	if outbound.Off() {
		grimmoryFailure(w, &grimmory.Error{Kind: grimmory.Offline})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	admin := gdb.Admin{Host: req.Host, Port: req.Port, Name: req.Name, User: req.AdminUser, Password: req.AdminPassword}

	prov, err := s.grimProvision(ctx, admin)
	if err != nil {
		s.grimDBFailed(w, r, c, gdb.Words(err), gdb.KindOf(err) != 0)
		return
	}
	// The new user must be able to read what a sync needs, as this reader: that is what "ready" means.
	trial := *c
	trial.DBState, trial.DBHost, trial.DBPort, trial.DBName = "ready", prov.Host, prov.Port, prov.Name
	trial.DBUser, trial.DBPassword = prov.User, prov.Password
	src, closeDB, err := s.grimDBFor(ctx, &trial)
	if err != nil {
		// Do not leave a user behind that cannot be used. The administrator login is still in hand, for this request only.
		reason := gdb.Words(err)
		if derr := s.grimDropUser(ctx, admin, prov.UserHost); derr != nil {
			reason += "; the user Tippani made could not be removed again, so remove " + gdb.ReadOnlyUser + "@" + prov.UserHost + " yourself"
		}
		s.grimDBFailed(w, r, c, reason, gdb.KindOf(err) != 0)
		return
	}
	_ = src
	closeDB()

	// A user Tippani made before for another host is dropped, so only one is ever left.
	if c.DBUser != "" && c.DBUserHost != "" && c.DBUserHost != prov.UserHost && (c.DBHost == prov.Host && dbPortOf(c.DBPort) == dbPortOf(prov.Port)) {
		_ = s.grimDropUser(ctx, admin, c.DBUserHost)
	}
	if _, err := s.Store.DB.Exec(`UPDATE grimmory_connections SET db_state = 'ready', db_words = '', db_host = ?, db_port = ?, db_name = ?,
		db_user = ?, db_user_host = ?, db_password = ? WHERE user_id = ?`,
		prov.Host, dbPortOf(prov.Port), prov.Name, prov.User, prov.UserHost, prov.Password, uid); err != nil {
		internalError(w, r, "grimmory database setup: save", err)
		return
	}
	s.handleGrimmoryStatus(w, r)
}

// grimDBFailed records a failed setup on the connection and answers it plainly. A reader who already has a working login keeps
// it: a retry that did not work must not take away what did.
func (s *Server) grimDBFailed(w http.ResponseWriter, r *http.Request, c *grimConn, reason string, theirs bool) {
	words := grimDBFailedWords(reason)
	var qerr error
	if c.DBState == "ready" {
		_, qerr = s.Store.DB.Exec(`UPDATE grimmory_connections SET db_words = ? WHERE user_id = ?`,
			"A new database setup did not work: "+reason+". The earlier one still works; you can try again whenever you want.", c.UserID)
	} else {
		_, qerr = s.Store.DB.Exec(`UPDATE grimmory_connections SET db_state = 'failed', db_words = ? WHERE user_id = ?`, words, c.UserID)
	}
	if qerr != nil {
		internalError(w, r, "grimmory database setup: record", qerr)
		return
	}
	status := http.StatusBadGateway
	if !theirs {
		status = http.StatusInternalServerError
	}
	writeErr(w, status, words)
}

// handleGrimmoryDBOff stops using the database login, and drops the user if the reader gives the administrator login again.
// With nothing to forget it dismisses a failed setup's message.
func (s *Server) handleGrimmoryDBOff(w http.ResponseWriter, r *http.Request) {
	var req grimDBRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCRUDBody)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	uid := userID(r)
	c, err := s.grimConnOf(uid)
	switch {
	case err != nil:
		internalError(w, r, "grimmory database off", err)
		return
	case c == nil:
		writeErr(w, http.StatusConflict, "Grimmory is not connected.")
		return
	}
	words := ""
	if c.DBUser != "" {
		words = s.dropOrLeave(r.Context(), c, req)
	}
	if _, err := s.Store.DB.Exec(grimForgetDBSQL, uid); err != nil {
		internalError(w, r, "grimmory database off: forget", err)
		return
	}
	s.writeGrimmoryStatusWith(w, r, words)
}

// grimForgetDBSQL clears the stored login and any message about the setup.
const grimForgetDBSQL = `UPDATE grimmory_connections SET db_state = '', db_words = '', db_host = '', db_port = 0, db_name = '',
	db_user = '', db_user_host = '', db_password = '' WHERE user_id = ?`

// dropOrLeave removes the user Tippani made when the administrator login is given again, and otherwise says plainly that it is
// still in the database and how to remove it. It says so too when the drop did not work, since the login is gone by then.
func (s *Server) dropOrLeave(ctx context.Context, c *grimConn, req grimDBRequest) string {
	left := fmt.Sprintf("DROP USER '%s'@'%s';", c.DBUser, c.DBUserHost)
	if strings.TrimSpace(req.AdminUser) == "" {
		return fmt.Sprintf("Tippani no longer uses a database login. The read-only user %s@%s is still in your database; remove it with %s", c.DBUser, c.DBUserHost, left)
	}
	if outbound.Off() {
		return fmt.Sprintf("Offline mode is on, so the database was not reached. The read-only user %s@%s is still in your database; remove it with %s", c.DBUser, c.DBUserHost, left)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	host, port := c.DBHost, c.DBPort
	if h := strings.TrimSpace(req.Host); h != "" {
		host, port = h, req.Port
	}
	admin := gdb.Admin{Host: host, Port: port, Name: c.DBName, User: strings.TrimSpace(req.AdminUser), Password: req.AdminPassword}
	if err := s.grimDropUser(ctx, admin, c.DBUserHost); err != nil {
		return fmt.Sprintf("The read-only user %s@%s could not be removed: %s. It is still in your database; remove it with %s", c.DBUser, c.DBUserHost, gdb.Words(err), left)
	}
	return fmt.Sprintf("The read-only user %s@%s was removed from your database.", c.DBUser, c.DBUserHost)
}

// writeGrimmoryStatusWith answers the status with one sentence on what the request did to the database user.
func (s *Server) writeGrimmoryStatusWith(w http.ResponseWriter, r *http.Request, words string) {
	if words == "" {
		s.handleGrimmoryStatus(w, r)
		return
	}
	rec := &statusCapture{header: http.Header{}}
	s.handleGrimmoryStatus(rec, r)
	var st map[string]any
	if json.Unmarshal(rec.body, &st) != nil {
		s.handleGrimmoryStatus(w, r)
		return
	}
	st["words"] = words
	writeJSON(w, rec.status(), st)
}

// statusCapture takes a handler's JSON answer so one more field can be added to it.
type statusCapture struct {
	header http.Header
	code   int
	body   []byte
}

func (c *statusCapture) Header() http.Header  { return c.header }
func (c *statusCapture) WriteHeader(code int) { c.code = code }
func (c *statusCapture) Write(b []byte) (int, error) {
	c.body = append(c.body, b...)
	return len(b), nil
}
func (c *statusCapture) status() int {
	if c.code == 0 {
		return http.StatusOK
	}
	return c.code
}

// cleanDBHost is the host in what a reader typed for the database's address, and the port written after it, 0 when there is
// none. It drops a scheme, a path, a query and a user name, and reads a bracketed IPv6 address. An address with
// several colons and no brackets is an IPv6 address and is returned as it is.
func cleanDBHost(raw string) (host string, port int) {
	h := strings.TrimSpace(raw)
	if i := strings.Index(h, "://"); i >= 0 {
		h = h[i+3:]
	}
	if i := strings.IndexAny(h, "/?#"); i >= 0 {
		h = h[:i]
	}
	if i := strings.LastIndex(h, "@"); i >= 0 {
		h = h[i+1:]
	}
	if strings.HasPrefix(h, "[") {
		if end := strings.Index(h, "]"); end > 0 {
			rest := h[end+1:]
			h = h[1:end]
			if strings.HasPrefix(rest, ":") {
				port, _ = strconv.Atoi(rest[1:])
			}
			return h, port
		}
	}
	if strings.Count(h, ":") == 1 {
		i := strings.Index(h, ":")
		port, _ = strconv.Atoi(h[i+1:])
		h = h[:i]
	}
	return h, port
}
