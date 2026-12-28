package httpapi

// The speech models the Android app downloads from this server and runs itself (ADR-0941). The server never
// transcribes: it fetches the files once from Hugging Face, checks each against a pinned sha256, and serves them to
// phones. Routes, all under /api:
//
//	GET    /models/speech                     the models on offer and the state of each (signed in)
//	GET    /models/speech/{id}/files/{name}   one file of a ready model, with Range and resume (signed in)
//	POST   /admin/models/speech/{id}/fetch    queue the fetch as a job of kind models.fetch (admin)
//	DELETE /admin/models/speech/{id}          delete the model's files (admin)
//
// Every id and file name is looked up in the catalogue compiled into the server (internal/speechmodels). A name from
// the path is never used to build a filesystem path.

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"tippani/internal/jobs"
	"tippani/internal/outbound"
	"tippani/internal/speechmodels"
	"tippani/internal/store"
)

const (
	speechFetchKind = "models.fetch"
	// speechModelsDirName is the data directory's top-level folder for the models. A backup leaves it out and a
	// restore leaves it in place (controlEntry).
	speechModelsDirName = "models"
	speechOfflineWords  = "This server is switched to offline mode, so it cannot download the speech model."
)

type speechFileView struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// speechModelView is one model of GET /models/speech.
type speechModelView struct {
	ID        string           `json:"id"`
	Language  string           `json:"language"`
	SizeBytes int64            `json:"size_bytes"`
	State     string           `json:"state"` // absent | fetching | ready | failed
	Message   string           `json:"message"`
	Files     []speechFileView `json:"files"`
	Licence   string           `json:"licence"`
	Source    string           `json:"source"`
}

func (s *Server) speechModels() []speechmodels.Model {
	if s.speechCatalog != nil {
		return s.speechCatalog
	}
	return speechmodels.Catalog()
}

func (s *Server) speechModel(id string) (speechmodels.Model, bool) {
	for _, m := range s.speechModels() {
		if m.ID == id {
			return m, true
		}
	}
	return speechmodels.Model{}, false
}

// liveSpeechJob is the queued or running fetch of model id, whoever started it, or 0.
func (s *Server) liveSpeechJob(id string) int64 {
	var jid int64
	err := s.Store.DB.QueryRow(heldCTE+`SELECT id FROM jobs WHERE kind = ? AND queued = 1 AND json_extract(params, '$.id') = ?
		AND `+shownState+` IN ('queued', 'running') ORDER BY id DESC LIMIT 1`, jobs.HeldJSON(s.heldStops()), speechFetchKind, id).Scan(&jid)
	if err != nil {
		return 0
	}
	return jid
}

func (s *Server) speechFailure(id string) string {
	s.speechMu.Lock()
	defer s.speechMu.Unlock()
	return s.speechFailed[id]
}

func (s *Server) setSpeechFailure(id, msg string) {
	s.speechMu.Lock()
	defer s.speechMu.Unlock()
	if msg == "" {
		delete(s.speechFailed, id)
		return
	}
	if s.speechFailed == nil {
		s.speechFailed = map[string]string{}
	}
	s.speechFailed[id] = msg
}

// speechBegin claims the fetch of one model, so two never write the same files. A second claim fails.
func (s *Server) speechBegin(id string) bool {
	s.speechMu.Lock()
	defer s.speechMu.Unlock()
	if s.speechRunning[id] {
		return false
	}
	if s.speechRunning == nil {
		s.speechRunning = map[string]bool{}
	}
	s.speechRunning[id] = true
	return true
}

func (s *Server) speechEnd(id string) {
	s.speechMu.Lock()
	defer s.speechMu.Unlock()
	delete(s.speechRunning, id)
}

