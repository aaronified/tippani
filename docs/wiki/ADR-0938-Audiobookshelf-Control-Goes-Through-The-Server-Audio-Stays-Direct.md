# ADR-0938: Audiobookshelf control goes through the server; audio, downloads and covers stay direct

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 2 December 2026, after the measurements below: "1. Split." and "Do it."

**What was decided.** The Android app keeps talking to Audiobookshelf (ABS) directly for the bytes, and talks to the Tippani server for everything
else about ABS. This finishes what [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md) began.

| Goes through the server | Stays phone to ABS |
|---|---|
| The ABS connection: address, sign-in, libraries chosen, disconnect | Audio streaming |
| Progress sync (already built) | Downloads |
| Browsing: libraries, series, authors, search | Cover images |
| ABS bookmarks | |
| Starting and closing a playback session | |

The phone still needs an ABS token to stream. The server keeps the long-lived pair and its rotation, and hands the phone a short-lived access token
for audio, downloads and covers. The phone never holds the refresh token.

The ABS connection is set up and changed **from the app**, in its server settings, like every other server option. The server's web page gets the same
connection options (address, sign-in, libraries, sync now, disconnect). The web page has **no listening or playback**: ABS's own web player and apps are
the better fit on desktop and iOS, and the Android app is where Tippani's extra features are.

**Why.** The owner asked for ABS to be served from the server as a single gateway, but only if latency, I/O and processing load did not go up, and
otherwise to keep the app's direct link. Measured on the owner's PC with a fake ABS behind a Go reverse proxy, the proxy pinned to one core and then two:
one call at a time and 256 KiB audio reads showed no measurable added latency (under the 0.5 ms the Windows timer resolves); a bulk download ran at
484 MB/s on one core and 1,315 MB/s on two, against 2,900 MB/s direct, far above any VPN link to a phone; 32 clients in a tight loop dropped to 542 requests
per second on one core (p50 63 ms) against 56,000 direct. A phone sends one control call every few seconds, so the control traffic is safe to route. Audio
is where the bytes are and the only traffic whose cost grows with the proxy, so it is not routed. The cost is real CPU and memory per proxied byte, not
zero, so "no increase in any way" can only hold for the traffic left direct.

**Also decided, and why.**

- **Playback survives a Tippani outage.** A book already started or downloaded keeps playing with the server down, including on Android Auto. Browsing
  and syncing wait for the server.
- **No cache of browse results or covers on the server.** Tippani and ABS share a machine and a VPN, so ABS answers in a few milliseconds, and a cache would
  save almost nothing while adding a way to show stale progress or a missing new book.
- **Reachability is not a new risk.** The phone already has to reach Tippani wherever it reaches ABS.
- **Everything goes in small pull requests**, server first, then the app piece by piece, each with its own changelog entry. The app keeps its direct ABS
  code until each piece is switched, so nothing breaks half-way.

**Rejected.**

- *Everything through the server, audio too.* The simplest picture, and one login for the phone, but a Tippani crash or update would silence playback and
  Android Auto, and every byte of every book would cost the server CPU and memory. The proxy would also have to pass `Range` requests exactly and cancel the
  ABS side when the phone drops.
- *Keeping the app as it is.* No new failure point, but the ABS tokens stay on the phone and every ABS change needs an app release.

**Costs.** The phone still holds a short-lived ABS token. A proxy's connection settings matter: Go's default transport keeps two idle connections to the
upstream, which ran the test out of sockets, so the server's ABS client sets its own. Playback sessions, bookmarks, browse routes and the token route do
not exist on the server yet.

**Not verified.** The benchmark ran on a desktop, not on the NAS or over the VPN; the staged NAS run was not made. Nothing here has been run against the
owner's real ABS.

See also: [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md).
