# ADR-0936: A book has separate shelf state for its audiobook

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**What was decided.** A book carries two shelf states: the text form (ebook or physical), which is everything that existed before, and the
audiobook. Migration 0095 adds `books.audio_status` (`''`, `reading`, `paused`, `abandoned`, `completed`, the same words as `status`) and
`books.audio_progress` (0-100), and `work_reads.format` (`text` or `audio`, default `text`). It also adds `audio_status` and `audio_progress` to
`staged_works`, so an import carries them through the approval queue. Every existing row is the text form and is not changed.

**The wire.** Book JSON, in the list rows and in the detail, gains `audio_status` and `audio_progress`. Every read gains `format`.
`PUT /books/{id}/status` takes `format` (`""` or `text`, the default, or `audio`) and runs the one status machine of
[ADR-0116](ADR-0116-Status-Progress-And-The-Read-Log-Move-Together-Through-Their-Own.md) against the audiobook's columns and the audiobook's reads:
starting opens an audio read, finishing closes it as finished, abandoning closes it as abandoned, clearing drops the open audio read, and a
completed audiobook can only be started again. `POST /books/{id}/reads` and `PUT /reads/{id}` take `format`; on POST an empty one means text, on
PUT an empty one leaves the read where it is. The rule of one open read per work is now one per work and format. An audiobook has no pages, so it
is counted in percent only and the position columns stay the text form's. API revision 13, feature `audiobook-state`.

**The full-record PUT does not write it.** `PUT /books/{id}` still does not carry status or progress (ADR-0116: an ordinary edit-form save must not
rewrite reading history), so it does not carry `audio_status` or `audio_progress` either, and leaves them as they are. They change only through
the status endpoint, which keeps the audiobook's state and reads consistent.

**What stays the text form's.** `read_count` (finished reads), `last_read_at`, the "Last read" sort and the shelf cap mean the text form. A
finished audio read does not count as a finished text read, and the other way round. No list filter by status exists, so none was added for
`audio_status`.

**Films and shows.** Nothing changes. A request for the audio form on a film is refused (400), and every read of a film is `text`.

**Export and import.** The book's Markdown export writes `reads:` with the text reads only, and the audiobook in three keys of its own,
`audio_status`, `audio_progress` and `audio_reads`, each dropped while empty, so a book with no audiobook exports the bytes it did before. The importer
reads the three keys, and staging carries them. At approval the audiobook state and the audio reads are adopted on the same fill-empty rule as the text
form, judged per format, so a book that already has a text history can still take an imported audio one.

**The web app.** Unchanged. It shows the text status only. Showing the audiobook there is a design decision, not a plumbing one.

**Rejected.** A `format` on the status columns themselves (one row per format), which would have turned `books.status` into a join for every list.
Two columns and a column on the read log is the smaller change, and it keeps every existing query meaning the text form.

See also: [ADR index](ADR-Index.md) · [ADR-0113](ADR-0113-A-Read-Log-So-A-Reread-Is-History-Rather-Than-An-Overwrite.md) ·
[ADR-0356](ADR-0356-Status-Progress-Position-And-The-Read-Log-Round-Trip.md)
