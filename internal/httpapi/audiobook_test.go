package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

// A book carries separate shelf state for its audiobook (0095). The text form is
// everything that existed before: status, progress, the position, the reads with
// no format. The audiobook runs the same status machine against its own columns
// and its own reads.

func newAudioBook(t *testing.T, c *testClient, title string) int64 {
	t.Helper()
	return decode[bookDetail](t, c.mustDo("POST", "/books", map[string]any{"title": title}, http.StatusCreated)).ID
}

func setAudioTestStatus(t *testing.T, c *testClient, id int64, body map[string]any) bookDetail {
	t.Helper()
	return decode[bookDetail](t, c.mustDo("PUT", "/books/"+itoa(id)+"/status", body, http.StatusOK))
}

func TestAudioStatusAndProgressRoundTrip(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Heard Not Read")

	b := setAudioTestStatus(t, c, id, map[string]any{
		"format": "audio", "status": "reading", "progress": 35, "started_at": "2026-02-01",
	})
	if b.AudioStatus != "reading" || b.AudioProgress != 35 {
		t.Fatalf("audio state = %q %d", b.AudioStatus, b.AudioProgress)
	}
	// The text form is untouched.
	if b.Status != "" || b.Progress != 0 || b.Unit != "" {
		t.Fatalf("text state changed: %q %d %q", b.Status, b.Progress, b.Unit)
	}

	got := decode[bookDetail](t, c.mustDo("GET", "/books/"+itoa(id), nil, 200))
	if got.AudioStatus != "reading" || got.AudioProgress != 35 {
		t.Fatalf("GET audio state = %q %d", got.AudioStatus, got.AudioProgress)
	}

	list := decode[struct {
		Books []struct {
			ID            int64  `json:"id"`
			Status        string `json:"status"`
			AudioStatus   string `json:"audio_status"`
			AudioProgress int    `json:"audio_progress"`
		} `json:"books"`
	}](t, c.mustDo("GET", "/books", nil, 200))
	if len(list.Books) != 1 || list.Books[0].AudioStatus != "reading" || list.Books[0].AudioProgress != 35 || list.Books[0].Status != "" {
		t.Fatalf("list = %+v", list.Books)
	}

	// The full-record PUT keeps its convention: it does not write status, so it
	// does not write audio_status either, and it leaves it alone.
	c.mustDo("PUT", "/books/"+itoa(id), map[string]any{
		"title": "Heard Not Read", "audio_status": "completed", "audio_progress": 100,
	}, 200)
	got = decode[bookDetail](t, c.mustDo("GET", "/books/"+itoa(id), nil, 200))
	if got.AudioStatus != "reading" || got.AudioProgress != 35 {
		t.Fatalf("full PUT changed audio state: %q %d", got.AudioStatus, got.AudioProgress)
	}
}

func TestAudioStatusIsValidatedLikeStatus(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "B")
	c.mustDo("PUT", "/books/"+itoa(id)+"/status", map[string]any{
		"format": "audio", "status": "watching",
	}, http.StatusBadRequest)
	c.mustDo("PUT", "/books/"+itoa(id)+"/status", map[string]any{
		"format": "vinyl", "status": "reading",
	}, http.StatusBadRequest)
	// Progress is clamped, not refused, as for the text form.
	b := setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading", "progress": 250})
	if b.AudioProgress != 100 {
		t.Fatalf("progress = %d", b.AudioProgress)
	}
}

func TestEachFormatKeepsItsOwnOpenRead(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Both Ways")

	setAudioTestStatus(t, c, id, map[string]any{"status": "reading", "started_at": "2026-01-01"})
	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading", "started_at": "2026-03-01"})
	// Resuming either one continues its read rather than opening a second.
	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "paused"})
	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading"})
	setAudioTestStatus(t, c, id, map[string]any{"status": "paused"})
	setAudioTestStatus(t, c, id, map[string]any{"status": "reading"})

	open := map[string]int{}
	for _, r := range readsOf(t, c, "books", id) {
		if r.Outcome == ReadOpen {
			open[r.Format]++
		}
	}
	if open["text"] != 1 || open["audio"] != 1 || len(open) != 2 {
		t.Fatalf("open reads by format = %v", open)
	}
}

func TestAFinishedAudioReadIsNotAFinishedTextRead(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Heard It")

	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading", "started_at": "2026-01"})
	b := setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "completed", "finished_at": "2026-02"})
	if b.AudioStatus != "completed" || b.AudioProgress != 100 {
		t.Fatalf("audio = %q %d", b.AudioStatus, b.AudioProgress)
	}
	if b.Status != "" {
		t.Fatalf("text status = %q", b.Status)
	}
	if len(b.Reads) != 1 || b.Reads[0].Format != "audio" || b.Reads[0].Outcome != ReadFinished {
		t.Fatalf("reads = %+v", b.Reads)
	}

	readCount := func() (int, string) {
		list := decode[struct {
			Books []struct {
				ReadCount  int    `json:"read_count"`
				LastReadAt string `json:"last_read_at"`
			} `json:"books"`
		}](t, c.mustDo("GET", "/books", nil, 200))
		return list.Books[0].ReadCount, list.Books[0].LastReadAt
	}
	if n, last := readCount(); n != 0 || last != "" {
		t.Fatalf("an audio read counted as a text read: count=%d last=%q", n, last)
	}

	// And the other way round: a text finish leaves the audio form where it was.
	setAudioTestStatus(t, c, id, map[string]any{"status": "completed", "started_at": "2020", "finished_at": "2020-06"})
	n, last := readCount()
	if n != 1 || last != "2020-06" {
		t.Fatalf("text read count=%d last=%q", n, last)
	}
	b = decode[bookDetail](t, c.mustDo("GET", "/books/"+itoa(id), nil, 200))
	if b.AudioStatus != "completed" || b.Status != "completed" || len(b.Reads) != 2 {
		t.Fatalf("book = %+v", b)
	}
}

