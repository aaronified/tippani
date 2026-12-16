# Plans index

Source of truth: this wiki page.

A plan describes something that is **designed and not built yet**, one page per feature. Nothing on a plan page describes the app
as it stands. The [roadmap](Roadmap.md) says what is built and what is next; a plan holds the detail; the decisions that shaped it
are [ADRs](ADR-Index.md).

**When a plan is built, it is folded into an ADR and its page is deleted.** A plan for a feature that shipped is a design document
in a place whose whole promise is *this is not built yet*, and it goes stale in the one way nothing can detect: every sentence was
true when it was written, some still are, and nothing marks which. So this index lists what is coming and never what has shipped.
The ADR records where the plan turned out to be wrong; git holds the retired page.

A plan that is partly built is cut down to the part that is not, and says so at the top.

## The queue

The order work is taken in, one plan at a time, each its own release. It is the owner's order and is not reordered by whoever
builds.

1. [Tile slots](Plan-Tile-Slots.md): the machinery for choosing one surface of a material set exists and nothing reaches it.
2. [Episodes](Plan-Episodes.md): episode names, and up to three orderings of a series. The drag it was to extend now exists
   (`reorder.js`, built with the anthologies); reuse it.
3. [Design consistency](Plan-Design-Consistency.md): last; an adversarial pass over the design against the owner's principles.
4. [The web app, stripped](Plan-Phone-Web.md): the PWA cut to eight jobs for iPhone users. Added at the owner's request on 23
   November; the owner has not yet placed it in the order. Most of it shipped in 3.13.0 (see the page's status); the page is kept for the part left.

## Partly built

- [Work source files](Plan-Work-Source-Files.md): a work keeps the file its quotes came from. All of it shipped in 3.4.0 except a
  bulk-editor screen for the context span fields, corrections for ambiguous matches, an undo for an accepted correction, a per-file
  "skip the mark buckets" and a note about the file itself; this page holds only those.
- [Locators from files](Plan-Locators-From-Files.md): a position for a quote, from the file. Times for film lines and chapter
  and percent for book quotes shipped in 3.4.0; this page holds only what remains: EPUB page-list publisher pages.

## Proposed, not yet in the queue

- [KOReader sync and delivery](Plan-KOReader-Sync.md): a Tippani-owned KOReader plugin (own repository, tippani.koreader) that syncs progress and notes and fetches books over HTTPS, a device API, and a real OPDS feed. Asked for on 4 December 2026; the first alpha (credential, place, notes) is built, ADR-0953, and released as plugin v0.1.0-alpha on 11 December 2026 (not yet run on a device); the server half of the shelf, book download, notes down, hashing and the setup page's backend is built, ADR-0972; the OPDS catalogue is built too, [ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md), and not yet run against an OPDS client; the web setup card and a book's KOReader shelf button are built too, [ADR-0974](ADR-0974-The-Web-Has-A-KOReader-Card-In-Settings-And-A-KOReader-Button-On-A-Book-That-Is-A-Panel-Of-Tick-Boxes.md), run in a browser and not with a device; the app's screen and the plugin's use of the new routes are not; Readest's place sync over the kosync protocol is built, [ADR-0975](ADR-0975-Tippani-Speaks-The-Kosync-Protocol-To-Readest-Over-A-Books-One-Place.md), and every device has a name and a shelf of its own, [ADR-0976](ADR-0976-Every-KOReader-And-Readest-Has-A-Name-Of-Its-Own-And-A-Shelf-Named-For-It.md).
- [Grimmory sync](Plan-Grimmory-Sync.md): the server syncs a reader's Grimmory through its REST API (books, file types, metadata, covers, ratings both ways, read state, annotations), in parts. Asked for on 9 December 2026; ADR-0954. All five parts are built and it has run against the owner's Grimmory (3.16.1); the page is kept for the research and for what is left to decide.

## Left out of the queue by the owner

- [Atrium, the glass material set](Plan-Atrium-Liquid-Glass.md): partly built; the opt-in True glass lens and saving the set
  shipped, the set itself did not.
- [Admin and profile](Plan-Admin-And-Profile.md)
- [Nightly backup](Plan-Nightly-Backup.md): only the last-backup display exists. The rest needs something that wakes up at four in the morning, and the standing invariant is that
  nothing wakes on a timer.
- [Prefetch and loaders](Plan-Prefetch-And-Loaders.md): a discussion rather than a design; the image loader shipped, client
  prefetch did not.

## Audits and lists

Not features. The found-and-unfixed halves of adversarial passes, and what a release left over. A fixed defect leaves a commit, a
test and a changelog entry; an unfixed one leaves nothing, so these are where it is written down. Each retires when its list is
empty.

- [Screen audit](Plan-Screen-Audit.md): five unconfirmed findings.
- [Codebase audit](Plan-Codebase-Audit.md): two things to decide, and the design departures nobody has ruled on.
- [Follow-ups](Plan-Follow-Ups.md): what is left over from a release's task list, one line per task, and the known limit of the source sweeps.

See also: [Roadmap](Roadmap.md) · [ADR Index](ADR-Index.md) · [Home](Home.md)
