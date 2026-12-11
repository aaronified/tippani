// Package grimmory talks to one Grimmory server as one signed-in user: it signs in, keeps the token pair fresh and asks
// for libraries, books and covers. It knows nothing about Tippani's library; internal/httpapi decides what to do with
// what it reads. The decision is ADR-0954 and the first build ADR-0955.
//
// NOTHING HERE HAS RUN AGAINST A REAL GRIMMORY. The routes and book fields come from Grimmory's published API reference,
// which says the API is unstable; the sign-in shapes are a guess and live in shape.go alone. Every reader is forgiving,
// and a shape it cannot read is a BadResponse in plain words rather than a half-filled library.
package grimmory

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"tippani/internal/outbound"
)

// Kind says why a call failed. The words for the reader come from Words.
type Kind int

const (
	// Network: no answer. Offline, a wrong address, or the server is down.
	Network Kind = iota + 1
	// Timeout: no answer in time.
	Timeout
	// Unauthorised: the server refused the credential and a refresh did not help. Sign in again.
	Unauthorised
	// Forbidden: the signed-in user may not do this.
	Forbidden
	// RateLimited: too many attempts.
	RateLimited
	// Server: the server failed.
	Server
	// BadResponse: the server sent something that is not understood.
	BadResponse
	// NotFound: the book or route is not there.
	NotFound
	// Offline: TIPPANI_OFFLINE is on, so nothing left this machine.
	Offline
	// Rejected: the server answered 400 and said why (its validation message), which is shown to the reader as it came.
	Rejected
)

// Error is a failed call to Grimmory.
type Error struct {
	Kind   Kind
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return "grimmory: " + Words(e)
	}
	return "grimmory: " + Words(e) + " (" + e.Detail + ")"
}

// KindOf is the Kind of err, or 0 when err is not one of this package's.
func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return 0
}

// Words is what to tell a reader about err, in plain words.
func Words(err error) string {
	switch KindOf(err) {
	case Network:
		return "Grimmory did not answer. Check the address and that the server is running"
	case Timeout:
		return "Grimmory took too long to answer"
	case Unauthorised:
		return "Grimmory did not accept the sign-in. Tippani signs in to Grimmory with a Grimmory username and password, so an account that only has single sign-on in Grimmory needs a password set in Grimmory's own user settings first. Signing in to Tippani with Authelia does not change that. Connect again with your Grimmory password"
	case Forbidden:
		return "Grimmory says this account may not do that"
	case RateLimited:
		return "Grimmory has refused too many attempts. Wait a few minutes and try once more"
	case Server:
		return "Grimmory failed on its side"
	case BadResponse:
		var e *Error
		if errors.As(err, &e) && e.Detail != "" {
			return "That server did not answer the way Grimmory does: " + e.Detail
		}
		return "That server did not answer the way Grimmory does"
	case NotFound:
		return "Grimmory does not have that"
	case Offline:
		return "This server is switched to offline mode, so it cannot reach Grimmory"
	case Rejected:
		var e *Error
		if errors.As(err, &e) && e.Detail != "" {
			return "Grimmory did not accept that: " + e.Detail
		}
		return "Grimmory did not accept that"
	}
	return "Grimmory could not be reached"
}

// failWith is failFor for a call whose answer body is at hand: a 400 that says why is a Rejected with Grimmory's own words.
func failWith(status int, data []byte) *Error {
	if status == http.StatusBadRequest || status == http.StatusUnprocessableEntity {
		if w := problemWords(data); w != "" {
			return &Error{Kind: Rejected, Detail: w}
		}
	}
	return failFor(status)
}

func failFor(status int) *Error {
	switch {
	case status == http.StatusUnauthorized:
		return &Error{Kind: Unauthorised}
	case status == http.StatusForbidden:
		return &Error{Kind: Forbidden}
	case status == http.StatusNotFound:
		return &Error{Kind: NotFound}
	case status == http.StatusTooManyRequests:
		return &Error{Kind: RateLimited}
	case status >= 500:
		return &Error{Kind: Server}
	case status >= 300 && status < 400:
		return &Error{Kind: BadResponse, Detail: "the server redirected; use the address it redirects to"}
	}
	return &Error{Kind: BadResponse, Detail: "status " + strconv.Itoa(status)}
}

// maxBody caps what is read from Grimmory: a page of books is well under it, and a cover is held to the image limit on
// the storing side.
const maxBody = 32 << 20

