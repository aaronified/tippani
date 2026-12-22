-- 0103: Grimmory's annotations, ADR-0958.
--
-- The sync reads a linked book's highlights and notes from Grimmory and stages them in the import queue, where the reader
-- accepts them as with every other source. Nothing is written to Grimmory.
--
-- grimmory_annotations remembers each annotation that was seen, so a second sync stages nothing twice and a quote the reader
-- accepted or discarded does not come back. It is the same job koreader_sent does for a KOReader (0100).
--   annotation_id  Grimmory's own id for it, part of the identity: two annotations of the same words stay two
--   content_hash   of what Tippani would stage (words, note, colour, chapter): a different one is an edit
--   dedupe_hash    the hash the staged row was given, so an edit can find that row while it still waits in the queue
--   updated_at     Grimmory's own `updatedAt`, kept for the log and for a later version
--   cfi            Grimmory's EPUB position, kept and not shown: Tippani's quotes have no field that can hold one
-- One row per annotation per edition, gone with the edition and the reader. Its edition points at it with a real foreign
-- key, so a removed edition takes its annotations with it.
CREATE TABLE grimmory_annotations (
  edition_id    INTEGER NOT NULL REFERENCES grimmory_editions(id) ON DELETE CASCADE,
  user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  annotation_id TEXT    NOT NULL,
  content_hash  TEXT    NOT NULL,
  dedupe_hash   TEXT    NOT NULL,
  updated_at    TEXT    NOT NULL DEFAULT '',
  cfi           TEXT    NOT NULL DEFAULT '',
  seen_at       TEXT    NOT NULL DEFAULT (datetime('now')),
  PRIMARY KEY (edition_id, annotation_id)
);

-- When this edition's annotations were last asked for. Grimmory's book list does not say which books have any, so each run
-- asks for a bounded number of editions, the longest-unasked first ('' first), and every book is reached over a few runs.
-- This column is not part of what the phone sees, and the rating trigger of 0102 is limited to its own columns, so writing
-- it makes no change for the sync feed.
ALTER TABLE grimmory_editions ADD COLUMN annotations_at TEXT NOT NULL DEFAULT '';
