# ADR-0990: A speaker is looked up by name, and only one clear person answers

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

**Decided.** A speaker's Fetch asks English Wikipedia and Wikidata who the name is, and takes the picture, the birth and
death years, a description, the signature and the two links from them (issue #243). The answer is taken only when all of
these hold:

- English Wikipedia has an article at exactly that name, redirects followed, and it is not a disambiguation page;
- the article's Wikidata item is a human;
- the name is the article's title, or one of the item's English or all-language names.

Otherwise nothing is taken from either, and the Open Library lookup a speaker had before still runs.

**Why.** An author is told from a namesake by the books the reader has. A speaker has no book, and was sent to Open Library
with no titles, which gave a well-known public figure a link and nothing else. A name alone is not a person, so the rule
leans on what Wikipedia's editors have already decided: where one person owns a name the article sits at it, and where
several share it a list does. The other two conditions keep out "Mom", which leads to the article on mothers, and a name
that redirects to the article of a spouse or a parent.

**What it does not do.** A private person who shares their exact name with the one person Wikipedia has at it will be given
that person's life; the reader can remove it. Only English Wikipedia is asked, so a name written in another script usually
finds nothing. A Re-verify of a speaker asks the same way. The row's link lookup still asks TMDB.

**Rejected:** accepting only a name that one human in all of Wikidata holds, which finds nobody for Winston Churchill,
whose name the prime minister shares with a novelist and others; and taking the first search result, which is a guess.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
