---
name: sweep-check
description: The recurring Tippani defect class — a rule added to some of the places that need it. Use when adding a condition, filter, column, status, kind, media type, or vocabulary value that more than one site must learn.
---

# Sweep, don't patch the reported case

This repo's most-documented failure class, by a distance. It has bitten `AI.md` five
separate times, and every instance has the same shape: **a rule that several sites must
share was added to some of them.** Nothing throws. Nothing is red. The symptom is a number
that disagrees with a list, or a control that offers the wrong things.

The rule: **when you add a condition, find every site that must learn it before you write
the first one.** If a rule is spliced into more than one query, it belongs in the one string
they share.

## The five that already happened

1. **A switch written as a default plus overrides is a bomb with the fuse in the next
   feature.** `handlePeopleNames` read `q := <the books.author query>` and then overrode `q`
   for actor, director and speaker. Correct for exactly as long as author was the only
   book-side role — and the moment translator became valid, **asking for translators
   answered with every AUTHOR in the library**, tallied, named as translators, and offered
   for renaming. The same file already carried a twenty-line comment explaining this hazard
   about two *other* functions. Knowing the shape is not the same as having swept for it.
2. **A rule five queries splice belongs in the one string they share.** Keeping a quote out
   of the Daily Quiz is a single condition reaching three candidate fetches, the cards-left
   badge and the "where you stand" breakdown. Written into four of the five, the failure is
   **a badge counting a card the deck will never serve** — which reads as the quiz being
   broken rather than as a filter being inconsistent. `reviewSource.where()` already existed
   as that shared string.
3. **A bug of omission needs an invariant, not a case.** Scrolling inside a popup also
   scrolled the page behind it. The fix is one CSS property and the temptation is to add it
   to the popup that was reported — but the defect is that *nobody thought about scroll
   chaining at all*. So the test is a sweep over the stylesheet: every scroll container
   declares `overscroll-behavior`, with a named exemption list **and a guard that the sweep
   still matches something**. Widening it from vertical to sideways immediately found one
   nobody had reported, and showed that seven of eleven full-viewport overlays never froze
   the page behind them at all.
4. **The safest-looking way to walk a schema was the one that lost data.** "Follow the
   foreign keys" cannot go stale and needs no list — except `item_reviews` is polymorphic
   `(kind, item_id)` and `work_reads` is `(kind, work_id)`, so an FK walk finds neither. The
   restore then works perfectly and a year of review history is silently a new card.
5. **A presence flag is a function waiting to be called.** The selection bar passed a bare
   `true` into the action registry to mean "available". Fine for two releases, until a new
   action was one whose `run` the bar actually invoked.

## How to sweep

1. **Name the rule in one sentence.** "A game is played, not watched." "A studio is not a
   director."
2. **Grep for the sites, not for the bug.** The useful pattern is the *shared thing* — the
   table name, the column, the helper, the vocabulary constant:

   ```powershell
   cd "d:\Code Projects\tippani"
   ```

   ```bash
   rg -n "FROM movies" internal/
   rg -n "kind === 'movie'" web/frontend/src/
   ```

3. **Look for the `default:` arm.** A `switch` that ends in `default: return 2` will
   silently hand a new kind the wrong answer. Every new value needs an arm that was
   *decided*, not defaulted.
4. **Check both halves of every hand-maintained pair** — the four nav lists in `routes.js`,
   the demo shim, the help registry, the FTS table and its three triggers, the code registry
   and `troubleshoot.md`.
5. **Write the invariant, not the case.** If the sweep found five sites, the test asserts
   over all five rather than the one that was reported — and includes a guard that the sweep
   still matches something, so it cannot quietly start covering nothing.
6. **Break it on purpose.** Neuter the predicate and confirm the tests notice. The search
   facets landed green on the first run, which is not reassuring on a change touching
   fifteen queries — so the predicate was neutered to confirm seventeen tests noticed, and
   again for a subtler reversal. **A test that passes first try on a query change is not yet
   evidence.**

## The known hot spots

| Site | Why it is easy to miss |
| :-- | :-- |
| `people_handlers.go` — `personCreditSQL`, `orphanRefQuery` | Read `FROM movies` with no media-type filter. This is failure 1, twice fixed and once missed. |
| `shelf.go` — `shelfCap`, `activeStatus`, `normalizeStatus` | End in a `default:` arm. |
| `routes.js` | Four hand-maintained nav lists of the same tab keys. |
| `demo/install.js`, `help.jsx` | Fail by rendering something wrong, never by throwing. |
| FTS table + its three triggers | A new column on an indexed table must be listed four times. |
| `olog/codes.go` + `docs/troubleshoot.md` | Enforced by a test — but only for existence. |
| `actions.jsx` | One list read by the card row, the ⋯ overflow and the bulk bar, so they cannot offer different sets. |
