# ADR-0961: Audiobookshelf wins an audiobook that Grimmory holds too: its position and status are the audiobook's

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (the fifth part of the [Grimmory plan](Plan-Grimmory-Sync.md)). The owner, 9 December 2026, asked the question below and answered "Audiobookshelf wins (Recommended)".

**The question, as asked.** "Grimmory can hold an audiobook that Audiobookshelf also holds. Which one should Tippani treat as the source for that audiobook's listening position and reading state?" The options were: Audiobookshelf wins; the newest change wins; Grimmory wins.

**What was decided and built.**

1. When a book has a **linked Audiobookshelf edition** (`abs_editions.state = 'linked'`) and a Grimmory edition that holds **only an audiobook file**, the audiobook's status and position come from Audiobookshelf alone. For that audiobook form the Grimmory sync neither reads Grimmory's status or percent nor sends the shelf's, and it leaves the edition's agreed base as it was. The sync's words say how many audiobooks were left to Audiobookshelf (`audio_left_to_abs` in the job's counts).
2. The Grimmory audiobook file is still recorded as a file type, so the library screen shows its Audio pill.
3. The **book form** is not touched: a Grimmory book held with a text file still gives its status and percent to the book's own form. The audiobook **rating** is not state and is not touched either: it still inherits from the Grimmory audiobook edition, and is sent to it with pushing on ([ADR-0956](ADR-0956-A-Work-Has-One-Rating-Of-The-Readers-Own-For-The-Book-And-One-For-The-Audiobook.md), [ADR-0960](ADR-0960-An-Audiobook-Rating-Stays-In-Tippani-Because-Audiobookshelf-Has-Nowhere-To-Keep-One.md)).
4. Where **Grimmory holds the only audiobook** (no linked Audiobookshelf edition, or Audiobookshelf has stopped listing it so its edition is `missing`), nothing changes: Grimmory is the source, by the three-way compare of [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md). When Audiobookshelf lists the book again, it wins again.

**Why.** Audiobookshelf is the reader's audiobook player and already keeps listening position both ways (ADR-0937). Two sources moving the same position, each with its own clock and its own idea of finished, is the case a three-way compare handles worst, so one of them is simply not asked.

**What it costs.** A reader who plays an audiobook from Grimmory while Audiobookshelf also holds it sees that listening ignored by Tippani. If that ever matters, the answer is to stop Audiobookshelf listing the book, not a second rule.

**Tests.** A journey with both sources and one book proves Grimmory's 25 percent never replaces Audiobookshelf's 50, even when Grimmory finishes the book, and that with the Audiobookshelf item gone Grimmory becomes the source. Taking the rule out fails the first.
