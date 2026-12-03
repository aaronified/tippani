package speechmodels

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tippani/internal/outbound"
)

// NewClient is the one outbound client of this package. It carries the offline gate, so TIPPANI_OFFLINE refuses it.
// There is no overall timeout, because a model is over a hundred megabytes on a slow line; a stalled download is
// ended by the idle limit in Fetch instead.
func NewClient() *http.Client {
	return &http.Client{
		Transport: outbound.Transport(&http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			DisableCompression:    true,
		}),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			// A model must not be taken over a plain connection because a redirect said so.
			if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("redirected to a connection that is not encrypted")
			}
			return nil
		},
	}
}

// MismatchError is a file that arrived whole but is not the file the catalogue pins.
type MismatchError struct {
	File      string
	Got, Want string
	// GotSize and WantSize differ when the length was wrong, in which case the sum was not read.
	GotSize, WantSize int64
}

func (e *MismatchError) Error() string {
	if e.GotSize != e.WantSize {
		return fmt.Sprintf("%s is %d bytes, not the %d this server expects", e.File, e.GotSize, e.WantSize)
	}
	return fmt.Sprintf("%s has checksum %s, not the %s this server expects", e.File, e.Got, e.Want)
}

// Words is the error for the person who pressed the button.
func (e *MismatchError) Words() string {
	return "The file " + e.File + " from Hugging Face is not the file this version of Tippani expects, so nothing was kept. " +
		"Hugging Face may have changed it. Update Tippani and try again."
}

// ErrStopped is a fetch ended because the job was stopped. What was downloaded stays, to resume from.
var ErrStopped = errors.New("stopped")

// Fetcher gets a model's files from Base.
type Fetcher struct {
	Client *http.Client
	// Base is HuggingFace in production.
	Base string
	// Logf says what is happening, one plain line at a time.
	Logf func(format string, args ...any)
	// Progress is told how many files are done of how many.
	Progress func(done, total int)
	// Stopping is asked between reads: true ends the fetch with ErrStopped.
	Stopping func() bool
	// Attempts is how many times one file is tried when the connection fails (default 3), waiting Wait (default
	// 2 s) times the try number between them. Each try resumes where the last one ended.
	Attempts int
	Wait     time.Duration
	// Idle is how long a download may send nothing before it is given up (default 60 s).
	Idle time.Duration
}

func (f *Fetcher) logf(format string, args ...any) {
	if f.Logf != nil {
		f.Logf(format, args...)
	}
}

// Fetch brings every file of m that is not ready into the store, one at a time. A checksum that differs removes
// everything held for m and returns a *MismatchError. Any other failure keeps the partial download, so the next
// fetch resumes it.
func (st *Store) Fetch(ctx context.Context, m Model, f *Fetcher) error {
	if f.Client == nil {
		f.Client = NewClient()
	}
	if f.Base == "" {
		f.Base = HuggingFace
	}
	if f.Attempts <= 0 {
		f.Attempts = 3
	}
	if f.Wait == 0 {
		f.Wait = 2 * time.Second
	}
	if f.Idle <= 0 {
		f.Idle = 60 * time.Second
	}
	if err := os.MkdirAll(st.Dir(m.ID), 0o700); err != nil {
		return fmt.Errorf("the folder for the model could not be made: %w", err)
	}
	st.sweep(m)
	done := 0
	for _, file := range m.Files {
		if f.Stopping != nil && f.Stopping() {
			return ErrStopped
		}
		if f.Progress != nil {
			f.Progress(done, len(m.Files))
		}
		if st.FileReady(m, file) {
			f.logf("%s is already here", file.Name)
			done++
			continue
		}
		err := st.fetchFile(ctx, m, file, f)
		var mm *MismatchError
		switch {
		case errors.As(err, &mm):
			f.logf("%s", mm.Error())
			_ = st.Remove(m)
			return err
		case err != nil:
			return err
		}
		done++
	}
	if f.Progress != nil {
		f.Progress(done, len(m.Files))
	}
	return nil
}

// sweep removes what the catalogue does not name from the model's folder: a temp file of a name that is no longer a
// file of this model, or anything else that wandered in.
func (st *Store) sweep(m Model) {
	entries, err := os.ReadDir(st.Dir(m.ID))
	if err != nil {
		return
	}
	for _, e := range entries {
		keep := false
		for _, file := range m.Files {
			if e.Name() == file.Name || e.Name() == file.Name+".part" {
				keep = true
			}
		}
		if !keep {
			_ = os.RemoveAll(filepath.Join(st.Dir(m.ID), e.Name()))
		}
	}
}

