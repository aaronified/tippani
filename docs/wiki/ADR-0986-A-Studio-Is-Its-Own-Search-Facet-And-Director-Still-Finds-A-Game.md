# ADR-0986: A studio is its own search facet, and `director:` still finds a game

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

A game's studio lives in the column that holds a film's director. The record page already called it a studio; Search and
Metadata went on saying "director" (issue #180).

**THERE IS A `studio:` FACET.** It matches games only. The vocabulary offers a studio under `studios` and no longer under
`directors`, so a studio is offered once, by its own name. Search's results list "Studios" apart from "Directors".

**`director:` MATCHES WHAT IT MATCHED BEFORE, GAMES INCLUDED.** A chip, a saved filter or a fill rule written before
`studio:` existed names a studio as a director, and narrowing `director:` to films would empty it with nothing on screen
saying why. The word is wrong on such a chip and the rows are right.

**THE COLUMN IS NOT SPLIT.** `media_type` already says which reading a row takes. A second column would need a migration,
and every importer and export would have to choose between the two.

See also: [ADR Index](ADR-Index.md) · [Design decisions](Design-decisions.md) · [Home](Home.md)
