# ADR-0975: Tippani speaks the kosync protocol to Readest, over a book's one place

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (server). The owner, 14 December 2026, on Readest scrolling better than KOReader on Android and offered as a second reader: "Progress sync is needed." It **changes [ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md) item 4** ("Tippani does not serve the stock kosync protocol"), which was decided when the plugin was the only reader.

**What was decided.** Readest has no plugin and keeps its data where no other app can read it, and its only progress door to a server of the reader's own is the kosync protocol. Tippani now answers it at `/api/kosync/`: `GET users/auth`, `POST users/create` (always `402`: accounts are made in Tippani), `PUT syncs/progress` and `GET syncs/progress/{document}`. The address typed into Readest is the server's followed by `/api/kosync`.

1. **One place, two doors.** The kosync door reads and writes `koreader_progress`, through the same function the plugin's door uses (`koWriteProgress`). A place saved from Readest is the place the plugin is offered, and the reverse; the newest write wins, by the server's clock. Readest writes and reads KOReader's own position strings (`/body/DocFragment[7]/…`) and resolves them against its own copy of the book, so the two readers agree on where a place is, not only on how far.
2. **The credential is the same one**, a KOReader-scope device credential, given as the **password of HTTP basic auth** with the username ignored, as the OPDS catalogue takes it ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md)). The protocol's own `X-Auth-User`/`X-Auth-Key` carry an unsalted MD5 of a password, which cannot be matched to a credential kept only as a hash, so they are answered `401`; Readest then retries with basic auth, which is the path that works. No `WWW-Authenticate` is sent. The app's credential and the account's password are refused, as for OPDS.
3. **Migration 0110** adds `device_id` to `koreader_progress`. A kosync client compares the id it reads back with its own and treats its own earlier write as no news; without the column it would offer to move the reader to where they already are. The plugin's door writes the empty default, and the write resets it, so an id from Readest is not claimed by the next e-reader write.
4. A percentage a hair over 1 (a client rounding) is kept at 1 on this door; the plugin's door still refuses it.

**Rejected.** *Serving KOReader's own sync plugin too*: it signs with the MD5 and would need a second credential store. *A kosync account separate from the device credential*: a second secret to revoke. *Fixing Readest*: not ours to maintain.

**Not done / not verified.** No Readest was run against it: the tests play Readest's calls from its source (`KOSyncClient.ts`, read on 14 December 2026). Readest's own "KOReader sync" screen has never been tried with this address. A reader still needs a password: the credential is made the way a plugin's is (a pairing code claimed once, the token shown once), and a screen in the app that makes one for Readest is the app's part, not this change.
