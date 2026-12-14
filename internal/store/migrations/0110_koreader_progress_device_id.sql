-- 0110 — the name a kosync client gives itself, kept beside a book's place (ADR-0975).
--
-- Readest, and any other client of the kosync protocol, sends a `device_id` with every place and compares the one it
-- reads back with its own: a place it wrote itself is not news and must not ask its reader whether to jump. Without
-- the column Tippani would hand back a place with no id and the client would offer to move the reader to where they
-- already are. The plugin's door (ADR-0953) never sent one, so it keeps writing the empty default, and the write
-- resets it to empty: an id left from a Readest write must not be claimed by the next write from an e-reader.
--
-- Not a CHECK, not NOT NULL without a default: existing rows are every one of them a plugin's.
ALTER TABLE koreader_progress ADD COLUMN device_id TEXT NOT NULL DEFAULT '';
