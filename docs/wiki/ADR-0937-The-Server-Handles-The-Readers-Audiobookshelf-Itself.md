# ADR-0937: The server handles the reader's Audiobookshelf itself

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner: "move all server stuff to the server. Tippani server will handle the integration with ABS and the others."

**What was decided.** The Tippani server signs in to a reader's own Audiobookshelf (ABS), makes a book of every item in the libraries the reader
chose, fills in covers and details, and keeps listening progress the same on both sides. Until now the Android app did all of this itself
(`lib/listen/abs` and `lib/listen/mirror` in the app repository) and the server knew nothing about ABS. This is the same integration, ported, so the app
can later drop its copy. The app still does its own ABS work until it is switched; nothing here changes what it sends or reads.

**Connection.** Migration 0096, `abs_connections`, one row per reader: address, ABS username, the token pair ABS issued, the chosen library ids, and
what the last sync did. The password is typed once, used for one sign-in and never kept. ABS refresh tokens rotate, so the rotated pair is written back
before the call that needed it goes on, and one client is kept per connection so two calls never spend the same refresh token. An ABS that refuses the
pair marks the connection `needs_login`; nothing signs in by itself, because failed logins share one bucket on ABS for every client. Tokens are
stored as the Pushover token in `notify_settings` is: plain, in the database, and in a backup only inside the sealed archive. They are left out of a
deleted account's bin entry, as device tokens are (`accountSkipTables`).

**Addresses.** Plain `http` is accepted only for this machine and private networks (including the tailnet range and `.local`, `.lan`, `.home.arpa`), as
in the app, unless `TIPPANI_ABS_ALLOW_HTTP=1`. A dial to a link-local or unspecified address (the cloud metadata address) is refused after DNS
whatever the name said. Loopback and private addresses are allowed, because a self-hosted ABS is usually on the same network. Redirects are not
followed. The client is built in `internal/abs` and goes through `internal/outbound`, so `TIPPANI_OFFLINE` refuses it and every call is in the log.

**The mirror.** Migration 0096 also adds `abs_editions`: an ABS item linked to a book, with how it was matched (`strong`, `created`, or `weak`), its state
(`linked`, `missing`, `dismissed`), the progress both sides last agreed on, and whether its cover and details were looked for. For each unseen item the
sync makes a book (title, author, language, year, through the same insert as `POST /books`) or joins it to a book that already has the same title and
first author. The rules are the app's `match.dart`: titles compare without case, punctuation, accents or a leading article; authors by first author with
the words in any order. Strong is joined silently. Weak (same title, one side has no author) is **never** joined: the item gets its own book and the
sync's log names it as a possible duplicate, because a duplicate is easier to undo than a book that is missing. A book that already has an audiobook
linked is not joined a second time. Then, for books that lack them, ABS's cover, description, publisher, subtitle, ISBN, series and genres are
filled in and the narrator becomes a cast row; **nothing a book already has is overwritten**, and an ISBN that another of the reader's books holds is
left out. At most 100 books are filled per run, and a book is looked at once, so a book ABS has no cover for is not asked again every fifteen minutes.
An item ABS no longer lists is marked `missing`; the book and its quotes stay, and it is linked again if the item returns. A book the reader deletes is
`dismissed` and is not made again.

**Progress, both ways**, for every linked audiobook, finished ones too, through `applyStatusChange` so the read log stays in step with the status. It is
ADR-0039 of the app, as `progress_sync.dart` has it: a three-way compare against the state both sides agreed on last time. Only ABS changed, so it goes
onto the shelf. Only the shelf changed, so it goes to ABS (Finished marks it finished, a cleared status deletes the progress record, a percent moves the
place). Both changed, ABS wins. A finish brought in from ABS is dated with ABS's `finishedAt`. Paused and abandoned have no ABS equivalent: they stay on
the shelf and nothing is sent. **One deliberate difference from the app:** when there is nothing to send, the agreed state is kept as ABS's own, not the
shelf's. The app records the shelf's paused state, and the next run then sees ABS differ from that and puts ABS's state over the pause, so a pause lasts
one run. The server keeps the pause until ABS moves. The app has the same flaw and should be fixed when it is switched.

**The API** (revision 14, capability `abs-integration`), all the signed-in reader's own:
`GET /api/integrations/abs` (status), `PUT` (connect: `address`, `username`, `password`), `DELETE` (disconnect),
`GET /api/integrations/abs/libraries`, `PUT /api/integrations/abs/libraries` (`libraries`: ids of book libraries), `POST /api/integrations/abs/sync`. A sync is a
queued job of kind `abs.sync`, so it is in Settings > Jobs with a log, runs one at a time per reader (a press while one is queued or running is answered
with that job), and is refused in offline mode. A refusal from ABS is never a 401, because the web app reads a 401 as being signed out of Tippani; a wrong
password is a 400. Choosing libraries does not start a sync by itself; the app presses Sync, or the timer does.

**A timer, which this server did not have.** Every fifteen minutes the server queues a sync for each reader who is connected and has a library chosen.
CLAUDE.md said nothing wakes on a clock unless the owner says so; the owner asked for this. It is one goroutine started with the server and stopped first
when it shuts down. It only reads one table, queues nothing for a reader with no connection, a dead sign-in or no library, and queues nothing at all in
offline mode. It queues rather than runs, so the queue's duplicate rule is what keeps it from overlapping a run the reader pressed.

**Disconnecting** deletes the connection and its tokens and keeps the books and the editions. Reconnecting to the same server then resumes with no
second copy of anything and with the agreed progress still known. The chosen libraries are kept only if the address is the same. `abs_editions` is in a
deleted account's bin entry; `abs_connections` is not.

**What is deliberately not here.** Playback and streaming tokens, play sessions and bookmarks to ABS, downloads, browser (OpenID) sign-in, and an API-key
sign-in (not tried against 2.37.2). No undo of a sync: the app could remove the books a run made that had no quote and were not edited, but on the server a
book made by a sync is an ordinary book the web app can already delete (it goes to the bin), and a run-by-run undo would need the books to be marked
by run. A narrator is a cast row on the book called `Narrator: Name`, because a book's cast has no performer column; there is no narrator credit. The
`audiobookshelf` source is not in the field-provenance vocabulary, so books made here show as the reader's own. Other integrations: the owner will add
"the others" later, and this is the shape to copy: a package that is the client, a connection table, a job kind, a capability.

**Not verified.** Nothing was run against the owner's real ABS. Everything is tested against `internal/abs/absfake`, which answers the way the app's
`fake_abs.dart` does, built from what the app measured on 2.37.2.

**Rejected.** Running the sync inside the request, which the press could not outlive. Storing the password to sign in again when the pair dies, which
turns every restore and every backup into a password leak and would retry a login on a shared bucket. A timer that runs the sync itself instead of
queueing it, which would need its own overlap rule beside the queue's.

See also: [ADR index](ADR-Index.md) · [ADR-0936](ADR-0936-A-Book-Has-Separate-Shelf-State-For-Its-Audiobook.md) ·
[ADR-0931](ADR-0931-The-Android-App-Lives-In-Its-Own-Repository.md)
