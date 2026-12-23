# ADR-0981: Metadata Sources says a thing once, and a failure is told in words

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built. From issue #162, a screenshot review of Metadata › Sources with the server offline. The issue
  names what is wrong and what each screen should say; the choices past that wording are Claude's, open to the owner's reversal.

**What was decided.**

1. **A failed source says why in one sentence, on its own row.** "Could not reach Open Library: the server is set to stay
   offline", with the source's own message, web address and all, behind a Details button. The server sends a `reason`
   (`offline`, `timeout`, `unreachable`, or none) read from the error itself, so the screen never parses an English message.
2. **The failures are counted in one line at the head of the card**, and the list of them that closed the card is gone, with its
   capital-letter chips and its "last error" line. The rows already said all of it.
3. **Nothing is said of what is not there.** A row with no fields, works or people draws no count, which replaces "Zero fields
   reads 0 fields" in [ADR-0901](ADR-0901-Single-Sign-On-A-Dashboard-Widget-And-Pushover.md). A source nothing has asked has no
   line about that. The key to the marks names only the marks a row wears.
4. **A key field opens with its row.** An unset one is a box already, and says "not set"; a stored one says "saved" and keeps
   its pencil, because saving its box blank clears the key. The tick is plain until a press would change something. The
   supplier's mark that each field repeated is gone: the field sits under the row that wears it.
5. **The All sources card is not numbered**, a departure from [ADR-0898](ADR-0898-One-Card-Head-On-Metadata-And-Settings.md)'s
   number on every section with two cards: the section is one long list and a short setting under it.
6. **Test wears a plug** (Tabler's `plug-connected`), since the download arrows mean that something is fetched and kept.
7. **The credit separators have a heading, "Split names at"**, and a separator that is off keeps a border and full-strength ink.

**Rejected.** Matching the error's English text in the browser, which would break the sentence the first time a message was
reworded. Keeping the chips and dropping the rows' lines: a failure belongs beside the source it is about.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
