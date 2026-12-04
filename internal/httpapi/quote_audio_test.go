package httpapi

// The audiobook position of a book highlight (ADR-0943, migration 0097).
//
// This is an API journey over the real handlers and a real SQLite file, so it knows the addresses it calls and the JSON
// names the phone app sends and reads (`audio`, `start`, `end`, `item_id`, `chapter`, `end_chapter`, `clear`), because
// those names ARE the contract the app is built to and nothing on a screen could stand in for them here.

import (
	"net/http"
	"strings"
	"testing"
)

type audioOut struct {
	Start  float64  `json:"start"`
	End    *float64 `json:"end"`
	ItemID string   `json:"item_id"`
	Chap   *struct {
		Index int    `json:"index"`
		Title string `json:"title"`
	} `json:"chapter"`
	EndChap *struct {
		Index int    `json:"index"`
		Title string `json:"title"`
	} `json:"end_chapter"`
}

type audioQuote struct {
	ID    int64     `json:"id"`
	Quote string    `json:"quote"`
	Audio *audioOut `json:"audio"`
}

func audioBook(t *testing.T, c *testClient) int64 {
	t.Helper()
	return idOf(t, c.mustDo("POST", "/books", map[string]any{"title": "Project Hail Mary"}, http.StatusCreated).Body.Bytes())
}

func spanBody(bookID int64, quote string) map[string]any {
	return map[string]any{
		"book_id": bookID, "quote": quote,
		"audio": map[string]any{
			"start": 3723.5, "end": 3790.25, "item_id": "li_abc",
			"chapter":     map[string]any{"index": 4, "title": "Chapter 5"},
			"end_chapter": map[string]any{"index": 5, "title": "Chapter 6"},
		},
	}
}

func readOne(t *testing.T, c *testClient, id int64) audioQuote {
	t.Helper()
	list := decode[struct {
		Annotations []audioQuote `json:"annotations"`
	}](t, c.mustDo("GET", "/annotations?id="+itoa(id), nil, http.StatusOK))
	if len(list.Annotations) != 1 {
		t.Fatalf("read %d: %d rows", id, len(list.Annotations))
	}
	return list.Annotations[0]
}

func wantSpan(t *testing.T, what string, a *audioOut) {
	t.Helper()
	if a == nil {
		t.Fatalf("%s: no audio object", what)
	}
	if a.Start != 3723.5 || a.End == nil || *a.End != 3790.25 || a.ItemID != "li_abc" {
		t.Errorf("%s: %+v", what, a)
	}
	if a.Chap == nil || a.Chap.Index != 4 || a.Chap.Title != "Chapter 5" {
		t.Errorf("%s: start chapter %+v", what, a.Chap)
	}
	if a.EndChap == nil || a.EndChap.Index != 5 || a.EndChap.Title != "Chapter 6" {
		t.Errorf("%s: end chapter %+v", what, a.EndChap)
	}
}

func TestAHighlightKeepsTheTimeAndChaptersOfItsPortion(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)

	created := decode[audioQuote](t, c.mustDo("POST", "/annotations", spanBody(book, "Rocky is my friend"), http.StatusCreated))
	wantSpan(t, "create answer", created.Audio)
	wantSpan(t, "list", readOne(t, c, created.ID).Audio)

	// A search hit is the same quote and carries the same position.
	hits := decode[struct {
		Annotations []audioQuote `json:"annotations"`
	}](t, c.mustDo("GET", "/search?q=Rocky", nil, http.StatusOK))
	if len(hits.Annotations) != 1 {
		t.Fatalf("search found %d highlights", len(hits.Annotations))
	}
	wantSpan(t, "search hit", hits.Annotations[0].Audio)
}

