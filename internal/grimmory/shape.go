package grimmory

import "strings"

// THE ONE PLACE THAT GUESSES. Grimmory's published API reference lists the sign-in routes but not what they send and
// answer, so everything here is the most likely shape, written down once and read forgivingly. The sign-in and refresh
// ANSWERS have NOT been checked against a real server (ADR-0955). Two things were, on the owner's own Grimmory v3.5.1 on
// 9 December 2026: the login route takes the fields `username` and `password` (a blank one is a 400 in the shape
// problemWords reads), and `GET /api/v1/healthcheck` answers 200 without a sign-in (the shape healthy reads). When the
// owner's server says otherwise about the rest, this file is what changes; nothing else in the package or the server
// knows the field names.
//
//	POST /api/v1/auth/login    {"username": "...", "password": "..."}   -> {"accessToken": "...", "refreshToken": "..."}
//	POST /api/v1/auth/refresh  {"refreshToken": "..."}                  -> {"accessToken": "...", "refreshToken": "..."}
//
// The answer is read from the top of the object, or from one level down under `data`, `user` or `tokens`, and each
// token under any of its usual names, so a server that wraps its answer or spells a field another way still signs in.

const (
	loginPath   = "/api/v1/auth/login"
	refreshPath = "/api/v1/auth/refresh"
)

// loginBody is what to send to sign in.
func loginBody(username, password string) map[string]string {
	return map[string]string{"username": username, "password": password}
}

// refreshBody is what to send to trade a refresh token for a new pair.
func refreshBody(refresh string) map[string]string {
	return map[string]string{"refreshToken": refresh}
}

var (
	accessNames  = []string{"accessToken", "access_token", "token", "jwt", "jwtToken"}
	refreshNames = []string{"refreshToken", "refresh_token"}
	wrapperNames = []string{"data", "user", "tokens", "result"}
)

func firstString(m map[string]any, names []string) string {
	for _, n := range names {
		if s := str(m[n]); s != "" {
			return s
		}
	}
	return ""
}

// tokensFrom reads a login or refresh answer. A refresh answer that carries no new refresh token keeps the one that
// was used, as the Audiobookshelf client does.
func tokensFrom(j any, previous *Tokens) (Tokens, bool) {
	root := obj(j)
	level := []map[string]any{root}
	for _, w := range wrapperNames {
		if m, ok := root[w].(map[string]any); ok {
			level = append(level, m)
		}
	}
	var t Tokens
	for _, m := range level {
		if t.Access == "" {
			t.Access = firstString(m, accessNames)
		}
		if t.Refresh == "" {
			t.Refresh = firstString(m, refreshNames)
		}
		if t.Username == "" {
			t.Username = str(m["username"])
		}
	}
	if t.Access == "" {
		return Tokens{}, false
	}
	if previous != nil {
		if t.Refresh == "" {
			t.Refresh = previous.Refresh
		}
		if t.Username == "" {
			t.Username = previous.Username
		}
	}
	return t, true
}

// healthy says whether a health check answer is a Grimmory's. A real one (v3.5.1) is
//
//	{"data":{"status":"UP","message":"Application is running smoothly.","version":"v3.5.1"},"message":"Pong","status":200}
//
// and the answer is read from the top or from under `data`: a status of "UP", or a top status of 200. A server that
// answers 200 with a web page (Grimmory itself does for a route it does not know) is not a Grimmory's health check.
func healthy(j any) bool {
	root := obj(j)
	if len(root) == 0 {
		return false
	}
	if strings.EqualFold(str(root["status"]), "UP") {
		return true
	}
	if n, ok := root["status"].(float64); ok && n == 200 {
		return true
	}
	return strings.EqualFold(str(obj(root["data"])["status"]), "UP")
}

// problemWords reads what Grimmory says went wrong in an answer that is not a success, as its validation errors come:
//
//	{"details":["username: Username must not be blank","password: Password must not be blank"],"message":"Validation error","status":400,...}
//
// It returns "" when the answer says nothing of the kind, so the caller falls back to the status alone. Never longer than
// 300 characters, because it is shown to the reader.
func problemWords(data []byte) string {
	root := obj(decode(data))
	msg := strings.TrimSpace(str(root["message"]))
	if msg == "" {
		return ""
	}
	if list, ok := root["details"].([]any); ok {
		var parts []string
		for _, d := range list {
			if s := strings.TrimSpace(str(d)); s != "" {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 {
			msg += ": " + strings.Join(parts, "; ")
		}
	}
	if r := []rune(msg); len(r) > 300 {
		msg = string(r[:300]) + "…"
	}
	return msg
}