// Client is a call to one Grimmory as one user.
type Client struct {
	base string
	http *http.Client

	// OnTokens is called with every new token pair, before the call that needed it goes on, so the caller can keep it. A
	// refresh token may work once (the common design), so a pair that was rotated and not kept signs the reader out. An
	// error from it ends the call.
	OnTokens func(Tokens) error

	mu        sync.Mutex // guards tokens and noPage
	tokens    *Tokens
	noPage    bool
	refreshMu sync.Mutex // one refresh at a time
}

// New makes a client for the server at base (an origin abs.CheckAddress returned), with the tokens it already holds, if
// any. hc is abs.NewHTTPClient() in production: gated by TIPPANI_OFFLINE, never following a redirect.
func New(base string, hc *http.Client, tokens *Tokens) *Client {
	return &Client{base: strings.TrimRight(base, "/"), http: hc, tokens: tokens}
}

// Base is the server address the client calls.
func (c *Client) Base() string { return c.base }

// Tokens is the pair now held.
func (c *Client) Tokens() *Tokens {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tokens == nil {
		return nil
	}
	t := *c.tokens
	return &t
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any, bearer string) (*http.Response, []byte, error) {
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return c.sendURL(ctx, method, u, body, bearer)
}

func (c *Client) sendURL(ctx context.Context, method, u string, body any, bearer string) (*http.Response, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		rd = strings.NewReader(string(b))
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, nil, &Error{Kind: Network, Detail: "bad address"}
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, */*")
	resp, err := c.http.Do(req)
	if err != nil {
		switch {
		case errors.Is(err, outbound.ErrOffline):
			return nil, nil, &Error{Kind: Offline}
		case errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil:
			return nil, nil, &Error{Kind: Timeout}
		case ctx.Err() != nil:
			return nil, nil, ctx.Err()
		}
		var ne interface{ Timeout() bool }
		if errors.As(err, &ne) && ne.Timeout() {
			return nil, nil, &Error{Kind: Timeout}
		}
		// The text of a transport error carries the address, which is not worth keeping in a log line: none of it is.
		return nil, nil, &Error{Kind: Network}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, &Error{Kind: Network, Detail: "the answer was cut short"}
	}
	return resp, data, nil
}

func decode(data []byte) any {
	if len(data) == 0 {
		return nil
	}
	var v any
	if json.Unmarshal(data, &v) != nil {
		return nil
	}
	return v
}

// Check asks whether the address is a Grimmory. GET /api/v1/healthcheck is the one route the README names. An answer of
// 401 or 403 still says something is there that wants a sign-in, which is a Grimmory behind a stricter proxy; a 404 says
// it is some other program.
func (c *Client) Check(ctx context.Context) error {
	resp, data, err := c.send(ctx, "GET", "/api/v1/healthcheck", nil, nil, "")
	if err != nil {
		return err
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		// Grimmory answers 200 with its web page for a route it does not know, so a 200 alone proves nothing.
		if !healthy(decode(data)) {
			return &Error{Kind: BadResponse, Detail: "the health check did not say it is running"}
		}
		return nil
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return nil
	case resp.StatusCode == http.StatusNotFound:
		return &Error{Kind: BadResponse, Detail: "not a Grimmory server"}
	}
	return failFor(resp.StatusCode)
}

func (c *Client) adopt(data []byte, previous *Tokens) (Tokens, error) {
	t, ok := tokensFrom(decode(data), previous)
	if !ok {
		return Tokens{}, &Error{Kind: BadResponse, Detail: "no token in the sign-in answer"}
	}
	// Kept first, then held: memory must never run ahead of what is stored, or a second client built from the stored pair
	// would spend a refresh token that has already been spent. When keeping fails the pair is still held, so this client
	// can finish its call, and the failure is returned.
	var keepErr error
	if c.OnTokens != nil {
		keepErr = c.OnTokens(t)
	}
	c.mu.Lock()
	c.tokens = &t
	c.mu.Unlock()
	if keepErr != nil {
		return Tokens{}, fmt.Errorf("the new sign-in could not be kept: %w", keepErr)
	}
	return t, nil
}

// Login signs in with a username and password. ONE ATTEMPT: nothing here retries and no caller may loop on it, because a
// wrong password repeated is how a reader is locked out.
func (c *Client) Login(ctx context.Context, username, password string) (Tokens, error) {
	resp, data, err := c.send(ctx, "POST", loginPath, nil, loginBody(username, password), "")
	if err != nil {
		return Tokens{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Tokens{}, failWith(resp.StatusCode, data)
	}
	return c.adopt(data, nil)
}

// refresh gets a new pair for the access token that was refused. One at a time: a caller that waited finds the pair
// already new and uses it, because a second refresh with the old token would spend a token that no longer works.
func (c *Client) refresh(ctx context.Context, refused string) (Tokens, error) {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()
	cur := c.Tokens()
	if cur == nil || cur.Refresh == "" {
		return Tokens{}, &Error{Kind: Unauthorised}
	}
	if cur.Access != refused {
		return *cur, nil
	}
	resp, data, err := c.send(ctx, "POST", refreshPath, nil, refreshBody(cur.Refresh), "")
	if err != nil {
		return Tokens{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// The refresh token is spent or revoked: the reader has to sign in again.
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusBadRequest {
			return Tokens{}, &Error{Kind: Unauthorised}
		}
		return Tokens{}, failFor(resp.StatusCode)
	}
	return c.adopt(data, cur)
}

// authed makes a call with the access token and, when it is refused, refreshes once and repeats the call.
func (c *Client) authed(ctx context.Context, method, path string, query url.Values) (any, []byte, *http.Response, error) {
	u := path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return c.authedURL(ctx, method, c.base+u)
}

func (c *Client) authedURL(ctx context.Context, method, u string) (any, []byte, *http.Response, error) {
	return c.authedBody(ctx, method, u, nil)
}

// authedBody is authedURL with a JSON body, for the two writes.
func (c *Client) authedBody(ctx context.Context, method, u string, body any) (any, []byte, *http.Response, error) {
	t := c.Tokens()
	if t == nil {
		return nil, nil, nil, &Error{Kind: Unauthorised}
	}
	resp, data, err := c.sendURL(ctx, method, u, body, t.Access)
	if err != nil {
		return nil, nil, nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		fresh, err := c.refresh(ctx, t.Access)
		if err != nil {
			return nil, nil, nil, err
		}
		if resp, data, err = c.sendURL(ctx, method, u, body, fresh.Access); err != nil {
			return nil, nil, nil, err
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, resp, failFor(resp.StatusCode)
	}
	return decode(data), data, resp, nil
}

// itemsOf finds the list in an answer that may be a bare array or a page object, and the total when it says one.
func itemsOf(j any) (items []any, total int, last bool, ok bool) {
	if l, isList := j.([]any); isList {
		return l, len(l), true, true
	}
	m, isObj := j.(map[string]any)
	if !isObj {
		return nil, 0, false, false
	}
	for _, k := range []string{"content", "items", "results", "books", "data"} {
		if l, isList := m[k].([]any); isList {
			items, ok = l, true
			break
		}
	}
	if !ok {
		return nil, 0, false, false
	}
	total = len(items)
	for _, k := range []string{"totalElements", "total", "totalItems", "count"} {
		if t, has := m[k].(float64); has {
			total = int(t)
			break
		}
	}
	last, _ = m["last"].(bool)
	// Grimmory v3.5.1 puts the paging in a `page` object ({number, size, totalElements, totalPages, cursor}) beside the
	// `content`, not at the top level (read on the owner's server, 9 December 2026).
	if pg, has := m["page"].(map[string]any); has {
		if t, ok := pg["totalElements"].(float64); ok {
			total = int(t)
		}
		if n, ok := pg["number"].(float64); ok {
			if pages, ok := pg["totalPages"].(float64); ok {
				last = int(n)+1 >= int(pages)
			}
		}
	}
	return items, total, last, true
}

// Libraries lists the server's libraries.
func (c *Client) Libraries(ctx context.Context) ([]Library, error) {
	j, _, _, err := c.authed(ctx, "GET", "/api/v1/libraries", nil)
	if err != nil {
		return nil, err
	}
	items, _, _, ok := itemsOf(j)
	if !ok {
		return nil, &Error{Kind: BadResponse, Detail: "no list of libraries"}
	}
	var out []Library
	for _, l := range items {
		m := obj(l)
		if id := trimmed(m["id"]); id != "" {
			out = append(out, Library{ID: id, Name: trimmed(m["name"])})
		}
	}
	return out, nil
}

// Books is one page of the books of every library the account can see. page counts from zero. The paged route
// (/api/v1/books/page) is asked first; a server that has no such route answers 404 or 405, and then the whole list
// (/api/v1/books) is read as one page and the client remembers not to ask again. Which libraries a book belongs to is on
// the book, so the caller picks.
func (c *Client) Books(ctx context.Context, page, size int) (BookPage, error) {
	c.mu.Lock()
	noPage := c.noPage
	c.mu.Unlock()
	if !noPage {
		q := url.Values{"page": {strconv.Itoa(page)}, "size": {strconv.Itoa(size)}}
		j, _, _, err := c.authed(ctx, "GET", "/api/v1/books/page", q)
		switch k := KindOf(err); {
		case err == nil:
			items, total, last, ok := itemsOf(j)
			if !ok {
				return BookPage{}, &Error{Kind: BadResponse, Detail: "no list of books"}
			}
			return pageOf(items, total, last), nil
		case k == NotFound || (k == BadResponse && strings.Contains(err.Error(), "status 405")):
			c.mu.Lock()
			c.noPage = true
			c.mu.Unlock()
		default:
			return BookPage{}, err
		}
	}
	if page > 0 {
		return BookPage{Last: true}, nil
	}
	j, _, _, err := c.authed(ctx, "GET", "/api/v1/books", nil)
	if err != nil {
		return BookPage{}, err
	}
	items, total, _, ok := itemsOf(j)
	if !ok {
		return BookPage{}, &Error{Kind: BadResponse, Detail: "no list of books"}
	}
	return pageOf(items, total, true), nil
}

func pageOf(items []any, total int, last bool) BookPage {
	p := BookPage{Total: total, Last: last}
	for _, it := range items {
		if b := bookFrom(it); b.ID != "" {
			p.Books = append(p.Books, b)
		}
	}
	return p
}

// Book is one book with everything the list may leave out.
func (c *Client) Book(ctx context.Context, id string) (Book, error) {
	j, _, _, err := c.authed(ctx, "GET", "/api/v1/books/"+url.PathEscape(id), nil)
	if err != nil {
		return Book{}, err
	}
	if _, ok := j.(map[string]any); !ok {
		return Book{}, &Error{Kind: BadResponse, Detail: "no book"}
	}
	b := bookFrom(j)
	if b.ID == "" {
		b.ID = id
	}
	return b, nil
}

// coverURL resolves the cover address Grimmory gave against the server's own. An address on another host is refused:
// the call carries the reader's token, and a book's field is not a reason to send it elsewhere.
func (c *Client) coverURL(raw string) (string, bool) {
	if raw == "" {
		return "", false
	}
	base, err := url.Parse(c.base)
	if err != nil {
		return "", false
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	u := base.ResolveReference(ref)
	if u.Host != base.Host || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	return u.String(), true
}

// Cover is a book's cover as bytes, or nil when it has none. The address the book gave is tried first, then the route
// the reference names for it. Cover trouble is not worth failing a sync over, so the caller treats an error as no cover
// this time.
func (c *Client) Cover(ctx context.Context, b Book) ([]byte, error) {
	var tries []string
	if u, ok := c.coverURL(b.ThumbnailURL); ok {
		tries = append(tries, u)
	}
	tries = append(tries, c.base+"/api/v1/media/book/"+url.PathEscape(b.ID)+"/cover")
	var last error
	for _, u := range tries {
		_, data, _, err := c.authedURL(ctx, "GET", u)
		if err == nil && len(data) > 0 {
			return data, nil
		}
		if err != nil && KindOf(err) != NotFound {
			last = err
		}
	}
	return nil, last
}

// AccessToken is a token that works now, for a caller that hands it to a phone so the bytes of a file go from Grimmory to
// the phone and not through this server. A token with more than a minute left is returned as it is; one without is
// renewed by the cheapest call there is, which is the only way a refresh happens here. exp is zero when the token carries
// no time. The token is a credential: never log it.
func (c *Client) AccessToken(ctx context.Context) (string, time.Time, error) {
	if t := c.Tokens(); t != nil {
		if exp := jwtExpiry(t.Access); !exp.IsZero() && time.Until(exp) > time.Minute {
			return t.Access, exp, nil
		}
	}
	if _, err := c.Libraries(ctx); err != nil {
		return "", time.Time{}, err
	}
	t := c.Tokens()
	if t == nil || t.Access == "" {
		return "", time.Time{}, &Error{Kind: Unauthorised}
	}
	return t.Access, jwtExpiry(t.Access), nil
}

// jwtExpiry reads the `exp` claim of a JWT without checking it, or the zero time when there is none to read.
func jwtExpiry(tok string) time.Time {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil || claims.Exp <= 0 {
		return time.Time{}
	}
	return time.Unix(int64(claims.Exp), 0)
}
