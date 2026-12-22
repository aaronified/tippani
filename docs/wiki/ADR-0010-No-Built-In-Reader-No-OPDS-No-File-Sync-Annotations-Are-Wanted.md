# ADR-0010: No built-in reader, no OPDS, no file sync — annotations are wanted, files are not

Source of truth: this wiki page.

- **Area:** [§1 The Target Host, the Budgets, and the Scope They Fix](ADR-Index.md#area-1)
- **Status:** Accepted, then changed in part by [ADR-0942](ADR-0942-Tippani-Syncs-KOReader-Progress-And-Delivers-Books-To-KOReader-Devices.md) (4 December 2026): Tippani still keeps no copy of a book, but it may read a book from the read-only library mount and send it to a KOReader device, and it becomes a KOReader progress sync server. A real OPDS feed is built since ([ADR-0973](ADR-0973-Tippani-Serves-An-OPDS-Catalogue-Of-The-Readers-Ebooks-To-Any-Reader-App-Holding-A-KOReader-Credential.md)), so the "no OPDS" below no longer holds. Still out: a reader, format conversion, and a Kobo or Kindle store sync.
- **Version:** pre-1.0

**Decided.** Tippani holds no book files. No reader, no OPDS catalogue, no sync to a Kobo or Kindle.

**Why.** It is a home for what you marked, not for what you own. Grimmory, Kavita, Calibre-Web and Audiobookshelf all do the shelf properly, one of them is already a planned sync source, and competing means carrying a format zoo, a streaming path and a storage story for no gain. The distinction worth stating, because the two look alike from outside: reading annotations out of KOReader or Kobo is very much wanted and is on the roadmap; serving files is not.

**Approved.** My call, recorded under "Considered and set aside" so the boundary stays a decision instead of reading as a missing feature.

<sub>pre-1.0 — `docs/roadmap.html`</sub>

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
