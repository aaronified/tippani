# internal/grimmory

Talking to one Grimmory server as one signed-in user. It knows nothing about Tippani's library: `internal/httpapi/grimmory_*.go` decides what to do with what it reads.
The decisions are [ADR-0954](../../docs/wiki/ADR-0954-Grimmory-Is-Synced-Through-Its-REST-API-As-The-Reader-Not-By-Reading-Its-Database.md) (the REST API, not the database)
and [ADR-0955](../../docs/wiki/ADR-0955-The-Grimmory-Sync-Starts-Read-Only-With-Its-Sign-In-Shape-Guessed-In-One-File.md) (the first part, read only), then ADR-0956 and ADR-0957 (ratings and reading state, with the gated writes). The plan is `docs/wiki/Plan-Grimmory-Sync.md`.

**NOTHING HERE HAS SIGNED IN TO A REAL GRIMMORY.** Two things were checked on the owner's own Grimmory v3.5.1 on 9 December 2026, with no sign-in ([ADR-0959](../../docs/wiki/ADR-0959-Grimmory-Has-A-Card-On-The-Web-Page-And-A-New-Connection-Counts-Ratings-Out-Of-Ten.md)): the health check answers 200 with `{"data":{"status":"UP",...}}`, and the login route takes `username` and `password` and answers a blank one with a 400 `{"details":[...],"message":"Validation error"}`. `Check` now reads that body (a 200 web page is not a Grimmory), and a 400 that says why is `Rejected`, with Grimmory's own words. The routes and book fields come from Grimmory's published API reference (grimmory.org/api, read on 9 December 2026), which says the
API is unstable. The sign-in and refresh shapes are a guess, and they are in `shape.go` and nowhere else: when the owner's server says otherwise, that file is what changes.

- `client.go`: `Client`. Checks an address (`Check`, the one route the README names, `/api/v1/healthcheck`), signs in with a password (`Login`, one attempt, never looped), keeps the
  token pair fresh, and asks for libraries (`Libraries`), a page of books (`Books`, `/api/v1/books/page` and, when that route is not there, the whole `/api/v1/books` as one page, which it
  then remembers), one book (`Book`) and a cover (`Cover`, the address the book gave if it is on the same host, then `/api/v1/media/book/{id}/cover`). A refresh token may work once, so one
  refresh runs at a time, a caller that waited uses the pair that was just made, the new pair goes to `OnTokens` before the call that needed it goes on, and an error from `OnTokens`
  ends the call. A failure is an `Error` with a `Kind`, and `Words` says it plainly. It never follows a redirect and never sends the reader's token to another host.
- `shape.go`: the sign-in and refresh bodies, and how an answer is read: from the top of the object or under `data`, `user`, `tokens` or `result`, each token under its usual names
  (`accessToken`, `access_token`, `token`; `refreshToken`, `refresh_token`).
- `writes.go`: the two writes Tippani makes, and only when the reader has switched pushing on ([ADR-0957](../../docs/wiki/ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md)): `SetPersonalRating` (`PUT /api/v1/books/personal-rating {ids, rating}`) and `SetReadStatus` (`POST /api/v1/books/status {bookIds, status}`). Each returns what Grimmory says the book holds **after** the write, so the caller can tell a value that was not taken the way it was meant from one that was. The bodies and the allowed values are from the reference, not from a running server (UNVERIFIED).
- `annotations.go`: `Annotation` and `Client.Annotations` (`GET /api/v1/annotations/book/{id}`): the highlights and notes a reader made in Grimmory, read forgivingly (a plain list, a wrapped one or null) and kept to `id`, `cfi`, `text`, `note`, `color`, `style`, `chapterTitle` and the two dates. A 404 is a `NotFound` error and an answer that is no list is a `BadResponse`. The shape is from the published reference (UNVERIFIED; [ADR-0958](../../docs/wiki/ADR-0958-Grimmory-Annotations-Are-Pulled-Into-The-Import-Queue-Remembered-By-Their-Own-Id-And-Never-Written-Back.md)).
- `models.go`: the small, forgiving shapes (`Library`, `Book`, `File`, `Tokens`). A missing or null field becomes an empty value. A book's file types are read from `primaryFile` and
  `alternativeFormats` (`bookType` in lower case, the extension, the size), each format once. `HasPersonalRating` is false for a missing or null `personalRating`, which is not a
  rating of 0. `TextPercent` and `AudioPercent` are the furthest of the text progress objects (`epubProgress`, `pdfProgress`, `cbxProgress`, `koreaderProgress`, `koboProgress`) and the audiobook's, read as 0 to 100 (UNVERIFIED), with `HasTextPercent` and `HasAudioPercent` for absent. `HasMeta` says the answer carried a metadata object, so a list that leaves it out is told from one that has nothing to say.
- `address.go`: `TIPPANI_GRIMMORY_ALLOW_HTTP`, the switch that lets plain `http` go to an address that is not on a private network. The address rules themselves are `internal/abs`'s
  (`CheckAddress`, `NewHTTPClient`), which the server calls: a bare host takes https, plain `http` only for this machine and private networks, no redirects, no link-local addresses,
  and `outbound.Transport`, so `TIPPANI_OFFLINE` refuses everything.
- `grimmoryfake/`: a Grimmory in memory for tests. See its README.

Tests: `client_test.go`, against `grimmoryfake` on a real loopback port. The journeys over the whole integration are `internal/httpapi/grimmory_integration_test.go`.
