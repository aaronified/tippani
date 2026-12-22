package httpapi

// THE KOSYNC DOOR (ADR-0975). Readest, and any other app that syncs a place with "KOReader Sync", talks the kosync
// protocol: PUT /syncs/progress, GET /syncs/progress/{document}, GET /users/auth. Tippani answers it under /api/kosync/,
// so the address a reader types into Readest is the server's followed by /api/kosync. It is a second door onto the one
// place a book has (koreader_progress, written by koWriteProgress): a place saved from Readest is the place the plugin
// is offered, and the reverse. KOReader's own sync plugin is not served: it signs with an unsalted MD5 of a password,
// which cannot be matched to a credential kept only as a hash.
//
// THE CREDENTIAL IS A KOREADER-SCOPE DEVICE CREDENTIAL given as the password of HTTP basic auth, the username ignored,
// exactly as the OPDS catalogue takes it (ADR-0973). A client that sends the protocol's own X-Auth-User/X-Auth-Key
// first is answered 401, and Readest then retries with basic auth, which is the path that works. No WWW-Authenticate
// is sent: a client that is not a browser needs none, and a browser's dialog is worse than a failure message.

import (
	"database/sql"
	"net/http"
	"strings"
	"time"
)

const koSyncMaxField = 80 // a device's name and id, as a client sends them

// requireKOSync admits a KOReader-scope credential given as a basic-auth password.
func (s *Server) requireKOSync(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, token, ok := r.BasicAuth()
		var r2 *http.Request
		status := http.StatusUnauthorized
		if ok && token != "" {
			r2, status = s.koAdmit(r, token)
		}
		if status != 0 {
			writeJSON(w, status, map[string]string{"message": http.StatusText(status)})
			return
		}
		next(w, r2)
	})
}

// handleKOSyncAuth: GET /kosync/users/auth. What a client asks to know its credential works.
func (s *Server) handleKOSyncAuth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"authorized": "OK"})
}

// handleKOSyncCreate: POST /kosync/users/create. A client that is refused tries to register; Tippani's accounts are
// made in Tippani, and 402 is what the protocol says for "not allowed", which Readest shows as invalid credentials.
func (s *Server) handleKOSyncCreate(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusPaymentRequired, map[string]string{"message": "Accounts are made in Tippani, and the password is a KOReader credential made there"})
}

type koSyncPlace struct {
	Document   string  `json:"document"`
	Progress   string  `json:"progress"`
	Percentage float64 `json:"percentage"`
	Device     string  `json:"device"`
	DeviceID   string  `json:"device_id"`
}

// handleKOSyncPut: PUT /kosync/syncs/progress. Saved the way the plugin's is, by this server's clock.
func (s *Server) handleKOSyncPut(w http.ResponseWriter, r *http.Request) {
	var req koSyncPlace
	if !decodeBody(w, r, &req) {
		return
	}
	doc := strings.ToLower(req.Document)
	if !koDoc.MatchString(doc) {
		writeErr(w, http.StatusBadRequest, "not a document id (32 hex characters)")
		return
	}
	if len(req.Progress) > koMaxPosition {
		writeErr(w, http.StatusBadRequest, "position too long")
		return
	}
	// A client rounds, and a book read to its last page can come out a hair over 1: kept, not refused.
	pct := min(max(req.Percentage, 0), 1)
	device, _ := trimCap(strings.TrimSpace(req.Device), koSyncMaxField)
	deviceID, _ := trimCap(strings.TrimSpace(req.DeviceID), koSyncMaxField)
	out, err := s.koWriteProgress(r, doc, req.Progress, pct, device, deviceID)
	if err != nil {
		internalError(w, r, "kosync progress write", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"document": doc, "timestamp": koUnix(out.UpdatedAt)})
}

// handleKOSyncGet: GET /kosync/syncs/progress/{doc}. A book with no place is `200 {}`, as the protocol's own server answers.
func (s *Server) handleKOSyncGet(w http.ResponseWriter, r *http.Request) {
	doc := strings.ToLower(r.PathValue("doc"))
	if !koDoc.MatchString(doc) {
		writeErr(w, http.StatusBadRequest, "not a document id (32 hex characters)")
		return
	}
	var p koSyncPlace
	var at string
	err := s.Store.DB.QueryRow(`
		SELECT position, percentage, device_name, device_id, updated_at FROM koreader_progress WHERE user_id = ? AND doc = ?`,
		userID(r), doc).Scan(&p.Progress, &p.Percentage, &p.Device, &p.DeviceID, &at)
	switch {
	case err == sql.ErrNoRows:
		writeJSON(w, http.StatusOK, map[string]any{})
	case err != nil:
		internalError(w, r, "kosync progress read", err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"document": doc, "progress": p.Progress, "percentage": p.Percentage,
			"device": p.Device, "device_id": p.DeviceID, "timestamp": koUnix(at),
		})
	}
}

// koUnix is a stored `YYYY-MM-DD HH:MM:SS` (UTC) as the seconds since 1970 the protocol carries; 0 for one that is not.
func koUnix(stamp string) int64 {
	t, err := time.Parse("2006-01-02 15:04:05", stamp)
	if err != nil {
		return 0
	}
	return t.Unix()
}
