-- 0107 — a font is a family, a style and a weight, and a second upload of the same triple replaces the first.
--
-- 0039 stored one row per file and named it from the filename, which was enough while the only reader of the list was the
-- web app's own picker. The Android app syncs the same list (ADR-0969), and a phone that uploads "Literata Italic 400"
-- while the server already holds one must not end with two rows that disagree. So the triple (user, family, style, weight)
-- is the identity and the row keeps its id when it is replaced, because a preference names a font as `upload:<id>`.
--
-- THE TABLE IS EXTENDED, NOT REPLACED BY A SECOND ONE. A new `fonts` table beside `user_fonts` would be two lists of the
-- reader's typefaces, one for the picker and one for the phone, which is the disagreement this migration exists to
-- prevent. The bytes also stay in a file beside the covers, as 0039 decided: the backup takes that directory already, and a
-- blob column would make every list query page past megabytes it never reads.
--
-- sha256 and size are filled at upload. Rows older than this migration get them the first time they are listed or served
-- (a migration cannot read the file), so both are nullable here.
--
-- Existing rows are backfilled to family = their name, normal, 400. Two old rows can share a name, and the unique index
-- below would refuse the migration over them, so the later one of each pair takes " (id)" after its name: nothing is
-- deleted and no file is orphaned.
--
-- style and weight carry a CHECK because they are closed vocabularies (CSS has two styles and nine weights), unlike
-- media_type or status. SQLite allows ADD COLUMN with a CHECK when the default satisfies it.
ALTER TABLE user_fonts ADD COLUMN family TEXT NOT NULL DEFAULT '';
ALTER TABLE user_fonts ADD COLUMN style  TEXT NOT NULL DEFAULT 'normal' CHECK (style IN ('normal', 'italic'));
ALTER TABLE user_fonts ADD COLUMN weight INTEGER NOT NULL DEFAULT 400 CHECK (weight BETWEEN 100 AND 900);
ALTER TABLE user_fonts ADD COLUMN size   INTEGER;
ALTER TABLE user_fonts ADD COLUMN sha256 TEXT;

UPDATE user_fonts SET family = CASE WHEN name = '' THEN 'Uploaded font' ELSE name END;

UPDATE user_fonts SET family = family || ' (' || id || ')'
 WHERE id NOT IN (SELECT MIN(id) FROM user_fonts GROUP BY user_id, family);

CREATE UNIQUE INDEX idx_user_fonts_face ON user_fonts(user_id, family, style, weight);
