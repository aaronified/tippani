package abs

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"

	"tippani/internal/outbound"
)

// AllowPlainHTTPEnv, set to 1, lets a reader connect to an ABS over plain http at an address that is not on a private
// network. Off by default: a password and a token would cross the open internet in the clear.
const AllowPlainHTTPEnv = "TIPPANI_ABS_ALLOW_HTTP"

var (
	// ErrBadAddress is an address that cannot be a server.
	ErrBadAddress = errors.New("that is not a server address")
	// ErrCleartext is plain http to a host outside a private network.
	ErrCleartext = errors.New("that address is plain http and not on a private network, so a password would cross the internet unprotected; use https")
)

// NormaliseAddress turns what a reader typed into the origin the server keeps: a bare host or host:port takes
// https, the path is kept only when ABS is mounted under one, and a trailing slash or /api is dropped.
func NormaliseAddress(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", ErrBadAddress
	}
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	u, err := url.Parse(text)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "", ErrBadAddress
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", ErrBadAddress
	}
	// Anything that is not an origin and a path is refused rather than carried into every request.
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", ErrBadAddress
	}
	path := strings.TrimRight(u.Path, "/")
	path = strings.TrimSuffix(path, "/api")
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: path}).String(), nil
}

// CheckAddress is NormaliseAddress plus the plain-http rule: plain http is accepted only for a host that is this
// machine or on a private network, unless allowPlain says otherwise.
func CheckAddress(raw string, allowPlain bool) (string, error) {
	addr, err := NormaliseAddress(raw)
	if err != nil {
		return "", err
	}
	u, _ := url.Parse(addr)
	if u.Scheme == "http" && !allowPlain && !IsPrivateHost(u.Hostname()) {
		return "", ErrCleartext
	}
	return addr, nil
}

// AllowPlainHTTP reads the switch.
func AllowPlainHTTP() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(AllowPlainHTTPEnv))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// IsPrivateHost is true for this device and for private network addresses, including the tailnet range, which is
// private to the tailnet. A name ending .local, .lan or .home.arpa counts: it is a home network's own.
func IsPrivateHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") ||
		strings.HasSuffix(h, ".lan") || strings.HasSuffix(h, ".home.arpa") {
		return true
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return true
	}
	return false
}

// refuseAddr runs on the address actually dialled, after DNS: a name that resolves to a link-local or unspecified
// address (the cloud metadata address among them) is refused whatever it was called. Loopback and private addresses
// are allowed, because a self-hosted ABS is usually on the same network as this server.
func refuseAddr(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("unexpected dial address %q", address)
	}
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return fmt.Errorf("refusing to connect to %s", ip)
	}
	return nil
}

// NewHTTPClient is the one outbound client of this package: gated by TIPPANI_OFFLINE, never following a redirect
// (a redirect is how a request ends up somewhere the reader did not name), and refusing link-local addresses.
func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: outbound.Transport(&http.Transport{
			DialContext:           (&net.Dialer{Timeout: 10 * time.Second, Control: refuseAddr}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 25 * time.Second,
		}),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
