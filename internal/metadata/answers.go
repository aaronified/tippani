package metadata

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"tippani/internal/outbound"
)

// Several lookups here answer a failure with "nothing": they are one guess among
// several, and a guess that cannot be made must not fail the search it is part of.
// A caller that records what a supplier said still has to tell a refused
// connection from a page with no picture on it, so this hears every request on its
// way out and remembers whether the last one was answered.
//
// THE LAST ONE, not any one. A search often tries an address that is not there
// before the one that is, and a lookup that ends in an answer has been answered.

// Answers is what one lookup heard back. See Listen.
type Answers struct {
	mu  sync.Mutex
	err error
}

type answersKey struct{}

// Listen returns a context under which this package's requests are heard.
func Listen(ctx context.Context) (context.Context, *Answers) {
	a := &Answers{}
	return context.WithValue(ctx, answersKey{}, a), a
}

// Err is why the last request heard got no answer, or nil when it got one, or when
// nothing was asked.
func (a *Answers) Err() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.err
}

// Settle replaces the verdict, for a lookup that knows better than its last
// request whether the supplier answered. It does nothing where nobody listens.
func Settle(ctx context.Context, err error) {
	if a, ok := ctx.Value(answersKey{}).(*Answers); ok {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.err = err
	}
}

// A SUPPLIER THAT IS BUSY SAYS SO AND SAYS FOR HOW LONG. Wikidata answers 429
// with `Retry-After: 1`, and a search for everybody of a name asks it several
// things in a row, so one busy second failed the whole lookup. Under
// retryingBusy a 429 or a 503 is asked again, twice at most, after the wait the
// supplier named: one second where it named none, and never past the request's
// own context. A wait of more than five seconds is not waited for and the
// answer stands: asking sooner than asked spends both retries on two more
// refusals.
const (
	busyRetries = 2
	busyWait    = time.Second
	busyWaitMax = 5 * time.Second
)

type retryBusyKey struct{}

func retryingBusy(ctx context.Context) context.Context {
	return context.WithValue(ctx, retryBusyKey{}, true)
}

// retryAfter reads the wait a Retry-After header asks for, which is seconds or
// an HTTP date.
func retryAfter(header string) time.Duration {
	if n, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && n >= 0 {
		// Bounded so that no number of seconds overflows a Duration.
		return time.Duration(min(n, 24*60*60)) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil {
		return max(time.Until(at), 0)
	}
	return busyWait
}

// do is httpClient.Do, asked again while the supplier says it is busy.
func do(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	again, _ := ctx.Value(retryBusyKey{}).(bool)
	for tried := 0; ; tried++ {
		resp, err := httpClient.Do(req)
		if err != nil || !again || tried == busyRetries ||
			(resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable) {
			return resp, err
		}
		asked := retryAfter(resp.Header.Get("Retry-After"))
		if asked > busyWaitMax {
			return resp, nil
		}
		wait := time.NewTimer(asked)
		resp.Body.Close()
		select {
		case <-ctx.Done():
			wait.Stop()
			return nil, ctx.Err()
		case <-wait.C:
		}
		// A POST's body was read by the attempt before.
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req = req.Clone(ctx)
			req.Body = body
		}
	}
}

// send is httpClient.Do, heard. Every request this package makes goes through it.
//
// A 404 (and a 410) IS AN ANSWER: the supplier was reached and holds nothing at
// that address. Any other status of 400 and up is the supplier refusing or failing.
func send(req *http.Request) (*http.Response, error) {
	resp, err := do(req)
	switch {
	case err != nil:
		Settle(req.Context(), outbound.RedactError(err))
	case resp.StatusCode >= http.StatusBadRequest && resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusGone:
		Settle(req.Context(), fmt.Errorf("%s: status %d", req.URL.Host, resp.StatusCode))
	default:
		Settle(req.Context(), nil)
	}
	return resp, err
}
