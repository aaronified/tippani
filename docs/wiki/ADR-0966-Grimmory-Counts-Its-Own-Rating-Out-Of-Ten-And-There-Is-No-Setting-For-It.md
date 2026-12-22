# ADR-0966: Grimmory counts its own rating out of ten, and there is no setting for it

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built. The owner, 10 December 2026: "grimmory stars are confirmed to be 10. Why do we still have an option for that?", and, asked in the same message to make the server settings pages short: "make the texts concise and do not overwhelm the user with so much text."

**What was decided.**

1. Grimmory's own rating is read and written **out of 10**, always. The choice between 5 stars, 10 stars and "not said" (ADR-0956, ADR-0957) is gone from the web card, and the phone's screen drops it in the same change.
2. Half stars map one to one onto Grimmory's whole numbers: 4.5 stars is 9. Nothing is rounded.
3. Migration 0106 sets every existing connection to 10. The column stays, so a restored backup that says 0 or 5 is read as 10 (`grimmoryRatingScale`), and an older phone that still shows the chooser gets the status back unchanged: `PATCH /integrations/grimmory` accepts `rating_scale` and ignores it, and the status still says `rating_scale: 10`.
4. The state "the reader has not said the scale, so nothing is inherited" no longer exists: the reader's own Grimmory rating is inherited at once. The public ratings of the sites Grimmory looks books up on stay provider ratings (ADR-0963).
5. The server's own words about ratings and sending are shorter ("Your Grimmory rating is out of 10.", "Nothing is sent to Grimmory."), and the web cards for Grimmory and Audiobookshelf lose their long introductions and warnings. The shorter wording is the owner's request; the app screens are shortened in a separate change.

**Why.** ADR-0959 started a new connection at 10 because the owner had said so, and left the chooser for connections that already existed. The owner has now confirmed the number, and a setting nobody needs is a question put to every reader for nothing.

**What it costs.** A Grimmory that counted out of 5 would be read wrongly, and a rating sent to it would be refused. The refusal switches sending off and says why (ADR-0957), so nothing is damaged, but there is no way to say "5" any more. The owner's Grimmory is out of 10.

**It changes** [ADR-0956](ADR-0956-A-Work-Has-One-Rating-Of-The-Readers-Own-For-The-Book-And-One-For-The-Audiobook.md) and [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md) in part (the scale setting), and [ADR-0959](ADR-0959-Grimmory-Has-A-Card-On-The-Web-Page-And-A-New-Connection-Counts-Ratings-Out-Of-Ten.md) (a new connection no longer "starts" at 10; all do).
