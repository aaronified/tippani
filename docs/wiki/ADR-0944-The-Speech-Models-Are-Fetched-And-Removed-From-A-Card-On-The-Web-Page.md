# ADR-0944: The speech models are fetched and removed from an admin-only card on the web page

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted. The owner, 4 December 2026, on the mockup "Speech Models Admin" and its four decisions: "Looks right, build it (Recommended)". This is the web half; the phone half is in the Android app's own wiki. The routes are [ADR-0941](ADR-0941-The-Server-Holds-The-Speech-Models-And-Phones-Download-Them-From-It.md).

**What was decided.**

1. **A "Speech models" card on Settings > Server, for admins only.** A reader who is not an admin does not see it and the page does not ask the server for the list. It is a card of its own, after Audiobookshelf, and the Settings search finds it by "speech".
2. **One row per model**, from `GET /api/models/speech`: the name ("English, small (tiny.en)", "English, larger (base.en)"), the size, "from Hugging Face" and the licence the server returns, and a state: Not on the server, Fetching, Ready or Failed. The header carries a count ("1 of 2 ready"). Under the rows: "Disk used: N MB. Models are not included in backups."
3. **The action that fits the state.** Absent or failed: "Fetch to server", which posts to `/api/admin/models/speech/{id}/fetch`. Ready: "Remove from server", which sends `DELETE /api/admin/models/speech/{id}` at once, with no confirmation, because phones that already downloaded the model keep it and the server can fetch it again. Fetching: neither; the job is on Settings > Jobs. (A "View job" link was decided here, but the Settings page never wired it up, so it never appeared; the unused link was removed in December 2026.) **There is no Stop**: the server has no route to stop a fetch.
4. **Words stay on the card.** A failed model shows the server's own message. A refusal (offline mode, 403, 409) shows the server's own words under the rows. None of it is a toast. No button is greyed while a request is out; a second press on the model whose request is out is ignored.
5. **The card asks again quietly every three seconds while any model is fetching**, and stops when none is.
6. **Not gated on the `speech-models` capability.** The web page is embedded in the same binary as the routes, so the capability cannot be missing from the server that served the page. If the list route answers 404 (an older build or a proxy in front), the card draws nothing.

**Why.** The mockup gave an admin the same actions on the phone and on the web page, and the web page is where an admin sits with the server's logs and jobs. Fetch once per model lets an admin skip the 161 MB model. Removing without a dialog follows the repo's rule that a press does what it says and is undone by pressing again, which here costs a fetch.

**Rejected.**

- **A Stop button, as the mockup first drew it.** No route stops a fetch, so the button would have done nothing. It was dropped from the approved version too.
- **A capability check from `/api/capabilities`.** One more request for a fact the page already guarantees.

**Costs.**

- **A fetch cannot be cancelled** from the card; it runs to its end or fails. Settings > Jobs has the log.
- **Polling.** One small request every three seconds while a model is fetching, and none otherwise.
- **The size shown is the sum of the model's files in decimal megabytes**, so it is "about 104 MB" for the small model, not the 103 MiB a file manager may print.
