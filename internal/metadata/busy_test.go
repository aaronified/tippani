package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// The wait a busy supplier names is read as it names it, and is one second where
// it names none; a reader who has gone is not waited for.
func TestTheWaitABusySupplierNames(t *testing.T) {
	for header, want := range map[string]time.Duration{
		"":                              time.Second,
		"soon":                          time.Second,
		"0":                             0,
		"3":                             3 * time.Second,
		"600":                           10 * time.Minute,
		"9999999999999999":              24 * time.Hour,
		"-4":                            time.Second,
		"Mon, 02 Jan 2006 15:04:05 GMT": 0,
	} {
		if got := retryAfter(header); got != want {
			t.Errorf("Retry-After %q waits %v, want %v", header, got, want)
		}
	}
}

// A supplier asking for longer than is ever waited is not asked again: asking
// sooner would only be refused twice more.
func TestAWaitTooLongGivesUpAtOnce(t *testing.T) {
	for _, header := range []string{"6", "600", "Fri, 01 Jan 2100 00:00:00 GMT"} {
		var asked atomic.Int64
		stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			asked.Add(1)
			w.Header().Set("Retry-After", header)
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		SetOpenLibraryBaseForTest(t, stub.URL)
		started := time.Now()
		_, err := SearchPeople(context.Background(), "author", "Somebody", PersonSources{})
		if took := time.Since(started); err == nil || asked.Load() != 1 || took > 2*time.Second {
			t.Errorf("Retry-After %q: asked %d times in %v, err %v; want one refusal at once", header, asked.Load(), took, err)
		}
		stub.Close()
	}
}

func TestAWaitEndsWithTheRequest(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer stub.Close()
	SetOpenLibraryBaseForTest(t, stub.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := SearchPeople(ctx, "author", "Somebody", PersonSources{}); err == nil {
		t.Fatal("a supplier that never answered gave no error")
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("waited %v after the request was over", took)
	}
}
