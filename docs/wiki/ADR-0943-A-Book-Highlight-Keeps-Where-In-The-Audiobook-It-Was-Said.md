# ADR-0943: A book highlight keeps where in the audiobook it was said

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 2 December 2026, in the "Bookmark Words" mockup of the Android app, decision 7: add numeric time fields (start, end, chapter) to the server's quote so "Play from here" works, "checking the schema first". He answered "Yes, check the schema first (Recommended)". The app side is ADR-0049 in the app repository.

**What the schema check found.**

- A quote's place is stored in three different ways, none of which fits an audiobook. `annotations.location` and `annotations.chapter` are free text. `annotations.chapter_no` is a REAL where 0 means absent (0044), so chapter index 0 cannot be told from no chapter. A film line has `dialogues.timestamp` and `timestamp_end` as clock text, on the dialogues table, not on a book's highlight.
- An audiobook bookmark becomes a book highlight (an `annotations` row). The audiobook itself is a book: ADR-0936 gave it `audio_status` and `audio_progress` (a percent), and ADR-0937 links a book to an Audiobookshelf item in `abs_editions` (`item_id`, `book_id`). Nothing stores a position inside the audiobook.
- The phone app's own quote model sends `chapter` and `location` as text and has no chapter number, so nothing it sends today can carry a number of seconds.
- `abs_editions` has no unique `book_id`: a book can be linked to more than one Audiobookshelf item.

**Decided.**

1. **Seven new columns on `annotations`** (migration 0097): `audio_start` and `audio_end` (REAL seconds, NULL when absent), `audio_chapter_no` and `audio_end_chapter_no` (INTEGER, NULL when absent), `audio_chapter`, `audio_end_chapter` and `audio_item_id` (TEXT, default empty). Nothing is backfilled, so every existing highlight is untouched. They are new columns and not a reuse of `location` or `timestamp` for the reasons above, and a parallel field was added only because none of the existing ones could hold the number.
2. **The wire is one `audio` object** on the annotation: `{"start": 3723.5, "end": 3790.25, "item_id": "li_abc", "chapter": {"index": 4, "title": "Chapter 5"}, "end_chapter": {"index": 5, "title": "Chapter 6"}}`. Only `start` is required. `end_chapter` is stored only when its index differs from `chapter`, so a missing one means "ends in the same chapter". The quote is filed under `chapter`.
3. **Reference to the audiobook: the Audiobookshelf `item_id` on the quote.** The highlight already has `book_id`, but a book can have several linked items and two editions of one book do not share a timeline, so the item the seconds were measured in is stored with them. It is optional; the server does not guess one.
4. **An absent `audio` leaves the stored position alone.** Every PUT here is full-state and revisions 5, 7 and 8 each cleared a field an older client did not send. This one cannot: `audio` absent or `null` changes nothing, `{"clear": true}` removes the position, and an object replaces all of it.
5. **Validation, in plain words, as a 400:** start and end are finite numbers of seconds, zero or more and at most a year (a larger number is a milliseconds mistake); end is not before start; chapter indexes are zero or more; a chapter needs its index; an end chapter needs a start chapter and cannot come before it; the item id and titles are length-capped.
6. **Where it is returned:** annotation list (including `?id=`), create and update answers (so also an `Idempotency-Key` replay and a duplicate's `409` body), and search hits. The book's Markdown export writes `audio_start`, `audio_end`, `audio_chapter`, `audio_end_chapter` and `audio_item` keys, each only when there is a value. Backups copy the database and the bin snapshots whole rows, so both keep the position.
7. **API revision 17**, feature `quote-audio-time`.

**Why.** "Play from here" has to jump to the exact moment, and a clip saved near a chapter's start or end must keep the right chapter. A number in a column is the only form the phone can use without parsing text, and one object that is written and cleared together is what lets an older client keep working.

**Costs.**

- Highlights only. Film lines and standalone quotes get nothing; an audiobook bookmark is a book highlight.
- The duplicate rule is unchanged: the same words in the same book are one highlight whatever their time, so a second bookmark with the same words answers `409` with the first one and does not take the new time.
- The Markdown importer ignores the new keys, so a book exported and imported again loses the positions. Reading them back is not done.
- The review card and the web app do not show or send the position.
- Staged imports carry no position, so an import cannot set one.

See also: [ADR index](ADR-Index.md) · [ADR-0936](ADR-0936-A-Book-Has-Separate-Shelf-State-For-Its-Audiobook.md) · [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)
