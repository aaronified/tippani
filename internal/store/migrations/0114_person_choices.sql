-- A name that more than one person carries, waiting for the reader to say which
-- (ADR-0995).
--
-- The app used to take the most-published namesake. Where nothing in the library
-- tells them apart it now keeps the question and fills nothing until it is
-- answered.
--
-- ONE QUESTION PER NAME AND READER, keyed by the folded name (metadata.FoldName),
-- so "J.K. Rowling" and "J. K. Rowling" are one question. Not by person id: a
-- question is often raised before any record exists, and the records a role
-- leaves behind are swept when its last credit goes.
--
-- `state` is open vocabulary with no CHECK, as the other vocabularies here are:
-- 'waiting', 'none' (the reader answered "None of these", so the name is not
-- asked about again) and 'asked' ("Not this person?" on a record that already
-- has an identity: answerable, listed nowhere, in no lookup's way). A picked or
-- linked answer deletes the row, and the record carries the identity from then
-- on.
CREATE TABLE person_choices (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name_key   TEXT NOT NULL,
  name       TEXT NOT NULL,
  kind       TEXT NOT NULL,
  -- The record the answer is written on, where there was one when the question
  -- was raised; a second record of a shared name can only be reached by it.
  person_id  INTEGER REFERENCES people(id) ON DELETE SET NULL,
  state      TEXT NOT NULL DEFAULT 'waiting',
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT NOT NULL DEFAULT (datetime('now')),
  UNIQUE (user_id, name_key)
);

-- The people a question offers. The ids are what a client answers with, and are
-- never reused (AUTOINCREMENT), so a phone holding an old question cannot pick
-- somebody else with it. `data` is what the option shows and what picking it
-- writes, as JSON; the two pictures are columns because the cover route has to
-- find their owner.
CREATE TABLE person_choice_options (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  choice_id      INTEGER NOT NULL REFERENCES person_choices(id) ON DELETE CASCADE,
  user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  seq            INTEGER NOT NULL,
  data           TEXT NOT NULL,
  image_path     TEXT NOT NULL DEFAULT '',
  signature_path TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_person_choice_options_choice ON person_choice_options(choice_id, seq);
CREATE INDEX idx_person_choice_options_image ON person_choice_options(image_path) WHERE image_path <> '';
CREATE INDEX idx_person_choice_options_signature ON person_choice_options(signature_path) WHERE signature_path <> '';
