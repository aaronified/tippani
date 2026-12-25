// Package translate runs a LibreTranslate engine on demand, for one pair of languages at a time.
//
// THE ENGINE IS NOT A SERVICE. Nothing here starts at boot, keeps a model in memory, or wakes on a clock: a request
// that needs a translation starts the operator's `libretranslate` program, asks it once, and stops it before the
// request returns. That is the rule the server holds itself to ("nothing runs unless a person or the app's own
// lookup started it") and it is also why the cost is bearable: an engine holds every model it loads in memory, so it
// is asked to load only the pair in question (plus English, which Argos pivots through) and it is gone a moment later.
//
// ONE AT A TIME, across the whole server. Two engines loaded at once is the memory the owner asked not to spend, so a
// request waits for the one before it (and gives up when its own caller does); a short queue keeps a stuck engine
// from piling up waiters.
//
// THE MODELS ARE FETCHED THE FIRST TIME A PAIR IS MET and stay on disk (Dir). Argos downloads them, not this server,
// so the fetch cannot go through the outbound gate; this package honours the gate's switch instead and never asks
// for a download while TIPPANI_OFFLINE is on.
package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

var (
	// ErrNotInstalled: no engine command is configured on this server.
	ErrNotInstalled = errors.New("translate: no engine is installed on this server")
	// ErrBusy: too many requests are already waiting for the engine.
	ErrBusy = errors.New("translate: the engine is busy")
	// ErrUnsupported: the engine has no model for this pair (and could not fetch one).
	ErrUnsupported = errors.New("translate: that pair of languages is not available")
	// ErrBadRequest: an empty text, a language code that is not one, or the same language twice.
	ErrBadRequest = errors.New("translate: the text or the languages are not usable")
	// ErrTooLong: the text is longer than one request may carry.
	ErrTooLong = errors.New("translate: the text is too long")
)

// MaxText is the longest text one request may translate. A quote is a passage; a pasted book is not a quote.
const MaxText = 20000

// maxWaiting is how many requests may queue behind the one running.
const maxWaiting = 4

var codeRe = regexp.MustCompile(`^[a-z]{2,3}$`)

// Engine runs the operator's LibreTranslate program on demand.
type Engine struct {
	// Command is the program to run (`libretranslate`, or a wrapper script). Empty means no engine is installed.
	Command string
	// Dir is where the models and the record of which pairs were fetched live.
	Dir string
	// Offline reports whether the server must not reach the internet (TIPPANI_OFFLINE); nil means online.
	Offline func() bool
	// Ready is how long to wait for the engine to start answering; zero means three minutes (a model loads from disk).
	Ready time.Duration

	slot    chan struct{}
	waiting atomic.Int32
}

// New builds an engine. command may be empty, which makes Available false.
func New(command, dir string, offline func() bool) *Engine {
	return &Engine{Command: strings.TrimSpace(command), Dir: dir, Offline: offline, slot: make(chan struct{}, 1)}
}

// Available is whether an engine program is configured.
func (e *Engine) Available() bool { return e != nil && e.Command != "" }

// Code makes a language code usable: lower case, the primary subtag only ("pt-BR" is "pt").
func Code(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	return s, codeRe.MatchString(s)
}

func (e *Engine) fetched(from, to string) string {
	return filepath.Join(e.Dir, "fetched", from+"-"+to)
}

// Translate returns text translated from one language into another. It starts the engine, asks once and stops it.
func (e *Engine) Translate(ctx context.Context, from, to, text string) (string, error) {
	if !e.Available() {
		return "", ErrNotInstalled
	}
	f, okF := Code(from)
	t, okT := Code(to)
	text = strings.TrimSpace(text)
	if !okF || !okT || f == t || text == "" {
		return "", ErrBadRequest
	}
	if len(text) > MaxText {
		return "", ErrTooLong
	}
	// one at a time: wait for the engine, unless too many are already waiting
	if e.waiting.Add(1) > maxWaiting {
		e.waiting.Add(-1)
		return "", ErrBusy
	}
	select {
	case e.slot <- struct{}{}:
		e.waiting.Add(-1)
	case <-ctx.Done():
		e.waiting.Add(-1)
		return "", ctx.Err()
	}
	defer func() { <-e.slot }()
	return e.run(ctx, f, t, text)
}

