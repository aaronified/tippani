# ADR-0954: Grimmory is synced through its REST API as the reader, not by reading its database

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted as the direction; the build follows the [plan](Plan-Grimmory-Sync.md). The owner, 9 December 2026: "Then build the grimmory sync feature". On ratings: "tippani rating is final. It will inherit ratings from grimmory and abs where it doesn't have one. And also, it will have format specific ratings too, which will apply to abs and grimmory (from tippani, bidirectional)." The choice of the REST API over the database is Claude's, made from the research below, and is open to the owner's reversal.

**What was decided.**

1. **The REST API, not MariaDB.** *(Amended on 9 December 2026 by [ADR-0964](ADR-0964-Grimmory-Is-Read-From-Its-Own-Database-First-And-Written-Only-Through-Its-API.md): the owner asked for the database to be read first. The API stays as the fallback, the sign-in and the only way anything is written.)* [Roadmap §19](Roadmap.md) planned to read Grimmory's MariaDB directly, with Tippani on the same compose file. That is replaced by Grimmory's documented API under `/api/v1`, signed in as the reader, like the [Audiobookshelf integration](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md).
2. **The server does it.** The reader signs in once through Tippani; tokens are kept, the password never. A job pulls and pushes. The phone and the web page get a settings card only.
3. **Ratings.** Tippani's rating is final and per format (a book rating and an audiobook rating). Where the reader has not rated, the Grimmory (book) or Audiobookshelf (audiobook) value is inherited and shown as inherited. A rating the reader sets is sent back to its own source.
4. **Built in parts**, each a pull request: client and connection with books, file types, metadata and covers first; then ratings and read state both ways; then annotations pulled; then the settings screens.
5. **Quotes are not pushed to Grimmory.** Its annotations are positioned by an EPUB position (`cfi`), which Tippani's quotes do not have.

**Why the API.** The database is Grimmory's private schema and changes with every release, and reading it needs a database login and a shared network, which most installs do not have. The API is documented, is what Grimmory's own apps use, works through a reverse proxy, and carries the three things wanted here (file types, ratings, status) in one book object. It is marked unstable by Grimmory, so the client reads forgivingly.

**What it costs.** An API that is marked unstable can change under the code; a changed shape is reported in plain words and the sync stops without writing. Writes (ratings, status) are held back until the rating range and the status values are confirmed on the owner's own server. Nothing has run against a real Grimmory.

**It changes** [roadmap §19](Roadmap.md) (the database pull) and builds on [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md). The one-rating rule revises the reading of [ADR-0085](ADR-0085-Ratings-Retired-In-Two-Stages-With-Two-Dead-Columns-Deliberately.md) and [ADR-0086](ADR-0086-Reviving-A-Rating-Is-Recorded-As-A-Reversal-To-Weigh-Not-As.md).
