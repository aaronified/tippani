# ADR-0950: A phone syncs from a change log, not by reading every list

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted
- **The ask, December 2026:** the Android app syncs by reading every list (`/books`, `/movies`, `/annotations`, `/dialogues`,
  `/quotes`, `/boards`) on every sync, and learns that a row was deleted only from its absence. With 10,000 books and 50,000
  quotes that is tens of MB a sync. The phone should ask what changed since its cursor, and get the changed rows and the ids
  deleted.

**What was decided.** A new route, `GET /sync/changes`, answers that question for the signed-in reader, from a change log that
migration 0098 keeps with triggers. The list endpoints are not changed: an app that has not heard of this keeps working. The
capability is advertised in `GET /capabilities` as `"incremental_sync": 1` (the feed's own version number) and as the feature
string `incremental-sync`, with `api_revision` 20.

## The contract

`GET /api/sync/changes?since=<cursor>&limit=<n>`, signed in (a device token or a session).

| Parameter | |
| --- | --- |
| `since` | Optional. The `next` of the previous answer, as given. Absent: start from nothing (a new phone, or after `reset`). A value this server did not issue is a 400. |
| `limit` | Optional, 1 to 1000 (the list endpoints' own ceiling), default 500. It counts log entries: changed rows plus deletions. A page may carry a few more rows than that, because a quote brings its work (below). |

The answer, always 200:

```json
{
  "books":       [ /* rows exactly as GET /books sends them */ ],
  "movies":      [ /* as GET /movies */ ],
  "annotations": [ /* as GET /annotations */ ],
  "dialogues":   [ /* as GET /dialogues */ ],
  "utterances":  [ /* as GET /quotes */ ],
  "boards":      [ /* as GET /boards (without its `total`) */ ],
  "deleted":     [ {"kind": "annotation", "id": 12}, {"kind": "book", "id": 3} ],
  "next":  "1.9f3c2a7e01b4d6c8.4182.0",
  "more":  false,
  "reset": false
}
```

- **Rows are upserts.** Each is built by the same function as its list endpoint, so the two cannot send different shapes.
- **`deleted` kinds** are `book`, `movie`, `annotation`, `dialogue`, `utterance`, `board`. A deletion of a row the phone never
  had is ignored.
- **`more`** is true when the log holds more after this page: ask again at once with `since=next`. Apply each page as it comes,
  then keep the last `next` for the next sync.
- **`next` is opaque.** Store it and send it back; do not take it apart.
- **A reset** is `{"reset": true, "reason": "…"}` and nothing else. The phone throws away what it holds from the server and
  pages again with no `since`. It comes when the cursor was issued against a library that has since been replaced (a restore of
  a backup, a recovery, an account deleted and brought back) or when the cursor is older than the deletions the server still
  keeps.

With no `since`, the same route pages through the whole library, so a new phone bootstraps through it. Deletions are left out of
a page with no `since` (a phone starting from nothing has nothing to delete); every later page carries them.

**A quote brings its work, and a standalone quote its board.** A page is cut in the order things last changed, so a highlight
saved years ago can fall on page one and its book, edited last week, on page nine. The book rides along on the highlight's page
(it may then arrive twice, which an upsert does not notice), so a phone never holds a quote whose work it has not been sent.

## What the cursor counts

The log, `sync_changes`, holds one row per synced item: the last thing that happened to it, with a `seq` from AUTOINCREMENT. A
change inserts a new row and deletes the item's older one. "What changed after N" is a range read of a `(user_id, seq)` index:
it costs the rows that changed, not the library.

**`seq`, not a timestamp.** AUTOINCREMENT never hands a number out twice, and SQLite has one writer at a time, so every
transaction's numbers are higher than those of every transaction committed before it: a reader never sees 12 and later finds an
11 it missed. Two rows changed in the same second, or a server clock that jumps, change nothing. A row changed while a phone is
paging moves to a higher number, so it comes again later in the same run, in its newest state; a row deleted while paging comes
as a deletion.

The cursor is `1.<epoch>.<seq>.<floor>`:

- **epoch** is the reader's, kept in `sync_state` and made afresh whenever that row is. A swap of the database files (a restore,
  a recovery, a factory reset) clears every reader's row, and an account deletion takes its row with it, so a cursor from before
  either names an epoch that no longer exists and is answered with a reset, never read against a log it was not counted in.
- **seq** is the last entry the phone has been given.
- **floor** is how far deletions had been pruned when the cursor was issued.

## Deletions, and how long they are kept

A deletion is a row in the same log with `deleted = 1`. They are written by triggers on the six tables, so a single delete, a
bulk delete, a merge, a cascade from a book to its highlights, a deleted tag, a deleted account and an import that replaces rows
all write one, and so does any path written later. `store.TestEverySyncedTableLogsItsChanges` fails when a migration rebuilds
one of these tables and does not put its triggers back.

**The bin.** Binning a row deletes it and keeps a snapshot
([ADR-0058](ADR-0058-A-Delete-Is-A-Snapshot-In-A-Bin-Not-A-Flag-On-The-Row.md)), so the phone is told it is gone. Restoring it puts it back with the same id, which is a change.

**Retention: 90 days, pruned without a clock.** At the start of a reader's own sync, their deletions older than 90 days are
dropped and their `pruned_seq` raised past them. Nothing wakes on a timer to do it. A reader who never syncs keeps their
deletions, which cost a row each.

A cursor is answered with a reset when `pruned_seq > max(seq, floor)`: a deletion it may not have seen is gone. A prune at or
below that removed only deletions the phone either received or never held the row for, which is what lets a new phone page from
the start of a library whose old deletions are long gone without being reset halfway.

## What counts as a change

Whatever changes the row the list endpoint would send. So besides each row's own table:

| Row | Also changes when |
| --- | --- |
| book | its genres change or one is renamed; a read is logged, edited or removed; a highlight under it is added, edited, tagged or removed (its counts) |
| movie | the same, with its lines (and the actor text the `actors` list is made of) |
| annotation | its tags change or one is renamed; it is reviewed; its book's title, author, cover or review exclusion changes; the book's cast, or a character or person record that cast points at, changes (its chips) |
| dialogue | the same, against its film (the row repeats only the film's review exclusion) |
| utterance | its tags change or one is renamed; it is reviewed |
| board | a quote is filed on it, moved off it or deleted |

**The one thing it cannot follow** is the reader's credit-separator setting, which decides how a line naming "Rick & Ilsa" is
split into chips. It is a preference, not a row; a line is sent with the new split the next time it changes for any reason.

## Rejected

- **An `(updated_at, id)` cursor.** Two of the six tables have no `updated_at` that every write moves, timestamps are to the
  second, and the server's clock can go backwards. It would also leave deletions with nowhere to be.
- **A tombstone written by each delete path.** There are a dozen of them, and cascades reach rows no handler names. "A rule added
  to some of the places that need it" is the defect this repository keeps finding; a trigger is on the table, so no path can
  miss it.
- **A unique index and `INSERT OR REPLACE`.** It was the first draft and it lost changes. Inside a trigger, SQLite replaces the
  trigger's own conflict clause with the one on the statement that fired it: a bump fired by `INSERT OR IGNORE INTO
  annotation_tags` silently kept the old number, and one fired by a foreign key's `ON DELETE SET NULL` (a sticker deleted off a
  quote) aborted the delete. A plain insert into a table with no unique constraint, then a delete of the older row, has no
  conflict to re-resolve. `store.TestABumpFiredUnderAnotherConflictPolicyStillLands` presses both.
- **One row per event.** The log would grow with every edit and a first sync would read the library's history.
- **A `deleted_at` column on each table.** [The bin's own decision](ADR-0058-A-Delete-Is-A-Snapshot-In-A-Bin-Not-A-Flag-On-The-Row.md) rejected it for every query, count and
  export it would have to be added to.
- **410 Gone for a reset.** A client that treats every non-2xx as a failure would show an error for what is an instruction.

See also: [ADR-0571](ADR-0571-An-Unauthenticated-Api-Capabilities-Handshake.md) ·
[ADR-0570](ADR-0570-Pagination-Is-Opt-In-Limit-Offset-So-The-Web-UI-Is-Unchanged.md) ·
[Troubleshooting](Troubleshooting.md) · [Android app](Android-App.md)
