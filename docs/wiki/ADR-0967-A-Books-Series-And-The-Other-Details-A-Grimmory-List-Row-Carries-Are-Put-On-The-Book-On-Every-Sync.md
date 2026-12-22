# ADR-0967: A book's series, and the other details a Grimmory list row carries, are put on the book on every sync

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built. The owner, 10 December 2026: "i think the series identification is weak. I have the whole arsene lupin collection, but here I see only two marked as such. When i opened another one's details page, that got added there as well. I think the issue is the sync."

**The cause.** The details a book gets from Grimmory (series and its number, publisher, language, genres, description, ISBN) were applied only in the fill step, which makes at most 100 requests a run (`grimFillPerRun`, ADR-0955) and spends one of them on every book that has no cover. A library of five hundred books has hundreds of covers to fetch, so after the first hundred the rest of the books, and their series, waited for the next run, an hour and a half on the fifteen-minute clock. The details were free: Grimmory's list answer carries them. They were being held back by the budget meant for the covers.

**What was decided.**

1. The details a list row carries (the list answer, or the database read, ADR-0964) are put on the book **on every run, for every listed book**, in the same pass that makes or joins it (`record`). Nothing is requested for them, so there is no budget on them. The budget stays on the two things that cost a request each: a cover, and a book's own details when its list row had none.
2. Fields are still filled **only where the book has none** (`fillBook`): a series the reader typed, a publisher from another source, a description they wrote are never replaced. A second run changes nothing; a series Grimmory learns later fills a book that was blank, and one the reader changed is left alone.
3. The run says how many books it gave a series: `series_set` in the job counts and "series set on N" in the words.
4. A series written by the sync puts the book on the change feed (ADR-0950): `sync_books_au` fires on any update of a book, and the new test reads the series and its number from `/sync/changes`.

**What this does not do.** A book whose Grimmory metadata has no series name stays without one. Of the owner's collection that is the books Grimmory itself does not know to be Arsène Lupin; a suggestion in Checks, from the author and a shared name in the titles, is a separate change.

**It builds on** [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md) and [ADR-0964](ADR-0964-Grimmory-Is-Read-From-Its-Own-Database-First-And-Written-Only-Through-Its-API.md).
