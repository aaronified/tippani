-- 0098: a change log the phone can sync from, ADR-0950.
--
-- The Android app syncs by reading EVERY list (/books, /movies, /annotations, /dialogues, /quotes, /boards) and learns
-- that a row was deleted only from its absence. With ten thousand books and fifty thousand quotes that is tens of MB a
-- sync. GET /sync/changes answers "what changed since my cursor" instead, and this is what it reads.
--
-- ONE ROW PER SYNCED ITEM, NOT ONE ROW PER EVENT. `sync_changes` holds, for every book, film, highlight, screen line,
-- standalone quote and board, the LAST thing that happened to it: every change inserts a new row with a new `seq`, and
-- sync_changes_supersede deletes the item's older row in the same breath. So the log is as big as the library plus its
-- tombstones, never as big as its history, and "what changed after seq N" is a range read of the (user_id, seq) index
-- that costs the rows that changed and nothing else.
--
-- NOT A UNIQUE INDEX WITH INSERT OR REPLACE, which was the first draft and lost changes. Inside a trigger, SQLite
-- replaces the trigger's own conflict clause with the one on the statement that fired it — so a bump fired from an
-- `INSERT OR IGNORE INTO annotation_tags` became an INSERT OR IGNORE and silently kept the old seq, and one fired from a
-- foreign key's ON DELETE SET NULL (a sticker deleted off a quote) became an ABORT and failed the delete outright. A
-- plain INSERT into a table with no unique constraint, and a DELETE, have no conflict for anybody to re-resolve. Two
-- rows for one item, were the supersede ever skipped, would still be read correctly: a client applies them in seq
-- order, so the newer one wins.
--
-- `seq` IS THE CURSOR, NOT A TIMESTAMP. AUTOINCREMENT never hands out a number twice, even after a delete, and SQLite
-- has one writer at a time, so a transaction's numbers are all higher than those of every transaction committed before
-- it and lower than those of every one committed after: a reader never sees seq 12 and later finds an 11 it missed.
-- Two rows changed in the same second, or a server clock that jumps backwards, change nothing about that. `changed_at`
-- is kept only to decide which tombstones are old enough to prune.
--
-- TRIGGERS, NOT WRITES IN THE HANDLERS. A delete reaches these tables from a single delete, a bulk delete, a merge,
-- a cascade from a parent, a bin restore, an import, an account deletion and a dozen helpers, and "a rule added to
-- some of the places that need it" is this repo's recurring defect. A trigger is on the table, so no path can miss it,
-- and store.TestEverySyncedTableLogsItsChanges fails when a later migration rebuilds one of these tables and forgets to
-- put its triggers back (a rebuild drops them; 0018 and 0029 had to recreate the FTS and review triggers for the same
-- reason).
--
-- THE ORDER SQLITE RUNS THINGS IN DECIDES HOW EACH TRIGGER FINDS ITS OWNER, and it was measured before this was
-- written. Deleting a book runs: its BEFORE DELETE triggers, the row's removal, the ON DELETE CASCADE into its
-- highlights (whose own AFTER DELETE triggers then fire, with the book ALREADY GONE), and last its AFTER DELETE
-- triggers. So:
--
--   * a TOMBSTONE never asks the parent who owns the row — the parent may be mid-delete — it asks this table, where
--     every live row already has an entry carrying its user_id (the parent is the fallback);
--   * a LIVE BUMP always asks the real table whether the row still exists, and writes nothing when it does not. That
--     is what stops a cascade's cleanup (a tag join, a review row, a cast row) from overwriting a tombstone written a
--     moment earlier with a "changed" entry for a row that is gone.
--
-- WHAT COUNTS AS A CHANGE is whatever changes the JSON the list endpoint sends for that row, because that is the row
-- the feed sends. So besides each row's own table:
--
--   book       its genres (and a genre's rename), its reads (read_count, last_read_at), and its highlights and their
--              tag joins (annotation_count, favourite_count, tagged_count, noted_count);
--   movie      the same, with its lines, and their actor text (actors);
--   annotation its tags (and a tag's rename), its review state, its book's title, author, cover and review exclusion
--              (which the row repeats), and the book's cast and the character and person records it points at
--              (speaker_cast, character_images);
--   dialogue   the same, against its film (the row repeats only the film's review exclusion);
--   utterance  its tags (and a tag's rename) and its review state;
--   board      the quotes filed on it (quotes).
--
-- The one thing the rows show that this cannot follow is the reader's credit-separator setting, which decides how a
-- line naming "Rick & Ilsa" is split into chips: it is a preference, not a row. ADR-0950 says so.
--
-- NO FOREIGN KEY ON user_id. Tombstones are written DURING an account deletion's cascade, after the users row is gone,
-- and a foreign key would refuse them; sync_users_ad clears the account's log at the very end of that delete instead.
--
-- `sync_state` holds, per reader, the epoch the cursors are issued under and how far tombstones have been pruned. A
-- cursor names its epoch, so a state row that is replaced — an account deleted and brought back, a database restored
-- from a backup (store.swapLocked clears the table) — turns every cursor issued before it into a request to start
-- again, rather than into a quiet gap.
CREATE TABLE sync_changes (
  seq        INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    INTEGER NOT NULL,
  kind       TEXT    NOT NULL,                    -- book | movie | annotation | dialogue | utterance | board
  item_id    INTEGER NOT NULL,
  deleted    INTEGER NOT NULL DEFAULT 0,          -- 1: a tombstone
  changed_at TEXT    NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX sync_changes_item ON sync_changes(kind, item_id, seq);
CREATE INDEX sync_changes_user_seq ON sync_changes(user_id, seq);
CREATE INDEX sync_changes_old_tombstones ON sync_changes(user_id, changed_at) WHERE deleted = 1;

CREATE TABLE sync_state (
  user_id    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  epoch      TEXT    NOT NULL,
  pruned_seq INTEGER NOT NULL DEFAULT 0
);

-- each item keeps only its newest row
CREATE TRIGGER sync_changes_supersede AFTER INSERT ON sync_changes BEGIN
  DELETE FROM sync_changes WHERE kind = NEW.kind AND item_id = NEW.item_id AND seq < NEW.seq;
END;

-- ---------------------------------------------------------------------------
-- the six synced tables themselves
-- ---------------------------------------------------------------------------

CREATE TRIGGER sync_books_ai AFTER INSERT ON books BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'book', NEW.id, 0);
END;
CREATE TRIGGER sync_books_au AFTER UPDATE ON books BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'book', NEW.id, 0);
  -- an annotation row repeats its book's title, author, cover and review exclusion
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'annotation', a.id, 0 FROM annotations a
     WHERE a.book_id = NEW.id
       AND (OLD.title IS NOT NEW.title OR OLD.author IS NOT NEW.author
            OR OLD.cover_path IS NOT NEW.cover_path OR OLD.review_excluded IS NOT NEW.review_excluded);
END;
CREATE TRIGGER sync_books_ad AFTER DELETE ON books BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (OLD.user_id, 'book', OLD.id, 1);
END;

CREATE TRIGGER sync_movies_ai AFTER INSERT ON movies BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'movie', NEW.id, 0);
END;
CREATE TRIGGER sync_movies_au AFTER UPDATE ON movies BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'movie', NEW.id, 0);
  -- a dialogue row repeats its film's review exclusion
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'dialogue', d.id, 0 FROM dialogues d
     WHERE d.movie_id = NEW.id AND OLD.review_excluded IS NOT NEW.review_excluded;
END;
CREATE TRIGGER sync_movies_ad AFTER DELETE ON movies BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (OLD.user_id, 'movie', OLD.id, 1);
END;

CREATE TRIGGER sync_annotations_ai AFTER INSERT ON annotations BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', NEW.id, 0 FROM books b WHERE b.id = NEW.book_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;
CREATE TRIGGER sync_annotations_au AFTER UPDATE ON annotations BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', NEW.id, 0 FROM books b WHERE b.id = NEW.book_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id IN (NEW.book_id, OLD.book_id);
END;
CREATE TRIGGER sync_annotations_ad AFTER DELETE ON annotations BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u, 'annotation', OLD.id, 1 FROM (SELECT COALESCE(
      (SELECT user_id FROM sync_changes WHERE kind = 'annotation' AND item_id = OLD.id),
      (SELECT user_id FROM books WHERE id = OLD.book_id)) AS u) WHERE u IS NOT NULL;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = OLD.book_id;
END;

CREATE TRIGGER sync_dialogues_ai AFTER INSERT ON dialogues BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', NEW.id, 0 FROM movies m WHERE m.id = NEW.movie_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id = NEW.movie_id;
END;
CREATE TRIGGER sync_dialogues_au AFTER UPDATE ON dialogues BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', NEW.id, 0 FROM movies m WHERE m.id = NEW.movie_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id IN (NEW.movie_id, OLD.movie_id);
END;
CREATE TRIGGER sync_dialogues_ad AFTER DELETE ON dialogues BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u, 'dialogue', OLD.id, 1 FROM (SELECT COALESCE(
      (SELECT user_id FROM sync_changes WHERE kind = 'dialogue' AND item_id = OLD.id),
      (SELECT user_id FROM movies WHERE id = OLD.movie_id)) AS u) WHERE u IS NOT NULL;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id = OLD.movie_id;
END;

CREATE TRIGGER sync_utterances_ai AFTER INSERT ON utterances BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'utterance', NEW.id, 0);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'board', b.id, 0 FROM boards b WHERE b.id = NEW.board_id;
END;
CREATE TRIGGER sync_utterances_au AFTER UPDATE ON utterances BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'utterance', NEW.id, 0);
  -- a board row counts the quotes filed on it
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'board', b.id, 0 FROM boards b
     WHERE b.id IN (NEW.board_id, OLD.board_id) AND NEW.board_id IS NOT OLD.board_id;
