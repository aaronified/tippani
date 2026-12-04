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

kosync cannot carry them, so they travel the way the books do: through the LocalSend plugin, in the other direction. The owner's decision (4 December 2026): KOReader writes the notes file anyway, and the LocalSend plugin syncs everything.

- **On the device.** KOReader writes `<book>.annotations.lua` when a book is closed, if its export setting is on. Pointing the export at one ordinary, visible folder (the setting is `annotations_export_folder`) means the plugin's file picker can reach the files; the hidden `.sdr` folders are not needed, and that was the open question about the picker.
- **To Tippani.** On the plugin's Send screen, select the files in that folder, pick Tippani from the discovered devices, and send. Tippani is then a LocalSend **receiver**.
- **Receiving.** Tippani itself is the LocalSend receiver (the owner's decision, 4 December 2026: Tippani on the host network, as receiver and sender). It answers LocalSend 2.2: it announces itself on the multicast group, and serves `register`, `prepare-upload`, `upload` and `cancel` over HTTPS on port 53317, with a PIN, writing each file into an inbox folder under its data directory and importing from there. The protocol is four routes and one announcement, so it is built on an MIT-licensed Go library ([bethropolis/localgo](https://github.com/bethropolis/localgo) or a peer) if one can be used as a library, and written from the protocol document if not. The plugin offers only devices it finds by multicast, and a Docker bridge network does not carry multicast, so Tippani's compose service moves to the host network (see "What host networking changes").
- **Folding in.** Tippani reads the inbox, parses `*.annotations.lua` (and the older `metadata.*.lua`, the §8 importer), and merges into the same idempotent dedupe as the other importers. Sending the same file twice changes nothing, so a device can always "select all and send" without anyone tracking what was sent. The file is matched to a book by its name and by the partial MD5 Tippani computed for the book it delivered.
- **The PIN matters.** The receiver is on the LAN and the plugin sends to any device it can see. Without a PIN anyone on the network could drop files into Tippani's inbox. The plugin asks for the PIN when the receiver answers with a 401, so it is typed on the device at the first send.
- **Away from home.** LocalSend needs the device and the receiver on the same network with multicast, so notes are sent when the device is home on Wi-Fi. They are not lost: each book's file stays on the device and is overwritten when the book is closed again. Progress (part A) is the part that works from anywhere, because it is plain HTTPS.

A folder sync tool (Syncthing, WebDAV) that moves the same files to the NAS was set aside: it needs a second tool on every reader. A Tippani-owned plugin was set aside at first because Tippani would have to maintain it, and was then chosen by the owner after the overwrite limit was found; see part D.

### D. Tippani's own KOReader plugin

Chosen by the owner on 4 December 2026, as the answer to the LocalSend plugin never overwriting a file. It is a small KOReader plugin written in Lua and kept in its own repository, installed by copying its folder onto the device, like any plugin.

What it fixes that the LocalSend plugin cannot:

- It can **replace** a notes file, so updated notes reach a device that already has an export file for the book.
- It can **post notes to Tippani over HTTPS** with the same KOReader credential as progress sync, so notes work from anywhere, not only on the home network, and without a tap per send.
- It can read the export folder and the `.sdr` folders, so nobody has to choose files by hand, and it can send only what changed.

What it costs, and the owner has accepted the first two by choosing it: Tippani now maintains Lua code on devices it cannot test (Kindle, Kobo, Android, PocketBook behave differently); KOReader's internal API changes under it; and it must be released and installed by copying a folder. The licence has to be AGPL-3.0 (KOReader's), which is compatible with Tippani's GPL-3.0, to be confirmed.

**Scope is open and is the next question.** It can be small (notes only, in both directions, leaving books to the LocalSend plugin) or large (notes and books, over HTTPS, with no LocalSend at all). The small one keeps the plan's promise that the LocalSend plugin does the book delivery; the large one removes the host-network requirement and the accept tap, and turns this plugin into a full Tippani client.

### C. Books to the devices

Tippani is the LocalSend **sender**; the device is the receiver.

