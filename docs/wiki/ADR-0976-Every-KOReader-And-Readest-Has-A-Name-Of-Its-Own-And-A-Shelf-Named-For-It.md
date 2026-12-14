# ADR-0976: Every KOReader and Readest has a name of its own, and a shelf named for it

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted; the name rule is built here, the shelf's place in the apps is the app's ADR-0105. The owner, 14 December 2026: "Each koreader, when paired, should have a distinct name, and a shelf should be added in tippani with that name. This shelf will be auto synced. Readest pairs should get their shelves as well. But user will need to manually download books from there via opds."

**What was decided.**

1. **A KOReader-scope credential's name is unique per reader.** Claiming a pairing code under a name another of the reader's KOReader or Readest credentials already has (case ignored) names the new one "Kobo 2", "Kobo 3", and so on, within the 64 characters a name may have. Another reader's "Kobo" is their own. Phones are untouched.
2. **A device's shelf is the shelf of that name.** The shelf per device is the one of [ADR-0972](ADR-0972-A-KOReader-Has-A-Shelf-Per-Device-Fetches-Its-Books-From-The-Read-Only-Library-Folder-And-Is-Handed-Back-The-Notes-It-Lacks.md); the apps now show it as a shelf with the device's name, not as a button on the book (ADR-0105 of the app). A plugin fetches its shelf by itself ([ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md)). A Readest has no plugin, so its shelf is the OPDS catalogue's "this device's shelf" feed ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md)), and the reader downloads from it by hand.
3. **Status is not shelf.** Reading, Paused, Abandoned and Finished are where the reader is with a book, kept as the work's status (ADR-0970 and earlier); a shelf is a place a book is put. The apps draw them as two controls.

**Rejected.** *Refusing a second claim under a used name*: the plugin sends its device model, which two Kobos share, and a refusal on an e-ink keyboard is worse than a number. *Asking the plugin to send a unique name*: it cannot know what the reader's other devices are called.

**Not done.** The web still draws status under the word Shelf; it follows the apps. Renaming a device is where the devices are managed.
