package metadata

import (
	"context"
	"fmt"
	"net/http"
	"sync"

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

// send is httpClient.Do, heard. Every request this package makes goes through it.
//
// A 404 (and a 410) IS AN ANSWER: the supplier was reached and holds nothing at
// that address. Any other status of 400 and up is the supplier refusing or failing.
func send(req *http.Request) (*http.Response, error) {
	resp, err := httpClient.Do(req)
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
