# ADR-0977: Every speech model comes with the two voice models, and two more are Whisper exports that measure word times

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner's ask, through the Android app's [ADR-0112](https://github.com/aaronified/tippani-app) (words carry times and voices): the phone found "a Whisper export with attention outputs, a speaker segmentation model and a speaker embedding model" missing from this server. This extends [ADR-0941](ADR-0941-The-Server-Holds-The-Speech-Models-And-Phones-Download-Them-From-It.md); the card is [ADR-0944](ADR-0944-The-Speech-Models-Are-Fetched-And-Removed-From-A-Card-On-The-Web-Page.md).

**What was decided.**

1. **Every model carries the voice pair.** The phone finds them in a model's folder by words in the file names (`segmentation`; `speaker`, `embedding`, `titanet`, `voxceleb`, `eres2net` or `campplus`), so a reader who turns the feature on gets them with whichever Whisper they chose. They are `pyannote-segmentation-3-0.onnx` (pyannote segmentation-3.0, MIT, 5,992,913 bytes) and `wespeaker_en_voxceleb_resnet34.onnx` (WeSpeaker ResNet34 on VoxCeleb, Apache-2.0, 26,534,404 bytes). The segmentation file is fetched from the sherpa-onnx project's Hugging Face repository at a pinned commit, where it is called `model.onnx`; the catalogue's new `Remote` field is the name it has there, and `Name` is the name the phone is given. The embedding model is fetched from the project's `speaker-recongition-models` GitHub release (the spelling is theirs), like the Silero file.
2. **Two more models, with attention outputs.** `whisper-tiny-attention-int8` and `whisper-base-attention-int8` are Whisper exports sherpa-onnx can ask for measured word times (`enableTokenTimestamps`). Nobody official publishes them; the only ones found are the third-party Hugging Face repositories `clairemcw/sherpa-onnx-whisper-tiny-attention` and `...-base-attention`. They are **multilingual** (the phone already asks for English), not `.en`. The new `Rev` field pins them to the commit that was checked, so the repository's owner cannot change what `main` means; the sha256 of every file is pinned as before.
3. **The existing two models keep their ids and files**, and gain the two voice files. A model already fetched is therefore not `ready` until an admin presses Fetch again, which downloads only the two new files (a file that is already whole is skipped). Phones that already downloaded the model keep it.
4. **The phone's app has to choose the new ids** to get word times; until then the two `.en` models are what it offers, and they gain speakers only.

**Verified here, and not.**

- Verified: the GitHub release URLs answer 200 with the sizes above; the sha256 of the embedding and Silero files were computed from the downloaded bytes; the segmentation `model.onnx` inside the project's `sherpa-onnx-pyannote-segmentation-3-0.tar.bz2` has the same sha256 as Hugging Face's own record for the file; the sizes and sha256 of the attention files come from Hugging Face's API (`lfs.sha256`), and the existing Whisper files' sums were compared with it again and still agree; the licences are the model cards' (`pyannote/segmentation-3.0` MIT, `Wespeaker/wespeaker-voxceleb-resnet34` Apache-2.0).
- **Not verified:** Hugging Face's file host (the LFS CDN) was not reachable where this was written, so the attention files were never downloaded and **no one has confirmed that their decoder has the attention outputs** or that sherpa-onnx returns word times from them. The tokens file of those repositories was downloaded (same sum for both). Their repositories state no licence; the weights are OpenAI's Whisper.

**Why.** The phone downloads whatever a model lists, so adding files to the catalogue is the whole of the server's part. Putting the pair in every model, rather than in a model of their own, is what the phone needs: it looks in one folder.

**Rejected.**

- **A separate "voices" model.** The phone looks in the chosen Whisper's folder and would not find it.
- **Exporting the `.en` models with attention ourselves.** It needs PyTorch and Whisper on the server or a build step, and a place to host the result; neither exists.
- **The int8 segmentation file** (1.5 MB). The sherpa-onnx diarisation example uses the full-precision one and nothing here measured the difference.
- **Titanet small or 3D-Speaker ERes2Net for the embedding.** Both are on the same release; ERes2Net's are trained for Mandarin, and Titanet is CC-BY-4.0 with an attribution to carry. WeSpeaker's English VoxCeleb model is Apache-2.0.

**Costs.**

- **Disk.** 32.5 MB more per model, kept once per model (four models, so up to 130 MB if all are fetched). The two attention models are about 103 MB and 160 MB before the voice pair.
- **A third party's repository is now served to phones**, pinned by commit and checksum, which an admin must choose to fetch. It is the first model here from an unofficial source; the Silero file was moved off one for that reason (ADR-0941). If the owner prefers, remove the two entries.
- **A fetch of a model with a changed file list asks outward again** (Hugging Face and GitHub), as ADR-0941 already costs.
- **An older phone app downloads the extra 32.5 MB** it does not use.
