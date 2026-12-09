package httpapi

// SIGN-IN BY THE REVERSE PROXY (forward-auth, ADR-0965). Anyone who fronts Tippani with Authelia, Authentik or Tinyauth
// already signs in at the proxy, and the proxy tells the service behind it who that was in a request header (Authelia's is
// Remote-User). With this switched on, a request carrying that header, from the proxy and from nowhere else, signs the
// reader in as the Tippani account of that name, with the same session cookie a password sign-in gives. Single sign-on
// (OIDC, oidc_handlers.go) is the other way in with the same providers and stays; so does the password.
//
// OFF UNLESS ALL THREE ARE SET, and that is the whole safety of it. A header is only a claim; anything that can reach the
// port directly can type one. So it is trusted only from an address the operator listed:
//
//	TIPPANI_FORWARD_AUTH_USER_HEADER   the header that names the reader (Remote-User). Empty is off.
//	TIPPANI_TRUSTED_PROXY=1            the operator says a proxy fronts this server (the rate limiter's rule too).
//	TIPPANI_FORWARD_AUTH_PROXIES       the proxy's address or addresses, comma separated, IPs or CIDRs.
//	TIPPANI_FORWARD_AUTH_CREATE=1      optional: make an account for a name Tippani does not know. Off by default.
//
// Set the header without the other two and it is refused, with one line in the log, not half-trusted.
//
// THE PEER IS THE SOCKET'S, NOT X-Forwarded-For. The list is checked against the address the connection came from
// (r.RemoteAddr). X-Forwarded-For is a header and is client-forgeable; it names the browser behind the proxy, which is the
// rate limiter's business (clientIP) and not an authority for who may speak for the proxy.
//
// THE HEADER IS STRIPPED FROM EVERY REQUEST, trusted or not, before any handler sees it, so no route can read a value this
// file did not vouch for. A request carrying a device token (Authorization: Bearer) is not touched: the phone and KOReader
// have no browser to sign in with, and their token is what identifies them.
//
// IT NEVER MAKES AN ADMIN BY HEADER. A name that matches an existing account signs in as that account, whatever it is. A
// name that matches none is refused with words, unless the create flag is on, and then the account is made the way single
// sign-on makes one (createUnknownPasswordAccount): a password nobody knows, a reader, and the admin only if the users table
// was empty, the rule onboarding follows. So an empty server whose proxy is misconfigured can hand its admin to the first
// visitor: that is why the create flag is its own switch and is off.
//
// IT CANNOT SIGN YOU OUT. Tippani ends its own session, and the next request signs the reader straight back in because the
// proxy still vouches for them. So the Log out button gives way to words saying where to sign out (the proxy), the same
// answer /auth/logout gives a client that calls it anyway.
//
// NOTHING THE HEADER HOLDS IS LOGGED. It is a name, and names of readers are not for the system log; a failure says which
// thing was wrong and not who.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"tippani/internal/auth"
	"tippani/internal/olog"
)

// ForwardAuth is the operator's forward-auth setting; nil on a Server means it is off.
type ForwardAuth struct {
	// UserHeader is the header that names the reader, in its canonical form.
	UserHeader string
	// Proxies are the addresses the header is trusted from.
	Proxies []netip.Prefix
	// Create makes an account for a name Tippani has none for.
	Create bool
}

