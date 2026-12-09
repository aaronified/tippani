# ADR-0952: A picture is served only to the reader whose it is

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built

**Why.** `GET /covers/{file}` required a signed-in reader and nothing more. The names are sixteen random hex characters, so a file could not be guessed, but any reader who learned a name (from a shared screenshot, a log, an exported file) was served another reader's cover, portrait or avatar. Every other read in the app answers another reader's row with a 404; this was the one that did not. [ADR-0951](ADR-0951-A-Cover-Can-Be-Asked-For-Small-And-The-Small-Copy-Is-Kept-Until-Its-Cover-Goes.md) put small copies behind the same route, so they inherited the gap.

**What was decided.**

1. Before the file is touched, the route asks whether the signed-in reader owns a row that names it. The columns asked: a book's cover, a movie's poster, a person's picture and signature, a character's picture, a cast row's character picture, a board's picture, an anthology's cover and poster, a sticker, and an account's avatar.
2. A file that is not the reader's answers the same 404 body as a file that does not exist, so a stranger cannot tell the two apart. `?w=` copies follow, because the check runs first.
3. An admin is a reader like any other for everything but avatars: the user list shows every account's avatar, so an admin may fetch any of them.
4. A failed lookup answers 404 and logs `TIP-COVER-003`. A gate that fails open is not a gate.

**What it costs.** One indexed lookup per picture, against nine partial indexes (migration `0099`). Without them a reader with ten thousand books would scan all of them for each cover of a wall of two hundred.

**What it does not do.** It does not change who can see a picture inside a shared page: no such page serves a stored picture. It does not rename any file.

**Not verified.** The two journeys in `cover_owner_test.go` cover a book cover and an avatar. The other columns share one query, and none has its own journey.
