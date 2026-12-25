package httpapi

import (
	"net/http"
	"testing"
)

// The Checks badge wears the quote glyph, so the figure it is given counts quotes:
// one quote with two finds is one.
func TestCleanupCountsTheQuotesWithAnOpenFind(t *testing.T) {
	srv := newTestServer(t)
	c := signupAdmin(t, srv.Handler())
	answerFixture(t, c) // one quote, two finds

	list := decode[answerReply](t, c.mustDo("GET", "/cleanup?counts=1", nil, http.StatusOK))
	if list.Counts["open"] != 2 || list.Counts["open_quotes"] != 1 {
		t.Fatalf("counts %v, want two open finds in one quote", list.Counts)
	}

	// Ignoring every find in a quote takes it off the figure.
	for _, it := range cleanupList(t, c, "").Items {
		for _, f := range it.Findings {
			c.mustDo("POST", "/cleanup/ignore", map[string]any{"items": []map[string]any{
				{"kind": it.Kind, "id": it.ID, "rule": f.Rule, "field": f.Field, "match_hash": f.Hash},
			}}, http.StatusOK)
		}
	}
	list = decode[answerReply](t, c.mustDo("GET", "/cleanup?counts=1", nil, http.StatusOK))
	if list.Counts["open"] != 0 || list.Counts["open_quotes"] != 0 {
		t.Fatalf("counts %v, want nothing open once every find is ignored", list.Counts)
	}
}
