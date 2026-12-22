# ADR-0942: Tippani syncs KOReader progress and delivers books to KOReader devices

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Item 4 is changed by [ADR-0975](ADR-0975-Tippani-Speaks-The-Kosync-Protocol-To-Readest-Over-A-Books-One-Place.md). Accepted as a direction; the build is [planned](Plan-KOReader-Sync.md) and each part still needs the owner's answers there. The owner, 4 December 2026, in this order:
  - "tippani will become the koreader sync service ... Tippani will download books from the nas, and serve them to koreaders via the localsend.koplugin (use that to interface so we do not need to maintain everything). Plan only."
  - On how notes travel: "Koreader will write it whatever, the localsend plugin will be used to sync everything. Plan for the setup, and how that can be minimised."
  - Asked whether a separate receiver container may be used: "Put Tippani itself on the host network", adding "Tippani a LocalSend receiver. Also sender to send books with notes in the format that koreader can read."
  - Asked how to handle the LocalSend plugin never overwriting a file: "Write our own small plugin instead".
  - Asked how much that plugin does: "Notes and books, no LocalSend".
  - Then: "Create a separate repo for the plugin", "Tippani.koreader", and "It will also sync progress".
  - Asked whether to also serve the stock kosync protocol: "No, the plugin only".
  - Asked which devices to test first: "Kindle, Kobo, Android". Asked when to sync: "When Wi-Fi connects, plus on a press". Asked how to choose books: "A shelf to assign books and a browse via opds type system", then, asked what that means: "A real OPDS feed from Tippani". Asked for the licence: "AGPL-3.0, public when the first version works".

  It changes [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md) in part.

**What was decided.**

1. Tippani ships its own KOReader plugin, in its own repository, [aaronified/tippani.koreader](https://github.com/aaronified/tippani.koreader) (private for now, plugin folder `tippani.koplugin`). It syncs reading progress, sends and takes notes, and fetches books, all over HTTPS to Tippani.
2. Tippani adds a device API under `/api/koreader/v1/` for the plugin: progress, a per-device shelf of books, ranged book download from the NAS library mount, and notes up and down, with a per-device revocable credential.
3. **LocalSend is not used.** The first request was to use the existing LocalSend plugin so that Tippani maintains no KOReader-side software. The owner's own later answers reversed that, for reasons found on the way: the plugin never overwrites a file (a clash is saved as `Name (1).lua`, which KOReader ignores), it receives only while a person holds its screen open and accepts each batch, it finds peers by multicast (which forced Tippani onto the host network), and it has no licence, so it could not be forked. Tippani therefore now maintains Lua code on devices it cannot test.
4. Tippani does **not** serve the stock kosync protocol. The owner, asked whether to as well, chose "No, the plugin only": one progress path, with a per-device credential. A device without the plugin has no progress sync with Tippani.
5. Books are assigned to a named device's shelf in Tippani, and browsed through a real OPDS 1.2 feed served by Tippani at `/opds/` with HTTP basic auth and the per-device credential, which KOReader's built-in catalogue browser and other reader apps can use with no plugin.
6. The plugin syncs when Wi-Fi connects, when a book opens or closes, and on a press. It is tested first on Kindle, Kobo and Android, and claims only the versions it has been run on. Its licence is AGPL-3.0; the repository goes public when the first version works.
7. Notes that did not come from KOReader are placed into the open book by the plugin through KOReader's own annotation API, which avoids writing KOReader position data from the server. This is unproven and is the first spike.

**What changes in ADR-0010.** ADR-0010 said Tippani holds no book files and does not sync to a Kobo or Kindle. Now: Tippani still **keeps no copy** of any book; it reads files from the read-only library mount ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md)) and streams them to a device the reader chose. OPDS is now planned (item 5). Still out: a built-in reader, format conversion, and sync with a Kobo or Kindle store.

**Why.** Grimmory's KOReader sync matches only by content hash, so any difference in the file breaks it. Tippani is the only source of the bytes it hands a device, so the hash it computes at scan is the hash the device computes. KOReader's built-in sync carries only the reading position, and there is no standard protocol for notes, so a plugin of Tippani's own is the one piece that can carry progress, notes and books together, from anywhere, without a network mode change on the NAS.

**Costs and risks.**

- Tippani maintains a Lua plugin for Kindle, Kobo, Android and PocketBook, which behave differently, and KOReader's internal API changes under it. Compatibility is claimed only for the versions and devices someone has run.
- The plugin needs its licence decided (AGPL-3.0 is likely, since KOReader is AGPL-3.0) before it is made public.
- The plugin and KOReader's built-in progress sync must not both be on for a book.
- Nothing here was run. The kosync specification and KOReader's behaviour were read from sources, not tried on a device.
