package grimmory

// THE ONE PLACE THAT GUESSES. Grimmory's published API reference lists the sign-in routes but not what they send and
// answer, so everything here is the most likely shape, written down once and read forgivingly. It has NOT been checked
// against a real server (ADR-0955). When the owner's server says otherwise, this file is what changes; nothing else in
// the package or the server knows the field names.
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
