# internal/speechmodels

The speech models the Android app downloads from this server and runs itself. The server stores and serves the files and never transcribes. The decision is
[ADR-0941](../../docs/wiki/ADR-0941-The-Server-Holds-The-Speech-Models-And-Phones-Download-Them-From-It.md). `internal/httpapi/speech_models.go` has the routes and the
`models.fetch` job.

- `catalog.go`: the models compiled into the server (`whisper-tiny.en-int8`, `whisper-base.en-int8`, and the multilingual attention exports `whisper-tiny-attention-int8`, `whisper-base-attention-int8`, ADR-0977). Each has its files with name, Hugging Face repository (pinned to a commit when it is not the sherpa-onnx project's), the name at the source when it differs (`Remote`), size and
  sha256, the Silero voice-activity file and the two speaker-voice files (segmentation, embedding) every model shares, and the licences. A file name is only ever looked up here (`Model.File`), never built from a request.
- `store.go`: `Store`, the folder `<data dir>/models/speech/<id>/<file>`. A file is ready only when it is whole and its sha256 is the pinned one (`FileReady`), read
  again only when its size or time changes, so state comes from the disk and survives a restart. `Ready` is every file. `Remove` deletes a model, partial downloads
  included.
- `fetch.go`: `NewClient`, the one outbound client (it carries the offline gate), and `Store.Fetch`. Each file goes to `<name>.part`, is checked, then renamed into place.
  A dropped connection is tried again and resumes with a Range request; a stalled one is given up after the idle limit; a stop keeps what arrived. A file that is not
  the pinned one removes everything held for the model and returns a `MismatchError`.

Tests: `catalog_test.go` (the catalogue as the app reads it), `fetch_test.go` (the offline gate). The journeys over the routes, against a stand-in for Hugging Face, are
`internal/httpapi/speech_models_test.go`. No test downloads a real model.
