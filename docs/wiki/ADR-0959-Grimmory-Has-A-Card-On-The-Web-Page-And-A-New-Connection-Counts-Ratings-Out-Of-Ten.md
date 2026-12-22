# ADR-0959: Grimmory has a card on the web page, and a new connection counts its ratings out of ten

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built as part 4 of the [Grimmory plan](Plan-Grimmory-Sync.md) ([ADR-0954](ADR-0954-Grimmory-Is-Synced-Through-Its-REST-API-As-The-Reader-Not-By-Reading-Its-Database.md)), the web half. The phone's half is a separate change. The owner, 9 December 2026: "The mockup is fine to build." On the rating scale: "Grimmory has a 10 star rating scale." On checking: "you can check grimmory on the nas from the pc for checks."

**What was decided.**

1. **A Grimmory card on the web page, in Settings under Server, for every reader.** It is the Audiobookshelf card's shape ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)): address, username and password typed once, libraries to tick, Sync now, Disconnect that keeps every book, quote and rating. It adds the two settings the mockup showed: **how many stars Grimmory's own rating counts to** (Not said, 5 stars, 10 stars) and **Send to Grimmory** (Off, On), each saved by one `PATCH /integrations/grimmory`, and it shows the server's own words for what is inherited and what is sent (`rating_words`, `push_words`) as they come, because the server is what knows. Like every card here, nothing is greyed out, a failure stays on the screen in the server's words, and the password is emptied after it is used.
2. **No book list and no reader on the web page.** Grimmory is where to read. The owner's rule from the Audiobookshelf split ([ADR-0937](ADR-0937-The-Server-Handles-The-Readers-Audiobookshelf-Itself.md)) applies unchanged.
3. **A new connection counts Grimmory's rating out of 10.** The owner confirmed it. A connection made now starts with `rating_scale` 10, so the rating a reader gave in Grimmory is inherited at once, as half stars one to one. A connection that already exists keeps what it has, including "not said", and signing in again over it does not change it. **Sending stays off until the reader switches it on**, and is still held back by every gate in [ADR-0957](ADR-0957-Grimmory-Reading-State-Comes-In-By-The-Three-Way-Compare-And-Goes-Back-Only-When-The-Reader-Switches-Pushing-On.md).
4. **Two things were checked on the owner's own Grimmory, v3.5.1, on 9 December 2026, by asking it from this PC with no sign-in** (read only: the health check, and a sign-in with empty fields):
   - `GET /api/v1/healthcheck` answers 200 with `{"data":{"status":"UP","version":"v3.5.1",...},"message":"Pong","status":200}` and needs no sign-in.
   - `POST /api/v1/auth/login` validates the fields `username` and `password`, and answers a blank one with 400 and `{"details":["username: Username must not be blank","password: Password must not be blank"],"message":"Validation error","status":400}`.
5. **Because of that, the client's health check now reads the answer.** It used to accept any 200. Grimmory answers 200 with its web page for a route it does not know (seen on `/api/docs`, `/v3/api-docs`), so any single-page app on the address would have passed. A 200 now counts only when its body says `UP` (at the top or under `data`) or `200`. A 400 that says why is a new kind of failure, `Rejected`, shown as "Grimmory did not accept that: Validation error: username: Username must not be blank", instead of "status 400".

**Why a card per reader and not for admins.** The connection is the signed-in account's own, as Audiobookshelf's is, and a reader who is not an admin has the Server section with these cards alone.

**What it costs.** The words about ratings and sending are the server's English; they are not in the language pack. The Bengali strings for the card are mine and unreviewed. The card has no fixture in the web demo, as the Audiobookshelf card has none.

**Still unverified against a real Grimmory.** Everything that needs a sign-in: the answers to login and refresh, the paged books route, the cover route, the annotation list, and the words the status write takes. Those wait for the owner's password.

**Rejected.** Treating any 200 from the health route as a Grimmory (shown wrong above). Defaulting every existing connection to 10 in a migration (a reader who had said 5 would be changed under them). Showing Grimmory's books on the web page.
