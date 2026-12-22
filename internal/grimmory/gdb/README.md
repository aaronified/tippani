# internal/grimmory/gdb

Reads one reader's books, reading state and annotations straight out of Grimmory's own MariaDB (or MySQL) database, so a sync does not have to ask its API for each of them. The decision is
[ADR-0964](../../../docs/wiki/ADR-0964-Grimmory-Is-Read-From-Its-Own-Database-First-And-Written-Only-Through-Its-API.md): read the database first, fall back to the API, and write only through the API.

**Reading only reads.** Every statement is a `SELECT` inside a read-only transaction, the reading code has no `INSERT`, `UPDATE`, `DELETE`, DDL or `GRANT` in it (a test reads its own source to prove it), and the
connection refuses a statement that is not a `SELECT`. Writes to Grimmory go through its API, in `internal/grimmory`.

## How it is set up

There is nothing to configure on the server. When a reader connects Grimmory they may give a database host, port, database name and an administrator database login **once**
(`PUT /api/integrations/grimmory/database`, `internal/httpapi/grimmory_dbsetup.go`). `setup.go` uses that login in memory to make one user, `tippani_ro`, with a long random password and `SELECT` on that one
database, checks with `SHOW GRANTS` that nothing more was given, and the new login is kept on the reader's Grimmory connection. The administrator login is never kept, logged or returned. If the setup does not
work the sync reads through Grimmory's API and the connection status says why and that it can be tried again. The user is made for the narrowest host that works (`172.18.0.%` for a connection from `172.18.0.7`).

To see or remove the user by hand: ``SHOW GRANTS FOR 'tippani_ro'@'172.18.0.%';`` and ``DROP USER 'tippani_ro'@'172.18.0.%';``.

## Files

- `setup.go`: **the only file that is not a read.** `Provision` (`DROP USER IF EXISTS`, `CREATE USER`, `GRANT SELECT ON <db>.*`, then `SHOW GRANTS` to check, removing the user again if there is anything more), `DropUser`,
  `HostPattern`, and `Admin`. The administrator connection is behind an interface so a test supplies a recorder. A failure is told in this file's own words, never the driver's, which can carry a host or a user name.
- `reader.go`: `Reader` (the connection pool; `Open`, `For`), `Source` (one reader's view; made once per sync) and `Info` (the schema version, the reader's id and how many PDF annotation sets are not read). `For` checks the
  schema, finds the reader by the name they connected to Grimmory with (without regard to case) and refuses with an `Error` whose `Words` say why when it cannot. Every read goes through `selectOnly`.
- `books.go`: `Source.Books` returns the whole library as one page (`grimmory.BookPage` with `Last` set): the books and their metadata, authors in Grimmory's order, categories, files (the primary file first, each
  format once, the extension from the file's own name), the reader's shelves, and their read status, rating and progress. A progress row with no status is `UNSET`, as the API says; no row is no status. A percentage is held to 0 to 100.
- `annotations.go`: `Source.Annotations` returns a book's highlights from `annotations` (plain id, the id the API gives the row) and its notes from `book_notes_v2` (id prefixed `note:`, because the tables number
  their rows separately). PDF annotation sets are not read: their layout has not been seen on a real server.
- `schema.go`: the tables and columns that are required (a missing one means the database is not used), the optional ones (read when present), `TestedThrough` (Grimmory's Flyway migration 148, from the owner's v3.5.1) and the
  check itself, by columns and not by version.
- `config.go`: `Config` (host, port, database, user, password; its `String` and `Where` never show the user or the password) and the DSN with the timeouts.
- `errors.go`: `Error`, `Kind` (`NotConfigured`, `Unavailable`, `SchemaMismatch`, `NoSuchUser`, `Failed`) and `Words`. A message names the host and port and a fixed reason, never the driver's own text.
- `gdb_test.go`: the real queries against an in-memory SQLite laid out like Grimmory's tables, which is the double the repo already has: the books, the reader's own rows only, a dropped optional column, a missing
  required one, a newer schema, annotations, an unreachable database whose words hide the secrets, and the proof that nothing in the reading code writes.
- `setup_test.go`: the setup against a recorder: exactly three statements, the one user at the narrowest host, a long random password, a user with more than `SELECT` removed again, failures told in our own words with no secret,
  a database name that is not a name sending nothing, and a check that `setup.go` holds no other statement and no other privilege.

The driver is `github.com/go-sql-driver/mysql` (MPL-2.0), the fourth direct Go module ([ADR-0005](../../../docs/wiki/ADR-0005-Dependency-Budget-Three-Direct-Go-Modules-Three-Runtime-Npm.md), amended by ADR-0964).
Where the sync chooses between this and the API is `internal/httpapi/grimmory_reads.go`.
