# ADR-0139: A restored quote is re-linked from its name, not from the id in the snapshot

Source of truth: this wiki page.

- **Area:** [§6 People, Credits and Metadata Providers](ADR-Index.md#area-6)
- **Status:** Accepted
- **Version:** `internal/httpapi/trash_handlers.go`, `internal/httpapi/trash_undo.go`

**Decided.** `restoreSnapshot` drops `actor_id` / `speaker_id` from a `dialogues` or `utterances` row on the way in and calls `SyncQuotePerson` after the insert.

**Why.** The bin's snapshot is a `SELECT *` taken before the delete, and `handleDeleteDialogue` runs the orphan sweep immediately after binning — so the actor whose last line this was can be gone by the time the reader presses undo. With `foreign_keys(1)` the insert then fails the constraint and rolls back the **whole** restore, losing the quote to protect a number. Re-deriving is also the better answer rather than merely the safe one: the name is still on the row, so the quote is linked to whoever has that name now, and an entry binned before 0059 comes back linked rather than bare.

**The person the sweep removed is not left to a fresh write.** A bare record would lose a biography, a portrait, a signature and other names that nothing fetches back as they were. So the sweep first writes a copy of the record it is about to remove into the bin entries that point at it, and the restore brings that copy back before it links anything. What bounds it, so that Undo never puts back what the reader has taken away:

- An entry holds one copy: the record as the first sweep after its delete took it.
- The copy is written only onto a record Undo makes, or one made again under the name since the sweep. A record that was there all along, or one reached by another name the reader filed it under, is given nothing.
- A copy is spent once any entry has brought the person back, and when the reader removes something from the record (a fact, a picture, a name) or deletes it. A removed signature and a picture whose file has gone are never written.

A person the reader deleted or merged by hand before any of this is not made again: the restored row follows the merge, or comes back without a record.

<sub>`internal/httpapi/trash_handlers.go`</sub>

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
