# ADR-0991: An admin's signed-in client can read the supplier keys, so the app can look things up itself

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built; API revision 34, feature `metadata-key-values`. It amends
  [ADR-0158](ADR-0158-Provider-Secrets-Are-Booleans-On-Read-And-Pointers-On-Write-And.md),
  [ADR-0182](ADR-0182-Metadata-API-Keys-Save-Per-Field-And-A-Stored-Secret-Is.md) and
  [ADR-0186](ADR-0186-The-Amazon-Cookie-Is-Opt-In-Write-Only-And-Its-Risk-Is-Stated.md). The owner, 26 December 2026:
  "When syncing with server, get the creds. And allow the users to enter the creds on phone as well and then sync with
  the server. Same for all creds."

**Decided.** `GET /admin/metadata-keys/values` answers with the keys themselves:

- the saved TMDB, TheTVDB (and PIN), Google Books and IGDB credentials, the Amazon cookie and domain, and whether Google
  image results may be read; `""` where nothing is saved;
- under `default`, what the server falls back to for TMDB, TheTVDB and IGDB when nothing is saved: the key built into the
  image, `""` where there is none.

It answers an admin's sign-in and nothing less: a browser session (password, single sign-on or the proxy's header) or the
paired app's credential, each of an account that is an admin now. A KOReader credential, a dashboard widget key and an
OPDS or kosync password are refused. The answer is `Cache-Control: no-store`, and no value is written to a log or an error.
Saving stays with `PUT /admin/metadata-keys`, so a key typed on the phone reaches the server the way one typed in the web
does. `GET /admin/metadata-keys`, which the web reads, still answers with booleans only.

**Why.** The app is to look things up itself, with the same suppliers and the same keys as the server, and a key nothing
can read cannot be given to it. The paired app is let through because it is the client this is for, and because an admin's
app credential already opens everything an admin can do, the backup of the whole database included.

**What it costs.** ADR-0158's reason no longer holds for this route: a stolen admin cookie or an admin's unlocked phone can
now read every key, the Amazon cookie among them, which opens that Amazon account. A changed password ends browser sessions
and leaves paired devices, so a lost phone has to be removed under Profile. Over plain HTTP the keys cross the network in
the clear, as the password does at sign-in. An admin can also read the project's own built-in TMDB and TheTVDB keys, which
anybody holding the image could already take out of the binary.

**Rejected:** sending the keys to every signed-in reader, since they are the instance's and only an admin may set them;
putting them in the existing `GET /admin/metadata-keys`, which would send secrets to the web screen that has no use for
them; and having the app ask the server to make each lookup, which is what it does today and the owner asked to change.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
