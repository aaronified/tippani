# Plan: KOReader sync and delivery

Source of truth: this wiki page.

**Designed, not built.** The owner, 4 December 2026: "add a plan to interface with koreaders remotely and sync them. So tippani will become the koreader sync service (grimmory can do this too, but fails too often because naming issues or whatnot and cannot sync bookmarks/notes). Tippani will download books from the nas, and serve them to koreaders via the localsend.koplugin (use that to interface so we do not need to maintain everything). Plan only."

This sits beside the Grimmory plan ([roadmap §19](Roadmap.md), a direct pull from Grimmory's database) and the KOReader annotation importer ([roadmap §8](Roadmap.md)). It does not replace them. §19 stays for people who run Grimmory; this is for people who want Tippani to be the place their KOReaders talk to. It changes [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md) in part, recorded in [ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md).

## What the research found

Researched on 4 December 2026 from the sources named. Four of the starting points were not quite right, and the plan is built on the corrected ones.

| Starting point | What is true |
|---|---|
| The plugin is `localsend.koplugin`. | That repository does not exist. The plugin is [`bbsteel/localsend-lite.koplugin`](https://github.com/bbsteel/localsend-lite.koplugin) (it replaced a dev build of the old name). It is version 0.1.4, created 18 November 2026, one maintainer, one star, and it has **no licence**, so its code cannot be copied or forked, only used as it is. |
| Tippani can serve books to a KOReader through it. | Tippani can **push** books to a device, as a LocalSend sender. The device must be on the plugin's Receive screen and the person must accept each batch. Nothing is unattended and nothing is pulled by the device. The plugin has no download API, writes into one flat folder, cannot write into `.sdr`, and finds peers by multicast only. It has no PIN on receive. It speaks LocalSend 2.2. It was tested on the Linux emulator and an early build on a Kindle; Kobo, Android and PocketBook are unconfirmed. |
| Grimmory cannot sync notes. | True of KOReader's own sync (kosync), which carries only the reading position for every server. Grimmory has a separate alpha plugin, [`grimmory.koplugin`](https://github.com/grimmory-tools/grimmory.koplugin), that does sync annotations. |
| Grimmory fails on naming. | It matches **only by content hash** (KOReader's partial MD5), so the same bytes must be in both places, and an unknown hash is a 404. Its open issues also show failures behind a reverse proxy, a 200 with null fields, and lost PDF positions. |

Also found: KOReader (2024.07 and later) already writes its own annotation export, `<book>.annotations.lua`, with the device id, and imports one from another device when the book opens. It was built for folder sync tools such as Syncthing or WebDAV. There is **no standard annotation sync protocol**; every server has its own.

## Shape

Three parts that stand alone. Each can ship without the others.

### A. Tippani as a kosync server (progress only)

The protocol is small and written down in a third-party, CC0 specification with a conformance verifier ([pid1/kosync-conformance](https://github.com/pid1/kosync-conformance)). The reference server is AGPL, so Tippani implements from the specification and never copies it.

- Routes: `POST /users/create`, `GET /users/auth`, `PUT /syncs/progress`, `GET /syncs/progress/{document}`, `GET /healthcheck`, with the `application/vnd.koreader.v1+json` accept type.
- A document is a 32-character hex id that Tippani treats as opaque. The device chooses how to make it: the partial MD5 of the file's bytes (the default) or the MD5 of the file name. Tippani stores one record per (user, document): position string, percentage, device, device id, server timestamp. Last write wins. An unknown document answers `200 {}`, not 404.
- **Sign-in.** KOReader sends `x-auth-user` and an MD5 of the password as `x-auth-key`, with no salt. That is weak, so a KOReader password is its own credential per reader, never the Tippani password, and can be revoked. Registration over the sync route is off unless a reader switches it on.
- **Linking to books.** A record links to a book only when Tippani knows the file's partial MD5 (part C computes it from the NAS files). Without a link, the progress is still kept and served, so a device never fails because Tippani has not seen the book.
- It reaches Tippani through the same reverse proxy as everything else. The kosync routes sit outside the web app's login and must not redirect.

### B. Highlights, bookmarks and notes

kosync cannot carry them. Options, in order of preference:

1. **KOReader's own annotation export, moved by a folder sync you already run.** Turn on export on closing and set the export folder. A folder sync tool (Syncthing, WebDAV, a Nextcloud folder) moves the files to a folder on the NAS. Tippani reads that folder, parses `*.annotations.lua` and the older `metadata.*.lua` (the §8 importer), and folds the result into the same idempotent dedupe as the other importers. Nothing is installed on the device and Tippani maintains no Lua. This is the plan.
2. A small Tippani-owned KOReader plugin that posts the annotations as JSON. It works without a folder sync tool, but Tippani then maintains Lua code on devices Tippani cannot test.
3. Sending sidecar files by LocalSend from the device. Rejected: every send is manual, the plugin writes flat and cannot target `.sdr`, and its sender only reaches devices it discovers by multicast.

### C. Books to the devices

Tippani is the LocalSend **sender**; the device is the receiver.

- The book list comes from the NAS library folder Tippani already mounts read-only for its library scan ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md), [ADR-0917-A](ADR-0917-A-Library-Scan-Is-One-Press-And-A-Job.md)). Tippani keeps no copy: it reads the file and streams it, and writes nothing under the mount.
- A reader picks books in Tippani, then a device, then presses Send. The device must be on Receive and must accept. A device is found by multicast (`224.0.0.167:53317`, LocalSend 2.2) or saved as an address. Tippani speaks LocalSend through an MIT-licensed Go library ([bethropolis/localgo](https://github.com/bethropolis/localgo) or one of its peers), not its own copy of the protocol, so the plugin is the only KOReader-side software and nobody maintains a client.
- **Networking.** Multicast discovery needs the Tippani container on the host network or a macvlan, because a Docker bridge does not carry it. A saved address needs neither. A VPN or a second subnet needs the saved address. The plan makes the saved address the default and discovery an extra.
- **Bytes stay as they were.** The bytes sent are the bytes on the NAS, so the device's partial MD5 matches what Tippani computed at scan. That is the fix for Grimmory's naming and hash failures: Tippani is the only source of the file, and nothing rewrites it. A book changed by Calibre after delivery will not match, and Tippani says so.

## Order

Each is its own release, in this order, and each is useful alone.

1. **kosync server** (part A) with the conformance verifier in CI and a test against KOReader's Linux emulator.
2. **Hashing and linking.** The library scan records each book's partial MD5 (about 12 KiB read per book) so progress records link to books.
3. **Annotation import from the folder** (part B, option 1): the §8 importer for `.annotations.lua` and `.sdr` metadata, plus a settings entry that names the folder.
4. **Send to a device** (part C): saved devices first, discovery after.

## What the owner has to decide

Asked one at a time before anything is built.

- Which route for notes: the folder sync (recommended), a Tippani plugin, or both.
- Whether a folder sync tool (Syncthing or similar) is already running on the e-readers, or is acceptable.
- Whether pushing books with a tap to accept on the device is enough. The plugin cannot be unattended.
- Which devices matter first (Kindle, Kobo, Android, PocketBook): the plugin is only confirmed on Linux and an early Kindle build.
- Whether Roadmap §19 (the Grimmory database pull) stays.

## Load and I/O

The standing concern is that the server's load does not rise. kosync requests are tiny and rare (one write when a book closes). Hashing reads about 12 KiB per book, once, and later scans skip files that have not changed. A LocalSend send is a streamed read from the NAS to the LAN with no processing. The one real cost is the host-network or macvlan requirement for discovery, which a saved address avoids.

## Not verified

Nothing here was run. The kosync specification is third party and was read, not tested against KOReader. `localsend-lite.koplugin` was read, not run; Kobo and Android are unconfirmed, and whether a device's file picker shows hidden `.sdr` folders is unknown. The rule that multicast does not cross Docker bridges, VLANs or VPNs comes from a tool author's guide, not from Docker. The Grimmory failure causes are from its public issues, not reproduced. The plugin is three weeks old with one maintainer, so it may change or stop.

## What this does not do

No reader, no OPDS catalogue, no sync with a Kobo or Kindle store, no format conversion, no unattended push, and no copies of books kept by Tippani.

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md)
