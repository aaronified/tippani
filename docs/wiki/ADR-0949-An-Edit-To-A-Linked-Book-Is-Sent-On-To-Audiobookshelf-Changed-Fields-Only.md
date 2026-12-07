# ADR-0949: An edit to a linked book is sent on to Audiobookshelf, changed fields only

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted
- **The owner, December 2026:** "When I am changing a poster or any other metadata of an audiobook, does this change in ABS as well? If it doesn't, it should (via the Tippani server)." And, asked how far to overwrite: "Overwrite only the changed fields."

**What was decided.** When a reader saves a book that is linked to an Audiobookshelf (ABS) item ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)), the server sends the change to that item, as the reader, after the save has committed. Metadata goes with `PATCH /api/items/{id}/media`; a cover goes with `POST /api/items/{id}/cover`.

| | |
|---|---|
| Sent | Only the fields the save changed, compared the way the field-provenance record already compares them: title, subtitle, author, description, ISBN, publisher, year, genres, series (with its number). A field the save left alone is not named, so ABS keeps its own. |
| Not sent | Links and page count (ABS has no place for them), a cleared cover (ABS has no call to remove one), language, and anything the ABS sync itself fills in. |
| Cover | An uploaded picture, or one fetched from a link, replaces the item's cover. |
| Which items | Every `linked` edition of the book. A book with no audiobook sends nothing. |
| When | Inside the request that saved, one call, bounded at 20 seconds. Nothing is queued and nothing runs later. |

**Failure is the log's business, not the save's.** The edit is already kept here. If ABS is unreachable, offline mode is on, the sign-in has lapsed (the connection is marked as needing a login, as a sync would), or the account may not update items, the server writes one `TIP-ABS-001` line to the system log and the save succeeds. The reader's library is the record; ABS is told.

**What it does not do.** It never reads back what ABS then holds, and the next sync still fills only what a book lacks ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)), so a value sent here is not undone by the next run. The account the reader connected has to be allowed to update items in ABS; one that is not gets a 403 and a log line.

**Rejected.** Sending the whole record on every save: it would overwrite fields the reader never touched in ABS, which is what "only the changed fields" rules out. Queueing the push as a job: the edit is one small call, and a queued write could land after a later edit.

See also: [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md) · [ADR-0938](ADR-0938-Audiobookshelf-Control-Goes-Through-The-Server-Audio-Stays-Direct.md)
