# ADR-0980: A circa year is exported as its own key, and a book file's year is read back

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built; migration 0112. Found in a screenshot review of the Android app, which prints "c." before a year
  marked as a guess: the Markdown export wrote the plain year, so a library moved through its own export came back with every
  estimate turned into a date. The key's name and the pair rule below are Claude's choice, open to the owner's reversal.

**What was decided.**

1. **The export writes `year_circa: true` on the line after `year:`, for a book and for a film, show or game, when the year is
   a guess** (`published_circa` / `release_circa`, the flag 0030 added and the JSON already carries). With an exact year, or no
   year, the line is not written, so those files are byte-for-byte what they were.
2. **Its own key, and not a "c." inside `year:`.** Every importer that has ever read `year:` reads it as a number, so
   `year: c. 380` would be no year at all to a server older than this one. Every one of them ignores a key it does not know,
   so the separate key leaves the number readable to an old server and loses only the guess, which is what it had lost
   already. The value is `true`; `yes` and `1` are read too, as the quote's own `- circa:` binding reads them, and `circa:`
   and `year circa:` are accepted spellings of the key.
3. **The book importer reads `year:`.** The book export has written it since the first export and the book parser never read
   it, so a book's year did not survive the trip either; the catalogue parser always did. A year the work form would refuse
   (outside −4000 to 3000) is no year.
4. **The year and its circa are filled as one pair.** At approval an import fills a blank and never edits, as every other
   field does ([ADR-0351](ADR-0351-Both-Exports-Must-Round-Trip-Re-Importing-Either-Is-A-Dedupe.md)); here the blank is the
   YEAR. A work with no year takes both from the file. A work that has a year keeps it and keeps its own exactness, because
   the flag is a fact about one year: a file saying "c. 479 BCE" must not mark a year the reader typed as exact. A
   `year_circa:` with no `year:` is dropped. For a film this adds one thing that was not done before: a film anchored to an
   existing row that has no year now takes the file's year, on the same rule.
5. **The queue carries it.** `staged_works.year_circa` (0112) holds the flag between the parse and the approval, and
   `staged_works.release_year`, written "films/shows" in 0023, now holds a queued book's year too. A twin column for books
   would be a second place for approval to read the wrong half.

**Instead of.** Writing the year as text, "c. 380 BCE" (rejected: point 2, and it would put the display form into a file whose
`year:` sorts and buckets as a number); a `circa:` key alone (accepted as a spelling, not written: a work file may one day carry
another date, and `year_circa` says which one is the guess); leaving the book year unread and fixing only the flag (rejected:
the flag means nothing without the year it qualifies, and the test that a guess survives would have had nothing to stand on).

**What it costs.** One migration, a column on the import queue. A film's year is now filled on an anchored row that had none,
which an import of an IMDb file can do too; it fills a blank only.

**Not done here.** An anthology entry's work fields (`anthology_handlers.go`) send the year as a bare number with no circa, so a
circa year there reads as exact. The book parser also still does not read `genres:`, which the book export writes.
Both are their own pieces of work.

Tests: `internal/httpapi/year_circa_roundtrip_test.go` — a circa book and a circa film exported, imported into a second account
through the queue and approved; an exact year writes no line; and the pair rule against a dated and an undated book.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
