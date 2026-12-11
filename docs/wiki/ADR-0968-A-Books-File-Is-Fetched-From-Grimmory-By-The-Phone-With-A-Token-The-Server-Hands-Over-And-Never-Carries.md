# ADR-0968: A book's file is fetched from Grimmory by the phone, with a token the server hands over and never carries

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (feature `grimmory-files`, API revision 25). The owner, 11 December 2026: "There is no way to download the epub / mobi / pdf books. And unlike the audiobooks, they do not show their pills."

**What was decided.**

1. `GET /books/{id}/grimmory-file?format=EPUB` answers `{url, access_token, expires_at?, format, extension, size_kb}`. The phone fetches `url` with `Authorization: Bearer <access_token>`. The bytes go from Grimmory to the phone, as Audiobookshelf's do ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)): a book of a few hundred megabytes does not pass through a small box, and a Tippani outage does not stop a download that is under way.
2. The format must be one of the book's own `formats` (Grimmory's `bookType`, any case). A format the book lacks is 404, so is another reader's book and a book not held in Grimmory; no format is 400; the audiobook is 400, because it is Audiobookshelf's way. 409 when Grimmory is not connected or needs signing in again.
3. The url is Grimmory's `GET /api/v1/books/{id}/content?bookType=…`, which serves any of a book's files by type (the plain `/download` serves only the primary file). The token is the reader's own Grimmory access token, renewed first if it has under a minute left. It is sent `Cache-Control: no-store`, is not logged, and is not kept by the app beyond the download.
4. The pills: a book's file types are drawn on its page beside the audiobook's, one tile each, and a tile is how the file is downloaded.

**What this does not do.** It does not open the file: the server has no reader, and the app first handed the file to whichever program the phone had for it. The Android app has since gained a reader of its own for downloaded files; that is the app's decision and does not change what the server does. It does not send a book's file to Grimmory.

**Not verified:** against a real Grimmory. The route and the `bookType` parameter were read from Grimmory's source (`BookController.getBookContent`), and the tests prove what this server does with a fake that answers as that source does.

**It builds on** [ADR-0955](ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md) and [ADR-0963](ADR-0963-Public-Ratings-Are-Provider-Ratings-Kept-Beside-A-Book-And-Never-Stand-In-For-The-Readers-Own.md).
