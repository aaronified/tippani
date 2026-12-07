# internal/abs

Talking to one Audiobookshelf (ABS) server as one signed-in user. It knows nothing about Tippani's library: `internal/httpapi` decides what to do with
what it reads. The decision is [ADR-0937](../../docs/wiki/ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md).

- `client.go`: `Client`. Checks an address (`Status`), signs in with a password (`Login`, one attempt, never looped), keeps the token pair fresh, and asks for
  libraries, items, an item's details, the user's progress, and a cover; it writes progress (`SetProgress`) and deletes it (`ResetProgress`), and sends a book's edited fields (`UpdateMetadata`) and cover (`SetCover`) back to the item (ADR-0949). Refresh tokens
  rotate, so one refresh runs at a time and a caller that waited uses the pair that was just made; the new pair goes to `OnTokens` before the call that
  needed it goes on, and an error from `OnTokens` ends the call. An expired access token is refreshed once and the call repeated. A failure is an `Error` with
  a `Kind`, and `Words` says it plainly.
- `models.go`: the small, forgiving shapes (`Status`, `Tokens`, `Library`, `Book`, `Detail`, `Progress`). A missing or null field becomes an empty value. Read
  from ABS 2.37.2.
- `relay.go`: `Relay` passes one allowed call on as the reader (refreshing once on a 401) and `AccessToken` gives a token with time left, read from its
  JWT expiry; the gateway in `internal/httpapi/abs_gateway.go` uses both (ADR-0939). The refresh token never leaves the server.
- `match.go`: how an item is matched to a book that already exists. Titles compare without case, punctuation, accents or a leading article; authors by first
  author with the words in any order. Same title and author is `Strong`, same title with no author on one side is `Weak`, anything else is `None`. These are
  the Android app's rules (`match.dart`), so the two agree.
- `address.go`: what a reader typed for the server's address, turned into an origin (`NormaliseAddress`); the rule that plain `http` goes only to this machine and
  private networks unless `TIPPANI_ABS_ALLOW_HTTP=1` (`CheckAddress`); and `NewHTTPClient`, the one outbound client of the package. It carries `outbound.Transport`, so
  `TIPPANI_OFFLINE` refuses it, never follows a redirect, and refuses to dial a link-local or unspecified address.
- `absfake/`: an ABS in memory for tests. See its README.

Things the code relies on, measured on the owner's server by the app: ABS answers many writes with a bare `OK` (not JSON); failed logins share one bucket for every
client, so a login is never retried in a loop.

Tests: `client_test.go`, `match_test.go`, `address_test.go`, all against `absfake` on a real loopback port. The journeys over the whole integration are
`internal/httpapi/abs_integration_test.go`.
