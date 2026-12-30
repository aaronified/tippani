# ADR-0995: A name several people share is asked about, and never guessed

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted and built in the server (feature `person-choices`, API revision 35) and on the web; the Android screens
  are a separate change. It replaces the "most-published namesake" fallback of the author lookup, and narrows
  [ADR-0990](ADR-0990-A-Speaker-Is-Looked-Up-By-Name-And-Only-One-Clear-Person-Answers.md): Wikipedia's one article at a name
  no longer settles it when other people carry the name too. Of a signature the app could not find, I said: "This exists, but
  the lookup is inable to find this." Then: "Then just let the user select, no? The pending choices can live somewhere in the
  checks. The selection shall spell out their full names, birth year, year of death, image, signature, at most 5 books,
  whatever of these are available for each option. And when choosing, i should also be able to see which work the person is
  related to." And: "Same thing for directors, game studios, actors, speakers, etc. All people, same type of choice."

**The defect.** Open Library holds several authors named exactly "Bhagat Singh". With no book of the reader's on any of
them, the lookup took the one with the most works: a record mixing the revolutionary's books with computer textbooks, naming
no Wikidata item, so no signature could be found. The revolutionary's own record names Q377808, which has one.

**Decided.** For every kind of person (author, translator, editor, speaker, actor, director, studio, publisher), a by-name
lookup asks its suppliers for everybody of the name. The question is about two or more **different** people, not two or more
records:

- The same person in two suppliers counts once, joined by the Wikidata id or another id one supplier gives for the other.
  Names are compared without case, accents, punctuation or spacing.
- A record is **identified** when it has a Wikidata id, a year of birth, death or founding, a picture, a description or a
  biography. Otherwise it is **bare**: a name and some titles.
- A record with no Wikidata id whose years are all one namesake's, and exactly one namesake's, is that person. Open Library's
  second "Rabindranath Tagore", which says only that he died in 1941, is the poet.
- Where anybody of the name is identified, a bare record is neither offered nor counted, unless it holds a work of the
  reader's that credits the name.

Then:

1. A film's or game's own cast or crew that names an actor or director by id has said who they are. Nothing is asked.
2. One person left: filled in.
3. Several, and exactly one of the identified has among their works a work of the reader's that credits the name: filled in.
   Where none of them is identified, exactly one holding such a work settles it. A bare record is never taken by itself over
   identified namesakes, which would be the defect again.
4. Otherwise a question is kept (migration 0114) with up to eight people, those the library knows something of first, then
   those with the most to show. Nothing about that name is filled from a by-name lookup while it waits.

**A speaker** is asked of Open Library and Wikidata. Where neither has anybody of exactly that name and a TMDB key is set,
TMDB is asked too, for people of exactly that name only: one is filled in, two or more are offered in the same question, and
a near name is nobody. Its search answers with whoever is nearest, so the first of its answers is never taken for a speaker,
by this lookup or by the link lookup.

A supplier that answers the people search with 429 or 503 is asked again, twice at most, after the wait its `Retry-After`
names (one second where it names none), within the request. One that asks for more than five seconds is not asked again:
asking sooner than it said would spend both retries on two more refusals.

Each option keeps the name, years, a line of description, a picture, a signature, up to five works, how many works the
person has and the suppliers it came from. That count is never the suppliers' counts added up, which would count a work two of
them list twice: it is the number of different titles where every record listed all it counts, and otherwise the largest
count (Wikidata's notable works are never all of them). The list is headed by what it holds (books, games, or "Known for"),
and a studio's or a publisher's record and question say company where a person's say person; the question shows the reader's own works crediting the name. It is answered by picking one, by "None of these", which
is not asked again, or by pasting a Wikipedia, Wikidata, Open Library or TMDB link. Waiting questions are listed by
`GET /people/choices`. "Not this person?" (`POST /people/id/{id}/choices`) asks afresh for a record that already has an
identity, which is how a wrong one is put right. Nothing is re-asked on upgrade: a record with an identity keeps it, and a
later lookup that leads to somebody else by name asks about that identity instead.

**Crossing that question out leaves no trace.** A question "Not this person?" raises on a record that has an identity is set
aside (state `asked`): answered by its id, but not listed, not counted and in no lookup's way. Asking again replaces it. A
question that was already waiting, or answered "None of these", stays as it was.

**Choosing over an earlier answer** replaces the identity and what was fetched for it. A picture or a signature recorded as
uploaded or picked by the reader is kept, and so is one whose source was never recorded, which cannot be told from an upload.
A link the reader typed is kept, unless it is the old identity's own page. Biography, birth and death years carry no record
of who wrote them: they are replaced when the record had an identity, and only filled where empty when it had none. So the
chooser says, above the choices, that choosing replaces the biography and years, wherever the record has an identity and
either (`replaces` on the question). "None of these" over a record that already holds something says it was kept, not left
blank (`filled`).

**What it costs.** A lookup of a new name now searches Wikidata beside the role's own supplier and reads up to twelve people
from each, and a supplier that does not answer fails the whole lookup: a list built from the rest would be offered as
everybody. Famous names are asked about too. Without a TMDB or IGDB key an actor, director or studio gets nothing by name,
as before, and so is not asked about. Records of one person that state no year and name no Wikidata item are bare beside an
identified one, and are dropped. A record with years and no Wikidata item is merged only where exactly one other record of
the name states all those years: two that state the same years and nothing else are read as one, while a person with two such
copies beside their own record can still be offered more than once. Two different people with the same name and the same
years, one of them with no Wikidata item, would be read as one.

**On the web** the waiting names are a third tab of Checks with their count, which the Checks row of the sidebar and the ☰
menu carries too, beside the stray marks' own, and one chooser answers all of them. The
person's record has "Not this person?", every Fetch a reader presses on a shared name opens the chooser, and the bulk fill
and the re-check count the names they leave and lead to the tab. On a phone the chooser is a screen of its own even from
inside a record's panel, because eight cards of portraits and signatures do not fit a sheet over half of it.

**The options are a cache.** An account's bin keeps the questions and what was answered, not the options or their pictures;
a waiting question with nothing to offer is neither listed nor in the way, and the next lookup asks again.

**Rejected:** taking the person Wikipedia means by the name, which decides for a reader whose book is by somebody else;
keeping the most-published fallback for names with one famous bearer, which is the guess this replaces; and asking on screen
as each name is looked up, which a bulk fetch over hundreds of names cannot do.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
