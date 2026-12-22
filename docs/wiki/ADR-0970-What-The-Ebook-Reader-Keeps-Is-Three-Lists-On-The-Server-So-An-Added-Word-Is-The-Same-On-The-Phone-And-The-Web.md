# ADR-0970: What the ebook reader keeps is three lists on the server, so a word, a bookmark or a place is the same on the phone and the web

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (features `saved-words`, `bookmarks`, `reading-progress`, API revision 27). The owner: "there should be no difference between added in server or app, both synced seamlessly upon connection."

**What was decided.** Migration 0108 adds three per-reader tables and the app's ebook reader reads and writes them through the API, as [ADR-0969](ADR-0969-A-Typeface-Is-A-Family-A-Style-And-A-Weight-And-The-Same-List-Is-The-Servers-And-The-Phones.md) did for fonts.

1. **Saved words.** `saved_words`: `language` (1 to 16 characters), `word` (1 to 200), `note` (at most 2000), `entry` (the dictionary's own entry, copied at save time so the word opens offline, as JSON text of at most 64 KiB, or empty), `work_id` (the book it was found in, optional), `created_at`, `updated_at`; unique per reader, language and lower-cased word. `GET /saved-words[?language=]` answers `{saved_words:[...]}` newest first, entries included. `POST /saved-words` is an upsert on that identity: 201 for a new word, 200 for one already saved, and a field the body omits keeps what the row holds. `PATCH /saved-words/{id}` sets the note and nothing else; `DELETE` is 204. A `work_id` that is not the reader's is 400.
2. **Bookmarks.** `bookmarks`: `work_id` (required), `location` (an EPUB CFI or a PDF page, opaque, at most 512), `label` (200), `pin` (an icon name, 32), `excerpt` (300), `chapter` (200), `fraction` (0 to 1), `created_at`; unique per reader, work and location. `GET /bookmarks[?work_id=]` in reading order; `POST` upserts by location (201 or 200); `PATCH /bookmarks/{id}` sets label and pin; `DELETE` is 204.
3. **Reading progress.** `reading_progress`, one row per reader, work and format (`EPUB`, `PDF`, upper-cased): `location`, `fraction`, `device`, `updated_at`. `GET /reading-progress/{work_id}?format=` is the row or 404 (without a format, the most recently updated of the work's). `PUT /reading-progress/{work_id}` keeps the new place only when its `updated_at` is later than the held one, by the device's own stamp, and always answers 200 with the winner, so a device that lost learns where the winner is. An absent stamp is the server's clock; a stamp more than five minutes ahead of the server is replaced by now, so one device with a wrong clock cannot freeze the place for the others.
4. **Ownership.** Every statement carries `user_id`; another reader's row, or a work in a path that is not the reader's, is 404, never 403. A work named in a body that is not the reader's is 400, because no row was addressed.
5. **Backup and the bin.** The three tables are in the account snapshot after `books` (a deleted account comes back with them from the admin's bin) and in every backup, which copies the database whole. A deleted book takes its bookmarks and places with it; a saved word only remembers where it was found, so it keeps the word and loses the link.
6. **The web page.** Settings, Language and font, has a Saved words card: the words under their language, each with a note edit and a delete that asks first. There is no page for bookmarks or progress: the phone is where a book is read, and a work's detail has nowhere cheap to hang a list of CFIs.

**Rejected.**

- **Reusing `koreader_progress` for the place.** It is keyed by KOReader's partial MD5 of a file, has no work, and is ordered by the server's clock because an e-reader's clock is often wrong. The phone knows the work and its own stamp, and the two orderings cannot share a key. A third list of "where am I" is the price, paid in a table rather than in a column that means two things. Linking the two (a work to a file hash) is not done and would be its own decision.
- **Putting these in the phone sync feed of [ADR-0950](ADR-0950-A-Phone-Syncs-From-A-Change-Log-Not-By-Reading-Every-List.md).** Each list is small and the app reads the whole of it, as it reads `/fonts`; no tombstones are kept, so a deletion on one device reaches another when the list is next read in full.
- **A CHECK on `language` or `format`.** Both are open vocabularies; a new dictionary language or file type should not need a migration. The handlers bound the length and the characters.

**What this does not do.** No `?since=` on the lists, no merge of two devices' bookmarks beyond the identity above, and the dictionary entry is stored as sent and never parsed.

**It builds on** [ADR-0969](ADR-0969-A-Typeface-Is-A-Family-A-Style-And-A-Weight-And-The-Same-List-Is-The-Servers-And-The-Phones.md) and [ADR-0953](ADR-0953-A-KOReader-Has-Its-Own-Credential-And-Sends-Its-Place-And-Notes.md).
