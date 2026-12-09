-- 0101: the Grimmory integration, ADR-0954 and ADR-0955.
--
-- The server signs in to a reader's own Grimmory, mirrors its books into the library and learns which file types each
-- book is held in. Three tables, all per reader and all gone with the reader. It is the shape of 0096 (Audiobookshelf).
--
-- grimmory_connections: one row per reader. The address, the account name and the token pair Grimmory issued. The password
-- is typed once, used for one sign-in and never kept. `libraries` is the JSON array of chosen library ids, empty until the
-- reader ticks one. `needs_login` is set when Grimmory refused the refresh token: the pair is useless and the reader signs
-- in again. last_run_at / last_outcome / last_message say what the latest sync did, in plain words.
CREATE TABLE grimmory_connections (
  user_id       INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  address       TEXT    NOT NULL,
  username      TEXT    NOT NULL DEFAULT '',
  access_token  TEXT    NOT NULL DEFAULT '',
  refresh_token TEXT    NOT NULL DEFAULT '',
  libraries     TEXT    NOT NULL DEFAULT '[]',
  needs_login   INTEGER NOT NULL DEFAULT 0,
  last_run_at   TEXT    NOT NULL DEFAULT '',
  last_outcome  TEXT    NOT NULL DEFAULT '',   -- '' | ok | failed
  last_message  TEXT    NOT NULL DEFAULT '',
  created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
);

-- grimmory_editions: one Grimmory book linked to one Tippani book.
--   matched_by  strong   joined to a book that was already there (same ISBN, or same title and same first author)
--               created  a new book was made for it
--               weak     a new book was made although a book of the same title with no author to compare existed:
--                        a possible duplicate, named in the sync's log, never merged by the server
--   state       linked | missing (Grimmory no longer lists it; the book and its quotes stay) | dismissed (the book was
--               deleted, so the item is not made again)
--   filled      1 once the cover and details were looked for, so a book Grimmory has no cover for is not asked again at
--               every run.
--   read_status, personal_rating, rating   what Grimmory held at the last sync, KEPT AS READ AND NOT APPLIED TO THE BOOK.
--               They are the INHERITED values of ADR-0954: a book the reader has not rated shows them, and nothing in
--               this release writes them over anything. personal_rating is Grimmory's own integer scale, whose range its
--               reference does not state, and NULL says there is none (which is not a rating of 0). rating is the
--               metadata rating, 0 when there is none. This release never writes to Grimmory.
CREATE TABLE grimmory_editions (
  id              INTEGER PRIMARY KEY,
  user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  item_id         TEXT    NOT NULL,
  library_id      TEXT    NOT NULL DEFAULT '',
  book_id         INTEGER NOT NULL,
  matched_by      TEXT    NOT NULL DEFAULT 'created',
  state           TEXT    NOT NULL DEFAULT 'linked',
  filled          INTEGER NOT NULL DEFAULT 0,
  read_status     TEXT    NOT NULL DEFAULT '',
  personal_rating INTEGER,
  rating          REAL    NOT NULL DEFAULT 0,
  created_at      TEXT    NOT NULL DEFAULT (datetime('now')),
  UNIQUE (user_id, item_id)
);
CREATE INDEX idx_grimmory_editions_book ON grimmory_editions(book_id);

-- grimmory_formats: the file types a book is held in, one row per format and extension. This is what the library screen
-- draws as pills; a book with no row here and no file anywhere is annotation only. `format` is Grimmory's own bookType in
-- lower case (pdf, epub, cbx, fb2, mobi, azw3, audiobook), `extension` the file's own (epub, cbz, m4b) or ''. `source`
-- says who told Tippani, so a later source (a KOReader, a library scan) can add its own rows beside these without
-- reading them as Grimmory's.
--
-- It points at its edition with a real foreign key, so a removed edition takes its formats with it, and carries the
-- book id and the reader beside it for the book's JSON. The rows come and go with a sync, and the book's list row shows
-- them, so they feed the phone's change log (below).
CREATE TABLE grimmory_formats (
  id         INTEGER PRIMARY KEY,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  edition_id INTEGER NOT NULL REFERENCES grimmory_editions(id) ON DELETE CASCADE,
  book_id    INTEGER NOT NULL,
  format     TEXT    NOT NULL,
  extension  TEXT    NOT NULL DEFAULT '',
  size_kb    INTEGER NOT NULL DEFAULT 0,
  source     TEXT    NOT NULL DEFAULT 'grimmory',
  UNIQUE (edition_id, format, extension)
);
CREATE INDEX idx_grimmory_formats_book ON grimmory_formats(book_id);

-- Deleting a book does not delete its edition: the item stays known, as dismissed, so the next sync does not make the
-- book again. SQLite cannot point grimmory_editions.book_id at books with a cascade and keep this meaning. Its formats
-- go, because a book that is gone is held in no format.
CREATE TRIGGER grimmory_editions_book_ad AFTER DELETE ON books BEGIN
  UPDATE grimmory_editions SET state = 'dismissed' WHERE book_id = old.id;
  DELETE FROM grimmory_formats WHERE book_id = old.id;
END;

-- A book's list row (GET /books, and so GET /sync/changes) carries its formats, so a change to them is a change to the
-- book. Same shape as 0098's book_genres triggers: a live bump asks the real table whether the book still exists, so a
-- cascade's cleanup never overwrites a tombstone with a change.
CREATE TRIGGER sync_grimmory_formats_ai AFTER INSERT ON grimmory_formats BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;
CREATE TRIGGER sync_grimmory_formats_au AFTER UPDATE ON grimmory_formats BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id IN (NEW.book_id, OLD.book_id);
END;
CREATE TRIGGER sync_grimmory_formats_ad AFTER DELETE ON grimmory_formats BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = OLD.book_id;
END;
