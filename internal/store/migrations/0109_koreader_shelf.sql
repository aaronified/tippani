-- 0109: a KOReader's shelf, and the partial MD5 that links its files to works (ADR-0972). Forward-only.
--
-- ko_md5 is KOReader's partial MD5 of the file a work_sources row points at (internal/koreader): the name
-- a KOReader gives the same bytes on every device. Computed when a mounted ebook is attached, or lazily the
-- first time something asks, and kept with the size and modification time it was computed at, so a later
-- look skips a file that has not changed. Empty means not computed yet. A cache, not a record: a restored
-- account recomputes what it lacks, and nothing is lost by it.
ALTER TABLE work_sources ADD COLUMN ko_md5       TEXT    NOT NULL DEFAULT '';
ALTER TABLE work_sources ADD COLUMN ko_md5_size  INTEGER NOT NULL DEFAULT 0;
ALTER TABLE work_sources ADD COLUMN ko_md5_mtime INTEGER NOT NULL DEFAULT 0;
CREATE INDEX idx_work_sources_ko_md5 ON work_sources(user_id, ko_md5) WHERE ko_md5 != '';

-- The book a kept position belongs to, once a hash says so (0100 had none to give). NULL is "no book of
-- this reader's has this hash"; a book's deletion lets go of it rather than leaving an id that may be
-- handed to another book.
ALTER TABLE koreader_progress ADD COLUMN book_id INTEGER REFERENCES books(id) ON DELETE SET NULL;

-- Which books a reader put on which KOReader's shelf. The device is kept by NAME, not by its token's id:
-- a credential is deliberately not restored with an account (it is in accountSkipTables) and a device
-- paired again under the same name should find its shelf where it left it. A book only, because a
-- KOReader opens ebooks; a work with no file in a library folder cannot be put on a shelf (the handler
-- refuses it), and a file that goes missing later simply is not listed to the device.
CREATE TABLE koreader_shelf (
  user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  device_name TEXT    NOT NULL,
  book_id     INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  added_at    TEXT    NOT NULL DEFAULT (datetime('now')),
  PRIMARY KEY (user_id, device_name, book_id)
);
CREATE INDEX idx_koreader_shelf_book ON koreader_shelf(book_id);

-- When a KOReader first did each thing the setup page ticks off: sent a place, sent notes. Empty until it
-- has. On the credential, which is revoked with the device, so a device paired again starts unheard-from.
ALTER TABLE device_tokens ADD COLUMN ko_progress_at TEXT NOT NULL DEFAULT '';
ALTER TABLE device_tokens ADD COLUMN ko_notes_at    TEXT NOT NULL DEFAULT '';