func (st *Store) fetchFile(ctx context.Context, m Model, file File, f *Fetcher) error {
	final := st.Path(m, file)
	part := final + ".part"
	url := file.URL(f.Base)
	var err error
	for try := 1; try <= f.Attempts; try++ {
		if try > 1 {
			f.logf("trying %s again (%d of %d)", file.Name, try, f.Attempts)
			select {
			case <-time.After(f.Wait * time.Duration(try-1)):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		err = download(ctx, f, url, part, file)
		if err == nil || errors.Is(err, ErrStopped) || ctx.Err() != nil {
			break
		}
		var perm *permanentError
		if errors.As(err, &perm) {
			err = perm.error
			break
		}
		f.logf("%s: %v", file.Name, err)
	}
	if err != nil {
		if ctx.Err() != nil && !errors.Is(err, ErrStopped) {
			return ctx.Err()
		}
		return err
	}
	// Whatever the .part holds now has the right length. Whether it is the right file is a question for the sum.
	sum, err := SumFile(part)
	if err != nil {
		return fmt.Errorf("the downloaded file could not be read back: %w", err)
	}
	if sum != file.SHA256 {
		_ = os.Remove(part)
		return &MismatchError{File: file.Name, Got: sum, Want: file.SHA256, GotSize: file.Size, WantSize: file.Size}
	}
	if err := os.Rename(part, final); err != nil {
		// Windows will not rename over a file that is there.
		_ = os.Remove(final)
		if err := os.Rename(part, final); err != nil {
			return fmt.Errorf("the checked file could not be put in place: %w", err)
		}
	}
	f.logf("%s kept, checksum %s", file.Name, shortSum(sum))
	return nil
}

func shortSum(s string) string {
	if len(s) > 12 {
		return s[:12] + "..."
	}
	return s
}

// permanentError is a failure another try would not change.
type permanentError struct{ error }

// download fills part from url, resuming what is already there. It returns nil when part holds exactly file.Size
// bytes.
func download(ctx context.Context, f *Fetcher, url, part string, file File) error {
	have := int64(0)
	if info, err := os.Stat(part); err == nil {
		have = info.Size()
	}
	switch {
	case have > file.Size:
		_ = os.Remove(part)
		have = 0
	case have == file.Size:
		return nil
	}
	// The idle limit: the request is cancelled when no byte has arrived for f.Idle, from the first header on.
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	idle := time.AfterFunc(f.Idle, cancel)
	defer idle.Stop()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return &permanentError{err}
	}
	if have > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(have, 10)+"-")
		f.logf("resuming %s from %d of %d bytes", file.Name, have, file.Size)
	} else {
		f.logf("fetching %s (%d bytes)", file.Name, file.Size)
	}
	resp, err := f.Client.Do(req)
	if err != nil {
		if errors.Is(err, outbound.ErrOffline) {
			return &permanentError{err}
		}
		return err
	}
	defer resp.Body.Close()
	flags := os.O_WRONLY | os.O_CREATE
	switch {
	case resp.StatusCode == http.StatusPartialContent && have > 0 && startsAt(resp.Header.Get("Content-Range"), have):
		flags |= os.O_APPEND
	case resp.StatusCode == http.StatusOK:
		// The server sent the whole file, whatever was asked of it.
		flags |= os.O_TRUNC
	case resp.StatusCode == http.StatusRequestedRangeNotSatisfiable:
		_ = os.Remove(part)
		return errors.New("the server would not resume; starting again")
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return &permanentError{fmt.Errorf("Hugging Face does not give out %s (it answered %d)", file.Name, resp.StatusCode)}
	default:
		return fmt.Errorf("Hugging Face answered %d for %s", resp.StatusCode, file.Name)
	}
	out, err := os.OpenFile(part, flags, 0o600)
	if err != nil {
		return &permanentError{fmt.Errorf("the download could not be written: %w", err)}
	}
	buf := make([]byte, 256<<10)
	for {
		if f.Stopping != nil && f.Stopping() {
			_ = out.Close()
			return ErrStopped
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			idle.Reset(f.Idle)
			if _, werr := out.Write(buf[:n]); werr != nil {
				_ = out.Close()
				return &permanentError{fmt.Errorf("the download could not be written: %w", werr)}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			_ = out.Close()
			if ctx.Err() == nil && reqCtx.Err() != nil {
				return errors.New("the download stalled")
			}
			return rerr
		}
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return &permanentError{err}
	}
	if err := out.Close(); err != nil {
		return &permanentError{err}
	}
	info, err := os.Stat(part)
	if err != nil {
		return &permanentError{err}
	}
	switch {
	case info.Size() < file.Size:
		return fmt.Errorf("the connection ended early at %d of %d bytes", info.Size(), file.Size)
	case info.Size() > file.Size:
		_ = os.Remove(part)
		return &permanentError{&MismatchError{File: file.Name, GotSize: info.Size(), WantSize: file.Size}}
	}
	return nil
}

// startsAt is whether a Content-Range header ("bytes 100-199/200") begins at offset.
func startsAt(header string, offset int64) bool {
	rest, ok := strings.CutPrefix(header, "bytes ")
	if !ok {
		return false
	}
	first, _, _ := strings.Cut(rest, "-")
	n, err := strconv.ParseInt(strings.TrimSpace(first), 10, 64)
	return err == nil && n == offset
}
