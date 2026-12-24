package httpapi

// A SUPPLIER THAT DID NOT ANSWER IS NOT ONE THAT FOUND NOTHING.
//
// Each rung of a picture search swallows its own failure, so an offline or broken
// supplier used to reach the Sources page as a successful call with no results,
// and the picker as "0 pictures".

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"tippani/internal/metadata"
)

type triedResp struct {
	Tried []struct {
		Supplier string `json:"supplier"`
		Hits     int    `json:"hits"`
		Failed   string `json:"failed"`
	} `json:"tried"`
}

func TestAnUnansweredPictureSearchIsNotRecordedAsFoundNothing(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	serving := func(status int, body string) func(*testing.T) string {
		return func(t *testing.T) string {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, body)
			}))
			t.Cleanup(s.Close)
			return s.URL
		}
	}
	portrait := map[string]any{"kind": "portrait", "name": "Ursula K. Le Guin"}
	// A game's character goes to Fandom, which has to find the work's wiki first.
	gameCharacter := map[string]any{"kind": "character", "name": "Kratos", "title": "God of War", "media_type": "game"}

	cases := []struct {
		name  string
		host  func(*testing.T) string // nil keeps the quiet stubs, which answer and hold nothing
		body  map[string]any
		want  string // the reason each supplier gives; "" is an answer
		asked []string
		index func(*testing.T) string // Fandom's cross-wiki search, where it differs
	}{
		{"refused connection", func(*testing.T) string { return closed.URL }, portrait, "unreachable", []string{"wikimedia", "google-images"}, nil},
		{"a 503", serving(http.StatusServiceUnavailable, ""), portrait, "other", []string{"wikimedia", "google-images"}, nil},
		{"a 429", serving(http.StatusTooManyRequests, ""), portrait, "other", []string{"wikimedia", "google-images"}, nil},
		{"google's consent page", serving(http.StatusOK, `<form action="https://consent.google.com/save">`), portrait, "other", []string{"google-images"}, nil},
		{"nothing at that address", serving(http.StatusNotFound, ""), gameCharacter, "", []string{"fandom", "wikimedia"}, nil},
		{"reached and empty", nil, portrait, "", []string{"wikimedia", "google-images"}, nil},
		{"no wiki answers", func(*testing.T) string { return closed.URL }, gameCharacter, "unreachable", []string{"fandom"}, nil},
		// The wiki hosts said there is no wiki, so the index failing after them
		// does not make Fandom a supplier that never answered.
		{"no wiki, then the index fails", serving(http.StatusNotFound, ""), gameCharacter, "", []string{"fandom"}, serving(http.StatusServiceUnavailable, "")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(t)
			// AFTER newTestServer, which pins these at quiet stubs.
			if tc.host != nil {
				host := tc.host(t)
				metadata.SetWikipediaBaseForTest(t, host)
				metadata.SetFandomAndScrapeBasesForTest(t, host, host)
				metadata.SetFandomSearchBaseForTest(t, host)
				metadata.SetWikidataBaseForTest(t, host)
			}
			if tc.index != nil {
				metadata.SetFandomSearchBaseForTest(t, tc.index(t))
			}
			c := signupAdmin(t, srv.Handler())
			c.mustDo("PUT", "/admin/metadata-keys", map[string]any{"google_scrape": true}, 200)

			got := decode[triedResp](t, c.mustDo("POST", "/images/search", tc.body, http.StatusOK))
			rows := decode[sourcesResp](t, c.mustDo("GET", "/metadata/status", nil, http.StatusOK)).Sources
			for _, who := range tc.asked {
				found := false
				for _, a := range got.Tried {
					if a.Supplier != who {
						continue
					}
					found = true
					if a.Failed != tc.want {
						t.Errorf("the search says %s failed %q, want %q (%+v)", who, a.Failed, tc.want, got.Tried)
					}
				}
				if !found {
					t.Errorf("%s is not in the search's account: %+v", who, got.Tried)
				}
				last := sourceNamed(t, rows, who).Last
				switch {
				case last == nil:
					t.Errorf("%s was asked and its row holds nothing", who)
				case tc.want == "" && (!last.OK || last.Error != ""):
					t.Errorf("%s answered, and its row says it failed: %+v", who, *last)
				case tc.want == "unreachable" && (last.OK || last.Reason != "unreachable"):
					t.Errorf("%s could not be reached, and its row says: %+v", who, *last)
				case tc.want == "other" && (last.OK || last.Error == ""):
					t.Errorf("%s refused, and its row says: %+v", who, *last)
				}
			}
		})
	}
}
