# ADR-0978: A book's details can be sent to Grimmory, and what it cannot hold is sent in its nearest form and marked, so a pull never replaces the true value

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built; API revision 32; migration 0111. The owner, 17 December 2026: Grimmory cannot read BCE years, so the sync should send "the earliest it can", and "have a flag in the appdata to note the difference so it doesn't get lost in sync. The flag need not have any UI other than a infodot", and then: "the flag will be for all fields where grimmory is limited." The one switch, the three-way compare, which fields travel and what is done where both sides hold different values are Claude's choices, open to the owner's reversal.

This reverses one line of [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md) and [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md): Tippani wrote only a rating and a read status to Grimmory, and every pull was fill-only. It still writes nothing until the reader switches it on.

**What was decided.**

1. **A second switch, off by default.** `grimmory_connections.push_metadata`, set with `PATCH /integrations/grimmory {push_metadata: bool}` and read back as `push_metadata`. It is apart from `push` (state and rating) because a wrong rating is one number and a wrong title is the reader's whole catalogue. The Grimmory card has a row for it.
2. **The route.** `PUT /api/v1/books/{id}/metadata?replaceMode=REPLACE_WHEN_PROVIDED&mergeCategories=false`, body `{metadata: {...}, clearFlags: {}}`, read from Grimmory's source (`MetadataController.updateMetadata`, `BookMetadataUpdater`, `BookMetadata`; `grimmory-tools/grimmory` at `4b33e3a`). **Both query parameters are load-bearing**: the default mode, `REPLACE_ALL`, writes every field the body leaves out as empty, so a body of one field wipes the rest of the book. `REPLACE_WHEN_PROVIDED` sets only what is present and not blank; `mergeCategories=false` makes the categories replace the book's own. The answer is the book's metadata after the write, and is compared with what was sent.
3. **Which fields travel:** title, subtitle, publisher, description, series, series number, ISBN (sent as `isbn13`), page count, genres (as `categories`) and the year (as `publishedDate`). **Not** authors and narrator (Tippani keeps a credit line and a cast row; writing them means making author records there) and **not** language (what Grimmory keeps there, a code or a word, is not established). Nothing is ever cleared in Grimmory: no clear flag is sent, so a field emptied in Tippani is not emptied there.
4. **The three-way compare** (the shape of [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md)), in `grimmory_pushed`, one row per edition and field: `sent` is what Grimmory held when the row was written, `mine` what Tippani held. Grimmory holds something other than `sent`: **Grimmory changed and wins**, the value comes onto the book (the one place a pull replaces a value Tippani had, and only for a field Tippani sent). Grimmory holds `sent` and Tippani's value differs from `mine`: Tippani changed, and it is sent. Neither: nothing.
5. **A field with no row** is looked at once. Grimmory already holds what would be sent: a row is made, nothing is sent. Tippani has nothing: nothing. Grimmory holds nothing: it is filled. **Both hold different values: Tippani's is sent**, because the reader switched sending on and a book Tippani made from Grimmory differs only where the reader edited it. A field Grimmory has emptied is not an edit: it is filled again at the next sync.
6. **What Grimmory cannot hold is sent in its nearest form and marked.** The row's `limited` says why (`range`, `length`, `circa`, `precision`, `server`). The row is the marker. Tippani keeps the true value; a pull that finds Grimmory holding exactly `sent` changes nothing; a different value from Grimmory wins and the row is rewritten without a limit. **The marker is one general mechanism for every field**, so the next field Grimmory cannot hold is a row in one table in `gFields` and not a column.
7. **The marker is read-only on the book**: `grimmory_limited`, an array of `{field, why}`, empty and never null, on the list row (so on `GET /sync/changes`) and on the detail. `field` is Tippani's own name (`title`, `subtitle`, `publisher`, `description`, `series`, `series_index`, `isbn`, `pages`, `genres`, `published_year`). The web draws an info dot beside the field, named "<Field> in Grimmory", whose words say why; there is no other UI.
8. **A field the Grimmory user locked is left alone.** The write route is the editor's (`userEdit`) and ignores field locks, so Tippani reads each lock from the book and leaves a locked field out.
9. **Safety is ADR-0957's.** A refusal, or a failure that is not the network or the sign-in, switches `push_metadata` off, says why in the sync's message, sends nothing more and does not fail the sync. A book listed with no metadata object is skipped.

**What Grimmory cannot hold** (the limits, with where each was read):

| Field | Grimmory's column | What is sent | Marker |
|---|---|---|---|
| Year | `published_date DATE` (V1); `LocalDate`; MariaDB's documented range is 1000-01-01 to 9999-12-31; no year-only, no BCE, no "about" | `YYYY-01-01`; **a year before 1000, and every BCE year, as `1000-01-01`** | `range`; and `circa` for an "about" year, which Grimmory holds as a plain one |
| Title, subtitle, publisher, series name | `VARCHAR(1000)` (V19; V1 had 255) | cut to 1000 characters | `length` |
| Description | `TEXT`, 65,535 bytes (V1) | cut to 65,535 bytes at a character boundary | `length` |
| Category name | `VARCHAR(255) UNIQUE` (V1); same name in another case is the same category | each name cut to 255, names that differ only by case sent once | `length` |
| Series number | `Float` / `FLOAT` (V21) | the nearest 32-bit float | `precision` when digits are lost |
| ISBN | `VARCHAR(64)` (V19); Tippani's is always an ISBN-13 | as is | none |
| Page count | `INT` | as is | none |
| Any field | whatever the answer says | what Grimmory answered | `server` when the answer differs from what was sent |

**Instead of.** Sending the true value and letting Grimmory refuse it (rejected: the whole write fails, and the reader's other changes with it); a flag column on `books` for each field (rejected: the next field is a migration); a JSON column on the edition (rejected: it cannot be asked "which books", and it is rewritten whole for one field); refusing to send a limited field at all (the owner chose the nearest form); stopping on a differing answer as ratings do (rejected for details: recording what Grimmory answered as `sent` and marking it loses nothing, since Tippani keeps its value).

**What it costs, and the downside.**

- **Grimmory shows a wrong value for a limited field.** A reader looking at the Republic in Grimmory sees 1000-01-01. That is the owner's choice, and it is why the dot says so in Tippani and not in Grimmory.
- **Both sides non-empty and different, Tippani wins at the first sync** after the switch goes on. A reader who curated a title in Grimmory and edited it differently in Tippani loses Grimmory's.
- **An edit in Grimmory replaces Tippani's value**, including one the reader typed, when both changed: Grimmory wins, as it does for reading state.
- **The route is the editor's, so Grimmory does what an edit there does**: if it is set to write metadata into the book's file, a sidecar, or to move files to a naming pattern, it does that for this edit too, and Tippani cannot tell or prevent it.
- **Genres replace Grimmory's categories** for the book (not a merge), so a category added only in Grimmory is replaced by the next Tippani change to the genres, unless it was added after the last sync, in which case Grimmory's list wins.
- A field is compared at a sync: a cleared field is never cleared in Grimmory; a book listed without metadata (a Grimmory that sends only what a grid needs) is not compared.

**Not verified, all of it against a real Grimmory and a real MariaDB.** That the route answers with the metadata object as the fake does; that MariaDB refuses a date before 1000-01-01 (the code never sends one, so nothing depends on how); that 1000-01-01 is read back unchanged; that the database's character set counts `VARCHAR(1000)` as characters; that a Grimmory with no `Locked` flags in its list row (older versions) treats nothing as locked. Verified by reading Grimmory's source only; the Go journeys run against `grimmoryfake`, which refuses what the columns would.