// loaded is the languages the engine is asked to hold: the pair, and English because Argos pivots through it when
// there is no direct model.
func loaded(from, to string) string {
	set := []string{from, to}
	if from != "en" && to != "en" {
		set = append(set, "en")
	}
	return strings.Join(set, ",")
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func (e *Engine) run(ctx context.Context, from, to, text string) (string, error) {
	port, err := freePort()
	if err != nil {
		return "", err
	}
	args := []string{
		"--host", "127.0.0.1", "--port", fmt.Sprint(port),
		"--load-only", loaded(from, to),
		"--disable-web-ui", "--disable-files-translation",
	}
	_, seen := os.Stat(e.fetched(from, to))
	firstTime := seen != nil
	offline := e.Offline != nil && e.Offline()
	if firstTime && !offline {
		args = append(args, "--update-models")
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(runCtx, e.Command, args...)
	cmd.Env = append(os.Environ(),
		"XDG_DATA_HOME="+filepath.Join(e.Dir, "data"),
		"XDG_CACHE_HOME="+filepath.Join(e.Dir, "cache"),
		"ARGOS_PACKAGES_DIR="+filepath.Join(e.Dir, "packages"),
	)
	var tail bytes.Buffer
	cmd.Stderr = &limited{w: &tail, max: 4096}
	cmd.Stdout = io.Discard
	// Wait also waits for every holder of that pipe, and a wrapper's child is one. This stops it waiting for good.
	cmd.WaitDelay = 2 * time.Second
	if err := os.MkdirAll(e.Dir, 0o755); err != nil {
		return "", err
	}
	// the cancel below needs this process alive to run; a server that is killed takes the engine with it this way
	defer dieWithServer(cmd)()
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("translate: the engine would not start: %w", err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	// the engine stops before this returns, however it returns
	defer func() {
		cancel()
		<-exited
	}()

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 5 * time.Minute}
	wait := e.Ready
	if wait == 0 {
		wait = 3 * time.Minute
	}
	if err := ready(ctx, client, base, wait, exited, &tail); err != nil {
		return "", err
	}
	out, err := ask(ctx, client, base, from, to, text)
	if err != nil {
		return "", err
	}
	if firstTime {
		_ = os.MkdirAll(filepath.Dir(e.fetched(from, to)), 0o755)
		_ = os.WriteFile(e.fetched(from, to), []byte(time.Now().UTC().Format(time.RFC3339)), 0o644)
	}
	return out, nil
}

func ready(ctx context.Context, c *http.Client, base string, wait time.Duration, exited <-chan struct{}, tail *bytes.Buffer) error {
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/languages", nil)
		if resp, err := c.Do(req); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-exited:
			return fmt.Errorf("translate: the engine stopped before it was ready: %s", strings.TrimSpace(tail.String()))
		case <-deadline.C:
			return errors.New("translate: the engine did not become ready in time")
		case <-tick.C:
		}
	}
}

func ask(ctx context.Context, c *http.Client, base, from, to, text string) (string, error) {
	body, _ := json.Marshal(map[string]string{"q": text, "source": from, "target": to, "format": "text"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/translate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var got struct {
		Text  string `json:"translatedText"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&got); err != nil {
		return "", fmt.Errorf("translate: the engine's answer was not readable: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		// a pair with no model is the engine saying so in words; anything else is the engine failing
		if resp.StatusCode == http.StatusBadRequest && strings.Contains(strings.ToLower(got.Error), "not supported") {
			return "", ErrUnsupported
		}
		return "", fmt.Errorf("translate: the engine answered %d: %s", resp.StatusCode, got.Error)
	}
	if strings.TrimSpace(got.Text) == "" {
		return "", errors.New("translate: the engine returned nothing")
	}
	return got.Text, nil
}

// limited keeps the last bytes written, so an engine that dies leaves a reason to log without unbounded memory.
type limited struct {
	w   *bytes.Buffer
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	l.w.Write(p)
	if over := l.w.Len() - l.max; over > 0 {
		l.w.Next(over)
	}
	return len(p), nil
}
