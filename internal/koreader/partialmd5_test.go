package koreader

// What this knows, and why nothing observable could serve: PartialMD5 is the observable unit. Its
// promise is KOReader's util.partialMD5, so the expected values are computed here the way
// KOReader's Lua does it, by seeking a real file and reading, from a literal list of offsets.

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

var koreaderOffsets = []int64{0, 1024, 4096, 16384, 65536, 262144, 1048576, 4194304, 16777216, 67108864, 268435456, 1073741824}

// luaPartialMD5 reads the file as KOReader does: seek, read up to 1024, stop when nothing comes back.
func luaPartialMD5(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := md5.New()
	for _, off := range koreaderOffsets {
		if _, err := f.Seek(off, 0); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 1024)
		n, _ := f.Read(b)
		if n == 0 {
			break
		}
		h.Write(b[:n])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestPartialMD5MatchesKOReadersOwnReading(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	// Sizes on both sides of every sample edge, an empty file, and one that ends mid-sample.
	for _, size := range []int{0, 1, 1023, 1024, 1025, 2047, 2048, 4096, 5119, 5120, 16384, 17407, 17408, 70000, 262144, 263167, 263168, 3 << 20} {
		data := make([]byte, size)
		rng.Read(data)
		p := filepath.Join(t.TempDir(), "book.epub")
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := PartialMD5(bytes.NewReader(data), int64(size))
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if want := luaPartialMD5(t, p); got != want {
			t.Fatalf("size %d: got %s, KOReader reads %s", size, got, want)
		}
	}
}

func TestPartialMD5OfNothingIsTheEmptyHash(t *testing.T) {
	got, err := PartialMD5(bytes.NewReader(nil), 0)
	if err != nil || got != "d41d8cd98f00b204e9800998ecf8427e" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestPartialMD5ReadsOnlyTheSamples(t *testing.T) {
	// Bytes between the samples are not part of the answer, which is the whole reason it is cheap.
	a := make([]byte, 20000)
	b := make([]byte, 20000)
	b[3000], b[10000] = 9, 9 // inside the gaps 2048..4096 and 5120..16384
	ha, _ := PartialMD5(bytes.NewReader(a), int64(len(a)))
	hb, _ := PartialMD5(bytes.NewReader(b), int64(len(b)))
	if ha != hb {
		t.Fatal("a byte outside every sample changed the hash")
	}
	b[1500] = 9 // inside the sample at 1024
	hb, _ = PartialMD5(bytes.NewReader(b), int64(len(b)))
	if ha == hb {
		t.Fatal("a byte inside a sample did not change the hash")
	}
}