END;
CREATE TRIGGER sync_utterances_ad AFTER DELETE ON utterances BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (OLD.user_id, 'utterance', OLD.id, 1);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'board', b.id, 0 FROM boards b WHERE b.id = OLD.board_id;
END;

CREATE TRIGGER sync_boards_ai AFTER INSERT ON boards BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'board', NEW.id, 0);
END;
CREATE TRIGGER sync_boards_au AFTER UPDATE ON boards BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (NEW.user_id, 'board', NEW.id, 0);
END;
CREATE TRIGGER sync_boards_ad AFTER DELETE ON boards BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted) VALUES (OLD.user_id, 'board', OLD.id, 1);
END;

-- ---------------------------------------------------------------------------
-- what the rows carry from elsewhere: every one of these is a LIVE BUMP, so each
-- asks the real table whether the row it bumps still exists
-- ---------------------------------------------------------------------------

-- tags: the quote's own list, and a book's or film's tagged_count
CREATE TRIGGER sync_annotation_tags_ai AFTER INSERT ON annotation_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id WHERE a.id = NEW.annotation_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id WHERE a.id = NEW.annotation_id;
END;
CREATE TRIGGER sync_annotation_tags_au AFTER UPDATE ON annotation_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE a.id IN (NEW.annotation_id, OLD.annotation_id);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE a.id IN (NEW.annotation_id, OLD.annotation_id);
END;
CREATE TRIGGER sync_annotation_tags_ad AFTER DELETE ON annotation_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id WHERE a.id = OLD.annotation_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id WHERE a.id = OLD.annotation_id;
END;