// ParseForwardAuth reads the setting. An empty header is off (nil, nil). A header set without what makes it safe is an error
// with words for the log, and the caller leaves forward-auth off.
func ParseForwardAuth(userHeader, proxies string, create, trustedProxy bool) (*ForwardAuth, error) {
	userHeader = strings.TrimSpace(userHeader)
	if userHeader == "" {
		return nil, nil
	}
	if !validHeaderName(userHeader) {
		return nil, errors.New("TIPPANI_FORWARD_AUTH_USER_HEADER is not a header name")
	}
	if !trustedProxy {
		return nil, errors.New("TIPPANI_FORWARD_AUTH_USER_HEADER needs TIPPANI_TRUSTED_PROXY=1: a header is trusted only behind a proxy you run")
	}
	var list []netip.Prefix
	for _, f := range strings.Split(proxies, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if strings.Contains(f, "/") {
			p, err := netip.ParsePrefix(f)
			if err != nil {
				return nil, fmt.Errorf("TIPPANI_FORWARD_AUTH_PROXIES has an entry that is not an address or a range: %q", f)
			}
			list = append(list, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(f)
		if err != nil {
			return nil, fmt.Errorf("TIPPANI_FORWARD_AUTH_PROXIES has an entry that is not an address or a range: %q", f)
		}
		a = a.Unmap()
		list = append(list, netip.PrefixFrom(a, a.BitLen()))
	}
	if len(list) == 0 {
		return nil, errors.New("TIPPANI_FORWARD_AUTH_USER_HEADER needs TIPPANI_FORWARD_AUTH_PROXIES, the address of your proxy: a header can be forged by anything that reaches the port")
	}
	return &ForwardAuth{UserHeader: http.CanonicalHeaderKey(userHeader), Proxies: list, Create: create}, nil
}

// validHeaderName says s is a plain HTTP header name (a token).
func validHeaderName(s string) bool {
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// fromProxy says the connection came from an address on the list. The socket's address, never X-Forwarded-For.
func (f *ForwardAuth) fromProxy(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range f.Proxies {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// What the proxy's header did to this request, for the two routes that say so.
const (
	fwdSignedIn = "signed_in" // the reader is signed in by the proxy
	fwdUnknown  = "unknown"   // the proxy named a reader Tippani has no account for (and may not make one)
	fwdLimited  = "limited"   // too many sign-ins from one address
)

type fwdKey struct{}

// fwdState is what the middleware leaves on the request's context.
type fwdState struct {
	State string
	User  string // the name as the proxy gave it, cleaned; shown only to the reader it names
}

func fwdOf(r *http.Request) (fwdState, bool) {
	v, ok := r.Context().Value(fwdKey{}).(fwdState)
	return v, ok
}

func withFwd(r *http.Request, st fwdState) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), fwdKey{}, st))
}

// signedInByProxyWords is what the Log out button and /auth/logout say when the proxy is what signed the reader in.
const signedInByProxyWords = "You are signed in by your sign-in proxy, so Tippani cannot sign you out: it would sign you straight back in. Sign out of the proxy (Authelia, Authentik or whichever it is) instead."

// forwardAuth wraps the whole server. See the file's comment for what it does and does not trust.
func (s *Server) forwardAuth(next http.Handler) http.Handler {
	fa := s.FwdAuth
	if fa == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(r.Header.Get(fa.UserHeader))
		// Stripped from every request, trusted or not: no handler may read a value this function did not vouch for.
		r.Header.Del(fa.UserHeader)
		if raw == "" || !fa.fromProxy(r) {
			next.ServeHTTP(w, r)
			return
		}
		// A device token is its own identity; the proxy's header does not override or add to it.
		if _, bearer := bearerToken(r); bearer {
			next.ServeHTTP(w, r)
			return
		}
		name, ok := normalizeUsername(raw)
		if !ok {
			olog.Warnf(olog.CodeForwardAuth, "[forward-auth] the proxy sent a name that is not a valid account name; nobody was signed in")
			next.ServeHTTP(w, r)
			return
		}
		// Already signed in as the reader the proxy names: nothing to do, and no new session for every request.
		if c, err := r.Cookie(sessionCookie); err == nil {
			if _, uname, _, err := s.Sessions.Validate(c.Value); err == nil && strings.EqualFold(uname, name) {
				next.ServeHTTP(w, withFwd(r, fwdState{State: fwdSignedIn, User: uname}))
				return
			}
		}
		// A sign-in is the proxy's word turned into a session: the login limiter counts it, so a loop cannot mint sessions.
		if !s.loginLimiter.Allow(s.clientIP(r) + "|fwd") {
			next.ServeHTTP(w, withFwd(r, fwdState{State: fwdLimited, User: name}))
			return
		}
		id, uname, err := s.forwardAuthAccount(name, fa.Create)
		switch {
		case errors.Is(err, errForwardAuthNoAccount):
			olog.Warnf(olog.CodeForwardAuth, "[forward-auth] the proxy named a reader Tippani has no account for, and TIPPANI_FORWARD_AUTH_CREATE is off; nobody was signed in")
			next.ServeHTTP(w, withFwd(r, fwdState{State: fwdUnknown, User: name}))
			return
		case err != nil:
			olog.Errorf(olog.CodeForwardAuth, "[forward-auth] could not look up the reader the proxy named: %v", err)
			next.ServeHTTP(w, r)
			return
		}
		if old, err := r.Cookie(sessionCookie); err == nil && old.Value != "" {
			_ = s.Sessions.Delete(old.Value)
		}
		token, err := s.Sessions.Create(id)
		if err != nil {
			olog.Errorf(olog.CodeForwardAuth, "[forward-auth] could not start a session: %v", err)
			next.ServeHTTP(w, r)
			return
		}
		http.SetCookie(w, s.sessionCookie(token, int(auth.SessionLifetime.Seconds())))
		// The handlers below read the request's own cookie, so the new session has to be in it too.
		cookies := r.Cookies()
		r.Header.Del("Cookie")
		for _, c := range cookies {
			if c.Name != sessionCookie {
				r.AddCookie(c)
			}
		}
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		next.ServeHTTP(w, withFwd(r, fwdState{State: fwdSignedIn, User: uname}))
	})
}

var errForwardAuthNoAccount = errors.New("no account for the name the proxy sent")

// forwardAuthAccount finds the account a name belongs to, ignoring case, or makes one when that is switched on.
func (s *Server) forwardAuthAccount(name string, create bool) (int64, string, error) {
	var id int64
	var uname string
	err := s.Store.DB.QueryRow(`SELECT id, username FROM users WHERE username = ? COLLATE NOCASE ORDER BY username = ? DESC LIMIT 1`,
		name, name).Scan(&id, &uname)
	if err == nil {
		return id, uname, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", err
	}
	if !create {
		return 0, "", errForwardAuthNoAccount
	}
	return s.createUnknownPasswordAccount(name, nil)
}

// forwardAuthStatus is what /auth/status and /auth/me say about it, or nil when it is off.
func (s *Server) forwardAuthStatus(r *http.Request) any {
	if s.FwdAuth == nil {
		return nil
	}
	out := map[string]any{"enabled": true}
	if st, ok := fwdOf(r); ok {
		out["state"] = st.State
		out["user"] = st.User
		switch st.State {
		case fwdUnknown:
			out["words"] = "Your sign-in proxy signed you in as " + st.User + ", but Tippani has no account with that name. Ask an admin to add one, or sign in here with a password."
		case fwdLimited:
			out["words"] = "Too many sign-ins from this address in a minute. Wait a moment and reload."
		}
	}
	return out
}