// speechState is the state of model m as the disk and the queue say it now.
func (s *Server) speechState(m speechmodels.Model) (state, message string) {
	switch {
	case s.speechStore.Ready(m):
		return "ready", ""
	case s.liveSpeechJob(m.ID) != 0:
		return "fetching", ""
	}
	if msg := s.speechFailure(m.ID); msg != "" {
		return "failed", msg
	}
	return "absent", ""
}

func (s *Server) speechView(m speechmodels.Model) speechModelView {
	v := speechModelView{
		ID: m.ID, Language: m.Language, SizeBytes: m.SizeBytes(), Files: []speechFileView{},
		Licence: m.Licence, Source: m.Source(),
	}
	v.State, v.Message = s.speechState(m)
	for _, f := range m.Files {
		v.Files = append(v.Files, speechFileView{Name: f.Name, Size: f.Size, SHA256: f.SHA256})
	}
	return v
}

func (s *Server) handleSpeechModels(w http.ResponseWriter, r *http.Request) {
	out := []speechModelView{}
	for _, m := range s.speechModels() {
		out = append(out, s.speechView(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": out})
}

// handleSpeechFile serves one file of a model that is ready. The ETag is the file's sha256, which is pinned, so a
// phone that has the file can ask for it again for nothing and a half-finished download resumes with Range.
func (s *Server) handleSpeechFile(w http.ResponseWriter, r *http.Request) {
	m, ok := s.speechModel(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "no such speech model")
		return
	}
	file, ok := m.File(r.PathValue("name"))
	if !ok {
		writeErr(w, http.StatusNotFound, "no such file")
		return
	}
	if !s.speechStore.Ready(m) {
		writeErr(w, http.StatusNotFound, "that speech model is not on this server yet")
		return
	}
	f, err := os.Open(s.speechStore.Path(m, file))
	if err != nil {
		writeErr(w, http.StatusNotFound, "that speech model is not on this server yet")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		internalError(w, r, "speech file", err)
		return
	}
	// A file of this size outlives the server's 60 s write timeout on any real connection.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	h := w.Header()
	// Not a compressible type, so the gzip layer leaves it alone; the files are already compressed or are read in
	// ranges.
	h.Set("Content-Type", "application/octet-stream")
	h.Set("ETag", `"`+file.SHA256+`"`)
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, file.Name, info.ModTime(), f)
}

// handleSpeechFetch queues the fetch of one model as a job: in Settings > Jobs with a log, one at a time per model.
func (s *Server) handleSpeechFetch(w http.ResponseWriter, r *http.Request) {
	m, ok := s.speechModel(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "no such speech model")
		return
	}
	if s.Jobs == nil {
		noQueue(w)
		return
	}
	if s.speechStore.Ready(m) {
		writeJSON(w, http.StatusOK, map[string]any{"job_id": 0, "running": false, "state": "ready"})
		return
	}
	if outbound.Off() {
		writeErr(w, http.StatusServiceUnavailable, speechOfflineWords)
		return
	}
	if id := s.liveSpeechJob(m.ID); id != 0 {
		writeJSON(w, http.StatusOK, map[string]any{"job_id": id, "running": true, "state": "fetching"})
		return
	}
	id, err := s.Jobs.EnqueueContext(r.Context(), viewer(r), speechFetchKind, m.ID, struct {
		ID string `json:"id"`
	}{m.ID}, len(m.Files), nil)
	var dup *jobs.ErrDuplicate
	switch {
	case errors.As(err, &dup):
		writeJSON(w, http.StatusOK, map[string]any{"job_id": dup.ID, "running": true, "state": "fetching"})
	case store.IsBusy(err):
		writeErr(w, http.StatusServiceUnavailable, "The server is busy and could not start the download. Try again in a minute.")
	case err != nil:
		s.writeJobRefusal(w, r, err)
	default:
		writeJSON(w, http.StatusAccepted, map[string]any{"job_id": id, "running": false, "state": "fetching"})
	}
}

