# ADR-0962: Grimmory syncs on the same fifteen-minute clock as Audiobookshelf, which is still one clock

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built. The owner, 9 December 2026, asked the question below and answered "Yes, same schedule as Audiobookshelf (Recommended)".

**The question, as asked.** "Grimmory syncs only when you press Sync now. Should it also run by itself on a schedule, like Audiobookshelf does?" The options were: yes, the same schedule as Audiobookshelf; daily at night; only when I press Sync now.

**What was decided and built.**

1. The 15-minute run of [ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md) now also queues a `grimmory.sync` for each reader connected to Grimmory who has chosen a library. **There is still one clock**: the same ticker calls both `absTick` and `grimTick`, and Grimmory did not get a timer of its own. `StartABSSchedule` is now `StartSchedule`, started and stopped where it always was.
2. `grimTick` looks at one table, queues nothing for a reader with no connection, no chosen library or a sign-in Grimmory refused (`needs_login`), and queues nothing at all while `TIPPANI_OFFLINE` is on. It queues rather than runs: the queue's duplicate check keeps it from overlapping a run the reader pressed, and every run is in Settings, Jobs, with a log.
3. Pushing to Grimmory is still its own switch, off until the reader turns it on ([ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md)), so the clock pulls and, only if the reader said so, sends.

**Why one clock.** CLAUDE.md says nothing wakes on a timer except what the owner asked for, and a second ticker is a second thing waking an idle box. One ticker with two queues costs the same idle box nothing more than the first did. The owner's answer is the ask for Grimmory to join it.

**What it costs.** A Grimmory with many books is asked for its book list every fifteen minutes for each connected reader, and for the annotations of up to 200 books ([ADR-0958](ADR-0958-Grimmory-Annotations-Are-Pulled-Into-The-Import-Queue-Remembered-By-Their-Own-Id-And-Never-Written-Back.md)). Grimmory marks its API as unstable and nothing has run against a real one, so a changed answer would repeat its message every fifteen minutes until it is fixed; the message stays on the Grimmory card.

**Tests.** The clock queues a sync for the connected reader and for no one else, never two at once, and stops queueing when stopped; a Grimmory with no library, with a refused sign-in, or while offline is not asked. Taking the Grimmory tick out of the clock fails the first.
