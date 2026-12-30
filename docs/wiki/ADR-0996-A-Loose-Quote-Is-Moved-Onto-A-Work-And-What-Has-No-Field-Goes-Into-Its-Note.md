# ADR-0996: A loose quote is moved onto a work, and what has no field goes into its note

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built in the server (feature `quote-attach`, API revision 36) and on the web; the Android action is a
  separate change. Of a quote by Carl Sagan taken from The Demon-Haunted World, I said: "This is a quote from the demon haunted
  world. I added it in quotes, without a work. I should be able to attach it to a work later on (the columns which can will be
  migrated, others will be concatenated in notes (space separated)."

**Decided.** A standalone quote's menu has **Attach to a work**, over the reader's books, films, shows and games. It is a move
in one transaction: a highlight or a screen line is made, the standalone quote is deleted, and nothing goes to the bin, since
nothing was thrown away and a bin row would invite restoring the same line twice.

**Everything that names the quote moves with it**: its tags, review schedule and recall log, its places in anthologies and its
removals from them, the passage stored around it from a file, and the cleanup proposals the reader refused. Two tests read the
schema: one fails when a new column on `utterances` has no place in the mapping, the other when a new table names a quote and is
not moved.

**The mapping.** The phone applies the same one with no server, so this table is its contract.

| On the standalone quote | On a book's highlight | On a film's, show's or game's line |
| :-- | :-- | :-- |
| quote, colour, favourite, translation, language, noted_at, created_at, source, sticker and its position, review_excluded | carried | carried |
| note | carried, then whatever follows below is added to its end | the same |
| locator | `location` | `timestamp` for a film or show where it reads as a time (`12:04`, `1:02:33`, with or without a fraction); else the note |
| speaker | nothing where every name is the book's author; `character` where every name is a character on the book's cast; else the note | `character` (and who plays them) where every name is a character; `actor` where every name is a performer, with `character` where each plays one part; else the note |
| the person link on the speaker | the book's own author link stands | kept where the speaker landed in `actor` |
| occasion, occasion date, place, medium, recipient, region | the note | the note |
| typed source title | dropped where it is the work's title; else the note | the same |
| typed source author | dropped where every name is the work's author; else the note | the same, against the director or studio |
| kind | the note, unless unset or `other` | the same |
| board | its name in the note, unless it is the default board | the same |
| category | the note, unless `other` or the same word as the kind | the same |

The words added to the note are in this order, separated by single spaces: locator, speaker, occasion, date, place, medium,
recipient, region, source title, source author, kind, board, category. A date is written as stored (`1995-03-04`), with leading
zeros of the year dropped, ` BCE` after a year before the common era and `c. ` before an approximate one. Names are matched
without case or spacing differences, split on the reader's own credit separators, and take the cast list's spelling.

**A field the quote did not have stays empty on the new row**, so a file imported later can still fill it, and a screen line
with no time sorts after the timed ones.

**A work that already holds the line** changes nothing, and the answer names the work. The words are compared as the dedupe
hash reads them, against every line of the work: a show's or a game's line is filed under an episode or a quest, and a
standalone quote has neither.

**Rejected.** Copying and leaving the loose quote, which doubles the line in the review deck and on the next export. Doing the
move as a delete and a create, which the bin and every side table would record as losing one quote and gaining an unrelated
one. A form to edit the mapping before the tick: the note is editable afterwards, and nothing is lost either way. A column on
`annotations` for occasion, place and the rest: a highlight is placed by its page, and fields that exist only on moved quotes
would be empty on every other card.

**What it costs.** The note takes on plain words with no labels, in the app's stored vocabulary (`speech`, not a translated
word). The move cannot be undone with one press; the quote can be deleted from the work and captured again. A quote moved to a
work that is excluded from the quiz keeps its own setting.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
