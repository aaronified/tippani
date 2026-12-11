-- 0108 — three per-reader lists the Android app's ebook reader keeps, so a word saved, a page bookmarked or a place
-- reached on the phone is the server's too, and one added on the server is the phone's (ADR-0970).
--
-- saved_words: a word looked up in the reader's dictionary and kept. `entry` is the dictionary's own entry copied at
-- save time, as JSON text, so the word still opens with no network; it is stored as the phone sent it and never parsed
-- here. One row per (reader, language, lower-cased word): saving the same word again is the same row.
--
-- bookmarks: a page the reader marked. `location` is an EPUB CFI or a PDF page and is opaque to the server. One row per
-- (reader, work, location).
--
-- reading_progress: where the reader is in one FILE of one work, per format, because the EPUB and the PDF of a book are
-- two places. THIS IS NOT koreader_progress (0100). That table is keyed by KOReader's partial MD5 of the file, has no
-- work, and is written by server clock for an e-reader whose clock is wrong; the phone knows the work and wants its own
-- clock's order, so the two cannot share a key. A third list of "where am I" beside the second is the price, and it is
-- paid once, here, rather than in a column that means two things.
--
-- work_id points at books(id) with ON DELETE CASCADE: a book's bookmarks and place go with it, and a bin restore puts
-- the book back through the snapshot (these tables are in accountTables, after books). A saved word's work is only
-- where it was found, so deleting the work SETS NULL and keeps the word.
--
-- No CHECK on `language` or `format`: both are open vocabularies (a new dictionary language or file type is not a schema
-- change); the handlers bound their length and shape.
CREATE TABLE saved_words (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  language   TEXT    NOT NULL,
  word       TEXT    NOT NULL,
  note       TEXT    NOT NULL DEFAULT '',
  entry      TEXT    NOT NULL DEFAULT '',
  work_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
  created_at TEXT    NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE UNIQUE INDEX saved_words_unique ON saved_words (user_id, language, lower(word));
CREATE INDEX saved_words_by_user ON saved_words (user_id, created_at DESC, id DESC);

CREATE TABLE bookmarks (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  work_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  location   TEXT    NOT NULL,
  label      TEXT    NOT NULL DEFAULT '',
  pin        TEXT    NOT NULL DEFAULT '',
  excerpt    TEXT    NOT NULL DEFAULT '',
  chapter    TEXT    NOT NULL DEFAULT '',
  fraction   REAL    NOT NULL DEFAULT 0,
  created_at TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE UNIQUE INDEX bookmarks_unique ON bookmarks (user_id, work_id, location);

CREATE TABLE reading_progress (
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  work_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  format     TEXT    NOT NULL,
  location   TEXT    NOT NULL DEFAULT '',
  fraction   REAL    NOT NULL DEFAULT 0,
  device     TEXT    NOT NULL DEFAULT '',
  updated_at TEXT    NOT NULL,
  PRIMARY KEY (user_id, work_id, format)
);
