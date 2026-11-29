-- 0096: the Audiobookshelf (ABS) integration, ADR-0937.
--
-- The server signs in to a reader's own ABS, mirrors its books into the library and keeps listening progress the same
-- both ways. Two tables, both per reader and both gone with the reader.
--
-- abs_connections: one row per reader. The address, the account name on ABS and the token pair ABS issued. The
-- password is typed once, used for one sign-in and never kept. ABS refresh tokens ROTATE: a refresh token works once
-- and the answer carries the next one, so the pair is written back before the next call is made and only one refresh
-- runs at a time per connection. `libraries` is the JSON array of chosen library ids, empty until the reader ticks one.
-- `needs_login` is set when ABS refused the refresh token: the pair is useless and the reader signs in again.
-- last_run_at / last_outcome / last_message say what the latest sync did, in plain words.
CREATE TABLE abs_connections (
  user_id       INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  address       TEXT    NOT NULL,
  username      TEXT    NOT NULL DEFAULT '',
  abs_user_id   TEXT    NOT NULL DEFAULT '',
  access_token  TEXT    NOT NULL DEFAULT '',
  refresh_token TEXT    NOT NULL DEFAULT '',
  libraries     TEXT    NOT NULL DEFAULT '[]',
  needs_login   INTEGER NOT NULL DEFAULT 0,
  last_run_at   TEXT    NOT NULL DEFAULT '',
  last_outcome  TEXT    NOT NULL DEFAULT '',   -- '' | ok | failed
  last_message  TEXT    NOT NULL DEFAULT '',
  created_at    TEXT    NOT NULL DEFAULT (datetime('now'))
);

-- abs_editions: one ABS item linked to one book.
--   matched_by  strong   joined to a book that was already there (same title, same first author)
--               created  a new book was made for it
--               weak     a new book was made although a book of the same title with no author to compare existed:
--                        a possible duplicate, named in the sync's log, never merged by the server
--   state       linked | missing (ABS no longer lists it; the book and its quotes stay) | dismissed (the book was
--               deleted, so the item is not made again)
--   base_*      the audiobook state both sides agreed on at the last sync, the third side of the three-way compare
--               (ADR-0039 in the app). has_base is 0 until a sync has agreed on one.
--   filled      1 once the cover and details were looked for, so a book ABS has no cover for is not asked again
--               at every run.
CREATE TABLE abs_editions (
  id            INTEGER PRIMARY KEY,
  user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  item_id       TEXT    NOT NULL,
  library_id    TEXT    NOT NULL DEFAULT '',
  book_id       INTEGER NOT NULL,
  matched_by    TEXT    NOT NULL DEFAULT 'created',
  state         TEXT    NOT NULL DEFAULT 'linked',
  has_base      INTEGER NOT NULL DEFAULT 0,
  base_status   TEXT    NOT NULL DEFAULT '',
  base_progress INTEGER NOT NULL DEFAULT 0,
  filled        INTEGER NOT NULL DEFAULT 0,
  created_at    TEXT    NOT NULL DEFAULT (datetime('now')),
  UNIQUE (user_id, item_id)
);
CREATE INDEX idx_abs_editions_book ON abs_editions(book_id);

-- Deleting a book does not delete its edition: the item stays known, as dismissed, so the next sync does not make the
-- book again. SQLite cannot point abs_editions.book_id at books with a cascade and keep this meaning.
CREATE TRIGGER abs_editions_book_ad AFTER DELETE ON books BEGIN
  UPDATE abs_editions SET state = 'dismissed' WHERE book_id = old.id;
END;
