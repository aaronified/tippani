# ADR-0971: A reader can look a phrase up on Wikipedia and a work's Fandom wiki, and a pinned work's gaps are filled from them, never over a word the reader wrote

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built (feature `wiki-lookup`, API revision 28). The owner: "Alongside Wikipedia, do Fandom lookups. Tippani should enhance the metadata of already existing ones as well."

**What was decided.** Two things, over one MediaWiki fetch (`internal/metadata/wiki_lookup.go`).

1. **`GET /lookup/wiki?q=&lang=&work_id=`**, for the Android app. Signed in, read-only, answers 200 `{"wikipedia": {title, extract, url, image} | null, "fandom": {wiki, title, extract, url, image} | null}`. `q` is trimmed; empty or over 200 characters is 400. `lang` defaults to `en` and must be a language code (a shape, because it becomes a host name); anything else is 400. `work_id` is a movie, show or game of the reader's and picks the Fandom wiki the way re-verify and the picture ladder do (`fandomWikiFor`: the stored wiki, else a probe that is remembered); another reader's work, or none, is 404 and sends nothing outward; with no `work_id`, or no wiki found, `fandom` is null. Each side is one search that returns the lead extract, the image and the address together; a disambiguation page is skipped, and an extract is cut at 2000 characters. **A wiki that does not answer is null for that side, never a 5xx**: offline mode, a host that is down, a 404 and "nothing there" look the same to a reader and the other side still answers. Every call goes through `internal/outbound`, so `TIPPANI_OFFLINE` makes both sides null without a request. No new error code: the failure is a trace line, since a lookup nobody scheduled failing is the ordinary case.
2. **Wikipedia is a keyless description and picture supplier beside Fandom**, in the machinery that already fills gaps: `fetchAllMovieSources` asks it after Fandom, `knownMovieSource` accepts `wikipedia` as a recorded source, the Sources console lists it (and Tests it, on *Metropolis*), and `vocab.source.wikipedia.label` already existed in both locale files, so there is no new string and nothing to translate. The review screen offers it as one more per-field alternative and a fill credits the field to it.

**The invariants this keeps, and the one place it had to go further.**

- **A guess is never the only answer.** Letterboxd and Fandom find their page by guessing from the title, and re-verify asks them only when a pinned catalogue has already answered (`len(out) > 0`). Wikipedia sits inside that same gate: an unpinned work is never asked, and a fill over one says "unpinned". So the fill is automatic only for works already pinned, and the guessed text is always held beside a record the reader can see.
- **The guess has to be the work.** The fill writes unattended, so a search ranking is not enough: `wikipediaWorkFits` takes an article only when its title is the work's title whole (not "The Matrix Reloaded", not "The Matrix (franchise)") and its qualifier names the same kind of work or the same year ("(1999 film)"; a "(1960 film)" is another film when the work has a year). A bare title is taken. A disambiguation page is never taken.
- **Never over a word the reader wrote, never over anything.** A fill writes a field only where the stored value is empty (`missingStored`), and a typed description is a stored description. The picture is added only where the work has none, not where it is merely small, which is the one place the new rule is stricter than the review's own.
- **Where the gap fill had to be new.** Every diff was built from the first supplier to answer, so a pinned record with no overview produced no description diff at all and a keyless supplier's paragraph, though fetched, had nothing to attach to. `keylessGaps` adds a description or a picture from Fandom or Wikipedia where the work has none and the pinned supplier supplied none either, naming the supplier on the diff, which is what a fill credits and what the review defaults the pick to. It reads only keyless suppliers, so nothing a pinned supplier does changes.

**Rejected.**

- **Filling an unpinned work from Wikipedia.** It would be the only answer, a confident wrong record with nothing beside it to check it against, which `igdb_cast.go` already watched a fuzzy title search do. The cost is that a work that is not pinned to anything is not enhanced; Look up pins it first.
- **Trusting the top search hit.** A search ranks the franchise, the sequel and the novel above a film, and an unattended fill cannot look at the answer.
- **Reading structure out of an article.** As for Fandom (`fandom_details.go`): a lead extract and a picture, no director, year or genres, because infobox markup changes per wiki.
- **A second request per hit (search, then the REST summary).** One `generator=search` call returns the extract, image and address for each hit, and halves what a phone screen costs.
- **A new error code.** An unreachable wiki is not a fault the operator can act on.

**What this does not do.** Books are not filled from Wikipedia: a book's candidates come through a different merge, and the lookup endpoint serves a book's reader without it. People and characters are not gap-filled (their picture ladder already has Wikimedia and Fandom rungs). A work's Fandom page is the page the search ranks first and is not checked against the work. The picture of a Fandom page may be a logo rather than a poster, as it already could be in the review.

**It builds on** [ADR-0008](ADR-0008-Tippani-Looks-Outward-Only-When-A-Person-Or-The-App-S-Own-Lookup.md), [ADR-0156](ADR-0156-Metadata-Is-Fetched-When-Somebody-Asks-And-A-Pass-Over-Many.md) and [ADR-0970](ADR-0970-What-The-Ebook-Reader-Keeps-Is-Three-Lists-On-The-Server-So-An-Added-Word-Is-The-Same-On-The-Phone-And-The-Web.md).
