# Plan: KOReader sync and delivery

Source of truth: this wiki page.

**Alpha, the device API, the OPDS feed and the web screens built; the plugin's use of the new routes and the app's screen are not.** The first alpha is [ADR-0953](ADR-0953-A-KOReader-Has-Its-Own-Credential-And-Sends-Its-Place-And-Notes.md): a credential of its own, a book's furthest place, and a book's notes into the import queue, with the plugin in [tippani.koreader](https://github.com/aaronified/tippani.koreader). The plugin was released as v0.1.0-alpha on 11 December 2026 and has not yet been run on a device. The server half of the shelf, the book download, notes coming down, hashing and the setup page's backend is built ([ADR-0972](ADR-0972-A-KOReader-Has-A-Shelf-Per-Device-Fetches-Its-Books-From-The-Read-Only-Library-Folder-And-Is-Handed-Back-The-Notes-It-Lacks.md), 12 December 2026, tested through the real handlers and not with a plugin or a device). The OPDS feed is built too ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md), 12 December 2026, read by tests with an XML parser and not yet by any OPDS client). The web setup card and a book's KOReader shelf button are built ([ADR-0974](ADR-0974-The-Web-Has-A-KOReader-Card-In-Settings-And-A-KOReader-Button-On-A-Book-That-Is-A-Panel-Of-Tick-Boxes.md), 12 December 2026, run in a real browser against a real server and not with a device); the app's own screen and the plugin's use of the new routes are not built. Since: Tippani answers the kosync protocol for Readest ([ADR-0975](ADR-0975-Tippani-Speaks-The-Kosync-Protocol-To-Readest-Over-A-Books-One-Place.md), 14 December 2026, played from Readest's source and not run against a Readest), and a KOReader or Readest paired under a name already used is numbered, so each has a shelf of its own ([ADR-0976](ADR-0976-Every-KOReader-And-Readest-Has-A-Name-Of-Its-Own-And-A-Shelf-Named-For-It.md), 14 December 2026).

**Designed, not built (the rest).** The owner, 4 December 2026: "add a plan to interface with koreaders remotely and sync them. So tippani will become the koreader sync service (grimmory can do this too, but fails too often because naming issues or whatnot and cannot sync bookmarks/notes). Tippani will download books from the nas, and serve them to koreaders via the localsend.koplugin (use that to interface so we do not need to maintain everything). Plan only."

The plan then changed by the owner's own answers, and the LocalSend plugin is **not used**: see "What changed from the first request". Tippani ships its own KOReader plugin, in its own repository, [tippani.koreader](https://github.com/aaronified/tippani.koreader) (private for now; the plugin folder in it is `tippani.koplugin`). The plugin syncs reading progress and notes and fetches books, all over HTTPS to Tippani.

This sits beside the Grimmory plan ([roadmap §19](Roadmap.md), a direct pull from Grimmory's database) and the KOReader annotation importer ([roadmap §8](Roadmap.md)). It does not replace them: §19 stays for people who run Grimmory. It changes [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md) in part, recorded in [ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md).

## What the research found

Researched on 4 December 2026 from the sources named. Four starting points were not quite right.

| Starting point | What is true |
|---|---|
| The plugin is `localsend.koplugin`. | That repository does not exist. The plugin is [`bbsteel/localsend-lite.koplugin`](https://github.com/bbsteel/localsend-lite.koplugin), version 0.1.4, created 18 November 2026, one maintainer, and **no licence**, so its code cannot be copied or forked. |
| Tippani can serve books to a KOReader through it. | Only as a push. The device must be on the plugin's Receive screen and a person accepts every batch. It never overwrites a file (a clash is saved as `Name (1).lua`, read from its source), writes into one flat folder, cannot write into `.sdr`, and finds peers by multicast only. |
| Grimmory cannot sync notes. | True of KOReader's own sync (kosync), which carries only the reading position for every server. Grimmory has a separate alpha plugin, [`grimmory.koplugin`](https://github.com/grimmory-tools/grimmory.koplugin), that syncs annotations. |
| Grimmory fails on naming. | It matches **only by content hash** (KOReader's partial MD5), so the same bytes must be in both places, and an unknown hash is a 404. Its open issues also show failures behind a reverse proxy, a 200 with null fields, and lost PDF positions. |

Also found: there is **no standard annotation sync protocol**. KOReader (2024.07 and later) writes its own `<book>.annotations.lua` and imports one from another device when the book opens, and it reads and writes that file at the same path (`readerannotation.lua`, read on 4 December 2026).

## What changed from the first request

1. The first request used the LocalSend plugin so Tippani maintains nothing on the device.
2. Hosting the receiver put Tippani on the host network (the owner's choice), and sending notes with books ran into the plugin never overwriting a file.
3. The owner chose to write Tippani's own small plugin instead, and then chose that it carries **notes and books, with no LocalSend**.

The result is simpler on the server: no multicast, no host network, no PIN, no receiver, no accept tap, and it works from anywhere because it is plain HTTPS through the reverse proxy Tippani already has. The price is that Tippani now maintains Lua code on devices it cannot test.

## Shape

### A. A kosync server: not planned

KOReader's built-in progress sync speaks the kosync protocol, and the research found it small and well specified ([pid1/kosync-conformance](https://github.com/pid1/kosync-conformance), CC0). The owner decided on 4 December 2026 that Tippani will **not** serve it: the plugin syncs progress itself through the device API, with a per-device credential and the file's content hash, so there is one progress path to build and test. A device without the plugin has no progress sync with Tippani. If that changes, the notes from the research are: implement from the specification, never copy the AGPL reference server, answer an unknown document with `200 {}`, and treat the document id as opaque.

### B. The device API (books and notes)

New routes under `/api/koreader/v1/`, used only by Tippani's plugin, signed by the same per-device credential.

- **Books.** `GET .../shelf` lists the books assigned to this device (a reader assigns books to a named device's shelf in Tippani; the device sees its shelf). `GET .../books/{id}/file` serves the file from the read-only NAS library mount ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md)) with `Range`, a checksum and resume, streamed with no processing. Tippani keeps no copy and writes nothing under the mount. The bytes sent are the bytes on the NAS, so the partial MD5 the device computes equals the one Tippani computed at scan: that is the fix for Grimmory's naming and hash failures.
- **Notes up.** `PUT .../books/{document}/annotations` takes the book's annotations as KOReader holds them (text, note, chapter, page, position fields, drawer, colour, datetimes), is idempotent, and folds into the same dedupe as the other importers (the §8 importer, built on the same code). Only changed books are sent.
- **Notes down.** `GET .../books/{document}/annotations?since=` returns annotations Tippani holds that the device lacks, including notes that came from elsewhere (a Kindle, the web page).
- **An OPDS feed.** Tippani also serves a standard OPDS 1.2 catalogue (outside `/api`, at `/opds/`): this device's shelf, all books, authors, series and search, with acquisition links to the same ranged download, served by the same code at `/opds/books/{id}/file` and without the shelf rule, since browsing is the point. It uses HTTP basic auth with the per-device credential, because KOReader's built-in catalogue browser supports that; the app's credential is not accepted. **Built** ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md)). This is how a reader **browses** the library from a device: KOReader's own catalogue browser, and any other reader app that speaks OPDS, with no plugin involved. The owner's words, 4 December 2026: "A shelf to assign books and a browse via opds type system", then "A real OPDS feed from Tippani". It reverses ADR-0010's "no OPDS".
- **Progress.** `PUT .../books/{document}/progress` and `GET .../books/{document}/progress` carry position (KOReader's position string, and the percentage), device, device id and a server timestamp, keyed by the book's partial MD5 and linked to the book when Tippani knows it. Same last-write-wins rule as kosync, but with a per-device credential and JSON, so there is no unsalted MD5 key and no filename-versus-hash mix-up: the plugin always uses the file's content hash.
- The library scan computes each book's partial MD5 (about 12 KiB read per book), and later scans skip unchanged files. **Built as** a hash taken when a mounted ebook is attached and lazily for the rest, kept with the size and modification time it was taken at ([ADR-0972](ADR-0972-A-KOReader-Has-A-Shelf-Per-Device-Fetches-Its-Books-From-The-Read-Only-Library-Folder-And-Is-Handed-Back-The-Notes-It-Lacks.md)); the scan only proposes, so it does not hash what it has not attached. The shelf, the file route and notes down are built there too, with the shapes the plugin builds against; they send only the approved library, never the import queue.

### C. Tippani's own KOReader plugin

A small plugin in Lua, in its own repository ([aaronified/tippani.koreader](https://github.com/aaronified/tippani.koreader), created on 4 December 2026, private for now), installed by copying its `tippani.koplugin` folder onto the device. It does four things and nothing else.

1. **Sync progress.** Runs by itself when Wi-Fi connects, when a book opens or closes, and on a Sync now press (the owner's answer). When a book opens it asks Tippani for the furthest position another device or the app recorded and offers to jump there; as the book is read and when it closes it sends the position, with a delay so a page turn does not make a request. It uses KOReader's own way of moving to a position, as the built-in sync plugin does.
2. **Get books.** A menu entry lists this device's shelf and downloads the books into a chosen folder, with resume and a checksum. It can run when Wi-Fi comes up, or on a press.
3. **Send notes.** When a book is closed, it sends that book's annotations to Tippani, and it can send all changed books on a press.
4. **Take notes.** When a book is opened, it asks Tippani for annotations the device lacks and adds them **through KOReader's own annotation API**, with the book open. Because the plugin runs inside KOReader with the document loaded, it can find a text-only note's passage in the book and create the highlight itself. That removes the xpointer problem that a file written by Tippani would have (a KOReader import file must carry valid positions). It is feasible but unproven, and is the first spike.

The plugin and KOReader's built-in progress sync must not both be switched on for the same book, or two records fight; the plugin warns if it sees the built-in one enabled.

**Costs, accepted by the owner.** Tippani maintains Lua code on devices it cannot test (Kindle, Kobo, Android and PocketBook differ), KOReader's internal API changes under it, and it must be released and installed by hand. The licence has to be AGPL-3.0 (KOReader's), compatible with Tippani's GPL-3.0, to be confirmed. Compatibility is stated per KOReader version and per device, and only the combinations someone has run are claimed.

## Setting up a device

Once per device, and what Tippani does to shrink it:

1. Copy the plugin folder into KOReader's plugins folder and restart. Tippani cannot do this for the reader, so it shows the steps and the download.
2. Enter the Tippani address and the device credential in the plugin. Nothing else needs setting: the plugin keeps KOReader's own Progress sync off for the books it manages.
3. Add Tippani's OPDS address to KOReader's catalogue list, with the same credential, to browse. Whether the plugin can add that entry itself is unverified.

A **"Set up a KOReader" page** in the web page and the app generates the credential, shows it with the address, gives the exact menu path for each step (and a QR of the address and credential if the plugin can read one), and ticks a step when it hears from the device: the first progress write, then the first notes upload. Nothing else is needed on the Tippani side: no compose change, no port, no firewall. **Built on the web** as a KOReader card in Settings, Server, with a book's KOReader shelf button ([ADR-0974](ADR-0974-The-Web-Has-A-KOReader-Card-In-Settings-And-A-KOReader-Button-On-A-Book-That-Is-A-Panel-Of-Tick-Boxes.md)); it has the address, the code, the menu path, the ticks and the OPDS address, no QR, and cannot show a reader the credential for KOReader's own catalogue browser. The app's screen is not built.

## Order

Each is its own release, in this order, and each is useful alone.

1. **Hashing and linking.** The library scan records each book's partial MD5, so progress and notes link to books.
2. **The device API** (part B): progress, shelf, book download, notes up and down, plus the §8 importer.
3. **The OPDS feed**, over the same book download code. **Built** (ADR-0973).
4. **The plugin** (part C), first on KOReader's Linux emulator and then on the devices the owner has, one device at a time. Progress first, then books, then notes.
5. **The "Set up a KOReader" page**, with its ticks. The backend (`/koreader/setup`, ticked from what Tippani has heard) is built with part 2; the page in the web app and the phone app is not.
6. **The spike on placing text-only notes into a book** from the plugin, before notes from elsewhere are promised to a device.

## What the owner has decided, and what is still open

Decided on 4 December 2026, each by an answer to a question:

- Devices to test first: Kindle, Kobo and Android. The plugin claims only what has been run on each, with the KOReader version.
- Sync: when Wi-Fi connects, when a book opens or closes, and on a press.
- Books: a shelf per device assigned in Tippani, and browse through a real OPDS feed.
- Licence: AGPL-3.0 (KOReader's own). The plugin repository stays private until the first version works, then goes public.
- No kosync server; no LocalSend.

Still open:

- Whether Roadmap §19 (the Grimmory database pull) stays.
- Whether the plugin can add Tippani's OPDS catalogue to KOReader's list itself.
- The first spike's result: can the plugin place a text-only note into an open book.

## Load and I/O

The standing concern is that the server's load does not rise. kosync requests are tiny and rare (one write when a book closes). Hashing reads about 12 KiB per book, once. A book download is a streamed, ranged read from the NAS to the client with no processing. Notes are a few kilobytes per book. Nothing runs on a timer on the server.

## Not verified

Nothing here was run. The kosync specification is third party and was read, not tested against KOReader. KOReader's annotation behaviour was read from its source, not run. Whether a plugin can add a highlight to an open book from text alone through KOReader's API is unverified and is the first spike. Whether KOReader on Kindle, Kobo, Android and PocketBook lets a plugin download files, run on Wi-Fi connect and use HTTPS with a reverse proxy's certificate is unverified per device. The Grimmory failure causes are from its public issues, not reproduced.

## What this does not do

No reader, no sync with a Kobo or Kindle store, no format conversion, no LocalSend, and no copies of books kept by Tippani. (A real OPDS feed is built; ADR-0010's "no OPDS" no longer holds.)

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md)
