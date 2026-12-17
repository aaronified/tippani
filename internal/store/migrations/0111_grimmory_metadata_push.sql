-- 0111: a book's details can be sent to Grimmory, and the ones Grimmory cannot hold faithfully are marked, ADR-0978.
--
-- grimmory_connections.push_metadata is the reader's own switch for it, off until they turn it on, and apart from `push`
-- (reading state and rating): sending a rating costs nothing if it is wrong, sending a title or a description rewrites the
-- reader's library catalogue, so the two are decided separately.
--
-- grimmory_pushed is one row per linked edition and field that has been sent or checked. It is what makes the three-way
-- compare possible, the same shape ADR-0957 gives reading state:
--   sent     the value Grimmory held for the field when the row was last written, in the form Grimmory keeps it (a date is
--            "1000-01-01", a list of categories is its names joined). If Grimmory later holds something else, Grimmory's side
--            changed, and it wins.
--   mine     the value Tippani held then (a year is "-63|1": the year and the circa flag). If Tippani now holds something
--            else, Tippani's side changed, and it is sent.
--   limited  '' when Grimmory holds the field as Tippani does. Otherwise WHY it cannot: range (the value is outside what the
--            column holds, so the nearest one was sent), length (cut to the column's size), circa (Grimmory has no "about"),
--            precision (the number needs more digits than Grimmory keeps), server (Grimmory answered with a value other than
--            the one sent). A row with a reason is the marker: Tippani keeps the true value, and a pull that finds Grimmory
--            holding `sent` leaves it alone. It is shown as an info dot beside the field and as `grimmory_limited` in the
--            book's JSON.
--
-- ONE TABLE FOR EVERY FIELD, and not a column on books for each, because the next field Grimmory cannot hold is one more row
-- and not one more migration; and not a JSON column on grimmory_editions, because that cannot be asked "which books have a
-- limited field" and is rewritten whole for one field's change.
--
-- No CHECK on `field` or `limited`: the vocabularies are open on purpose (see 0030 and 0047 for the same call).
ALTER TABLE grimmory_connections ADD COLUMN push_metadata INTEGER NOT NULL DEFAULT 0;

CREATE TABLE grimmory_pushed (
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  edition_id INTEGER NOT NULL REFERENCES grimmory_editions(id) ON DELETE CASCADE,
  book_id    INTEGER NOT NULL,
  field      TEXT    NOT NULL,
  sent       TEXT    NOT NULL DEFAULT '',
  mine       TEXT    NOT NULL DEFAULT '',
  limited    TEXT    NOT NULL DEFAULT '',
  PRIMARY KEY (edition_id, field)
);
CREATE INDEX idx_grimmory_pushed_book ON grimmory_pushed(book_id);

-- A deleted book has nothing pushed for it (its edition stays, as dismissed, so the next sync does not make it again).
CREATE TRIGGER grimmory_pushed_book_ad AFTER DELETE ON books BEGIN
  DELETE FROM grimmory_pushed WHERE book_id = old.id;
END;

-- A book's row carries the fields Grimmory is limited in, so a change to those is a change to the book. Only a row that IS a
-- marker matters (before or after the change); the rows that merely remember what was sent are not in any list row. Same
-- shape as 0104's triggers: a live bump asks the real table whether the book still exists.
CREATE TRIGGER sync_grimmory_pushed_ai AFTER INSERT ON grimmory_pushed WHEN NEW.limited <> '' BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;
CREATE TRIGGER sync_grimmory_pushed_au AFTER UPDATE ON grimmory_pushed WHEN NEW.limited <> '' OR OLD.limited <> '' BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id IN (NEW.book_id, OLD.book_id);
END;
CREATE TRIGGER sync_grimmory_pushed_ad AFTER DELETE ON grimmory_pushed WHEN OLD.limited <> '' BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = OLD.book_id;
END;
