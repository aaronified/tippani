# ADR-0953: A KOReader has its own credential, and sends its place and its notes

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built as an alpha (feature `koreader-device-api`). Part of the [KOReader plan](Plan-KOReader-Sync.md) ([ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md)). The owner, 8 December 2026: "flesh out the koreader stuff. I mean the first alpha build."

**What the alpha is.** The smallest part of the plan that is useful alone: a KOReader plugin and the server routes behind it that do two things. It keeps a book's furthest-read position, so a second device offers to continue where the first stopped; and it sends a book's highlights and notes into the import queue, where the reader approves them like any other import. Books and OPDS (plan parts B and the shelf) are not in it.

**What was decided.**

1. **A credential of its own.** `device_tokens` gains `scope`: `app` (every token so far, the whole API) or `koreader` (`/api/koreader/v1/` only). `Validate`, which gates every other route, now answers only for `app`, so a credential typed onto an e-reader that is lost or lent cannot read the library. The device list shows each device's scope, and revoking it ends it.
2. **Pairing by a short code.** `POST /auth/devices/pair` takes an optional `{"scope":"koreader"}`; the code it returns is traded at `POST /auth/devices/claim` as before and yields a token of that scope. Typing eight characters on an e-ink keyboard replaces typing a token. An empty body pairs a phone, as it always did.
3. **Position.** `PUT` and `GET /koreader/v1/books/{doc}/progress`, keyed by KOReader's partial MD5 of the file (`doc`, 32 hex characters). One row per reader and book; the newest write wins by the **server's** clock, because an e-reader's own is often wrong. `position` is KOReader's own string and is opaque here. Nothing links a row to a work yet: Tippani does not hash its own files until the library scan does.
4. **Notes.** `PUT /koreader/v1/books/{doc}/annotations` takes the title, the authors and the notes as KOReader holds them, and stages them with source `koreader`. A note's identity is a hash of its words (`koreader_sent`), so the plugin may send a book's whole set every time it closes the book and only new notes are staged. A bookmark with no words is counted and skipped. KOReader's colours map onto the app's six (red to pink, cyan to blue, olive to green); gray and anything newer arrive as the default.
5. Both new tables come back with a restored account; the credentials do not (`device_tokens` is already skipped).

**Why not the existing token.** The phone's credential opens everything the reader owns. A KOReader is a shared-looking device that is often lent, left in a bag and synced over café Wi-Fi; giving it the whole library to send its place is the wrong size of key.

**What it costs.** Nothing runs on a timer. A progress write is one upsert; a notes send is one read of that book's hashes and one staging transaction.

**Not verified.** The routes are tested end to end through the real handler. The plugin is not: no KOReader was run for this ADR, on any device. KOReader's annotation fields are taken from its source ([Plan](Plan-KOReader-Sync.md#what-the-research-found)), not from a file a device wrote.