- The book list comes from the NAS library folder Tippani already mounts read-only for its library scan ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md), [ADR-0917-A](ADR-0917-A-Library-Scan-Is-One-Press-And-A-Job.md)). Tippani keeps no copy: it reads the file and streams it, and writes nothing under the mount.
- A reader picks books in Tippani, then a device, then presses Send. The device must be on Receive and must accept. A device is saved as an address (sending to a known address needs no discovery, so Tippani can stay on its normal network). Tippani speaks LocalSend through an MIT-licensed Go library ([bethropolis/localgo](https://github.com/bethropolis/localgo) or one of its peers), not its own copy of the protocol, so the plugin is the only KOReader-side software and nobody maintains a client.
- **Networking.** Sending to a saved address works from any network and over a VPN. The host network is needed for part B, because the plugin finds Tippani by multicast.

#### Books together with their notes

The owner also wants a book to arrive with its notes, in a form KOReader reads. KOReader's own import file is the form: `<book file name>.annotations.lua`, with `device_id`, `datetime`, `paging` and `annotations`. Read from KOReader's source (`readerannotation.lua`, read on 4 December 2026), it works like this:

- KOReader reads and writes that file at the same path: `annotations_export_folder` if set, otherwise the book's `.sdr` folder. The plugin saves into one flat folder and cannot write into `.sdr`, so the device's export folder is set to the plugin's receive folder (the library folder by default). Then a book and its notes file arrive side by side.
- When the book **opens**, KOReader imports the file if its `device_id` is not this device's, if `paging` matches the book type (not set for EPUB, true for PDF and comic files), and merges by position (for an EPUB, the `page` and `pos1` fields, which are CRe xpointers). Newer wins. It then deletes the file.
- Tippani writes its own `device_id`, the right `paging`, and a `datetime` of 1970. A `datetime` in the past matters: KOReader removes a local annotation that is older than the file's `datetime` and not in the file, so an old date keeps notes made only on the device. The cost is that a note deleted in Tippani is never deleted on the device.

Three limits, none of which Tippani can remove alone:

1. **Only the first delivery is reliable, with the LocalSend plugin.** It never overwrites. If a file of that name is already in the folder, the new one is saved as `Name (1).lua`, which KOReader ignores. A device that has exported a book's notes before (every close, with export on) keeps that file, so later updates collide. The owner's answer (4 December 2026): write Tippani's own small plugin instead (part D), which replaces files and does not depend on the LocalSend plugin for notes.
2. **Notes need KOReader positions.** The import matches on xpointers. A note that came from KOReader already has them, so KOReader to Tippani to another KOReader works. A note from anywhere else (a Kindle, the web page, typed by hand) has only text, and Tippani would have to find the text in the book's HTML and build a valid xpointer. That is possible but fragile, and it is a spike before it is promised.
3. **PDF and comic files** match by page and rectangle, not xpointer; they follow the same rule with other fields, and are lower priority.
- **Bytes stay as they were.** The bytes sent are the bytes on the NAS, so the device's partial MD5 matches what Tippani computed at scan. That is the fix for Grimmory's naming and hash failures: Tippani is the only source of the file, and nothing rewrites it. A book changed by Calibre after delivery will not match, and Tippani says so.

## Setting up a device, and keeping it small

What a reader does once per device, and what Tippani does to shrink it.

1. **Install the plugin.** Copy `localsend-lite.koplugin` into KOReader's plugins folder and restart. Tippani cannot do this for the reader (the plugin cannot write there), so it only shows the steps.
2. **Progress sync.** In KOReader's Progress sync, set a custom server (the Tippani address), the username and the password, and set document matching to Binary.
3. **Notes export.** Turn on export on closing and set the export folder to the same folder the plugin receives into (the library folder by default).
4. **First note send.** Pick Tippani on the Send screen and type the PIN once.

Once on the Tippani side: switch the compose service to host networking and create the reader's KOReader credential.

How the setup shrinks:

- **A "Set up a KOReader" page** in the web page and the app shows the address, the generated KOReader password and the PIN together, ready to copy, with the exact menu path for each step. It ticks a step when it hears from the device: the first progress write proves steps 1 to 2, the first file in the inbox proves steps 3 to 4.
- **The compose change** is one line (`network_mode: host`). The same page shows it, with the ports to check, so the Tippani side is one edit.
- **One export folder** means the routine for notes is "select all, send". The importer ignores repeats, so nobody tracks what was sent.
- **One saved address per device** makes sending books a single press after the first time.

What cannot shrink: copying the plugin onto the device, and the accept tap on the device each time Tippani sends a book.

After setup, each use is: progress syncs by itself; for books, open Receive on the device, press Send in Tippani and accept; for notes, open Send on the device, select all in the export folder, pick Tippani. Whether the plugin remembers the PIN after the first send is not known.

## Order

Each is its own release, in this order, and each is useful alone.

1. **kosync server** (part A) with the conformance verifier in CI and a test against KOReader's Linux emulator.
2. **Hashing and linking.** The library scan records each book's partial MD5 (about 12 KiB read per book) so progress records link to books.
3. **Notes inbox and import** (part B): Tippani's LocalSend receiver with a PIN, the inbox folder, and the §8 importer for `.annotations.lua` and `.sdr` metadata. This is the release that moves Tippani to the host network.
4. **Send books to a device** (part C): saved devices.
5. **Books with their notes** (part C): first deliveries with a notes file for notes that came from KOReader; later updates wait on the plugin maintainer's overwrite option or on the reader deleting the old file.
6. **Tippani's own KOReader plugin** (part D), once its scope is settled: replaces files, posts notes over HTTPS.
7. **A spike on xpointers:** can Tippani turn a text-only note into a valid KOReader position for an EPUB? Nothing is promised until it is answered.
8. **The "Set up a KOReader" page**, with its ticks, once the parts it checks exist. A first version can come with part 1.

## What the owner has to decide

Asked one at a time before anything is built.

- Settled by the owner: Tippani itself is on the host network, as receiver and sender.
- Whether notes sent only when the device is home on Wi-Fi is acceptable. Progress works from anywhere.
- The scope of Tippani's own plugin (part D): notes only, or notes and books.
- Whether notes that did not come from KOReader should be sent to devices at all, which depends on the xpointer spike.
- Whether pushing books with a tap to accept on the device is enough. The plugin cannot be unattended.
- Which devices matter first (Kindle, Kobo, Android, PocketBook): the plugin is only confirmed on Linux and an early Kindle build.
- Whether Roadmap §19 (the Grimmory database pull) stays.

## What host networking changes

Moving Tippani's compose service to `network_mode: host` is the one deployment change. On the NAS it means:

- The `ports:` mapping stops applying. Tippani listens on its own port directly on the NAS, so that port must be free, and anything that reaches Tippani by container name (a reverse proxy in the same compose network, a health check) reaches it at the NAS address instead.
- LocalSend uses 53317 on both UDP (announcements) and TCP (HTTPS); the NAS firewall must allow them on the home network only. The receiver is protected by its PIN, and it must not be exposed to the internet.
- With more than one network interface (a VPN, a bridge), the receiver announces on the home one, chosen by setting.
- Everything else in Tippani is unchanged: the database path, the library mount and the backup.
- If a reader would rather not do this, parts A and C (progress, and sending books to a saved address) still work on a normal network. Only receiving notes needs the host network.

## Load and I/O

The standing concern is that the server's load does not rise. kosync requests are tiny and rare (one write when a book closes). Hashing reads about 12 KiB per book, once, and later scans skip files that have not changed. A LocalSend send is a streamed read from the NAS to the LAN with no processing. The one real cost is the host-network or macvlan requirement for discovery, which a saved address avoids.

## Not verified

Nothing here was run. Whether a Go LocalSend library can be used as a receiver (unattended, with a PIN, into a chosen folder) was not checked; the fallback is writing the four routes from the protocol document. Whether KOReader accepts a notes file written by Tippani (the field set and its `device_id`) was read from KOReader's source and not tried on a device. Whether the plugin lets a person select a whole folder of files at once, and whether it remembers a PIN, was not checked. The kosync specification is third party and was read, not tested against KOReader. `localsend-lite.koplugin` was read, not run; Kobo and Android are unconfirmed, and whether a device's file picker shows hidden `.sdr` folders is unknown. The rule that multicast does not cross Docker bridges, VLANs or VPNs comes from a tool author's guide, not from Docker. The Grimmory failure causes are from its public issues, not reproduced. The plugin is three weeks old with one maintainer, so it may change or stop.

## What this does not do

No reader, no OPDS catalogue, no sync with a Kobo or Kindle store, no format conversion, no unattended push, and no copies of books kept by Tippani.

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md)
