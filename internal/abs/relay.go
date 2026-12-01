package abs

// What the gateway needs from the client (ADR-0938): to pass one call on to ABS as the reader, with the reader's token and
// the one refresh that rotation allows, and to hand the phone a short-lived access token for the bytes that do not go
// through the server (audio, downloads, covers). The refresh token is never given out.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// Relayed is ABS's answer to a relayed call, as it came.
type Relayed struct {
	Status      int
	ContentType string
	Body        []byte
}

// Relay makes one call as the reader and returns ABS's answer whatever its status. A 401 is refreshed once and the call
// repeated, as every other call is; a second 401, or a refresh ABS refuses, is an Unauthorised error and not an answer,
// so the caller can mark the sign-in dead instead of passing on a status the phone would read as being signed out of
// Tippani.
func (c *Client) Relay(ctx context.Context, method, path, rawQuery string, body []byte, contentType string) (Relayed, error) {
	t := c.Tokens()
	if t == nil {
		return Relayed{}, &Error{Kind: Unauthorised}
	}
	one := func(bearer string) (Relayed, error) {
		u := c.base + path
		if rawQuery != "" {
			u += "?" + rawQuery
		}
		var rd io.Reader
		if len(body) > 0 {
			rd = strings.NewReader(string(body))
		}
		req, err := http.NewRequestWithContext(ctx, method, u, rd)
		if err != nil {
			return Relayed{}, &Error{Kind: Network, Detail: "bad address"}
		}
		req.Header.Set("Authorization", "Bearer "+bearer)
		if len(body) > 0 && contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		resp, data, err := c.do(ctx, req)
		if err != nil {
			return Relayed{}, err
		}
		return Relayed{Status: resp.StatusCode, ContentType: resp.Header.Get("Content-Type"), Body: data}, nil
	}
	r, err := one(t.Access)
	if err != nil {
		return Relayed{}, err
	}
	if r.Status != http.StatusUnauthorized {
		return r, nil
	}
	fresh, err := c.refresh(ctx, t.Access)
	if err != nil {
		return Relayed{}, err
	}
	r, err = one(fresh.Access)
	if err != nil {
		return Relayed{}, err
	}
	if r.Status == http.StatusUnauthorized {
		return Relayed{}, &Error{Kind: Unauthorised}
	}
	return r, nil
}

// AccessToken is an access token with at least a minute left, refreshed first when it has less. ABS's access tokens are
// signed JWTs with an expiry in them; a token whose expiry cannot be read is passed on as it is and the phone's next
// request for one finds out. The second value is when it expires, or the zero time when that is not known.
func (c *Client) AccessToken(ctx context.Context) (string, time.Time, error) {
	t := c.Tokens()
	if t == nil {
		return "", time.Time{}, &Error{Kind: Unauthorised}
	}
	exp := jwtExpiry(t.Access)
	if !exp.IsZero() && time.Until(exp) < time.Minute {
		fresh, err := c.refresh(ctx, t.Access)
		if err != nil {
			return "", time.Time{}, err
		}
		return fresh.Access, jwtExpiry(fresh.Access), nil
	}
	return t.Access, exp, nil
}

// jwtExpiry reads the exp claim of a JWT without checking its signature (the holder is the server that was just
// given it by ABS), or returns the zero time.
func jwtExpiry(tok string) time.Time {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return time.Time{}
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if json.Unmarshal(b, &claims) != nil || claims.Exp == 0 {
		return time.Time{}
	}
	return time.Unix(int64(claims.Exp), 0)
}

// FailFor is the error for a status ABS answered with, for a caller that relayed the call and now has to word it.
func FailFor(status int) *Error { return failFor(status) }
