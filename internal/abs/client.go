// Package abs talks to one Audiobookshelf server as one signed-in user: it signs in, keeps the token pair fresh and
// asks for libraries, items and progress. It knows nothing about Tippani's library; internal/httpapi decides what to do
// with what it reads.
//
// Things the code relies on, measured on ABS 2.37.2 by the Android app (lib/listen/abs/README.md there): many writes
// answer a bare OK that is not JSON; refresh tokens rotate, so one refresh at a time and the new pair is kept before
// the next call; failed logins share one bucket for every client, so a login is never retried.
package abs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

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
	// RateLimited: too many sign-in attempts. ABS counts failed logins in one bucket, so wait.
	RateLimited
	// Server: the server failed.
	Server
	// BadResponse: the server sent something that is not understood.
	BadResponse
	// NotFound: the item or route is not there.
	NotFound
	// Offline: TIPPANI_OFFLINE is on, so nothing left this machine.
	Offline
)

// Error is a failed call to ABS.
type Error struct {
	Kind   Kind
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return "audiobookshelf: " + Words(e)
	}
	return "audiobookshelf: " + Words(e) + " (" + e.Detail + ")"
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
		return "Audiobookshelf did not answer. Check the address and that the server is running"
	case Timeout:
		return "Audiobookshelf took too long to answer"
	case Unauthorised:
		return "Audiobookshelf did not accept the sign-in. Tippani signs in to Audiobookshelf with an Audiobookshelf username and password, so an account that only has single sign-on there needs a password set in Audiobookshelf first. Signing in to Tippani with Authelia does not change that. Connect again with your Audiobookshelf password"
	case Forbidden:
		return "Audiobookshelf says this account may not do that"
	case RateLimited:
		return "Audiobookshelf has refused too many sign-in attempts. Wait a few minutes and try once more"
	case Server:
		return "Audiobookshelf failed on its side"
	case BadResponse:
		return "That server did not answer the way Audiobookshelf does"
	case NotFound:
		return "Audiobookshelf does not have that"
	case Offline:
		return "This server is switched to offline mode, so it cannot reach Audiobookshelf"
	}
	return "Audiobookshelf could not be reached"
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

// maxBody caps what is read from ABS: a library page of minified items is well under it, and a cover is held to the
// image limit on the storing side.
const maxBody = 16 << 20

// Client is a call to one ABS as one user.
type Client struct {
	base string
	http *http.Client

	// OnTokens is called with every new token pair, before the call that needed it goes on, so the caller can keep it.
	// ABS refresh tokens work once: a pair that was rotated and not kept signs the reader out. An error from it ends
	// the call.
	OnTokens func(Tokens) error

	mu        sync.Mutex // guards tokens
	tokens    *Tokens
	refreshMu sync.Mutex // one refresh at a time
}

