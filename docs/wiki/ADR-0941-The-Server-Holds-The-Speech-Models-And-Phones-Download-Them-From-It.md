# ADR-0941: The server holds the speech models, fetched once with a checksum, and phones download them from it

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 3 December 2026, choosing how the server gets the speech model files: "A button fetches them once, with a checksum (Recommended)". The app side is ADR-0049 and ADR-0051 of the Android app's wiki (its own Whisper model through sherpa-onnx, tiny.en first, base.en optional).

**What was decided.**

1. **A catalogue is compiled into the server.** Two models, `whisper-tiny.en-int8` and `whisper-base.en-int8`, both language `en`. Each lists its files (encoder, decoder, tokens, the int8 Whisper files from the Hugging Face repositories `csukuangfj/sherpa-onnx-whisper-tiny.en` and `csukuangfj/sherpa-onnx-whisper-base.en`) and the Silero voice-activity file `silero_vad.onnx`. Every file has a name, a source address, a size and a sha256 written into the code (`internal/speechmodels/catalog.go`). The values were taken from the files themselves; Hugging Face's own checksums for the Whisper files agree.
2. **An admin fetches a model once, as a job.** `POST /api/admin/models/speech/{id}/fetch` queues a job of kind `models.fetch`. It is in Settings > Jobs with a log line for every file, one at a time per model, and it is refused while `TIPPANI_OFFLINE` is set (the route answers 503 and the download client carries the offline gate too). Each file is downloaded to `<name>.part`, its sha256 and size are checked, and only then is it renamed into place. A download that stops keeps its `.part` file and the next fetch resumes it with a Range request. A file that arrives whole but is not the pinned file removes everything held for that model and fails the job with a plain message ("The file ... from Hugging Face is not the file this version of Tippani expects, so nothing was kept. Hugging Face may have changed it. Update Tippani and try again.").
3. **Files live under the data directory** as `models/speech/<id>/<file>`. A file counts as ready only when it is whole and its sha256 is the pinned one, so the state of a model is read from the disk and survives a restart. The checksum is read again only when a file's size or modification time changes. A model is `ready` when every file is. The folder is not in a backup and a restore leaves it where it is: it is large, it is not the reader's data, and it can be fetched again.
4. **Phones download from the server only.** `GET /api/models/speech` lists the models with `state` (`absent`, `fetching`, `ready`, `failed`), and `GET /api/models/speech/{id}/files/{name}` serves a file of a ready model with `http.ServeContent`: Range and resume work, the ETag is the file's sha256, Content-Length is set, nothing is compressed, and the cache is long. An id or name that is not in the catalogue, or a model that is not ready, is a 404. Names are checked against the catalogue and never read from the path into a file name. Any signed-in reader or device may download; only an admin may fetch or delete (`DELETE /api/admin/models/speech/{id}`, refused with 409 while a fetch is running).
5. **The server never transcribes.** It stores and serves files. The capability is `speech-models` and the API revision is 16.

**Why.** The phone should run the model itself, offline, and fetch it once. Sending every phone to Hugging Face would make each one depend on an outside host, and would put an outward call from the phone where Tippani promises none unasked. A checksum written into the code means a changed or damaged upstream file is refused instead of being handed to every phone.

**Rejected.**

- **A folder the owner fills by hand.** It works and needs no code, but it is a manual step on a NAS with no way to check the files, and a wrong or half-copied file would be served as it is.
- **Phones fetching from Hugging Face directly.** One outbound call per phone, a host the owner does not control, and no single place to remove or replace a model.

**Costs.**

- **Disk.** About 265 MB for both models (tiny.en about 103 MB, base.en about 161 MB, the Silero file 0.6 MB, kept once per model).
- **One outbound call per file per model**, to Hugging Face, when an admin presses the button. Nothing else goes out.
- **A new release is needed if upstream changes a file.** The pinned checksum refuses it, which is the point, and the fix is a new catalogue.
- **The Silero file comes from the sherpa-onnx project's own GitHub release** (`k2-fsa/sherpa-onnx`, release `asr-models`), so the server makes one outbound call to GitHub as well as the calls to Hugging Face. The bytes are identical to the copy the trial used (the sha256 was compared). An earlier version of this change pinned an unofficial personal Hugging Face repository; it was replaced for that reason.
- **Licences.** Whisper is Apache-2.0 per the model card of `openai/whisper-tiny.en` and `openai/whisper-base.en`. The `csukuangfj` repositories the files come from carry no model card and state no licence themselves. The Silero model is MIT. The catalogue reports both licences with each model.
- **A failed state is not remembered across a restart.** `failed` and its message live in memory, so after a restart a model that failed reads `absent`. The job's own log in Settings > Jobs keeps the detail.
