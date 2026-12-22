package httpapi

// THE SPEECH MODELS A PHONE DOWNLOADS FROM THIS SERVER (ADR-0941), as an admin and a phone use them through the API:
// press fetch, watch the job, list the models, download a file (whole and in ranges), delete, restart.
//
// WHAT IT KNOWS, declared because a test here may not know the code: the four addresses under /models/speech and
// /admin/models/speech and the JSON fields they answer, the job routes, and a stand-in for Hugging Face on a real
// loopback port, reached through the server's own fetch client. The models on offer are a small catalogue of the
// test's own (a real one is over 200 MB; no test downloads it). Exceptions, each because no request can show the
// thing: the files under <data dir>/models/speech (the claim is what is on DISK: nothing kept, no half file called
// ready), `speechStore` replaced by a fresh one (a restart forgets what a running server remembered), and
// controlEntry (the only place "a backup leaves the models out" is decided short of building an archive).
// Every decisive case was mutation-checked, which the commit names.

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"tippani/internal/speechmodels"
)

// huggingFace is a stand-in for the host the files come from.
type huggingFace struct {
	*httptest.Server
	mu      sync.Mutex
	files   map[string][]byte // "/<repo>/resolve/main/<name>"
	hits    map[string]int
	ranges  []string       // the Range header of every request that sent one
	cut     map[string]int // paths answered with only this many bytes, then the connection dropped
	gate    map[string]chan struct{}
	started map[string]chan struct{}
}

func newHuggingFace(t *testing.T) *huggingFace {
	t.Helper()
	h := &huggingFace{files: map[string][]byte{}, hits: map[string]int{}, cut: map[string]int{},
		gate: map[string]chan struct{}{}, started: map[string]chan struct{}{}}
	h.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		body, ok := h.files[r.URL.Path]
		cut, doCut := h.cut[r.URL.Path]
		gate := h.gate[r.URL.Path]
		started := h.started[r.URL.Path]
		h.hits[r.URL.Path]++
		if rg := r.Header.Get("Range"); rg != "" {
			h.ranges = append(h.ranges, rg)
		}
		h.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		if started != nil {
			close(started)
			<-gate
		}
		if doCut {
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body[:cut])
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close()
			return
		}
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(string(body)))
	}))
	t.Cleanup(h.Close)
	return h
}

func (h *huggingFace) total() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, c := range h.hits {
		n += c
	}
	return n
}

func (h *huggingFace) setCut(path string, n int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if n < 0 {
		delete(h.cut, path)
		return
	}
	h.cut[path] = n
}

// speechWorld is a server whose catalogue is two tiny models and whose Hugging Face is the stand-in.
type speechWorld struct {
	t      *testing.T
	srv    *Server
	hf     *huggingFace
	admin  *testClient
	reader *testClient
	cat    []speechmodels.Model
	data   map[string][]byte // file name -> bytes, for both models
}

const (
	tinyID = "test-tiny-int8"
	baseID = "test-base-int8"
)

func sumHex(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// bytesOf is a repeatable, non-uniform file body of n bytes, so a wrong range shows.
func bytesOf(seed byte, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7+int(seed)) ^ byte(i>>8)
	}
	return b
}

func newSpeechWorld(t *testing.T) *speechWorld {
	t.Helper()
	srv := newTestServer(t)
	hf := newHuggingFace(t)
	w := &speechWorld{t: t, srv: srv, hf: hf, data: map[string][]byte{}}
	mk := func(id, repo string, seed byte) speechmodels.Model {
		m := speechmodels.Model{ID: id, Language: "en", Licence: "Test licence", Repo: repo}
		for i, name := range []string{id + "-encoder.onnx", id + "-tokens.txt", "vad.onnx"} {
			body := bytesOf(seed+byte(i), 40_000+i*500)
			if name == "vad.onnx" {
				body = bytesOf(99, 7000)
			}
			w.data[name] = body
			hf.files["/"+repo+"/resolve/main/"+name] = body
			m.Files = append(m.Files, speechmodels.File{Name: name, Repo: repo, Size: int64(len(body)), SHA256: sumHex(body)})
		}
		return m
	}
	w.cat = []speechmodels.Model{mk(tinyID, "t/tiny", 1), mk(baseID, "t/base", 50)}
	srv.speechCatalog = w.cat
	srv.speechBase = hf.URL
	srv.speechWait = 1 // a nanosecond: tries follow each other at once
	h := srv.Handler()
	w.admin = signupAdmin(t, h)
	w.reader = addUser(t, h, w.admin, "bob")
	return w
}