// handleSpeechDelete removes a model's files, a partial download included. It is refused while a fetch is running,
// which would write them straight back.
func (s *Server) handleSpeechDelete(w http.ResponseWriter, r *http.Request) {
	m, ok := s.speechModel(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "no such speech model")
		return
	}
	if s.liveSpeechJob(m.ID) != 0 {
		// `busy` says a job holds it, so a client with no jobs page can say so in its own words.
		writeJSON(w, http.StatusConflict, map[string]any{"error": "That model is being downloaded. Stop the download in Settings > Jobs first.", "busy": true})
		return
	}
	if err := s.speechStore.Remove(m); err != nil {
		internalError(w, r, "speech model delete", err)
		return
	}
	s.setSpeechFailure(m.ID, "")
	writeJSON(w, http.StatusOK, s.speechView(m))
}

// speechFetchResult is what one fetch did.
type speechFetchResult struct {
	Files   int  `json:"files"`
	Fetched int  `json:"fetched"`
	Stopped bool `json:"stopped"`
}

// runSpeechFetch is the models.fetch job.
func runSpeechFetch(s *Server, ctx context.Context, j *jobs.Job) error {
	var p struct {
		ID string `json:"id"`
	}
	if err := j.Params(&p); err != nil {
		return errors.New("the job did not say which model to fetch")
	}
	m, ok := s.speechModel(p.ID)
	if !ok {
		return errors.New("this server has no speech model called " + p.ID)
	}
	if !s.speechBegin(m.ID) {
		return errors.New("that speech model is already being downloaded")
	}
	defer s.speechEnd(m.ID)
	j.Subject(m.ID)
	s.setSpeechFailure(m.ID, "")
	if outbound.Off() {
		s.setSpeechFailure(m.ID, speechOfflineWords)
		return errors.New(speechOfflineWords)
	}
	res := speechFetchResult{Files: len(m.Files)}
	before := 0
	for _, f := range m.Files {
		if s.speechStore.FileReady(m, f) {
			before++
		}
	}
	j.Log(jobs.LevelInfo, "fetching speech model %s (%d files, %d MB) from Hugging Face", m.ID, len(m.Files), m.SizeBytes()>>20)
	fetcher := &speechmodels.Fetcher{
		Client: s.speechClient, Base: s.speechBase, Wait: s.speechWait,
		Logf:     func(format string, args ...any) { j.Log(jobs.LevelInfo, format, args...) },
		Progress: j.Progress,
		Stopping: j.Stopping,
	}
	err := s.speechStore.Fetch(ctx, m, fetcher)
	for _, f := range m.Files {
		if s.speechStore.FileReady(m, f) {
			res.Fetched++
		}
	}
	res.Fetched -= before
	switch {
	case errors.Is(err, speechmodels.ErrStopped):
		res.Stopped = true
		j.Log(jobs.LevelInfo, "stopped; what was downloaded is kept and the next fetch carries on from it")
		err = nil
	case err != nil:
		words := speechWords(err)
		s.setSpeechFailure(m.ID, words)
		if serr := j.SetResult(res); serr != nil {
			j.Log(jobs.LevelWarn, "the result could not be kept: %v", serr)
		}
		return errors.New(words)
	default:
		j.Log(jobs.LevelInfo, "speech model %s is ready", m.ID)
	}
	if serr := j.SetResult(res); serr != nil {
		j.Log(jobs.LevelWarn, "the result could not be kept: %v", serr)
	}
	return err
}

// speechWords is err for the person who pressed the button.
func speechWords(err error) string {
	var mm *speechmodels.MismatchError
	switch {
	case errors.As(err, &mm):
		return mm.Words()
	case errors.Is(err, outbound.ErrOffline):
		return speechOfflineWords
	case errors.Is(err, context.Canceled):
		return "The download was interrupted. Fetch it again to carry on from where it stopped."
	}
	return "The download did not finish: " + err.Error() + ". What arrived is kept; fetch again to carry on."
}
