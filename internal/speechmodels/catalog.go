// Package speechmodels is the catalogue of speech-to-text models the Android app may download from this
// server, and the code that gets them onto the server's disk once (ADR-0941).
//
// The server never transcribes. It holds the files, checks them, and hands them to a phone.
package speechmodels

import "strings"

// HuggingFace is where the model files come from. A test points the fetch at its own server instead.
const HuggingFace = "https://huggingface.co"

// GitHub is where the voice-activity file comes from: the sherpa-onnx project's own release assets.
const GitHub = "https://github.com"

// File is one file of a model. Its size and sha256 are pinned here, so a file that is not exactly this one is
// never kept, whatever the server it came from said.
type File struct {
	Name string
	// Repo is the Hugging Face repository that holds it, as owner/name.
	Repo string
	// Release, when set, is a GitHub release path (owner/name/releases/download/tag) that holds it instead of a
	// Hugging Face repository.
	Release string
	Size    int64
	SHA256  string
}

// URL is where the file is fetched from, under base (HuggingFace in production).
func (f File) URL(base string) string {
	base = strings.TrimRight(base, "/")
	if f.Release != "" {
		if base == HuggingFace {
			base = GitHub
		}
		return base + "/" + f.Release + "/" + f.Name
	}
	return base + "/" + f.Repo + "/resolve/main/" + f.Name
}

// Model is one downloadable speech model.
type Model struct {
	ID       string
	Language string
	// Licence names the licence of every part, in words a person can read.
	Licence string
	// Repo is the model's own repository, shown as its source.
	Repo  string
	Files []File
}

// Source is the page the model's files come from.
func (m Model) Source() string { return HuggingFace + "/" + m.Repo }

// SizeBytes is the size of every file together.
func (m Model) SizeBytes() int64 {
	var n int64
	for _, f := range m.Files {
		n += f.Size
	}
	return n
}

// File is the file of m called name, if there is one. A name is only ever looked up here, never built into a path
// from a request.
func (m Model) File(name string) (File, bool) {
	for _, f := range m.Files {
		if f.Name == name {
			return f, true
		}
	}
	return File{}, false
}

// The Silero voice-activity file is the same bytes for every model. It is taken from the sherpa-onnx project's own
// GitHub release (the "asr-models" release), and the checksum pins exactly this 643,854-byte build.
const sileroRelease = "k2-fsa/sherpa-onnx/releases/download/asr-models"

var sileroVAD = File{
	Name:    "silero_vad.onnx",
	Release: sileroRelease,
	Size:    643854,
	SHA256:  "9e2449e1087496d8d4caba907f23e0bd3f78d91fa552479bb9c23ac09cbb1fd6",
}

const licence = "Whisper model: Apache-2.0 (OpenAI). Silero voice-activity model: MIT."

// Catalog is every model this server can hold. Both are OpenAI Whisper English models, int8, for sherpa-onnx.
func Catalog() []Model {
	const tiny = "csukuangfj/sherpa-onnx-whisper-tiny.en"
	const base = "csukuangfj/sherpa-onnx-whisper-base.en"
	return []Model{
		{
			ID: "whisper-tiny.en-int8", Language: "en", Licence: licence, Repo: tiny,
			Files: []File{
				{Name: "tiny.en-encoder.int8.onnx", Repo: tiny, Size: 12937772, SHA256: "0ce578b827c94a961aacb8fa14b02f096504b337e5c94be37c36238cbe3e8bc6"},
				{Name: "tiny.en-decoder.int8.onnx", Repo: tiny, Size: 89853865, SHA256: "06c0e6ff6348d427e51839219d1c886c18cfdf411e629e33f5e1679bff9c1527"},
				{Name: "tiny.en-tokens.txt", Repo: tiny, Size: 835554, SHA256: "306cd27f03c1a714eca7108e03d66b7dc042abe8c258b44c199a7ed9838dd930"},
				sileroVAD,
			},
		},
		{
			ID: "whisper-base.en-int8", Language: "en", Licence: licence, Repo: base,
			Files: []File{
				{Name: "base.en-encoder.int8.onnx", Repo: base, Size: 29120534, SHA256: "ef6b936f4c9b1d90a3b68634b60c4ed8576b26172b33c2535ec0e933c9edb823"},
				{Name: "base.en-decoder.int8.onnx", Repo: base, Size: 130669978, SHA256: "f7162ad6db2dbef16cfaeaa7f945b9d7dd9c1b8d472f6aca82f2273d185e4d41"},
				{Name: "base.en-tokens.txt", Repo: base, Size: 835554, SHA256: "306cd27f03c1a714eca7108e03d66b7dc042abe8c258b44c199a7ed9838dd930"},
				sileroVAD,
			},
		},
	}
}