func TestAnOldClientsSaveDoesNotClearTheTimeItCannotSee(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	q := decode[audioQuote](t, c.mustDo("POST", "/annotations", spanBody(book, "Amaze amaze amaze"), http.StatusCreated))

	// Full-state PUT with no `audio` at all, as every shipped client sends it.
	c.mustDo("PUT", "/annotations/"+itoa(q.ID), map[string]any{"quote": "Amaze amaze amaze", "note": "edited"}, http.StatusOK)
	wantSpan(t, "after an edit that did not send audio", readOne(t, c, q.ID).Audio)

	// An explicit null is also "not sent".
	c.mustDo("PUT", "/annotations/"+itoa(q.ID), map[string]any{"quote": "Amaze amaze amaze", "note": "again", "audio": nil}, http.StatusOK)
	wantSpan(t, "after audio:null", readOne(t, c, q.ID).Audio)

	// Sending a new one replaces it; clear removes it.
	c.mustDo("PUT", "/annotations/"+itoa(q.ID), map[string]any{
		"quote": "Amaze amaze amaze", "audio": map[string]any{"start": 10, "chapter": map[string]any{"index": 0}},
	}, http.StatusOK)
	got := readOne(t, c, q.ID).Audio
	if got == nil || got.Start != 10 || got.End != nil || got.EndChap != nil || got.ItemID != "" ||
		got.Chap == nil || got.Chap.Index != 0 {
		t.Errorf("replaced position = %+v", got)
	}
	c.mustDo("PUT", "/annotations/"+itoa(q.ID), map[string]any{"quote": "Amaze amaze amaze", "audio": map[string]any{"clear": true}}, http.StatusOK)
	if readOne(t, c, q.ID).Audio != nil {
		t.Error("clear left a position behind")
	}
}

func TestBadAudioValuesAreRefusedInPlainWords(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	cases := []struct {
		name  string
		audio map[string]any
		said  string
	}{
		{"end before start", map[string]any{"start": 100, "end": 99}, "end cannot be before the start"},
		{"negative start", map[string]any{"start": -1}, "zero or more"},
		{"negative end", map[string]any{"start": 0, "end": -5}, "zero or more"},
		{"milliseconds", map[string]any{"start": 9e9}, "milliseconds"},
		{"no start", map[string]any{"end": 5}, "needs a start"},
		{"negative chapter", map[string]any{"start": 1, "chapter": map[string]any{"index": -1}}, "zero or more"},
		{"chapter without index", map[string]any{"start": 1, "chapter": map[string]any{"title": "x"}}, "needs its index"},
		{"end chapter before start chapter", map[string]any{"start": 1, "chapter": map[string]any{"index": 3}, "end_chapter": map[string]any{"index": 2}}, "cannot come before"},
		{"end chapter alone", map[string]any{"start": 1, "end_chapter": map[string]any{"index": 2}}, "needs a chapter"},
	}
	for _, tc := range cases {
		rec := c.do("POST", "/annotations", map[string]any{"book_id": book, "quote": tc.name, "audio": tc.audio})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.said) {
			t.Errorf("%s: %d %s, want 400 saying %q", tc.name, rec.Code, rec.Body, tc.said)
		}
	}
	// Not a number at all is a 400 as well, and nothing was saved by any of the refusals.
	c.mustDo("POST", "/annotations", map[string]any{"book_id": book, "quote": "x", "audio": map[string]any{"start": "soon"}}, http.StatusBadRequest)
	list := decode[struct {
		Annotations []audioQuote `json:"annotations"`
	}](t, c.mustDo("GET", "/annotations", nil, http.StatusOK))
	if len(list.Annotations) != 0 {
		t.Errorf("a refused request saved %d highlights", len(list.Annotations))
	}
}

func TestAnEndChapterTheSameAsTheStartChapterIsNotStored(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	q := decode[audioQuote](t, c.mustDo("POST", "/annotations", map[string]any{
		"book_id": book, "quote": "same chapter",
		"audio": map[string]any{
			"start": 5, "end": 9,
			"chapter": map[string]any{"index": 2, "title": "Two"}, "end_chapter": map[string]any{"index": 2, "title": "Two"},
		},
	}, http.StatusCreated))
	if q.Audio == nil || q.Audio.EndChap != nil || q.Audio.Chap == nil || q.Audio.Chap.Index != 2 {
		t.Errorf("audio = %+v", q.Audio)
	}
}

func TestAClientThatNeverHeardOfAudioStillSavesAndReadsHighlights(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	rec := c.mustDo("POST", "/annotations", map[string]any{"book_id": book, "quote": "plain words", "chapter": "1", "location": "12"}, http.StatusCreated)
	if strings.Contains(rec.Body.String(), `"audio"`) {
		t.Errorf("a highlight with no position grew an audio key: %s", rec.Body)
	}
	if got := readOne(t, c, idOf(t, rec.Body.Bytes())); got.Audio != nil || got.Quote != "plain words" {
		t.Errorf("read back %+v", got)
	}
}

