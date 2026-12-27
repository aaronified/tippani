-- 0113: a work may hold the month and day of its year, ADR-0993.
--
-- A book has a first publication date and a film a release date, and only the year had anywhere to go. The owner: "A work
-- may also have a date (e.g. a first publication date)."
--
-- BESIDE THE YEAR AND NOT INSTEAD OF IT. published_year and release_year stay integers, signed for BCE (0030), because
-- sorting, the stats timeline, matching an import to a work and every client read them. A single text date would have made
-- each of those parse it, and a client that only knows the year would have lost the year with it. So the column holds the
-- rest: '' (the year is all there is), 'MM', or 'MM-DD'. It means nothing without the year and goes when the year goes.
--
-- TEXT AND NOT TWO INTEGERS: the three shapes are the whole vocabulary, and a day with no month cannot be spelled.
--
-- Validated in Go against the calendar (normalizeWorkMD), with no CHECK, on the same terms as the dates beside it.
ALTER TABLE books ADD COLUMN published_md TEXT NOT NULL DEFAULT '';
ALTER TABLE movies ADD COLUMN release_md TEXT NOT NULL DEFAULT '';

-- The import queue sits in the middle of the Markdown round trip (0112 says why), so it carries the pair too. One column
-- for both kinds, beside the one release_year both kinds already share there.
ALTER TABLE staged_works ADD COLUMN release_md TEXT NOT NULL DEFAULT '';
