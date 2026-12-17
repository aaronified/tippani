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

// phoneFinds is what the Android app makes of the file names in a model's folder (ModelFiles.find in its
// SpeechSentences.kt): which file is the encoder, the decoder, the tokens, the voice-activity file, and which two
// are the voice models. It is restated here because the contract is the app's, and it is the thing that broke
// before: a catalogue entry named `model.onnx` is a file the phone silently never uses.
func phoneFinds(names []string) (encoder, decoder, tokens, vad, segmentation, speaker string) {
	has := func(n, word string) bool { return strings.Contains(strings.ToLower(n), word) }
	var rest []string
	for _, n := range names {
		switch {
		case encoder == "" && has(n, "encoder") && strings.HasSuffix(n, ".onnx"):
			encoder = n
		case decoder == "" && has(n, "decoder") && strings.HasSuffix(n, ".onnx"):
			decoder = n
		case tokens == "" && strings.HasSuffix(n, "tokens.txt"):
			tokens = n
		case vad == "" && has(n, "silero") && strings.HasSuffix(n, ".onnx"):
			vad = n
		case strings.HasSuffix(n, ".onnx"):
			rest = append(rest, n)
		}
	}
	for _, n := range rest {
		if segmentation == "" && has(n, "segmentation") {
			segmentation = n
		}
	}
	for _, n := range rest {
		for _, w := range []string{"speaker", "embedding", "titanet", "voxceleb", "eres2net", "campplus"} {
			if speaker == "" && n != segmentation && has(n, w) {
				speaker = n
			}
		}
	}
	return
}

func TestEveryModelGivesThePhoneItsWhisperFilesAndBothVoiceModels(t *testing.T) {
	cat := Catalog()
	want := []string{"whisper-tiny.en-int8", "whisper-base.en-int8", "whisper-tiny-attention-int8", "whisper-base-attention-int8"}
	if len(cat) != len(want) {
		t.Fatalf("the catalogue is %v", cat)
	}
	for i, m := range cat {
		if m.ID != want[i] {
			t.Errorf("model %d is %s, want %s", i, m.ID, want[i])
		}
		var names []string
		for _, f := range m.Files {
			names = append(names, f.Name)
		}
		enc, dec, tok, vad, seg, spk := phoneFinds(names)
		if enc == "" || dec == "" || tok == "" || vad != "silero_vad.onnx" {
			t.Errorf("%s: the phone finds encoder %q decoder %q tokens %q vad %q in %v", m.ID, enc, dec, tok, vad, names)
		}
		if seg != "pyannote-segmentation-3-0.onnx" || spk != "wespeaker_en_voxceleb_resnet34.onnx" {
			t.Errorf("%s: the phone finds segmentation %q and speaker %q in %v", m.ID, seg, spk, names)
		}
		if m.Language != "en" || m.Licence == "" || !strings.Contains(m.Licence, "segmentation") || !strings.Contains(m.Licence, "WeSpeaker") {
			t.Errorf("%s: language %q, licence %q", m.ID, m.Language, m.Licence)
		}
		seen := map[string]bool{}
		for _, f := range m.Files {
			if seen[f.Name] {
				t.Errorf("%s lists %s twice", m.ID, f.Name)
			}
			seen[f.Name] = true
			if !hex64.MatchString(f.SHA256) || f.Size <= 0 {
				t.Errorf("%s/%s: size %d, sha256 %q", m.ID, f.Name, f.Size, f.SHA256)
			}
		}
	}
}

func TestEveryFileIsFetchedFromTheAddressItWasCheckedAt(t *testing.T) {
	const gh = "https://github.com/k2-fsa/sherpa-onnx/releases/download/"
	wantURL := map[string]string{
		"silero_vad.onnx":                     gh + "asr-models/silero_vad.onnx",
		"wespeaker_en_voxceleb_resnet34.onnx": gh + "speaker-recongition-models/wespeaker_en_voxceleb_resnet34.onnx",
		// Served as one name, fetched as another, from a pinned commit.
		"pyannote-segmentation-3-0.onnx": "https://huggingface.co/csukuangfj/sherpa-onnx-pyannote-segmentation-3-0/resolve/9403a6902bb58e3d5ae8c7e77c3422de279db2e0/model.onnx",
		"tiny.en-encoder.int8.onnx":      "https://huggingface.co/csukuangfj/sherpa-onnx-whisper-tiny.en/resolve/main/tiny.en-encoder.int8.onnx",
		"tiny-decoder.int8.onnx":         "https://huggingface.co/clairemcw/sherpa-onnx-whisper-tiny-attention/resolve/c592e68e4eae6ebe0c838a9a89e9e95c048ada63/tiny-decoder.int8.onnx",
		"base-tokens.txt":                "https://huggingface.co/clairemcw/sherpa-onnx-whisper-base-attention/resolve/d4a913286986b5d3124ae76eeeb992eb1b679b9b/base-tokens.txt",
	}
	got := map[string]string{}
	for _, m := range Catalog() {
		for _, f := range m.Files {
			got[f.Name] = f.URL(HuggingFace)
		}
	}
	for name, want := range wantURL {
		if got[name] != want {
			t.Errorf("%s is fetched from %q, want %q", name, got[name], want)
		}
	}
	// The shared files are one file whichever model asks.
	cat := Catalog()
	for _, name := range []string{"silero_vad.onnx", "pyannote-segmentation-3-0.onnx", "wespeaker_en_voxceleb_resnet34.onnx"} {
		first, _ := cat[0].File(name)
		for _, m := range cat[1:] {
			if f, ok := m.File(name); !ok || f != first {
				t.Errorf("%s differs between %s and %s: %+v vs %+v", name, cat[0].ID, m.ID, first, f)
			}
		}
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
