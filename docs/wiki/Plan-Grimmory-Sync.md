# Plan: Grimmory sync

Source of truth: this wiki page.

**Designed; the first part (order item 1, read only) is built, [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md), and has not run against a real Grimmory.** The owner, 9 December 2026: "Then build the grimmory sync feature", after asking for a library screen that filters by file type, reading status, era and rating, with "we can fetch the ratings from grimmory metadata", and then: "tippani rating is final. It will inherit ratings from grimmory and abs where it doesn't have one. And also, it will have format specific ratings too, which will apply to abs and grimmory (from tippani, bidirectional)."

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

1. **Books.** Every book in the libraries the reader ticks becomes a work, or joins the work that is the same book, by the rules in `internal/abs/match.go` (title and first author), plus ISBN where both sides have one. A weak match makes a new work and says so in the log; the server never merges. A book Grimmory no longer lists is marked missing, and the work and its quotes stay.
2. **File types.** Each work records which formats Grimmory holds for it (EPUB, PDF, CBX, MOBI, AZW3, FB2, AUDIOBOOK). This is what the library screen's file type pills show. A work with no file anywhere (annotation only) has none.
3. **Metadata and covers.** Authors, year, series, publisher, pages, ISBN, language, genres and the description fill the work's blanks only, never over what the reader typed. The cover is fetched once and kept as Tippani's own copy, the same as for Audiobookshelf.
4. **Ratings.** The rating Grimmory holds is **inherited**: it shows on a work where Tippani has none, and is never copied in as the reader's own (see Ratings below).
5. **Reading state and progress.** Grimmory's read status and per-format progress feed the work's book shelf state, with the same three-way compare the Audiobookshelf audiobook state uses, so neither side overwrites a change the other made since the last sync.
6. **Annotations.** Highlights and notes become staged quotes with source `grimmory`, with the chapter title and the position kept as the locator, folded into the same dedupe as every importer. Read only in the first versions.

### Push (Tippani into Grimmory)

- **Ratings**, bidirectionally and per format: a rating the reader sets in Tippani is written to Grimmory's `personalRating` for a book, and to Audiobookshelf for an audiobook.
- **Read status**, when the reader changes it in Tippani.
- Not pushed: quotes. Grimmory's annotation model is EPUB-position-based and Tippani's quotes are not; writing them back is a separate decision.

## Ratings, as the owner decided

- Tippani's own rating is final: one reader-set value.
- Where the reader has not rated, the value from Grimmory (for a book) or Audiobookshelf (for an audiobook) is **inherited** and shown as such until the reader rates it.
- A work can have a **book rating and an audiobook rating**, each sent to its own source. Grimmory's `personalRating` is an integer with an undocumented range; Tippani holds half stars (0 to 10), so the mapping is confirmed against the owner's server before any rating is written, and a rating is never written if the mapping is not known.
- The server's `books.rating` column is a leftover from 0006 and has a 0 to 5 check, so it cannot hold half stars. The rating work adds its own columns for the book and the audiobook in a new migration.

## Order

Each is its own pull request, in this order, and each is useful alone.

1. **The client and the connection.** `internal/grimmory` (sign-in, refresh, books, a cover, forgiving shapes), `grimmoryfake` for tests, the `/integrations/grimmory` routes (status, connect, disconnect, libraries, sync) and a `grimmory.sync` job. Pull of books, file types, metadata and covers. Capability `grimmory-sync`.
2. **Ratings and read state**, both ways, with the book and audiobook rating columns and the inheritance rule; the app and web page get the fields.
3. **Annotations**, pulled.
4. **A settings card** on the web page and a screen in the app, like the Audiobookshelf ones.
5. **The two audiobooks question** (Grimmory and Audiobookshelf both holding one), once both are connected on a real server.

## Not verified

Nothing here ran against a real Grimmory. The login and refresh shapes, the rating range, the read-status write values and how a book from two libraries appears are all to be confirmed on the owner's server. The first pull is read only until they are.

## What this does not do

No reader, no copy of book files (Tippani reads metadata and covers, not the books), no writing quotes into Grimmory, and no direct database access.

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [Plan: KOReader sync and delivery](Plan-KOReader-Sync.md)
