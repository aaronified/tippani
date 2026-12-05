package speechmodels

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store is where the models live: <data dir>/models/speech/<id>/<file>.
//
// A file is in its final place only when it is complete and its sha256 is the pinned one: it is downloaded to
// <name>.part, checked, then renamed. So what the disk says is what is ready, and it survives a restart with no
// record kept anywhere else.
type Store struct {
	root string

	mu       sync.Mutex
	verified map[string]stamp
}

// stamp is a file the checksum was last read over. A same-sized file with a new modification time is read again.
type stamp struct {
	size int64
	mod  time.Time
	ok   bool
}

// NewStore is the store under dataDir.
func NewStore(dataDir string) *Store {
	return &Store{root: filepath.Join(dataDir, "models", "speech"), verified: map[string]stamp{}}
}

// Dir is the folder of one model. id must come from the catalogue.
func (st *Store) Dir(id string) string { return filepath.Join(st.root, id) }

// Path is where file f of m is kept once it is ready.
func (st *Store) Path(m Model, f File) string { return filepath.Join(st.Dir(m.ID), f.Name) }

// FileReady is whether f is on disk, whole, with the pinned checksum. The checksum is read once per file as it
// stands (its size and time), not on every call.
func (st *Store) FileReady(m Model, f File) bool {
	p := st.Path(m, f)
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() != f.Size {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if s, ok := st.verified[p]; ok && s.size == info.Size() && s.mod.Equal(info.ModTime()) {
		return s.ok
	}
	sum, err := SumFile(p)
	ok := err == nil && sum == f.SHA256
	st.verified[p] = stamp{size: info.Size(), mod: info.ModTime(), ok: ok}
	return ok
}

// Ready is whether every file of m is ready.
func (st *Store) Ready(m Model) bool {
	for _, f := range m.Files {
		if !st.FileReady(m, f) {
			return false
		}
	}
	return true
}

// Remove deletes everything held for m, partial downloads included.
func (st *Store) Remove(m Model) error {
	err := os.RemoveAll(st.Dir(m.ID))
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, f := range m.Files {
		delete(st.verified, st.Path(m, f))
	}
	return err
}

// SumFile is the lower-case hex sha256 of the file at path.
func SumFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
