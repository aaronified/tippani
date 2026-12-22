-- 0104: provider ratings, ADR-0963.
--
-- The ratings of the sites a source looks a book up on (Goodreads, Hardcover, Amazon, ...), which Grimmory carries in a book's
-- metadata. They are what that provider thinks, kept beside the book. They are NOT the reader's own rating and are never
-- shown in its place (the owner, 9 December 2026: "Public rating can be added in Tippani, as provider ratings. Will come via
-- grimmory"), so nothing here touches books.rating_book / rating_audio or what 0102 inherits.
--
--   provider  the site, in lower case: goodreads, hardcover, amazon, audible, applebooks, douban, lubimyczytac, ranobedb
--   value     the mean, out of `scale` (5 or 10); always above 0, a missing rating has no row
--   rating_count  how many ratings it is the mean of, 0 when the source does not say
--   source    who told Tippani: grimmory. A later source can add its own rows beside these.
--
-- One row per book, provider and source. A sync replaces an edition's rows as a set, so a rating Grimmory stops carrying goes
-- away. The rows point at their edition with a real foreign key (a removed edition takes its ratings with it) and carry the
-- book and the reader beside it for the book's JSON, as grimmory_formats does.
CREATE TABLE provider_ratings (
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  edition_id INTEGER NOT NULL REFERENCES grimmory_editions(id) ON DELETE CASCADE,
  book_id    INTEGER NOT NULL,
  provider   TEXT    NOT NULL,
  value      REAL    NOT NULL CHECK (value > 0),
  scale      INTEGER NOT NULL CHECK (scale IN (5, 10)),
  rating_count INTEGER NOT NULL DEFAULT 0,
  source     TEXT    NOT NULL DEFAULT 'grimmory',
  PRIMARY KEY (book_id, provider, source)
);
CREATE INDEX idx_provider_ratings_edition ON provider_ratings(edition_id);

-- A deleted book is held by no provider's rating. (Its edition stays, as dismissed, so the next sync does not make the book
-- again; see 0101.)
CREATE TRIGGER provider_ratings_book_ad AFTER DELETE ON books BEGIN
  DELETE FROM provider_ratings WHERE book_id = old.id;
END;

-- A book's list row carries its provider ratings, so a change to them is a change to the book. Same shape as 0101's format
-- triggers: a live bump asks the real table whether the book still exists, so a cascade's cleanup never overwrites a
-- tombstone with a change.
CREATE TRIGGER sync_provider_ratings_ai AFTER INSERT ON provider_ratings BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;
CREATE TRIGGER sync_provider_ratings_au AFTER UPDATE ON provider_ratings BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id IN (NEW.book_id, OLD.book_id);
END;
CREATE TRIGGER sync_provider_ratings_ad AFTER DELETE ON provider_ratings BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = OLD.book_id;
END;