func TestARepeatedKeyedCreateKeepsTheTimeAndMakesOneHighlight(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	first := postKeyed(t, c, "POST", "/annotations", spanBody(book, "once"), "k-audio")
	second := postKeyed(t, c, "POST", "/annotations", spanBody(book, "once"), "k-audio")
	if first.Code != http.StatusCreated || second.Body.String() != first.Body.String() {
		t.Fatalf("first %d %s, second %d %s", first.Code, first.Body, second.Code, second.Body)
	}
	wantSpan(t, "replayed answer", decode[audioQuote](t, second).Audio)
	list := decode[struct {
		Annotations []audioQuote `json:"annotations"`
	}](t, c.mustDo("GET", "/annotations", nil, http.StatusOK))
	if len(list.Annotations) != 1 {
		t.Errorf("%d highlights, want 1", len(list.Annotations))
	}
}

func TestTheBinKeepsTheTimeOfADeletedHighlight(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	q := decode[audioQuote](t, c.mustDo("POST", "/annotations", spanBody(book, "bin me"), http.StatusCreated))
	c.mustDo("DELETE", "/annotations/"+itoa(q.ID), nil, http.StatusOK)
	bin := binOf(t, c)
	if len(bin.Trash) != 1 {
		t.Fatalf("bin: %+v", bin.Trash)
	}
	restore(t, c, bin.Trash[0].ID, http.StatusOK)
	wantSpan(t, "restored", readOne(t, c, q.ID).Audio)
}

func TestARestoredBackupKeepsTheTimeOfAHighlight(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	book := audioBook(t, admin)
	q := decode[audioQuote](t, admin.mustDo("POST", "/annotations", spanBody(book, "kept"), http.StatusCreated))
	backupNow(admin)
	admin.mustDo("PUT", "/annotations/"+itoa(q.ID), map[string]any{"quote": "kept", "audio": map[string]any{"clear": true}}, http.StatusOK)
	safetyBackup(t, admin)
	admin.mustDo("POST", "/admin/restore", map[string]any{"password": testPw}, http.StatusOK)

	fresh := &testClient{t: t, h: h}
	login := fresh.do("POST", "/auth/login", map[string]string{"username": "alice", "password": "supersecret"})
	if login.Code != http.StatusOK {
		t.Fatalf("login after restore: %d %s", login.Code, login.Body)
	}
	fresh.cookie = cookieOf(t, login)
	wantSpan(t, "after restore", readOne(t, fresh, q.ID).Audio)
}

func TestTheBookExportWritesThePositionAndOnlyWhereThereIsOne(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	book := audioBook(t, c)
	c.mustDo("POST", "/annotations", spanBody(book, "with time"), http.StatusCreated)
	c.mustDo("POST", "/annotations", map[string]any{"book_id": book, "quote": "without time"}, http.StatusCreated)
	body := c.mustDo("GET", "/books/"+itoa(book)+"/export", nil, http.StatusOK).Body.String()
	for _, want := range []string{"- audio_start: 3723.5", "- audio_end: 3790.25", "- audio_chapter: 4 Chapter 5", "- audio_end_chapter: 5 Chapter 6", "- audio_item: li_abc"} {
		if !strings.Contains(body, want) {
			t.Errorf("export lacks %q:\n%s", want, body)
		}
	}
	if n := strings.Count(body, "audio_start"); n != 1 {
		t.Errorf("audio_start written %d times, want once (the other highlight has no time)", n)
	}
}

func TestTheCapabilitiesAdvertiseQuoteAudioTime(t *testing.T) {
	c := signupAdmin(t, newTestServer(t).Handler())
	got := decode[struct {
		Revision int      `json:"api_revision"`
		Features []string `json:"features"`
	}](t, c.mustDo("GET", "/capabilities", nil, http.StatusOK))
	has := false
	for _, f := range got.Features {
		has = has || f == "quote-audio-time"
	}
	if got.Revision < 17 || !has {
		t.Fatalf("revision %d, features %v", got.Revision, got.Features)
	}
}