func TestAudioRereadStartsAgainFromCompleted(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Twice")
	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "completed", "started_at": "2025", "finished_at": "2025"})
	// Completed is settled for the audiobook as it is for the text.
	c.mustDo("PUT", "/books/"+itoa(id)+"/status", map[string]any{"format": "audio", "status": "paused"}, http.StatusConflict)
	b := setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading", "started_at": "2026"})
	if b.AudioStatus != "reading" || b.AudioProgress != 0 {
		t.Fatalf("reread = %q %d", b.AudioStatus, b.AudioProgress)
	}
	// Clearing the audiobook drops only its open read.
	b = setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": ""})
	if len(b.Reads) != 1 || b.Reads[0].Outcome != ReadFinished {
		t.Fatalf("reads = %+v", b.Reads)
	}
}

func TestReadEndpointsTakeAFormat(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Past")

	def := decode[readRow](t, c.mustDo("POST", "/books/"+itoa(id)+"/reads", map[string]any{
		"started_at": "2010", "outcome": "finished",
	}, http.StatusCreated))
	if def.Format != "text" {
		t.Fatalf("default format = %q", def.Format)
	}
	au := decode[readRow](t, c.mustDo("POST", "/books/"+itoa(id)+"/reads", map[string]any{
		"started_at": "2022", "outcome": "finished", "format": "audio",
	}, http.StatusCreated))
	if au.Format != "audio" {
		t.Fatalf("format = %q", au.Format)
	}
	c.mustDo("POST", "/books/"+itoa(id)+"/reads", map[string]any{
		"started_at": "2022", "outcome": "finished", "format": "cassette",
	}, http.StatusBadRequest)

	// PUT without a format leaves it; with one, moves the read.
	put := decode[readRow](t, c.mustDo("PUT", "/reads/"+itoa(au.ID), map[string]any{
		"started_at": "2022-01", "outcome": "finished",
	}, http.StatusOK))
	if put.Format != "audio" {
		t.Fatalf("PUT without format changed it to %q", put.Format)
	}
	put = decode[readRow](t, c.mustDo("PUT", "/reads/"+itoa(au.ID), map[string]any{
		"started_at": "2022-01", "outcome": "finished", "format": "text",
	}, http.StatusOK))
	if put.Format != "text" {
		t.Fatalf("format = %q", put.Format)
	}
}

func TestNothingChangesForFilms(t *testing.T) {
	h := newTestServer(t).Handler()
	c := signupAdmin(t, h)
	m := decode[movieDetail](t, c.mustDo("POST", "/movies", map[string]any{"title": "Stalker"}, http.StatusCreated))

	resp := c.mustDo("PUT", "/movies/"+itoa(m.ID)+"/status", map[string]any{"format": "audio", "status": "watching"}, http.StatusBadRequest)
	if !strings.Contains(resp.Body.String(), "audiobook") {
		t.Fatalf("body = %s", resp.Body.String())
	}
	c.mustDo("POST", "/movies/"+itoa(m.ID)+"/reads", map[string]any{
		"started_at": "2020", "outcome": "finished", "format": "audio",
	}, http.StatusBadRequest)

	got := decode[movieDetail](t, c.mustDo("PUT", "/movies/"+itoa(m.ID)+"/status", map[string]any{
		"status": "watching", "started_at": "2026",
	}, http.StatusOK))
	if got.Status != "watching" || len(got.Reads) != 1 || got.Reads[0].Format != "text" {
		t.Fatalf("film = %+v", got)
	}
	if strings.Contains(c.mustDo("GET", "/movies/"+itoa(m.ID), nil, 200).Body.String(), "audio_status") {
		t.Fatal("a film's JSON carries audio_status")
	}
}

func TestAudioStateSurvivesExportAndImport(t *testing.T) {
	s := newTestServer(t)
	h := s.Handler()
	c := signupAdmin(t, h)
	id := newAudioBook(t, c, "Round Trip")
	setAudioTestStatus(t, c, id, map[string]any{"status": "completed", "started_at": "2019", "finished_at": "2019-04"})
	setAudioTestStatus(t, c, id, map[string]any{"format": "audio", "status": "reading", "progress": 60, "started_at": "2026-05"})

	md := c.mustDo("GET", "/books/"+itoa(id)+"/export", nil, 200).Body.String()
	for _, want := range []string{"audio_status: reading", "audio_progress: 60%", "audio_reads: 2026-05 —", "reads: 2019 — 2019-04"} {
		if !strings.Contains(md, want) {
			t.Fatalf("export lacks %q:\n%s", want, md)
		}
	}
	// The text line must not carry the audio read.
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "reads:") && strings.Contains(line, "2026-05") {
			t.Fatalf("audio read leaked into reads: %q", line)
		}
	}
}
