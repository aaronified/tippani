package httpapi

// The gateway to the reader's Audiobookshelf (ADR-0938). The phone sends the calls it used to send to ABS, here instead:
//
//	ANY  /api/integrations/abs/api/{path...}  one allowed ABS call, made as the reader, answered as ABS answered it
//	GET  /api/integrations/abs/token          {address, access_token, expires_at}: a short-lived token for the bytes
//
// The calls that carry the audio, the downloads and the covers are not on the list and never will be: those go from the
// phone to ABS with the token, so that a Tippani outage never stops a book that is playing and the server never carries
// them. The list is what the phone needs to browse, start and close a playback session, keep a bookmark and move its
// progress. It is an allowlist because the reader's ABS account may be an admin account, and nothing the phone is meant to do
// needs ABS's users, libraries, backups or settings.
//
// A failure answers {error} in plain words, as every route does, and an ABS 401 is never passed on as a 401 (see abs_handlers.go).

import (
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"tippani/internal/abs"
)

const absGatewayBody = 1 << 20

// absID is one path segment that names something on ABS: an id, or a number of seconds for a bookmark.
const absID = `[A-Za-z0-9_\-.:]+`

type absRoute struct {
	method string
	re     *regexp.Regexp
}

func absAllow(method, pattern string) absRoute {
	return absRoute{method, regexp.MustCompile(`^` + strings.ReplaceAll(pattern, "{id}", absID) + `$`)}
}

// absAllowed is every ABS call the phone may make through the server. The path is relative to ABS's /api.
var absAllowed = []absRoute{
	// Browse.
	absAllow("GET", `libraries`),
	absAllow("GET", `libraries/{id}`),
	absAllow("GET", `libraries/{id}/(items|series|authors|collections|personalized|search|filterdata|stats)`),
	absAllow("GET", `items/{id}`),
	absAllow("GET", `authors/{id}`),
	absAllow("GET", `series/{id}`),
	absAllow("GET", `collections/{id}`),
	absAllow("GET", `me`),
	absAllow("GET", `me/(items-in-progress|listening-stats|listening-sessions)`),
	// Playback sessions: start one, keep it, close it, and hand in what was heard offline.
	absAllow("POST", `items/{id}/play`),
	absAllow("POST", `session/{id}/(sync|close)`),
	absAllow("POST", `session/local`),
	absAllow("POST", `session/local-all`),
	// Progress.
	absAllow("PATCH", `me/progress/{id}`),
	absAllow("DELETE", `me/progress/{id}`),
	absAllow("GET", `me/progress/{id}/remove-from-continue-listening`),
	// Bookmarks.
	absAllow("POST", `me/item/{id}/bookmark`),
	absAllow("PATCH", `me/item/{id}/bookmark`),
	absAllow("DELETE", `me/item/{id}/bookmark/{id}`),
}

// absCallAllowed says whether a call is on the list. A path with a dot-dot, a doubled slash or anything but plain
// characters is not.
func absCallAllowed(method, path string) bool {
	if path == "" || strings.Contains(path, "..") || strings.Contains(path, "//") {
		return false
	}
	for _, rt := range absAllowed {
		if rt.method == method && rt.re.MatchString(path) {
			return true
		}
	}
	return false
}

// handleABSGateway passes one allowed call to ABS.
func (s *Server) handleABSGateway(w http.ResponseWriter, r *http.Request) {
	path := r.PathValue("path")
	if !absCallAllowed(r.Method, path) {
		writeErr(w, http.StatusNotFound, "That Audiobookshelf call is not available through the server.")
		return
	}
	c, cl, ok := s.absLive(w, r)
	if !ok {
		return
	}
	var body []byte
	if r.Body != nil && r.Method != http.MethodGet {
		var err error
		body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, absGatewayBody))
		if err != nil {
			writeErr(w, http.StatusRequestEntityTooLarge, "That request is too big.")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	got, err := cl.Relay(ctx, r.Method, "/api/"+path, r.URL.RawQuery, body, r.Header.Get("Content-Type"))
	if err != nil {
		if abs.KindOf(err) == abs.Unauthorised {
			s.absNeedsLogin(c.UserID)
			writeErr(w, http.StatusConflict, abs.Words(err))
			return
		}
		absFailure(w, err)
		return
	}
	if got.Status < 200 || got.Status >= 300 {
		status := got.Status
		if status == http.StatusUnauthorized || status >= 500 {
			status = http.StatusBadGateway
		}
		writeErr(w, status, abs.Words(abs.FailFor(got.Status)))
		return
	}
	if got.ContentType != "" {
		w.Header().Set("Content-Type", got.ContentType)
	}
	w.WriteHeader(got.Status)
	_, _ = w.Write(got.Body)
}

// handleABSToken hands the phone what it needs to fetch audio, downloads and covers straight from ABS: the address and
// an access token with time left. Never the refresh token: the server alone keeps and rotates that.
func (s *Server) handleABSToken(w http.ResponseWriter, r *http.Request) {
	c, cl, ok := s.absLive(w, r)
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
		if abs.KindOf(err) == abs.Unauthorised {
			s.absNeedsLogin(c.UserID)
			writeErr(w, http.StatusConflict, abs.Words(err))
			return
		}
		absFailure(w, err)
		return
	}
	out := map[string]any{"address": c.Address, "access_token": tok}
	if !exp.IsZero() {
		out["expires_at"] = exp.UTC().Format(time.RFC3339)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}
