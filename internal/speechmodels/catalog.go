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
	// Remote is the file's name at the source when it is not Name. The phone finds the voice models by words in
	// the name it is given (`segmentation`, `voxceleb`), and an upstream's own `model.onnx` says nothing.
	Remote string
	// Rev pins a Hugging Face repository to one commit when it is not the sherpa-onnx project's own, so the
	// repository's owner cannot change what "main" means. Empty is "main".
	Rev string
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
		return base + "/" + f.Release + "/" + f.sourceName()
	}
	rev := f.Rev
	if rev == "" {
		rev = "main"
	}
	return base + "/" + f.Repo + "/resolve/" + rev + "/" + f.sourceName()
}

func (f File) sourceName() string {
	if f.Remote != "" {
		return f.Remote
	}
	return f.Name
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

// The two voice models that let the phone say who is speaking (ADR-0977). They are found by the phone by words in
// their names, so the names here are the contract: `segmentation` for the first, `voxceleb` for the second.
//
// Segmentation is pyannote's segmentation-3.0 (MIT) as the sherpa-onnx project converted it, from its Hugging Face
// repository; the same bytes are in the project's `speaker-segmentation-models` release, which was how the sum was
// checked, because Hugging Face's file host is not reachable from where this was written. The embedding model is
// WeSpeaker's ResNet34 trained on VoxCeleb (Apache-2.0), from the project's `speaker-recongition-models` release
// (the misspelling is the release's own).
var segmentationModel = File{
	Name:   "pyannote-segmentation-3-0.onnx",
	Remote: "model.onnx",
	Repo:   "csukuangfj/sherpa-onnx-pyannote-segmentation-3-0",
	Rev:    "9403a6902bb58e3d5ae8c7e77c3422de279db2e0",
	Size:   5992913,
	SHA256: "220ad67ca923bef2fa91f2390c786097bf305bceb5e261d4af67b38e938e1079",
}

var embeddingModel = File{
	Name:    "wespeaker_en_voxceleb_resnet34.onnx",
	Release: "k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models",
	Size:    26534404,
	SHA256:  "6928c40c3b5c695352998c261cb6f2250c4e52a991e324c0f63c2e10fe7c31f8",
}

const licence = "Whisper model: Apache-2.0 (OpenAI). Silero voice-activity model: MIT. " +
	"Speaker segmentation (pyannote 3.0): MIT. Speaker embedding (WeSpeaker ResNet34): Apache-2.0."

// attentionLicence is for the Whisper exports that carry attention outputs. Nobody official publishes them, so they
// come from a third party's repositories that state no licence of their own; the weights are OpenAI's.
const attentionLicence = "Whisper model: Apache-2.0 (OpenAI), re-exported with attention outputs by a third party " +
	"who states no licence of their own. Silero voice-activity model: MIT. Speaker segmentation (pyannote 3.0): MIT. " +
	"Speaker embedding (WeSpeaker ResNet34): Apache-2.0."

// Catalog is every model this server can hold, all int8 for sherpa-onnx. Every model carries the voice pair, so
// whichever Whisper a phone chooses it gets speakers named S1, S2 with it.
//
// The first two are OpenAI's English models, which give sentence times only. The last two are multilingual Whisper
// exports with attention outputs, which sherpa-onnx needs to measure word times; the phone asks for English.
func Catalog() []Model {
	const tiny = "csukuangfj/sherpa-onnx-whisper-tiny.en"
	const base = "csukuangfj/sherpa-onnx-whisper-base.en"
	const tinyAtt = "clairemcw/sherpa-onnx-whisper-tiny-attention"
	const baseAtt = "clairemcw/sherpa-onnx-whisper-base-attention"
	const tinyAttRev = "c592e68e4eae6ebe0c838a9a89e9e95c048ada63"
	const baseAttRev = "d4a913286986b5d3124ae76eeeb992eb1b679b9b"
	// Both repositories carry the same multilingual tokens file.
	const attTokens = "b34b360dbb493e781e479794586d661700670d65564001f23024971d1f2fa126"
	return []Model{
		{
			ID: "whisper-tiny.en-int8", Language: "en", Licence: licence, Repo: tiny,
			Files: []File{
				{Name: "tiny.en-encoder.int8.onnx", Repo: tiny, Size: 12937772, SHA256: "0ce578b827c94a961aacb8fa14b02f096504b337e5c94be37c36238cbe3e8bc6"},
				{Name: "tiny.en-decoder.int8.onnx", Repo: tiny, Size: 89853865, SHA256: "06c0e6ff6348d427e51839219d1c886c18cfdf411e629e33f5e1679bff9c1527"},
				{Name: "tiny.en-tokens.txt", Repo: tiny, Size: 835554, SHA256: "306cd27f03c1a714eca7108e03d66b7dc042abe8c258b44c199a7ed9838dd930"},
				sileroVAD, segmentationModel, embeddingModel,
			},
		},
		{
			ID: "whisper-base.en-int8", Language: "en", Licence: licence, Repo: base,
			Files: []File{
				{Name: "base.en-encoder.int8.onnx", Repo: base, Size: 29120534, SHA256: "ef6b936f4c9b1d90a3b68634b60c4ed8576b26172b33c2535ec0e933c9edb823"},
				{Name: "base.en-decoder.int8.onnx", Repo: base, Size: 130669978, SHA256: "f7162ad6db2dbef16cfaeaa7f945b9d7dd9c1b8d472f6aca82f2273d185e4d41"},
				{Name: "base.en-tokens.txt", Repo: base, Size: 835554, SHA256: "306cd27f03c1a714eca7108e03d66b7dc042abe8c258b44c199a7ed9838dd930"},
				sileroVAD, segmentationModel, embeddingModel,
			},
		},
		{
			ID: "whisper-tiny-attention-int8", Language: "en", Licence: attentionLicence, Repo: tinyAtt,
			Files: []File{
				{Name: "tiny-encoder.int8.onnx", Repo: tinyAtt, Rev: tinyAttRev, Size: 12938775, SHA256: "1e85aabdf8af25e2f71d242cf210d9a16879706e9cc661bcf3ab77c9f7a96cfc"},
				{Name: "tiny-decoder.int8.onnx", Repo: tinyAtt, Rev: tinyAttRev, Size: 89944699, SHA256: "272de460ed78fd83ca544fc21692ab6dd52b0cac029bb1b1eb538b2046e62132"},
				{Name: "tiny-tokens.txt", Repo: tinyAtt, Rev: tinyAttRev, Size: 816730, SHA256: attTokens},
				sileroVAD, segmentationModel, embeddingModel,
			},
		},
		{
			ID: "whisper-base-attention-int8", Language: "en", Licence: attentionLicence, Repo: baseAtt,
			Files: []File{
				{Name: "base-encoder.int8.onnx", Repo: baseAtt, Rev: baseAttRev, Size: 29122009, SHA256: "1eaf4df4dc40ec020926955b0f44eb817007fde8ea5702d8e5808df45e3cb895"},
				{Name: "base-decoder.int8.onnx", Repo: baseAtt, Rev: baseAttRev, Size: 130804195, SHA256: "331c3f61b61ae3480e5e636b78033f9db5e5c4766ac1dcf8404e91698d447bff"},
				{Name: "base-tokens.txt", Repo: baseAtt, Rev: baseAttRev, Size: 816730, SHA256: attTokens},
				sileroVAD, segmentationModel, embeddingModel,
			},
		},
	}
}