// New makes a client for the server at base (an origin CheckAddress returned), with the tokens it already holds, if
// any. hc is NewHTTPClient() in production.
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

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any, header http.Header, bearer string) (*http.Response, []byte, error) {
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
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
	for k, v := range header {
		req.Header[k] = v
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(ctx, req)
}

// do sends a built request and reads the answer, capped, with every failure put in the words of a Kind.
func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, []byte, error) {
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

// decode reads a body as JSON. ABS answers many writes with a bare OK, so a body that is not JSON is nil here, and a
// caller that needs an object says so with a type check.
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

// Status asks what the server is. It needs no credential, so it is also the check of an address.
func (c *Client) Status(ctx context.Context) (Status, error) {
	resp, data, err := c.send(ctx, "GET", "/status", nil, nil, nil, "")
	if err != nil {
		return Status{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Status{}, failFor(resp.StatusCode)
	}
	m, ok := decode(data).(map[string]any)
	if !ok || str(m["app"]) != "audiobookshelf" {
		return Status{}, &Error{Kind: BadResponse, Detail: "not an Audiobookshelf server"}
	}
	st := Status{Version: str(m["serverVersion"])}
	for _, a := range list(m["authMethods"]) {
		st.AuthMethods = append(st.AuthMethods, str(a))
	}
	return st, nil
}

func (c *Client) adopt(data []byte, previous *Tokens) (Tokens, error) {
	t, ok := tokensFrom(decode(data), previous)
	if !ok {
		return Tokens{}, &Error{Kind: BadResponse, Detail: "no token in the answer"}
	}
	// Kept first, then held: memory must never run ahead of what is stored, or a second client built from the stored
	// pair would spend a refresh token that has already been spent. When keeping fails the pair is still held, so
	// this client can finish its call, and the failure is returned.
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

// Login signs in with a username and password. ONE ATTEMPT: ABS limits failed logins to a handful per ten minutes for
// everyone, so nothing here retries and no caller may loop on it.
func (c *Client) Login(ctx context.Context, username, password string) (Tokens, error) {
	resp, data, err := c.send(ctx, "POST", "/login", nil,
		map[string]string{"username": username, "password": password},
		http.Header{"X-Return-Tokens": {"true"}}, "")
	if err != nil {
		return Tokens{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Tokens{}, failFor(resp.StatusCode)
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
	resp, data, err := c.send(ctx, "POST", "/auth/refresh", nil, nil, http.Header{"X-Refresh-Token": {cur.Refresh}}, "")
	if err != nil {
		return Tokens{}, err
	}
	if resp.StatusCode != http.StatusOK {
		// The refresh token is spent or revoked: the reader has to sign in again.
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return Tokens{}, &Error{Kind: Unauthorised}
		}
		return Tokens{}, failFor(resp.StatusCode)
	}
	return c.adopt(data, cur)
}

// authed makes a call with the access token and, when it is refused, refreshes once and repeats the call.
func (c *Client) authed(ctx context.Context, method, path string, query url.Values, body any) (any, []byte, error) {
	t := c.Tokens()
	if t == nil {
		return nil, nil, &Error{Kind: Unauthorised}
	}
	resp, data, err := c.send(ctx, method, path, query, body, nil, t.Access)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		fresh, err := c.refresh(ctx, t.Access)
		if err != nil {
			return nil, nil, err
		}
		if resp, data, err = c.send(ctx, method, path, query, body, nil, fresh.Access); err != nil {
			return nil, nil, err
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, failFor(resp.StatusCode)
	}
	return decode(data), data, nil
}

// Libraries lists the server's libraries.
func (c *Client) Libraries(ctx context.Context) ([]Library, error) {
	j, _, err := c.authed(ctx, "GET", "/api/libraries", nil, nil)
	if err != nil {
		return nil, err
	}
	raw := list(obj(j)["libraries"])
	if raw == nil {
		return nil, &Error{Kind: BadResponse, Detail: "no libraries list"}
	}
	var out []Library
	for _, l := range raw {
		m := obj(l)
		out = append(out, Library{ID: str(m["id"]), Name: str(m["name"]), MediaType: str(m["mediaType"])})
	}
	return out, nil
}

// Items is one page of a library's items. page counts from zero.
func (c *Client) Items(ctx context.Context, libraryID string, page, limit int) (BookPage, error) {
	q := url.Values{"limit": {strconv.Itoa(limit)}, "page": {strconv.Itoa(page)},
		"sort": {"media.metadata.title"}, "minified": {"1"}}
	j, _, err := c.authed(ctx, "GET", "/api/libraries/"+url.PathEscape(libraryID)+"/items", q, nil)
	if err != nil {
		return BookPage{}, err
	}
	m := obj(j)
	results := list(m["results"])
	if results == nil {
		return BookPage{}, &Error{Kind: BadResponse, Detail: "no results list"}
	}
	p := BookPage{Total: len(results)}
	if t, ok := m["total"].(float64); ok {
		p.Total = int(t)
	}
	for _, r := range results {
		b := bookFrom(r)
		if b.ID == "" {
			continue
		}
		if b.LibraryID == "" {
			b.LibraryID = libraryID
		}
		p.Books = append(p.Books, b)
	}
	return p, nil
}

// Item is one item with its description, publisher and genres.
func (c *Client) Item(ctx context.Context, itemID string) (Detail, error) {
	j, _, err := c.authed(ctx, "GET", "/api/items/"+url.PathEscape(itemID), url.Values{"expanded": {"1"}}, nil)
	if err != nil {
		return Detail{}, err
	}
	if _, ok := j.(map[string]any); !ok {
		return Detail{}, &Error{Kind: BadResponse, Detail: "no item"}
	}
	return detailFrom(j), nil
}

// MyProgress is where the signed-in user is in every item they have started, from GET /api/me.
func (c *Client) MyProgress(ctx context.Context) ([]Progress, error) {
	j, _, err := c.authed(ctx, "GET", "/api/me", nil, nil)
	if err != nil {
		return nil, err
	}
	m, ok := j.(map[string]any)
	if !ok {
		return nil, &Error{Kind: BadResponse, Detail: "no user"}
	}
	var out []Progress
	for _, p := range list(m["mediaProgress"]) {
		out = append(out, progressFrom(p))
	}
	return out, nil
}

// ProgressPatch is what to change in an item's progress; only what is set is sent.
type ProgressPatch struct {
	Finished    *bool
	CurrentTime *float64
	Duration    *float64
}

// SetProgress is PATCH /api/me/progress/{itemId}. The answer is a bare OK.
func (c *Client) SetProgress(ctx context.Context, itemID string, p ProgressPatch) error {
	body := map[string]any{}
	if p.Finished != nil {
		body["isFinished"] = *p.Finished
	}
	if p.CurrentTime != nil {
		body["currentTime"] = *p.CurrentTime
	}
	if p.Duration != nil {
		body["duration"] = *p.Duration
	}
	if p.CurrentTime != nil && p.Duration != nil && *p.Duration > 0 {
		body["progress"] = *p.CurrentTime / *p.Duration
	}
	_, _, err := c.authed(ctx, "PATCH", "/api/me/progress/"+url.PathEscape(itemID), nil, body)
	return err
}

// ResetProgress deletes a progress record, so the item is unstarted. progressID is the record's own id, not the item's.
func (c *Client) ResetProgress(ctx context.Context, progressID string) error {
	_, _, err := c.authed(ctx, "DELETE", "/api/me/progress/"+url.PathEscape(progressID), nil, nil)
	return err
}

// Cover is an item's cover as bytes, or nil when it has none. Cover trouble is not worth failing a sync over, so the
// caller treats an error as no cover this time.
func (c *Client) Cover(ctx context.Context, itemID string) ([]byte, error) {
	q := url.Values{"width": {"400"}, "format": {"webp"}}
	_, data, err := c.authed(ctx, "GET", "/api/items/"+url.PathEscape(itemID)+"/cover", q, nil)
	if err != nil {
		if KindOf(err) == NotFound {
			return nil, nil
		}
		return nil, err
	}
	return data, nil
}

// UpdateMetadata is PATCH /api/items/{id}/media with the metadata fields given, and only those: ABS leaves a field the
// body does not name as it is. The fields are ABS's own (title, subtitle, authors, series, genres, publishedYear,
// publisher, description, isbn). The account has to be allowed to update items, or ABS answers 403.
func (c *Client) UpdateMetadata(ctx context.Context, itemID string, metadata map[string]any) error {
	_, _, err := c.authed(ctx, "PATCH", "/api/items/"+url.PathEscape(itemID)+"/media", nil, map[string]any{"metadata": metadata})
	return err
}

// SetCover is POST /api/items/{id}/cover with the picture as a multipart upload, which replaces the item's cover. Like
// UpdateMetadata it needs an account allowed to update items.
func (c *Client) SetCover(ctx context.Context, itemID, fileName string, data []byte) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("cover", fileName)
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}
	got, err := c.Relay(ctx, "POST", "/api/items/"+url.PathEscape(itemID)+"/cover", "", buf.Bytes(), mw.FormDataContentType())
	if err != nil {
		return err
	}
	if got.Status < 200 || got.Status >= 300 {
		return failFor(got.Status)
	}
	return nil
}
