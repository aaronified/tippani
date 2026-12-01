# ADR-0939: The gateway is an allowlisted pass-through, not a rewrite of Audiobookshelf's API

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 2 December 2026: "Do it." (on the split of [ADR-0938](ADR-0938-Audiobookshelf-Control-Goes-Through-The-Server-Audio-Stays-Direct.md)). The shape below is my choice inside that decision.

**What was decided.** The server gets two routes (capability `abs-gateway`, API revision 15):

- `ANY /api/integrations/abs/api/{path...}` makes one call to the reader's Audiobookshelf (ABS) as the reader and answers with ABS's own JSON. The path is
  the ABS path after `/api`. Only the calls on a fixed list are passed (`absAllowed` in `abs_gateway.go`): browsing libraries, items, series, authors,
  collections and search; `GET me` and `me/items-in-progress`; starting a playback session (`items/{id}/play`), syncing and closing it, and handing in
  offline sessions (`session/local`); progress (`me/progress`); and bookmarks (`me/item/{id}/bookmark`). Everything else answers 404 and is not sent.
- `GET /api/integrations/abs/token` answers `{address, access_token, expires_at}`: an access token with at least a minute left (refreshed first if not),
  for the audio, downloads and covers that go from the phone to ABS directly. The refresh token is never in an answer, and the answer is `no-store`.

**Why a pass-through.** The phone already reads ABS's own JSON for all of this (`abs_client.dart`, `AbsNet.kt`, `BrowseTree.kt`). Returning that JSON
unchanged means the phone's parsing does not change when it is switched; only the address and the sign-in do. Translating each call into a Tippani shape
would be hundreds of lines on the server and again on the phone, would lag every ABS feature, and could be wrong in a way the pass-through cannot.

**Why an allowlist.** The reader's ABS account may be an admin account. A gateway that passed every path would let anyone with a Tippani session reach
ABS's users, settings and backups through it. The phone needs none of those. A path with `..`, a doubled slash or any character outside letters, digits and
`_-.:` is refused. Covers, files and downloads are deliberately not on the list: they are the bytes, and they stay direct.

**How a call is made.** The server's one client per connection (the one that keeps the rotated token pair) makes it, so two calls never spend the same
refresh token. An ABS 401 is refreshed once and the call repeated, as every call is. If the refresh is refused the connection is marked `needs_login`
and the answer is a 409 in words; a 401 is never passed on, because the phone reads a 401 as being signed out of Tippani. Other ABS failures answer 404, 400,
403 or 429 as ABS did, and 502 for a server error or an unreachable ABS, always as `{error}` in plain words. Offline mode refuses. A request body is capped at
1 MiB and an answer at 16 MiB; a call times out after 45 seconds.

**Costs.** Every browse call now has one more hop; measured in [ADR-0938](ADR-0938-Audiobookshelf-Control-Goes-Through-The-Server-Audio-Stays-Direct.md)
as under the 0.5 ms the test could resolve. An ABS feature the phone starts to use must be added to the list first. ABS's own plain-text error bodies are not
passed on; the phone gets the words of the failure's kind.

**Not verified.** Run against `absfake` only, never against a real ABS. The paths on the list come from the app's own calls and were not each checked on ABS
2.37.2.