type speechModelOut struct {
	ID        string `json:"id"`
	Language  string `json:"language"`
	SizeBytes int64  `json:"size_bytes"`
	State     string `json:"state"`
	Message   string `json:"message"`
	Licence   string `json:"licence"`
	Source    string `json:"source"`
	Files     []struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

func (w *speechWorld) list(c *testClient) map[string]speechModelOut {
	w.t.Helper()
	out := decode[struct {
		Models []speechModelOut `json:"models"`
	}](w.t, c.mustDo("GET", "/models/speech", nil, http.StatusOK))
	m := map[string]speechModelOut{}
	for _, x := range out.Models {
		m[x.ID] = x
	}
	return m
}

func (w *speechWorld) state(id string) speechModelOut { w.t.Helper(); return w.list(w.admin)[id] }

type fetchOut struct {
	JobID   int64  `json:"job_id"`
	Running bool   `json:"running"`
	State   string `json:"state"`
}

// fetch presses the admin's fetch button and waits for the job to end.
func (w *speechWorld) fetch(id string) wireJob {
	w.t.Helper()
	out := decode[fetchOut](w.t, w.admin.mustDo("POST", "/admin/models/speech/"+id+"/fetch", nil, http.StatusAccepted))
	return w.admin.jobEnded(out.JobID)
}

func (w *speechWorld) onDisk(id string) []string {
	entries, _ := os.ReadDir(filepath.Join(w.srv.DataDir, "models", "speech", id))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func (w *speechWorld) download(c *testClient, id, name string, hdr map[string]string) *httptest.ResponseRecorder {
	w.t.Helper()
	req := httptest.NewRequest("GET", apiPath("/models/speech/"+id+"/files/"+name), nil)
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func TestTheAdminFetchesAModelOnceAndAPhoneDownloadsEveryFile(t *testing.T) {
	w := newSpeechWorld(t)

	before := w.list(w.reader)[tinyID]
	if before.State != "absent" || before.Language != "en" || before.Licence != "Test licence" || len(before.Files) != 3 {
		t.Fatalf("before the fetch the model reads %+v", before)
	}
	if before.SizeBytes != w.cat[0].SizeBytes() || before.Source != "https://huggingface.co/t/tiny" {
		t.Fatalf("size and source read %d, %q", before.SizeBytes, before.Source)
	}

	job := w.fetch(tinyID)
	if job.State != "succeeded" {
		t.Fatalf("the fetch job ended %s: %+v", job.State, job)
	}
	log := string(w.admin.mustDo("GET", "/jobs/"+strconv.Itoa(int(job.ID))+"/log.md", nil, http.StatusOK).Body.String())
	if !strings.Contains(log, tinyID+"-encoder.onnx kept") || !strings.Contains(log, "is ready") {
		t.Fatalf("the job log does not say what it did:\n%s", log)
	}

	after := w.list(w.reader)
	if after[tinyID].State != "ready" || after[baseID].State != "absent" {
		t.Fatalf("after the fetch: tiny %s, base %s", after[tinyID].State, after[baseID].State)
	}
	for _, f := range after[tinyID].Files {
		rec := w.download(w.reader, tinyID, f.Name, nil)
		if rec.Code != 200 || sumHex(rec.Body.Bytes()) != f.SHA256 {
			t.Fatalf("download of %s: %d, %d bytes, sum %s want %s", f.Name, rec.Code, rec.Body.Len(), sumHex(rec.Body.Bytes()), f.SHA256)
		}
		if rec.Header().Get("Content-Length") != strconv.Itoa(int(f.Size)) {
			t.Fatalf("%s Content-Length %q, want %d", f.Name, rec.Header().Get("Content-Length"), f.Size)
		}
	}
	// One outbound call per file, and nothing more: the phones' downloads came from the disk.
	if got := w.hf.total(); got != 3 {
		t.Fatalf("Hugging Face was asked %d times for three files", got)
	}

	// Fetching a ready model again does not go back out.
	rec := w.admin.mustDo("POST", "/admin/models/speech/"+tinyID+"/fetch", nil, http.StatusOK)
	if decode[fetchOut](t, rec).State != "ready" || w.hf.total() != 3 {
		t.Fatalf("a second fetch of a ready model: %s, %d calls", rec.Body, w.hf.total())
	}
}

func TestAFileWithTheWrongChecksumIsRejectedAndNothingIsKept(t *testing.T) {
	w := newSpeechWorld(t)
	// The same length, other bytes: only the checksum can tell.
	bad := append([]byte(nil), w.data[tinyID+"-tokens.txt"]...)
	bad[10] ^= 0xff
	w.hf.files["/t/tiny/resolve/main/"+tinyID+"-tokens.txt"] = bad

	job := w.fetch(tinyID)
	if job.State != "failed" {
		t.Fatalf("a file with the wrong checksum ended the job %s", job.State)
	}
	m := w.state(tinyID)
	if m.State != "failed" || !strings.Contains(m.Message, "not the file this version of Tippani expects") || !strings.Contains(m.Message, "nothing was kept") {
		t.Fatalf("the model reads %s %q, which does not say what happened in plain words", m.State, m.Message)
	}
	if left := w.onDisk(tinyID); len(left) != 0 {
		t.Fatalf("nothing should be kept after a checksum failure, found %v", left)
	}
	for name := range w.data {
		if rec := w.download(w.reader, tinyID, name, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("%s is served (%d) although its model never became ready", name, rec.Code)
		}
	}

	// The upstream file is put right: pressing again works, and clears the failure.
	w.hf.files["/t/tiny/resolve/main/"+tinyID+"-tokens.txt"] = w.data[tinyID+"-tokens.txt"]
	if job := w.fetch(tinyID); job.State != "succeeded" || w.state(tinyID).State != "ready" {
		t.Fatalf("fetching again after the fix: job %s, model %s", job.State, w.state(tinyID).State)
	}
}

func TestAnInterruptedFetchLeavesNothingReadyAndTheNextOneResumes(t *testing.T) {
	w := newSpeechWorld(t)
	path := "/t/tiny/resolve/main/" + tinyID + "-encoder.onnx"
	w.hf.setCut(path, 12_345) // the connection drops every time, part way

	job := w.fetch(tinyID)
	if job.State != "failed" {
		t.Fatalf("a dropped connection ended the job %s", job.State)
	}
	if m := w.state(tinyID); m.State == "ready" || m.State != "failed" || m.Message == "" {
		t.Fatalf("after a dropped connection the model reads %s %q", m.State, m.Message)
	}
	if rec := w.download(w.reader, tinyID, tinyID+"-encoder.onnx", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("a half-downloaded file is served (%d)", rec.Code)
	}
	for _, n := range w.onDisk(tinyID) {
		if n == tinyID+"-encoder.onnx" {
			t.Fatalf("the half file sits under its real name")
		}
	}

	w.hf.setCut(path, -1) // the line is back
	if job := w.fetch(tinyID); job.State != "succeeded" {
		t.Fatalf("fetching again ended %s", job.State)
	}
	w.hf.mu.Lock()
	ranges := append([]string(nil), w.hf.ranges...)
	w.hf.mu.Unlock()
	resumed := false
	for _, r := range ranges {
		if r == "bytes=12345-" {
			resumed = true
		}
	}
	if !resumed {
		t.Fatalf("the second fetch started over instead of resuming; ranges asked: %v", ranges)
	}
	rec := w.download(w.reader, tinyID, tinyID+"-encoder.onnx", nil)
	if rec.Code != 200 || sumHex(rec.Body.Bytes()) != sumHex(w.data[tinyID+"-encoder.onnx"]) {
		t.Fatalf("the resumed file is not the file: %d", rec.Code)
	}
	for _, n := range w.onDisk(tinyID) {
		if strings.HasSuffix(n, ".part") {
			t.Fatalf("a temp file is left behind: %s", n)
		}
	}
}

func TestAPhoneCanAskForARangeAndGetExactlyThoseBytes(t *testing.T) {
	w := newSpeechWorld(t)
	w.fetch(tinyID)
	name := tinyID + "-encoder.onnx"
	want := w.data[name]

	rec := w.download(w.reader, tinyID, name, map[string]string{"Range": "bytes=100-299", "Accept-Encoding": "gzip"})
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("a range request answered %d", rec.Code)
	}
	if string(rec.Body.Bytes()) != string(want[100:300]) {
		t.Fatalf("the range holds the wrong bytes")
	}
	if cr := rec.Header().Get("Content-Range"); cr != "bytes 100-299/"+strconv.Itoa(len(want)) {
		t.Fatalf("Content-Range %q", cr)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("a model file was compressed in transit: %q", rec.Header().Get("Content-Encoding"))
	}
	etag := rec.Header().Get("ETag")
	if etag != `"`+sumHex(want)+`"` {
		t.Fatalf("ETag %q is not the file's sha256", etag)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=31536000") {
		t.Fatalf("Cache-Control %q is not a long cache", cc)
	}

	// Resume from the end of what a phone already has.
	tail := w.download(w.reader, tinyID, name, map[string]string{"Range": "bytes=" + strconv.Itoa(len(want)-50) + "-"})
	if tail.Code != http.StatusPartialContent || string(tail.Body.Bytes()) != string(want[len(want)-50:]) {
		t.Fatalf("resuming the tail: %d, %d bytes", tail.Code, tail.Body.Len())
	}
	// A phone that already holds the file is told so, for nothing.
	if again := w.download(w.reader, tinyID, name, map[string]string{"If-None-Match": etag}); again.Code != http.StatusNotModified {
		t.Fatalf("asking again with the ETag answered %d", again.Code)
	}
	// A phone that is signed out gets nothing.
	if rec := w.download(&testClient{t: t, h: w.admin.h}, tinyID, name, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("a signed-out request answered %d", rec.Code)
	}
}

func TestOnlyAnAdminCanFetchOrDeleteAModel(t *testing.T) {
	w := newSpeechWorld(t)
	w.reader.mustDo("POST", "/admin/models/speech/"+tinyID+"/fetch", nil, http.StatusForbidden)
	w.reader.mustDo("DELETE", "/admin/models/speech/"+tinyID, nil, http.StatusForbidden)
	if w.hf.total() != 0 || w.state(tinyID).State != "absent" {
		t.Fatalf("a refused reader still started something: %d calls, %s", w.hf.total(), w.state(tinyID).State)
	}

	w.fetch(tinyID)
	w.reader.mustDo("DELETE", "/admin/models/speech/"+tinyID, nil, http.StatusForbidden)
	if w.state(tinyID).State != "ready" {
		t.Fatalf("a reader's refused delete removed the model")
	}
	// The admin can, and it is gone.
	w.admin.mustDo("DELETE", "/admin/models/speech/"+tinyID, nil, http.StatusOK)
	if w.state(tinyID).State != "absent" || len(w.onDisk(tinyID)) != 0 {
		t.Fatalf("after the admin's delete: %s, %v", w.state(tinyID).State, w.onDisk(tinyID))
	}
	if rec := w.download(w.reader, tinyID, tinyID+"-encoder.onnx", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("a deleted model is still served (%d)", rec.Code)
	}
}

func TestAnUnknownModelOrFileIsNotFound(t *testing.T) {
	w := newSpeechWorld(t)
	w.fetch(tinyID)
	// Files that exist beside the model's own, which a name read from the path would reach.
	root := filepath.Join(w.srv.DataDir, "models", "speech")
	for _, p := range []string{filepath.Join(root, "outside.txt"), filepath.Join(root, tinyID, "stray.txt")} {
		if err := os.WriteFile(p, []byte("not a model file"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w.admin.mustDo("POST", "/admin/models/speech/nope/fetch", nil, http.StatusNotFound)
	w.admin.mustDo("DELETE", "/admin/models/speech/nope", nil, http.StatusNotFound)
	for _, c := range []struct{ id, name string }{
		{"nope", "x"},
		{tinyID, "nope.onnx"},
		{tinyID, "..%2f" + tinyID + "-tokens.txt"}, // a literal ../ is cleaned and redirected by the mux before any handler
		{tinyID, "..%2foutside.txt"},
		{tinyID, "stray.txt"},
		{tinyID, baseID + "-tokens.txt"}, // a real file of the other model
		{baseID, baseID + "-tokens.txt"}, // a real file of a model that is not fetched
	} {
		if rec := w.download(w.reader, c.id, c.name, nil); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s/files/%s answered %d, want 404", c.id, c.name, rec.Code)
		}
	}
}

func TestOfflineModeRefusesTheFetchBeforeAnyCallLeaves(t *testing.T) {
	w := newSpeechWorld(t)
	t.Setenv("TIPPANI_OFFLINE", "1")
	rec := w.admin.mustDo("POST", "/admin/models/speech/"+tinyID+"/fetch", nil, http.StatusServiceUnavailable)
	if !strings.Contains(rec.Body.String(), "offline mode") {
		t.Fatalf("the refusal does not say why: %s", rec.Body)
	}
	if w.hf.total() != 0 || w.state(tinyID).State != "absent" {
		t.Fatalf("offline, %d calls left and the model reads %s", w.hf.total(), w.state(tinyID).State)
	}
}

func TestAJobStartedBeforeTheSwitchIsStillRefusedAtTheGate(t *testing.T) {
	w := newSpeechWorld(t)
	m := w.cat[0]
	t.Setenv("TIPPANI_OFFLINE", "1")
	// The route refuses first; this goes round it, as a job queued before the switch was thrown would arrive.
	err := w.srv.speechStore.Fetch(t.Context(), m, &speechmodels.Fetcher{Client: w.srv.speechClient, Base: w.hf.URL, Wait: 1, Attempts: 2})
	if err == nil || w.hf.total() != 0 {
		t.Fatalf("offline, the fetch client reached Hugging Face %d times (err %v)", w.hf.total(), err)
	}
}

func TestAModelBeingFetchedIsFetchingOnceAndCannotBeDeletedUnderTheDownload(t *testing.T) {
	w := newSpeechWorld(t)
	path := "/t/tiny/resolve/main/" + tinyID + "-encoder.onnx"
	started, release := make(chan struct{}), make(chan struct{})
	w.hf.mu.Lock()
	w.hf.started[path], w.hf.gate[path] = started, release
	w.hf.mu.Unlock()

	first := decode[fetchOut](t, w.admin.mustDo("POST", "/admin/models/speech/"+tinyID+"/fetch", nil, http.StatusAccepted))
	<-started
	if m := w.list(w.reader)[tinyID]; m.State != "fetching" {
		t.Fatalf("mid-download the model reads %s", m.State)
	}
	// Pressing again is answered with the job already running, not a second download.
	second := decode[fetchOut](t, w.admin.mustDo("POST", "/admin/models/speech/"+tinyID+"/fetch", nil, http.StatusOK))
	if !second.Running || second.JobID != first.JobID {
		t.Fatalf("a second press started %+v beside %+v", second, first)
	}
	w.admin.mustDo("DELETE", "/admin/models/speech/"+tinyID, nil, http.StatusConflict)

	close(release)
	if job := w.admin.jobEnded(first.JobID); job.State != "succeeded" {
		t.Fatalf("the fetch ended %s", job.State)
	}
	w.hf.mu.Lock()
	hits := w.hf.hits[path]
	w.hf.mu.Unlock()
	if hits != 1 || w.state(tinyID).State != "ready" {
		t.Fatalf("the big file was asked for %d times, the model reads %s", hits, w.state(tinyID).State)
	}
}

func TestAReadyModelIsStillReadyAfterARestartAndATamperedOneIsNot(t *testing.T) {
	w := newSpeechWorld(t)
	w.fetch(tinyID)
	w.fetch(baseID)

	// A restart: nothing the running server remembered survives, the disk is all there is.
	w.srv.speechStore = speechmodels.NewStore(w.srv.DataDir)
	w.srv.speechFailed = nil
	if got := w.list(w.reader); got[tinyID].State != "ready" || got[baseID].State != "ready" {
		t.Fatalf("after a restart: tiny %s, base %s", got[tinyID].State, got[baseID].State)
	}
	if rec := w.download(w.reader, tinyID, tinyID+"-tokens.txt", nil); rec.Code != 200 {
		t.Fatalf("a file of a model that survived the restart answered %d", rec.Code)
	}

	// The same length, one byte different, put there by hand: it is not the file, so the model is not ready.
	p := filepath.Join(w.srv.DataDir, "models", "speech", baseID, baseID+"-encoder.onnx")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	b[3] ^= 0xff
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	w.srv.speechStore = speechmodels.NewStore(w.srv.DataDir)
	got := w.list(w.reader)
	if got[baseID].State == "ready" || got[tinyID].State != "ready" {
		t.Fatalf("after tampering: base %s, tiny %s", got[baseID].State, got[tinyID].State)
	}
	if rec := w.download(w.reader, baseID, baseID+"-tokens.txt", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("a model with a bad file still serves its other files (%d)", rec.Code)
	}
}

func TestTheModelsAreNotInABackupAndARestoreLeavesThemAlone(t *testing.T) {
	// Declared above: controlEntry is the one place this is decided short of building an archive.
	w := newSpeechWorld(t)
	if !w.srv.controlEntry("models") {
		t.Fatal("the models folder would be archived and swapped by a restore")
	}
	if w.srv.controlEntry("MediaCover") {
		t.Fatal("the covers folder became a control entry")
	}
}

func TestTheCapabilitiesSayThisServerHoldsSpeechModels(t *testing.T) {
	w := newSpeechWorld(t)
	got := decode[struct {
		Revision int      `json:"api_revision"`
		Features []string `json:"features"`
	}](t, w.reader.mustDo("GET", "/capabilities", nil, http.StatusOK))
	has := false
	for _, f := range got.Features {
		has = has || f == "speech-models"
	}
	if got.Revision < 16 || !has {
		t.Fatalf("capabilities say revision %d, features %v", got.Revision, got.Features)
	}
}

// THE REAL CATALOGUE, as a phone reads it from the list route: whichever Whisper a reader chooses comes with the
// two voice models, under the names the phone looks for. (The catalogue under test is the compiled-in one; nothing
// is fetched.)
func TestEveryModelOnOfferListsTheVoiceModelsUnderNamesThePhoneFinds(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	admin := signupAdmin(t, h)
	phone := addUser(t, h, admin, "bob")
	out := decode[struct {
		Models []speechModelOut `json:"models"`
	}](t, phone.mustDo("GET", "/models/speech", nil, http.StatusOK))
	if len(out.Models) < 4 {
		t.Fatalf("the server offers %d models", len(out.Models))
	}
	for _, m := range out.Models {
		var seg, spk int
		for _, f := range m.Files {
			n := strings.ToLower(f.Name)
			if strings.Contains(n, "segmentation") && strings.HasSuffix(n, ".onnx") {
				seg++
			}
			for _, w := range []string{"speaker", "embedding", "titanet", "voxceleb", "eres2net", "campplus"} {
				if strings.Contains(n, w) && !strings.Contains(n, "segmentation") && strings.HasSuffix(n, ".onnx") {
					spk++
					break
				}
			}
		}
		if seg != 1 || spk != 1 || m.State != "absent" {
			t.Errorf("%s: %d segmentation, %d speaker files, state %s, files %+v", m.ID, seg, spk, m.State, m.Files)
		}
		if !strings.Contains(m.Licence, "pyannote") || !strings.Contains(m.Licence, "WeSpeaker") {
			t.Errorf("%s does not say the licence of the voice models: %q", m.ID, m.Licence)
		}
	}
}

// A file the phone must find by a word in its name is often called something else upstream (`model.onnx`), and a
// third party's repository is fetched at the commit that was checked. The phone downloads it by the name the list
// gave, and the server asked upstream for the other one.
func TestAFileIsServedUnderItsOwnNameAndFetchedUnderTheUpstreamOne(t *testing.T) {
	w := newSpeechWorld(t)
	body := bytesOf(7, 30_000)
	w.hf.files["/t/seg/resolve/abc123/model.onnx"] = body
	w.srv.speechCatalog = []speechmodels.Model{{
		ID: "voices", Language: "en", Licence: "Test licence", Repo: "t/seg",
		Files: []speechmodels.File{{Name: "pyannote-segmentation-3-0.onnx", Remote: "model.onnx", Repo: "t/seg", Rev: "abc123", Size: int64(len(body)), SHA256: sumHex(body)}},
	}}

	if job := w.fetch("voices"); job.State != "succeeded" {
		t.Fatalf("the fetch ended %s: %+v", job.State, job)
	}
	rec := w.download(w.reader, "voices", "pyannote-segmentation-3-0.onnx", nil)
	if rec.Code != 200 || sumHex(rec.Body.Bytes()) != sumHex(body) {
		t.Fatalf("the phone's download: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	if rec := w.download(w.reader, "voices", "model.onnx", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("the upstream name is served too: %d", rec.Code)
	}
	if got := w.onDisk("voices"); len(got) != 1 || got[0] != "pyannote-segmentation-3-0.onnx" {
		t.Fatalf("on disk: %v", got)
	}
}
