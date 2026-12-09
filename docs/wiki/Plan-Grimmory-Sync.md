# Plan: Grimmory sync

Source of truth: this wiki page.

**All five parts of the order below are built, and none has run against a real Grimmory; the first part (order item 1, read only) is built, [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md), and has not run against a real Grimmory.** The owner, 9 December 2026: "Then build the grimmory sync feature", after asking for a library screen that filters by file type, reading status, era and rating, with "we can fetch the ratings from grimmory metadata", and then: "tippani rating is final. It will inherit ratings from grimmory and abs where it doesn't have one. And also, it will have format specific ratings too, which will apply to abs and grimmory (from tippani, bidirectional)."

This replaces the way [roadmap §19](Roadmap.md) described the sync (reading Grimmory's MariaDB directly). The decision is [ADR-0954](ADR-0954-Grimmory-Is-Synced-Through-Its-REST-API-As-The-Reader-Not-By-Reading-Its-Database.md). It sits beside the [Audiobookshelf integration](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md), which it copies in shape, and the [KOReader plan](Plan-KOReader-Sync.md).

## What the research found

Read on 9 December 2026 from Grimmory's published API reference (grimmory.org/api) and its README. Nothing was run against a Grimmory.

- It has a documented REST API under `/api/v1`. The reference says the API is **unstable**, so the code must read what it gets forgivingly and say so plainly when a shape changed.
- **Sign-in:** `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, and OIDC routes. No API-key route is listed. The shapes of the login body and its answer were not on the pages read and must be confirmed against the owner's server.
- **A book** (`GET /api/v1/books`, `/books/{id}`, `/books/page`): `id`, `title`, `addedOn`, `lastReadTime`, `readStatus`, `dateFinished`, `personalRating` (integer), `rating` (the metadata rating, a double), `thumbnailUrl`, `primaryFile` and `alternativeFormats[]` (each with `bookType`: PDF, EPUB, CBX, FB2, MOBI, AZW3, AUDIOBOOK; `extension`, `fileName`, `fileSizeKb`), `metadata` (title, subtitle, authors, publisher, publishedDate, seriesName and number, isbn13, isbn10, language, pageCount, categories, moods, tags, description, narrator, ratings from Goodreads, Hardcover, Amazon and others), `audiobookMetadata` (duration, chapters), progress objects per format (`epubProgress`, `pdfProgress`, `cbxProgress`, `audiobookProgress`, `koreaderProgress`, `koboProgress`), and `shelves[]`.
- **Writes:** `PUT /api/v1/books/personal-rating` with `{"ids":[...],"rating":n}` (the allowed range is not documented), `POST /api/v1/books/status` with `{"bookIds":[...],"status":"..."}` where the answer's status is one of `UNREAD`, `READING`, `RE_READING`, `READ`, `PARTIALLY_READ`, `PAUSED`, `WONT_READ`, `ABANDONED`, `UNSET`, and `PUT /api/v1/books/progress`.
- **Annotations:** `GET /api/v1/annotations/book/{bookId}`, `POST /api/v1/annotations` and `PUT` and `DELETE /api/v1/annotations/{id}`. An annotation has `cfi` (an EPUB position), `text`, `note`, `color` (a hex colour), `style` (highlight, underline, strikethrough, squiggly) and `chapterTitle`, with `createdAt` and `updatedAt`.
- **Grimmory also holds audiobooks** (`AUDIOBOOK`, with chapters and a position), so a work can reach Tippani from Grimmory and from Audiobookshelf both. The two must not fight over one audiobook.
- OPDS is at `/api/v1/opds` with its own users, separate from Grimmory accounts. Not used here.

## What it does

Per reader, as the Audiobookshelf integration does: the reader gives Tippani the address of their Grimmory and signs in once; Tippani keeps the tokens (the password is never kept), and a sync job pulls and pushes. The server does it, so the phone and the web page need nothing more than a settings card.

### Pull (Grimmory into Tippani)

**Read from the database first (ADR-0964).** The owner asked for Grimmory to be read straight from its MariaDB, for updates to go back through the API, and for Tippani to make the database login itself: "Tippani should create that automatically when connected with grimmory". So when a reader connects Grimmory they may give a database host and an administrator login once; Tippani uses it in memory to make one read-only user (`tippani_ro`, `SELECT` on that one database only), keeps only that, and a run reads everything below from the database, falling back to the API, in plain words, when it cannot: not set up, not reachable, a different layout, no such user. A setup that does not work is told plainly on the connection status ("it failed, and you can try again whenever you want; otherwise Grimmory's API is used"), nothing retries by itself, and the administrator login is never kept. Covers and the sign-in still use the API, and every write does. Measured on the owner's Grimmory v3.5.1: 522 books in 205 ms. PDF annotations, reading sessions and bookmarks are not read from the database yet. The web card and the app screen do not have the fields for the database setup yet; the API is ready for them (`PUT` and `DELETE /integrations/grimmory/database`, `db_state`).

1. **Books.** Every book in the libraries the reader ticks becomes a work, or joins the work that is the same book, by the rules in `internal/abs/match.go` (title and first author), plus ISBN where both sides have one. A weak match makes a new work and says so in the log; the server never merges. A book Grimmory no longer lists is marked missing, and the work and its quotes stay.
2. **File types.** Each work records which formats Grimmory holds for it (EPUB, PDF, CBX, MOBI, AZW3, FB2, AUDIOBOOK). This is what the library screen's file type pills show. A work with no file anywhere (annotation only) has none.
3. **Metadata and covers.** Authors, year, series, publisher, pages, ISBN, language, genres and the description fill the work's blanks only, never over what the reader typed. The cover is fetched once and kept as Tippani's own copy, the same as for Audiobookshelf.
4. **Ratings.** The reader's own rating in Grimmory is **inherited**: it shows on a work where Tippani has none, and is never copied in as the reader's own (see Ratings below). The ratings of the sites Grimmory looks a book up on (Goodreads, Hardcover, Amazon and so on, which it keeps in the book's metadata) are **provider ratings**, kept per book and shown as the provider's, never as the reader's ([ADR-0963](ADR-0963-Public-Ratings-Are-Provider-Ratings-Kept-Beside-A-Book-And-Never-Stand-In-For-The-Readers-Own.md)).
5. **Reading state and progress.** Grimmory's read status and per-format progress feed the work's book shelf state, with the same three-way compare the Audiobookshelf audiobook state uses, so neither side overwrites a change the other made since the last sync.
6. **Annotations.** Highlights and notes become staged quotes with source `grimmory`, with the chapter title and the position kept as the locator, folded into the same dedupe as every importer. Read only in the first versions.

### Push (Tippani into Grimmory)

- **Ratings**, bidirectionally and per format: a rating the reader sets in Tippani is written to Grimmory's `personalRating` for a book, and to Audiobookshelf for an audiobook.
- **Read status**, when the reader changes it in Tippani.
- Not pushed: quotes. Grimmory's annotation model is EPUB-position-based and Tippani's quotes are not; writing them back is a separate decision.
- **Pushing is gated** (ADR-0957): off until the reader turns it on; a rating is sent only once they have said how many stars Grimmory counts to; every write is checked against Grimmory's answer, and one that is refused or answered with another value stops the pushing and switches it off. The percent of progress, and a cleared rating, are not sent.

## Ratings, as the owner decided

- Tippani's own rating is final: one reader-set value.
- Where the reader has not rated, the value from Grimmory (for a book) or Audiobookshelf (for an audiobook) is **inherited** and shown as such until the reader rates it. For Grimmory this is the reader's **own** Grimmory rating only, once the scale is said; its public ratings are provider ratings and never stand in for it (the owner, 9 December 2026: "Public rating can be added in Tippani, as provider ratings. Will come via grimmory"; ADR-0963).
- A work can have a **book rating and an audiobook rating**, each sent to its own source. Grimmory's `personalRating` is an integer with an undocumented range; Tippani holds half stars (0 to 10), so the mapping is confirmed against the owner's server before any rating is written, and a rating is never written if the mapping is not known.
- The server's `books.rating` column is a leftover from 0006 and has a 0 to 5 check, so it cannot hold half stars. The rating work added its own columns for the book and the audiobook (migration 0102).
- **Audiobookshelf has no rating of a user's own**, so "inherit from Audiobookshelf and send back to it" cannot be done for audiobooks; an audiobook rating is inherited from a Grimmory audiobook where there is one and otherwise lives in Tippani alone (ADR-0956).

## Order

Each is its own pull request, in this order, and each is useful alone.

1. **The client and the connection.** Built ([ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md), API revision 21): `internal/grimmory`, `grimmoryfake`, the `/integrations/grimmory` routes, the `grimmory.sync` job, and the pull of books, file types, metadata and covers. Read only.
2. **Ratings and read state, both ways.** Built ([ADR-0956](ADR-0956-A-Work-Has-One-Rating-Of-The-Readers-Own-For-The-Book-And-One-For-The-Audiobook.md), [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md), API revision 22, feature `ratings`, server side): the reader's own book and audiobook ratings in half stars (`PUT /books/{id}/ratings`), the rating inherited from Grimmory where there is none (`ratings` on every book), Grimmory's read status taken onto the shelf by the three-way compare, and, only when the reader has switched pushing on, the shelf's status and the book rating sent back, each write checked against Grimmory's answer. The phone's side (the `formats` and `ratings` fields, the pills, the rating screens) is built in the app against this contract. **Audiobookshelf has no user rating**, so an audiobook rating is not inherited from it or sent to it.
3. **Annotations**, pulled. Built ([ADR-0958](ADR-0958-Grimmory-Annotations-Are-Pulled-Into-The-Import-Queue-Remembered-By-Their-Own-Id-And-Never-Written-Back.md), no new capability): a linked book's highlights and notes are staged under source `grimmory` in the import queue, remembered by Grimmory's own id, an edit reaches a quote while it waits, and nothing is written back. Up to 200 books are asked for a run. The annotation list's shape, field names and the 404 for a book with none are unverified.
4. **A settings card** on the web page and a screen in the app, like the Audiobookshelf ones: connect, libraries, sync now, the stars setting and the push switch. The web card is built ([ADR-0959](ADR-0959-Grimmory-Has-A-Card-On-The-Web-Page-And-A-New-Connection-Counts-Ratings-Out-Of-Ten.md)); the app screen is built with the app. A new connection starts counting Grimmory's rating out of 10, which the owner confirmed.
5. **The two audiobooks question and the clock.** Built ([ADR-0960](ADR-0960-An-Audiobook-Rating-Stays-In-Tippani-Because-Audiobookshelf-Has-Nowhere-To-Keep-One.md), [ADR-0961](ADR-0961-Audiobookshelf-Wins-An-Audiobook-That-Grimmory-Holds-Too-Its-Position-And-Status-Are-The-Audiobook-s.md), [ADR-0962](ADR-0962-Grimmory-Syncs-On-The-Same-Fifteen-Minute-Clock-As-Audiobookshelf-Which-Is-Still-One-Clock.md)), from the owner's three answers on 9 December 2026: an audiobook rating stays in Tippani only (Audiobookshelf has nowhere to keep one); where a book is held by a linked Audiobookshelf edition and by Grimmory as an audiobook file, **Audiobookshelf is the source of the audiobook's status and position** and Grimmory's are neither read nor sent (the book form and the audiobook rating are not affected); and Grimmory syncs on the same fifteen-minute clock as Audiobookshelf, one clock with two queues, nothing while offline or while a sign-in is refused. It has been run only against the two fakes together.

## Signing in

Tippani signs in to Grimmory with a Grimmory username and password, once, and keeps the tokens. An account that only has single sign-on in Grimmory has no password Tippani can use, so a refused sign-in says that a password must be set in Grimmory's own user settings first, and that signing in to Tippani with Authelia does not change it (9 December 2026, [ADR-0965](ADR-0965-Tippani-Can-Sign-A-Reader-In-By-The-Reverse-Proxy-s-Header-From-The-Proxy-s-Address-Only.md)). Audiobookshelf is the same.

## Not verified

Checked on 9 December 2026 on the owner's own Grimmory v3.5.1: the health check answers 200 with `{"data":{"status":"UP",...}}`; the login route takes `username` and `password`; and, **with a sign-in, read only**, the guessed sign-in shape worked, the libraries (three) and the paged books route (`{"content": [...], "page": {number, size, totalElements, totalPages, cursor}}`, which the client had read wrongly and now reads right), one book's detail, the cover (by `/api/v1/media/book/{id}/cover`) and a progress percentage (0 to 100) are as the code expects. A real book carries no top-level `rating`, `personalRating` or `readStatus` until one is set, and the owner had rated nothing in Grimmory. The owner also confirmed the rating scale is 10. Still to be confirmed: the refresh answer, the two write routes (the read-status words and the rating body), the shape of an annotation (the owner has made none there, so the route answered an empty list for all 522 books), the audiobook fields (the library holds no audiobook), and how a book from two libraries appears. Pushing stays off until the write routes are.

## What this does not do

No reader, no copy of book files (Tippani reads metadata and covers, not the books), no writing quotes into Grimmory, and no direct database access.

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [Plan: KOReader sync and delivery](Plan-KOReader-Sync.md)
