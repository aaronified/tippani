package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The wait a busy supplier names is taken at its word up to five seconds, and is
// one second where it names none; a reader who has gone is not waited for.
func TestTheWaitABusySupplierNames(t *testing.T) {
	for header, want := range map[string]time.Duration{
		"":                              time.Second,
		"soon":                          time.Second,
		"0":                             0,
		"3":                             3 * time.Second,
		"600":                           5 * time.Second,
		"-4":                            time.Second,
		"Mon, 02 Jan 2006 15:04:05 GMT": 0,
		"Fri, 01 Jan 2100 00:00:00 GMT": 5 * time.Second,
	} {
		if got := retryAfter(header); got != want {
			t.Errorf("Retry-After %q waits %v, want %v", header, got, want)
		}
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
