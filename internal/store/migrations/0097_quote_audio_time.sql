-- 0097: a book highlight can say WHEN in the audiobook it was said, ADR-0943.
--
-- A reader who bookmarks a clip of an audiobook and selects a portion of it keeps three facts the quote could not hold:
-- the portion's start and end (seconds into the audiobook), the chapter it starts in, and the chapter it ends in when
-- that is another one. "Play from here" in the phone app needs the start as a NUMBER, so the server stores numbers.
--
-- WHY NOT THE EXISTING LOCATORS. `location` and `chapter` are free text and stay the reader's own words (a printed
-- page, "The Fall"). `chapter_no` is a REAL where 0 means absent, and a clip in an audiobook's first chapter starts at
-- index 0 and at second 0: "absent" and "zero" are different answers here. A film line's `timestamp` is HH:MM:SS text
-- on the dialogues table, not on a book's highlight. So these are new columns, all NULL or '' for every row that
-- exists, and nothing is backfilled.
--
--   audio_start, audio_end       seconds into the audiobook, REAL, NULL when the highlight has no audio position.
--                                audio_end is NULL for a point rather than a span.
--   audio_chapter_no/_title      the chapter the portion starts in: Audiobookshelf's own chapter index (0-based) and
--                                the title it gave. The quote is filed under this one.
--   audio_end_chapter_no/_title  the chapter it ends in, only when that is a different one, so a NULL means "the
--                                same chapter".
--   audio_item_id                the Audiobookshelf library item the seconds were measured in. A book can be linked
--                                to more than one item (abs_editions has no unique book_id) and two editions of one
--                                book do not share a timeline, so the item is stored with the time.
--
-- Titles are NOT NULL DEFAULT '' like every text column added since 0047; the numbers are nullable because 0 is real.
ALTER TABLE annotations ADD COLUMN audio_start          REAL;
ALTER TABLE annotations ADD COLUMN audio_end            REAL;
ALTER TABLE annotations ADD COLUMN audio_chapter_no     INTEGER;
ALTER TABLE annotations ADD COLUMN audio_chapter        TEXT NOT NULL DEFAULT '';
ALTER TABLE annotations ADD COLUMN audio_end_chapter_no INTEGER;
ALTER TABLE annotations ADD COLUMN audio_end_chapter    TEXT NOT NULL DEFAULT '';
ALTER TABLE annotations ADD COLUMN audio_item_id        TEXT NOT NULL DEFAULT '';
