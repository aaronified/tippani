# ADR-0948: Translation is an engine that runs only while a press is being answered

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted
- **The owner, December 2026:** "Go with LibreTranslate and those limits. But disable libretranslate by default and make it an engine that will only run on demand, and only for the pair in question (space is not a problem so it can fetch the data for all pairs it encounters, but will run only one at a time)."

**What was decided.** A reader can ask for a quote's translation into another language. The Tippani server does not translate: it starts [LibreTranslate](https://github.com/LibreTranslate/LibreTranslate) (AGPL-3.0, Argos Translate models), asks it, and stops it.

| | |
|---|---|
| Installed | The operator installs `libretranslate` and names it in `TIPPANI_TRANSLATE_COMMAND`. Empty means not installed, and the Docker image ships none. |
| Switched on | Off by default. An admin turns it on with `PUT /api/admin/translate {enabled}`; `GET` reports `installed` and `enabled`. Turning it on with nothing installed answers 409. |
| Advertised | Capability feature `translate`, only while installed and on (API revision 19). |
| Asked | `POST /api/translate {text, from, to}` for any signed-in reader answers `{text, cached}`. |
| Running | One engine at a time, started for the request, loading only `from`, `to` and English (Argos pivots through English), killed before the answer returns. Up to four more requests wait; the next gets 429. |
| Models | Kept under `<data>/translate/`. The first time a pair is met the engine is started with `--update-models`, which fetches that pair's models; afterwards it is not. Offline (`TIPPANI_OFFLINE`) it is never asked to fetch. |
| Kept | Each answer is stored in the settings table under a hash of `from`, `to` and the text, so a quote is translated once. |

**Why.** The engine holds hundreds of megabytes of models in memory while it runs, and the first design question was whether it would hog a small server. Run per request, over one pair, it costs nothing while nobody is translating, which keeps the rule that nothing runs unless a person or the app's own lookup started it ([ADR-0008](ADR-0008-Tippani-Looks-Outward-Only-When-A-Person-Or-The-App-S-Own-Lookup.md)): no goroutine outlives the request, no timer, no pool. The model download is outward traffic, so it happens on a press and nowhere else, and it respects `TIPPANI_OFFLINE`. On-device translation was the first plan; the only on-device engine with usable Bengali licensing was Google's ML Kit, which the app's licence rules exclude.

**Not verified here.** The tests drive a stand-in executable. The real LibreTranslate, its model download and its Bengali and Hindi pairs have not been run end to end in this environment.

**Rejected.** A long-running engine kept warm (idle memory, and a process that outlives its request); a translation table (a migration for a cache that can be rebuilt); a public LibreTranslate instance (a reader's quotes sent to a third party, and rate limits).
