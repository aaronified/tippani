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
- **Receiving.** The receiver runs in a small separate container beside Tippani (a LocalSend receiver such as [bethropolis/localgo](https://github.com/bethropolis/localgo), MIT, which has a Docker image), on the host network, with a PIN, writing into an inbox folder that Tippani reads. Tippani itself stays on its normal network, so nothing about how Tippani is deployed changes. The plugin offers only devices it finds by multicast, and a bridge network does not carry multicast, so the receiver is the one container that needs the host network. Whether localgo's receiver runs unattended and takes a PIN was not checked and is the first thing to test.
- **Folding in.** Tippani reads the inbox, parses `*.annotations.lua` (and the older `metadata.*.lua`, the §8 importer), and merges into the same idempotent dedupe as the other importers. Sending the same file twice changes nothing, so a device can always "select all and send" without anyone tracking what was sent. The file is matched to a book by its name and by the partial MD5 Tippani computed for the book it delivered.
- **The PIN matters.** The receiver is on the LAN and the plugin sends to any device it can see. Without a PIN anyone on the network could drop files into Tippani's inbox. The plugin asks for the PIN when the receiver answers with a 401, so it is typed on the device at the first send.
- **Away from home.** LocalSend needs the device and the receiver on the same network with multicast, so notes are sent when the device is home on Wi-Fi. They are not lost: each book's file stays on the device and is overwritten when the book is closed again. Progress (part A) is the part that works from anywhere, because it is plain HTTPS.

Two alternatives were set aside: a folder sync tool (Syncthing, WebDAV) that moves the same files to the NAS, which needs a second tool on every reader, and a Tippani-owned KOReader plugin that posts JSON, which Tippani would have to maintain.

### C. Books to the devices

Tippani is the LocalSend **sender**; the device is the receiver.

- The book list comes from the NAS library folder Tippani already mounts read-only for its library scan ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md), [ADR-0917-A](ADR-0917-A-Library-Scan-Is-One-Press-And-A-Job.md)). Tippani keeps no copy: it reads the file and streams it, and writes nothing under the mount.
- A reader picks books in Tippani, then a device, then presses Send. The device must be on Receive and must accept. A device is saved as an address (sending to a known address needs no discovery, so Tippani can stay on its normal network). Tippani speaks LocalSend through an MIT-licensed Go library ([bethropolis/localgo](https://github.com/bethropolis/localgo) or one of its peers), not its own copy of the protocol, so the plugin is the only KOReader-side software and nobody maintains a client.
- **Networking.** Sending to a saved address works from a bridge network and over a VPN. Only the receiving side (part B) needs the host network, because the plugin finds Tippani by multicast, and that is why it lives in its own container.
- **Bytes stay as they were.** The bytes sent are the bytes on the NAS, so the device's partial MD5 matches what Tippani computed at scan. That is the fix for Grimmory's naming and hash failures: Tippani is the only source of the file, and nothing rewrites it. A book changed by Calibre after delivery will not match, and Tippani says so.

## Setting up a device, and keeping it small

What a reader does once per device, and what Tippani does to shrink it.

1. **Install the plugin.** Copy `localsend-lite.koplugin` into KOReader's plugins folder and restart. Tippani cannot do this for the reader (the plugin cannot write there), so it only shows the steps.
2. **Progress sync.** In KOReader's Progress sync, set a custom server (the Tippani address), the username and the password, and set document matching to Binary.
3. **Notes export.** Turn on export on closing and name one visible export folder.
4. **First note send.** Pick Tippani on the Send screen and type the PIN once.

Once on the Tippani side: add the receiver container to the compose file and create the reader's KOReader credential.

How the setup shrinks:

- **A "Set up a KOReader" page** in the web page and the app shows the address, the generated KOReader password and the PIN together, ready to copy, with the exact menu path for each step. It ticks a step when it hears from the device: the first progress write proves steps 1 to 2, the first file in the inbox proves steps 3 to 4.
- **The compose block** comes from the same page with the inbox path already filled in, so the Tippani side is one paste.
- **One export folder** means the routine for notes is "select all, send". The importer ignores repeats, so nobody tracks what was sent.
- **One saved address per device** makes sending books a single press after the first time.

What cannot shrink: copying the plugin onto the device, and the accept tap on the device each time Tippani sends a book.

After setup, each use is: progress syncs by itself; for books, open Receive on the device, press Send in Tippani and accept; for notes, open Send on the device, select all in the export folder, pick Tippani. Whether the plugin remembers the PIN after the first send is not known.

## Order

Each is its own release, in this order, and each is useful alone.

1. **kosync server** (part A) with the conformance verifier in CI and a test against KOReader's Linux emulator.
2. **Hashing and linking.** The library scan records each book's partial MD5 (about 12 KiB read per book) so progress records link to books.
3. **Notes inbox and import** (part B): the receiver container with a PIN, the inbox folder, and the §8 importer for `.annotations.lua` and `.sdr` metadata, with a settings entry that names the inbox.
4. **Send to a device** (part C): saved devices.
5. **The "Set up a KOReader" page**, with its ticks, once the parts it checks exist. A first version can come with part 1.

## What the owner has to decide

Asked one at a time before anything is built.

- Whether the receiver may be a second, small container on the host network beside Tippani (the plan's answer), since the plugin only finds receivers by multicast.
- Whether notes sent only when the device is home on Wi-Fi is acceptable. Progress works from anywhere.
- Whether pushing books with a tap to accept on the device is enough. The plugin cannot be unattended.
- Which devices matter first (Kindle, Kobo, Android, PocketBook): the plugin is only confirmed on Linux and an early Kindle build.
- Whether Roadmap §19 (the Grimmory database pull) stays.

## Load and I/O

The standing concern is that the server's load does not rise. kosync requests are tiny and rare (one write when a book closes). Hashing reads about 12 KiB per book, once, and later scans skip files that have not changed. A LocalSend send is a streamed read from the NAS to the LAN with no processing. The one real cost is the host-network or macvlan requirement for discovery, which a saved address avoids.

## Not verified

Nothing here was run. Whether localgo's receiver runs unattended, takes a PIN and writes into a chosen folder was not checked. Whether the plugin lets a person select a whole folder of files at once, and whether it remembers a PIN, was not checked. The kosync specification is third party and was read, not tested against KOReader. `localsend-lite.koplugin` was read, not run; Kobo and Android are unconfirmed, and whether a device's file picker shows hidden `.sdr` folders is unknown. The rule that multicast does not cross Docker bridges, VLANs or VPNs comes from a tool author's guide, not from Docker. The Grimmory failure causes are from its public issues, not reproduced. The plugin is three weeks old with one maintainer, so it may change or stop.

## What this does not do

No reader, no OPDS catalogue, no sync with a Kobo or Kindle store, no format conversion, no unattended push, and no copies of books kept by Tippani.

See also: [Plans index](Plans-Index.md) · [Roadmap](Roadmap.md) · [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md)