CREATE TRIGGER sync_dialogue_tags_ai AFTER INSERT ON dialogue_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id WHERE d.id = NEW.dialogue_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id WHERE d.id = NEW.dialogue_id;
END;
CREATE TRIGGER sync_dialogue_tags_au AFTER UPDATE ON dialogue_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE d.id IN (NEW.dialogue_id, OLD.dialogue_id);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE d.id IN (NEW.dialogue_id, OLD.dialogue_id);
END;
CREATE TRIGGER sync_dialogue_tags_ad AFTER DELETE ON dialogue_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id WHERE d.id = OLD.dialogue_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id WHERE d.id = OLD.dialogue_id;
END;

CREATE TRIGGER sync_utterance_tags_ai AFTER INSERT ON utterance_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE u.id = NEW.utterance_id;
END;
CREATE TRIGGER sync_utterance_tags_au AFTER UPDATE ON utterance_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE u.id IN (NEW.utterance_id, OLD.utterance_id);
END;
CREATE TRIGGER sync_utterance_tags_ad AFTER DELETE ON utterance_tags BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE u.id = OLD.utterance_id;
END;

-- a tag's rename reaches every quote that wears it (a deleted tag cascades into the joins above)
CREATE TRIGGER sync_tags_au AFTER UPDATE OF name ON tags WHEN OLD.name IS NOT NEW.name BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'annotation', at.annotation_id, 0 FROM annotation_tags at WHERE at.tag_id = NEW.id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'dialogue', dt.dialogue_id, 0 FROM dialogue_tags dt WHERE dt.tag_id = NEW.id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'utterance', ut.utterance_id, 0 FROM utterance_tags ut WHERE ut.tag_id = NEW.id;
END;

