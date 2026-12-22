-- 0105: the read-only database login Tippani makes for itself when a reader connects Grimmory's database, ADR-0964.
--
-- The reader gives a database administrator login ONCE; Tippani uses it in memory to make one user of its own with SELECT on
-- Grimmory's one database and nothing else, and keeps only that new login here, on the reader's Grimmory connection. The
-- administrator login is never stored. Like the token pair beside them these columns are a credential: the whole table is left
-- out of backups, and no API returns the password.
--   db_state      '' not set up (the API is used) | ready (the sync reads this database) | failed (the setup did not work)
--   db_words      the plain-words reason of the last failed setup, kept on the status until the reader retries or dismisses it
--   db_host/port/name   where Grimmory's database is
--   db_user       the user Tippani made (always tippani_ro), db_user_host the host part it was made for, so it can be dropped
--   db_password   that user's long random password
ALTER TABLE grimmory_connections ADD COLUMN db_state     TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_words     TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_host      TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_port      INTEGER NOT NULL DEFAULT 0;
ALTER TABLE grimmory_connections ADD COLUMN db_name      TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_user      TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_user_host TEXT    NOT NULL DEFAULT '';
ALTER TABLE grimmory_connections ADD COLUMN db_password  TEXT    NOT NULL DEFAULT '';
