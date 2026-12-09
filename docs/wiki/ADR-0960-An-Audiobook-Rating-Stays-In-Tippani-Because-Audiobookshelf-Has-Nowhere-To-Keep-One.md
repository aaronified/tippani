# ADR-0960: An audiobook rating stays in Tippani, because Audiobookshelf has nowhere to keep one

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. Part of the [Grimmory plan](Plan-Grimmory-Sync.md). The owner, 9 December 2026, asked the question below and answered "Keep them in Tippani only (Recommended)". It settles a point [ADR-0956](ADR-0956-A-Work-Has-One-Rating-Of-The-Readers-Own-For-The-Book-And-One-For-The-Audiobook.md) had recorded as a limit.

**The question, as asked.** "Audiobookshelf has no rating of its own, so an audiobook rating cannot go back to it as you asked. What should Tippani do with audiobook ratings?" The options were: keep them in Tippani only; write the rating as a tag in Audiobookshelf; write it into the item's description.

**What was decided.**

1. A reader's own audiobook rating lives in Tippani and is shown on the phone and on the web page. Nothing is written to Audiobookshelf for it: no rating, no tag, no line in a description.
2. Where Grimmory also holds that audiobook (an `AUDIOBOOK` file), the audiobook rating is inherited from it where the reader has none, as [ADR-0956](ADR-0956-A-Work-Has-One-Rating-Of-The-Readers-Own-For-The-Book-And-One-For-The-Audiobook.md) says, and, with pushing on, is sent to Grimmory as before.
3. An audiobook that only Audiobookshelf holds has no inherited audiobook rating.

**Why.** Audiobookshelf has no field for a listener's own rating. The two ways to fake one change data the reader keeps in Audiobookshelf (a tag that must be kept in step on every change, or text in a description the reader may have written), so they were not chosen.

**What it costs.** An audiobook rating set in Tippani does not appear in Audiobookshelf, and one set there (there is none) cannot reach Tippani. This differs from "apply to abs and grimmory" in the owner's first statement of the rating rules, and the owner chose it knowing so.
