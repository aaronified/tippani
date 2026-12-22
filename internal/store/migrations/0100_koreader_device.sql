-- 0100: a KOReader device (ADR-0953). Three additions, all forward-only.
--
-- device_tokens.scope: what a credential may do. Every token minted so far is the
-- phone app's and keeps working as it did ('app'). A KOReader's ('koreader') opens
-- /api/koreader/v1/ and nothing else, so a credential typed onto an e-reader that is
-- lost or lent cannot read the library.
ALTER TABLE device_tokens ADD COLUMN scope TEXT NOT NULL DEFAULT 'app';

-- The furthest-read position of a book a KOReader has opened, one row per reader and
-- book. `doc` is KOReader's partial MD5 of the file: the same bytes hash the same on
-- every device, which is the whole fix for matching by file name. `position` is KOReader's
-- own position string and is opaque here: only a KOReader reads it back. The newest write
-- wins, by the server's clock and not the device's, because an e-reader's clock is often
-- wrong. No book id: Tippani does not hash its own files yet, so nothing links a row to a
-- work until it can.
CREATE TABLE koreader_progress (
  user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  doc         TEXT    NOT NULL,
  position    TEXT    NOT NULL DEFAULT '',
  percentage  REAL    NOT NULL DEFAULT 0,
  device_name TEXT    NOT NULL DEFAULT '',
  updated_at  TEXT    NOT NULL DEFAULT (datetime('now')),
  PRIMARY KEY (user_id, doc)
);

-- Which of a book's notes were already sent on, by a hash of the note's own words. The
-- plugin sends a book's whole set each time it closes the book; this is what keeps the
-- import queue from filling with the same highlights again. A hash and not the text, so
-- the queue stays the one place the words are kept.
CREATE TABLE koreader_sent (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  doc     TEXT    NOT NULL,
  hash    TEXT    NOT NULL,
  PRIMARY KEY (user_id, doc, hash)
);
