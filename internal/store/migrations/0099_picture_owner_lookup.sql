-- 0099: GET /covers/{file} now asks whose picture the file is (ADR-0952), one lookup per
-- request across every column that holds a stored picture's name. Without an index on
-- each, a reader with ten thousand books would scan all of them for every cover of a
-- wall of two hundred. Partial, so the many rows with no picture add nothing.
CREATE INDEX idx_books_cover_path        ON books(cover_path)        WHERE cover_path IS NOT NULL;
CREATE INDEX idx_movies_poster_path      ON movies(poster_path)      WHERE poster_path IS NOT NULL;
CREATE INDEX idx_people_image_path       ON people(image_path)       WHERE image_path <> '';
CREATE INDEX idx_people_signature_path   ON people(signature_path)   WHERE signature_path <> '';
CREATE INDEX idx_characters_image_path   ON characters(image_path)   WHERE image_path <> '';
CREATE INDEX idx_work_cast_char_image    ON work_cast(character_image_path) WHERE character_image_path <> '';
CREATE INDEX idx_boards_image_path       ON boards(image_path)       WHERE image_path <> '';
CREATE INDEX idx_anthologies_cover_path  ON anthologies(cover_path)  WHERE cover_path IS NOT NULL;
CREATE INDEX idx_anthologies_poster_path ON anthologies(poster_path) WHERE poster_path IS NOT NULL;
CREATE INDEX idx_stickers_path           ON stickers(path);
CREATE INDEX idx_users_avatar_path       ON users(avatar_path)       WHERE avatar_path <> '';
