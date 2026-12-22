-- 0102: the reader's own ratings, and Grimmory's reading state and ratings carried both ways, ADR-0956 and ADR-0957.
--
-- books.rating_book / books.rating_audio: the reader's own rating of a work, one for the book and one for the audiobook, in
-- HALF STARS from 0 to 10, 0 meaning none. Tippani's rating is final (ADR-0956): a source's rating is shown only where
-- these are 0, and is never copied into them. They are new columns on purpose. books.rating (0006) is a 0 to 5 whole-star
-- column that ADR-0085 left inert, its check cannot hold a half star, and rebuilding the books table to widen it would put
-- every book at risk for a few bytes. It stays as it is and nothing reads it.
ALTER TABLE books ADD COLUMN rating_book  INTEGER NOT NULL DEFAULT 0 CHECK (rating_book  BETWEEN 0 AND 10);
ALTER TABLE books ADD COLUMN rating_audio INTEGER NOT NULL DEFAULT 0 CHECK (rating_audio BETWEEN 0 AND 10);

-- grimmory_connections.rating_scale: how many stars Grimmory's own `personalRating` counts to. Its reference does not say, so
-- it is 0 (not said) until the reader says 5 or 10. While it is 0 Tippani inherits only Grimmory's public (metadata) rating,
-- which is a known 0 to 5, and writes no rating to Grimmory at all.
-- grimmory_connections.push: the reader's switch for sending Tippani's changes to Grimmory. Off until the reader turns it on;
-- nothing is ever written to Grimmory while it is off.
ALTER TABLE grimmory_connections ADD COLUMN rating_scale INTEGER NOT NULL DEFAULT 0 CHECK (rating_scale IN (0, 5, 10));
ALTER TABLE grimmory_connections ADD COLUMN push         INTEGER NOT NULL DEFAULT 0;

-- grimmory_editions: the third side of the three-way compare of reading state (the same one abs_editions keeps for an
-- audiobook, ADR-0937). base_* is the state both sides agreed on at the last sync, in the shelf's words ('' not started,
-- reading, paused, completed, abandoned) and a percent; has_base is 0 until a sync has agreed on one. rating_pushed is the
-- half-star rating of the reader's own that was last sent to Grimmory (0 when none was), so a rating is sent when it changes
-- and not at every run.
ALTER TABLE grimmory_editions ADD COLUMN has_base      INTEGER NOT NULL DEFAULT 0;
ALTER TABLE grimmory_editions ADD COLUMN base_status   TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_editions ADD COLUMN base_progress INTEGER NOT NULL DEFAULT 0;
ALTER TABLE grimmory_editions ADD COLUMN rating_pushed INTEGER NOT NULL DEFAULT 0;

-- What a book's list row inherits from Grimmory is read from its edition, so a change to the rating Grimmory holds, or to
-- whether the edition is still linked, is a change to the book. The books' own triggers (0098) already cover the reader's own
-- ratings, which are columns of books. Same shape as 0101's format triggers: ask the real table, so a cascade's cleanup never
-- overwrites a tombstone with a change.
CREATE TRIGGER sync_grimmory_editions_rating_au AFTER UPDATE OF personal_rating, rating, state ON grimmory_editions BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;

-- Saying how many stars Grimmory counts to changes what every linked book inherits, so every one of the reader's linked books
-- is a change.
CREATE TRIGGER sync_grimmory_scale_au AFTER UPDATE OF rating_scale ON grimmory_connections BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM grimmory_editions e JOIN books b ON b.id = e.book_id
     WHERE e.user_id = NEW.user_id AND e.state = 'linked';
END;
