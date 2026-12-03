package speechmodels

// THE COMPILED-IN CATALOGUE, read as a person reads it. It knows the ids and file names the Android app asks for
// (ADR-0049, ADR-0051 of the app) and what a checksum looks like. It cannot check the values against Hugging Face
// (no test goes out); they were taken from the files themselves and from Hugging Face's own X-Linked-ETag.

import (
	"regexp"
	"strings"
	"testing"
)

var hex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

func TestTheCatalogueOffersTheTwoModelsTheAppAsksFor(t *testing.T) {
	cat := Catalog()
	if len(cat) != 2 || cat[0].ID != "whisper-tiny.en-int8" || cat[1].ID != "whisper-base.en-int8" {
		t.Fatalf("the catalogue is %v", cat)
	}
	for _, m := range cat {
		short := strings.TrimSuffix(strings.TrimPrefix(m.ID, "whisper-"), "-int8") // tiny.en
		want := []string{short + "-encoder.int8.onnx", short + "-decoder.int8.onnx", short + "-tokens.txt", "silero_vad.onnx"}
		if m.Language != "en" || m.Licence == "" || !strings.HasPrefix(m.Source(), "https://huggingface.co/csukuangfj/sherpa-onnx-whisper-") {
			t.Errorf("%s: language %q, licence %q, source %q", m.ID, m.Language, m.Licence, m.Source())
		}
		if len(m.Files) != len(want) {
			t.Fatalf("%s has %d files, want %v", m.ID, len(m.Files), want)
		}
		for i, f := range m.Files {
			if f.Name != want[i] {
				t.Errorf("%s file %d is %s, want %s", m.ID, i, f.Name, want[i])
			}
			if !hex64.MatchString(f.SHA256) || f.Size <= 0 {
				t.Errorf("%s/%s: size %d, sha256 %q", m.ID, f.Name, f.Size, f.SHA256)
			}
			u := f.URL(HuggingFace)
			if f.Release != "" {
				// The voice-activity file comes from the sherpa-onnx project's own GitHub release.
				if want := "https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/" + f.Name; u != want {
					t.Errorf("%s/%s fetches from %q, want %q", m.ID, f.Name, u, want)
				}
			} else if !strings.HasPrefix(u, "https://huggingface.co/") || !strings.HasSuffix(u, "/resolve/main/"+f.Name) {
				t.Errorf("%s/%s fetches from %q", m.ID, f.Name, u)
			}
		}
	}
	// The voice-activity file is one file, whichever model asks for it.
	a, b := cat[0].Files[3], cat[1].Files[3]
	if a != b {
		t.Errorf("the shared Silero file differs between the models: %+v vs %+v", a, b)
	}
	// Both together are the disk the owner was told to expect, about 265 MB.
	if mb := (cat[0].SizeBytes() + cat[1].SizeBytes()) >> 20; mb < 250 || mb > 290 {
		t.Errorf("the two models come to %d MB, not the ~265 MB the decision records", mb)
	}
}

func TestAFileIsLookedUpByNameInTheCatalogueOnly(t *testing.T) {
	m := Catalog()[0]
	if _, ok := m.File("silero_vad.onnx"); !ok {
		t.Fatal("a file of the model was not found")
	}
	for _, n := range []string{"", "../tiny.en-tokens.txt", "tiny.en-tokens.txt/", "TINY.EN-TOKENS.TXT", "base.en-tokens.txt"} {
		if _, ok := m.File(n); ok {
			t.Errorf("%q was found", n)
		}
	}
}
