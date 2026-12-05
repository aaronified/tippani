package speechmodels

// THE OFFLINE GATE ON THIS PACKAGE'S OWN CLIENT. It knows NewClient and the Store's Fetch, and TIPPANI_OFFLINE.
// The journeys through the API are internal/httpapi/speech_models_test.go; this is the one thing they go round: a
// fetch that reaches the client with the switch already thrown.

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestTheFetchClientIsRefusedWhileTheServerIsOffline(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer srv.Close()
	t.Setenv("TIPPANI_OFFLINE", "1")

	m := Model{ID: "m", Files: []File{{Name: "f.bin", Repo: "a/b", Size: 3, SHA256: "00"}}}
	err := NewStore(t.TempDir()).Fetch(t.Context(), m, &Fetcher{Base: srv.URL, Attempts: 3, Wait: 1})
	if err == nil || hits.Load() != 0 {
		t.Fatalf("offline: err %v, %d calls reached the server", err, hits.Load())
	}
}