-- genres: a work's own list, and a genre's rename
CREATE TRIGGER sync_book_genres_ai AFTER INSERT ON book_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = NEW.book_id;
END;
CREATE TRIGGER sync_book_genres_au AFTER UPDATE ON book_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id IN (NEW.book_id, OLD.book_id);
END;
CREATE TRIGGER sync_book_genres_ad AFTER DELETE ON book_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE b.id = OLD.book_id;
END;
CREATE TRIGGER sync_movie_genres_ai AFTER INSERT ON movie_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id = NEW.movie_id;
END;
CREATE TRIGGER sync_movie_genres_au AFTER UPDATE ON movie_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id IN (NEW.movie_id, OLD.movie_id);
END;
CREATE TRIGGER sync_movie_genres_ad AFTER DELETE ON movie_genres BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE m.id = OLD.movie_id;
END;
CREATE TRIGGER sync_genres_au AFTER UPDATE OF name ON genres WHEN OLD.name IS NOT NEW.name BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'book', bg.book_id, 0 FROM book_genres bg WHERE bg.genre_id = NEW.id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT NEW.user_id, 'movie', mg.movie_id, 0 FROM movie_genres mg WHERE mg.genre_id = NEW.id;
END;

-- the review schedule, which every quote row reports (reviewed, stability, last_reviewed_at, last_result).
-- item_reviews is polymorphic and has no foreign key, so its kind names the table: 'book' is a highlight,
-- 'screen' a film line, 'utterance' a standalone quote.
CREATE TRIGGER sync_item_reviews_ai AFTER INSERT ON item_reviews BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE NEW.kind = 'book' AND a.id = NEW.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE NEW.kind = 'screen' AND d.id = NEW.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE NEW.kind = 'utterance' AND u.id = NEW.item_id;
END;
CREATE TRIGGER sync_item_reviews_au AFTER UPDATE ON item_reviews BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE NEW.kind = 'book' AND a.id = NEW.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE NEW.kind = 'screen' AND d.id = NEW.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE NEW.kind = 'utterance' AND u.id = NEW.item_id;
END;
CREATE TRIGGER sync_item_reviews_ad AFTER DELETE ON item_reviews BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE OLD.kind = 'book' AND a.id = OLD.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE OLD.kind = 'screen' AND d.id = OLD.item_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT u.user_id, 'utterance', u.id, 0 FROM utterances u WHERE OLD.kind = 'utterance' AND u.id = OLD.item_id;
END;

-- the read log, which a work row reports as read_count and last_read_at (polymorphic, like item_reviews)
CREATE TRIGGER sync_work_reads_ai AFTER INSERT ON work_reads BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE NEW.kind = 'book' AND b.id = NEW.work_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE NEW.kind = 'movie' AND m.id = NEW.work_id;
END;
CREATE TRIGGER sync_work_reads_au AFTER UPDATE ON work_reads BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b
     WHERE (NEW.kind = 'book' AND b.id = NEW.work_id) OR (OLD.kind = 'book' AND b.id = OLD.work_id);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m
     WHERE (NEW.kind = 'movie' AND m.id = NEW.work_id) OR (OLD.kind = 'movie' AND m.id = OLD.work_id);
END;
CREATE TRIGGER sync_work_reads_ad AFTER DELETE ON work_reads BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'book', b.id, 0 FROM books b WHERE OLD.kind = 'book' AND b.id = OLD.work_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'movie', m.id, 0 FROM movies m WHERE OLD.kind = 'movie' AND m.id = OLD.work_id;
END;

