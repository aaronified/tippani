# ADR-0993: A date is picked on wheels, and a work keeps its month and day beside its year

Source of truth: this wiki page.

- **Area:** [Later decisions, in the order they were made](ADR-Index.md#later-decisions)
- **Status:** Accepted

## The picker

**Decided.** The picker behind `DateField` (ADR-0992) is a panel of wheels: Day, Month, Century, Decade, Year. Each turns by
itself, by thumb, mouse or keyboard. The date is written out above them, CE/BCE and Circa sit under it where the field has
them, and nothing changes until **Use** is pressed. `—` on Day and Month keeps a coarser date, and a field that needs a whole
date has none. A wheel offers only what the field can hold. There is no year 0: with century and decade at 0 the Year wheel
starts at 1, and a year turned to 0 becomes 1. The owner chose it from a playable mockup: *"Wheels are the correct way."*

**Instead of.** The calendar grid it replaces went month by month, so a reader after another decade or century had to climb
levels. Buttons that jump a decade or a century were mocked up and turned down as not intuitive.

A wheel is a spinbutton to a keyboard and a screen reader: the arrow keys move to the row above or below, as they are drawn,
and typing a number or a month's name chooses it.

## A work's month and day

**Decided.** `books.published_md` and `movies.release_md` hold `''`, `MM` or `MM-DD` beside `published_year` and
`release_year` (migration 0113). The year stays an integer in the column every sort, count and match already reads. The month
and day need a year, follow the calendar (30 February is refused), and belong to that year: any change of year that does not
bring its own drops them. A save that does not mention them leaves them while the year is the same, so a client that has never
heard of the fields cannot erase them.

**For a client.** `published_md` (books) and `release_md` (films, shows, games) are strings: `""`, `"MM"` or `"MM-DD"`.

- Every read of a work carries them, `GET` of one and of the list alike, so the list a client syncs from has them.
- `POST /books` and `POST /movies` take them; they need the year in the same body.
- `PUT` of a work: left out (or `null`), the stored value stays while the year is the same and is dropped when the year
  changes. Sent, it is stored after the check; `""` clears it. A value the calendar does not have, or one with no year, is a
  `400`.
- A lookup candidate carries the field of its kind where its source gives one.
- `field_sources` on a work holds `published_md` or `release_md` with source `manual` once the reader has set or cleared it.
  A form that offered a supplier's day and had the reader take it out before saving sends `""` with
  `sources: {"published_md": "manual"}`.
- A re-verify difference in one of the two fields carries `yours: true` where the reader decided it: offer it unticked.
- A staged import row carries `release_md`, for a book as for a film.
- A re-verify offers a difference in a field of the same name whose value is the whole date, `"YYYY-MM"` or `"YYYY-MM-DD"`
  (`-0399-03-04` before the common era). Applying it writes only where that year is the work's own, so taking a new year
  means sending both fields.

**Lookups fill them**, under five rules: only as precise as the source is, never a `01` for what it does not say; only where
the source's year is the one the work keeps; never over a date already there; never where the reader set or cleared one; and
through one function, `fillWorkDate`, which the sweep below uses too.

**What the reader did stays.** Saving a month and day, changing one, or removing one (by clearing it, typing a year over the
whole date, or giving many works a new year at once) marks the field as theirs (`work_field_source`, the same record behind
the "you" tag). The mark outlives the year. No lookup, sync, fill of what is empty or later sweep writes there again. A year
typed on a work whose month and day they never touched has no mark and can be filled. A re-verify still shows the source's
date, unticked, and ticking it is the reader's choice, which removes the mark. One thing comes over regardless: a book whose
year changes in Grimmory takes Grimmory's whole date, since that is the reader's own entry there.

| Source | What it gives |
|---|---|
| Google Books | `publishedDate`: a day, a month or a year |
| TMDB | `release_date`, `first_air_date` |
| TheTVDB | `firstAired`, on a title's details, where it falls in the title's year |
| IGDB | a release date whose format says a day or a month |
| Wikidata (games) | publication date, to its stated precision |
| Letterboxd | the film's release date |
| Grimmory | `publishedDate`, except 1 January |
| Audiobookshelf | `publishedDate`, where it agrees with `publishedYear` |
| EPUB and MOBI files | `dc:date`, except 1 January and a time of day other than midnight |
| Markdown export and import | `month_day` |

Open Library gives a first publication year only, and Amazon and IMDb imports give no more than that. A PDF's date is the
file's, not the work's. 1 January is left out where a file or a server has no way to say "the year only" and writes that day
instead.

**Instead of.** One date column in place of the year, which every sort, filter and match would have had to learn; and asking
the reader to retype what a lookup already told the app.

## The sweep over existing works

**Decided.** **Find dates** on Metadata › Works starts a job (kind `dates`, `POST /jobs`) over the reader's works that have a
year and no month and day. The owner: *"Once the update lands, do a full sweep on all existing works for dates."* Nothing
starts it but that press. It runs on the server, so closing the tab does not stop it, and it can be run again.

It asks only what a work is already linked to by a stored id, never a title search, because nobody is there to see that a
title search answered with another work. It writes through `fillWorkDate` alone, so the rules above hold.

| Linked to | Asked | Why |
|---|---|---|
| an attached EPUB or MOBI | yes | read on the server, with no network |
| a Grimmory or Audiobookshelf edition | yes | the reader's own server |
| a Google Books volume, or an ISBN | yes | Google Books states a day, a month or a year |
| a TheTVDB, TMDB or IGDB record | yes | as a lookup reads them |
| an Open Library id or an ASIN | no | read for the year alone |
| an IMDb id | no | nothing is fetched by it |
| an attached PDF or text file | no | no date of the work is read from it |

A work's sources are asked until one gives a day of the work's year; a month is kept while the others are asked. Each work
ends as one of five: filled; year disagrees (both are shown and nothing changes); could not fetch, with why; no date found;
or no linked source. A work whose month and day the reader set or cleared is not asked about, and is counted. The job waits
half a second between requests, stops asking a source after five failures in a row or its quota, and sends nothing when
`TIPPANI_OFFLINE` is set.

**For a client.** `POST /jobs` `{"kind": "dates", "params": {}}`. The counts are `filled`, `disagree`, `failed`, `none`,
`unlinked` and `kept`; `GET /jobs/{id}/result` adds `works`, one row each, with `type`, `id`, `title`, `outcome`, `year`, and
where they apply `md`, `source`, `source_year`, `source_md`, `asked`, `cannot` and `problems` (`source`, `why`).

**Instead of.** Running it once as an upgrade step: the lookups go to suppliers under the reader's keys and can fail, so it is
a job the reader starts, watches and starts again.

**What follows.** A cleared date is not marked in a Markdown export, so the same file imported into an empty library can be
filled there. IGDB's format names are taken from its published type definitions and have not been checked against a live
answer; if they differ, nothing is filled.

See also: [ADR Index](ADR-Index.md) · [ADR-0992](ADR-0992-One-Template-Per-Kind-Of-Field-And-Every-Date-Is-Typed-Into-The-Same-One.md) · [Home](Home.md)
