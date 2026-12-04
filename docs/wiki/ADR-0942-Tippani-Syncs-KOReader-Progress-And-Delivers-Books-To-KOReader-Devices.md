# ADR-0942: Tippani syncs KOReader progress and delivers books to KOReader devices

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted as a direction; the build is [planned](Plan-KOReader-Sync.md) and each part still needs the owner's answers there. The owner, 4 December 2026: "tippani will become the koreader sync service ... Tippani will download books from the nas, and serve them to koreaders via the localsend.koplugin (use that to interface so we do not need to maintain everything). Plan only." On how notes travel, asked as one question: "Koreader will write it whatever, the localsend plugin will be used to sync everything. Plan for the setup, and how that can be minimised." It changes [ADR-0010](ADR-0010-No-Built-In-Reader-No-OPDS-No-File-Sync-Annotations-Are-Wanted.md) in part.

**What was decided.**

1. Tippani becomes a KOReader sync server for reading progress (the kosync protocol), implemented from the public specification, with a separate revocable credential for KOReader per reader.
2. Tippani delivers books from the NAS library folder to KOReader devices by acting as a LocalSend sender towards the existing `localsend-lite.koplugin`, so no KOReader-side software is written or maintained by Tippani.
3. Highlights, bookmarks and notes come from KOReader's own annotation export, sent by the same plugin to a small LocalSend receiver that runs beside Tippani on the host network, with a PIN, into an inbox folder Tippani reads. kosync cannot carry them. Notes therefore move when the device is on the home network; progress works from anywhere.

**What changes in ADR-0010.** ADR-0010 said Tippani holds no book files and does not sync to a Kobo or Kindle. Now: Tippani still **keeps no copy** of any book; it reads files from the read-only library mount ([ADR-0907](ADR-0907-Library-Folders-Are-Mounted-Read-Only-And-Only-Propose.md)) and streams them to a device a reader chose. Still out: a built-in reader, an OPDS catalogue, format conversion, and sync with a Kobo or Kindle store.

**Why.** Grimmory's KOReader sync matches only by content hash, so any difference in the file breaks it. Tippani is the only source of the bytes it hands a device, so the hash it computes at scan is the hash the device computes. kosync carries no annotations for any server, so the notes route has to be separate, and KOReader already writes a file for it.

**What the research corrected** (details in the plan): the plugin is `localsend-lite.koplugin` (version 0.1.4, one maintainer, no licence, so it is used as is and never copied); it receives only while its screen is open and a person accepts each batch, so delivery is a push and not unattended; and Grimmory has its own alpha plugin that syncs annotations.

**Costs and risks.** Delivery needs a tap on the device each time, and sending notes needs the device on the same network as the receiver. The receiver is a second container. Discovery by multicast needs host networking or a macvlan for the container, so a saved address is the default. The plugin is new and may change. A KOReader password is an unsalted MD5, which is why it is its own credential. Nothing here was run.