-- a work's cast decorates every quote of that work (speaker_cast, character_images). Which quotes name which
-- character is decided in Go with the reader's own separators, so this bumps every quote of the work, a superset
-- that is cheap and cannot miss. The update trigger fires only when a column those decorations read has changed,
-- because a cast-art pass rewrites rows a dozen times without changing what any chip shows.
CREATE TRIGGER sync_work_cast_ai AFTER INSERT ON work_cast BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE NEW.kind = 'book' AND a.book_id = NEW.work_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE NEW.kind = 'movie' AND d.movie_id = NEW.work_id;
END;
CREATE TRIGGER sync_work_cast_au AFTER UPDATE ON work_cast
WHEN OLD.kind IS NOT NEW.kind OR OLD.work_id IS NOT NEW.work_id OR OLD.character IS NOT NEW.character
  OR OLD.character_key IS NOT NEW.character_key OR OLD.character_image_path IS NOT NEW.character_image_path
  OR OLD.character_id IS NOT NEW.character_id OR OLD.actor IS NOT NEW.actor OR OLD.actor_id IS NOT NEW.actor_id
  OR OLD.origin IS NOT NEW.origin
BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE (NEW.kind = 'book' AND a.book_id = NEW.work_id) OR (OLD.kind = 'book' AND a.book_id = OLD.work_id);
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE (NEW.kind = 'movie' AND d.movie_id = NEW.work_id) OR (OLD.kind = 'movie' AND d.movie_id = OLD.work_id);
END;
CREATE TRIGGER sync_work_cast_ad AFTER DELETE ON work_cast BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM annotations a JOIN books b ON b.id = a.book_id
     WHERE OLD.kind = 'book' AND a.book_id = OLD.work_id;
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM dialogues d JOIN movies m ON m.id = d.movie_id
     WHERE OLD.kind = 'movie' AND d.movie_id = OLD.work_id;
END;

-- the character and person records a cast row points at give the chips their names and faces. Deleting either
-- sets work_cast's pointer to NULL, which is an update the trigger above already sees.
CREATE TRIGGER sync_characters_au AFTER UPDATE ON characters
WHEN OLD.name IS NOT NEW.name OR OLD.image_path IS NOT NEW.image_path BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM work_cast wc
      JOIN annotations a ON a.book_id = wc.work_id JOIN books b ON b.id = a.book_id
     WHERE wc.character_id = NEW.id AND wc.kind = 'book';
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM work_cast wc
      JOIN dialogues d ON d.movie_id = wc.work_id JOIN movies m ON m.id = d.movie_id
     WHERE wc.character_id = NEW.id AND wc.kind = 'movie';
END;
CREATE TRIGGER sync_people_au AFTER UPDATE ON people WHEN OLD.image_path IS NOT NEW.image_path BEGIN
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT b.user_id, 'annotation', a.id, 0 FROM work_cast wc
      JOIN annotations a ON a.book_id = wc.work_id JOIN books b ON b.id = a.book_id
     WHERE wc.actor_id = NEW.id AND wc.kind = 'book';
  INSERT INTO sync_changes (user_id, kind, item_id, deleted)
    SELECT m.user_id, 'dialogue', d.id, 0 FROM work_cast wc
      JOIN dialogues d ON d.movie_id = wc.work_id JOIN movies m ON m.id = d.movie_id
     WHERE wc.actor_id = NEW.id AND wc.kind = 'movie';
END;

-- an account's deletion cascades through everything above, writing tombstones on the way; they are cleared here,
-- the last thing that delete does
CREATE TRIGGER sync_users_ad AFTER DELETE ON users BEGIN
  DELETE FROM sync_changes WHERE user_id = OLD.id;
END;

-- ---------------------------------------------------------------------------
-- every row that exists today gets its entry, works and boards first, so a phone
-- bootstrapping from an old library meets a quote's work before the quote
-- ---------------------------------------------------------------------------
INSERT INTO sync_changes (user_id, kind, item_id) SELECT user_id, 'board', id FROM boards ORDER BY id;
INSERT INTO sync_changes (user_id, kind, item_id) SELECT user_id, 'book', id FROM books ORDER BY id;
INSERT INTO sync_changes (user_id, kind, item_id) SELECT user_id, 'movie', id FROM movies ORDER BY id;
INSERT INTO sync_changes (user_id, kind, item_id)
  SELECT b.user_id, 'annotation', a.id FROM annotations a JOIN books b ON b.id = a.book_id ORDER BY a.id;
INSERT INTO sync_changes (user_id, kind, item_id)
  SELECT m.user_id, 'dialogue', d.id FROM dialogues d JOIN movies m ON m.id = d.movie_id ORDER BY d.id;
INSERT INTO sync_changes (user_id, kind, item_id) SELECT user_id, 'utterance', id FROM utterances ORDER BY id;
