-- 0095 — A BOOK'S AUDIOBOOK HAS ITS OWN SHELF STATE AND ITS OWN READS.
--
-- Until now a book had one status and one read log, and listening to the audiobook and reading the text were the same
-- thing to it. They are not: someone can have finished the text years ago and be a third of the way through the audio.
--
-- books.status / progress / pos* and every existing work_reads row are the TEXT form (ebook or physical) and are not
-- touched. The audiobook gets two columns of its own, with the same vocabulary as status:
--
--   books.audio_status    '' | reading | paused | abandoned | completed
--   books.audio_progress  0-100
--
-- No CHECK, as in 0024: the values are validated in app code (normalizeStatus in httpapi).
--
-- A read belongs to one form. work_reads.format is 'text' or 'audio'; every existing row is 'text', and so is every read
-- of a film or a show, which have no audiobook. "At most one open read per work" is now per work and form, enforced in
-- app code as before.
ALTER TABLE books ADD COLUMN audio_status   TEXT    NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN audio_progress INTEGER NOT NULL DEFAULT 0;

ALTER TABLE work_reads ADD COLUMN format TEXT NOT NULL DEFAULT 'text';

-- Staging carries an imported audiobook state across the approval queue, as 0024 did for status and progress. The
-- audiobook's reads ride in reads_json, each with its own format.
ALTER TABLE staged_works ADD COLUMN audio_status   TEXT    NOT NULL DEFAULT '';
ALTER TABLE staged_works ADD COLUMN audio_progress INTEGER NOT NULL DEFAULT 0;
