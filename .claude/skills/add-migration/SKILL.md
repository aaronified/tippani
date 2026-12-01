---
name: add-migration
description: Schema-change conventions for Tippani (SQLite + FTS5). Use before touching internal/store/migrations or anything that alters tables, triggers, or the dedupe rule.
---

# Adding a migration

Files are `internal/store/migrations/NNNN_what_it_does.sql`, embedded, applied in lexical
order, one transaction each, tracked in `schema_version` by `internal/store/migrate.go`.
The highest number currently shipped is **0046** (`0046_review_exclusion_backfill.sql`).

## The rules

- **Never edit a shipped migration.** Shipped = present in a git commit that was released.
  Check with `git log --oneline -- internal/store/migrations/`; if the file exists only in
  the working tree, editing it is fine, otherwise add a new `NNNN` file with an `ALTER TABLE`.
  Someone is already running the old one.
- **Forward-only, and the runner refuses to open a database newer than itself.** That guard
  exists because the downgrade failure mode is a *success*: an old binary finds all of its
  own migrations applied, skips them, returns nil, and serves an app missing every table
  added since — with nothing in the log. It happened, from a stray tag winning `:latest`.
- **Every content table is per-user**: either a `user_id` column with
  `REFERENCES users(id) ON DELETE CASCADE`, or reachable through a parent that has one
  (annotations→books, dialogues→movies). Hard delete everywhere — no soft-delete, no
  tombstones.
- **The FTS pattern** (see `0001_init.sql:85-125` and copy it exactly): an external-content
  FTS5 table with `content='<table>', content_rowid='id',
  tokenize='unicode61 remove_diacritics 2', prefix='2 3'`, plus **three** triggers —
  `_ai` AFTER INSERT, `_ad` AFTER DELETE (writes the `'delete'` row), `_au` AFTER UPDATE
  (`'delete'` then insert). If you add a column to an FTS-indexed table, the FTS table **and
  all three triggers** must list it too, or the index silently stops matching on it.
- **Dedupe** is three functions in `internal/store/hash.go`, not one: `DedupeHash` (book
  highlights), `DialogueDedupeHash` (screen lines, keyed with season/episode) and
  `UtteranceDedupeHash` (standalone quotes, keyed with speaker/occasion). All fold case,
  collapse whitespace and normalise typographic punctuation. UNIQUE per parent. **Never
  include location or timestamp in a dedupe hash** — the same words at a different page are
  the same quote.
- **A column that exists but is never written is worse than one that is absent.** If the
  migration adds a column an existing write path should populate, find *every* write site —
  see the `sweep-check` skill.
- **Do not reach for a foreign-key walk to find a row's subtree.** Two tables that travel
  with a quote have no foreign key at all: `item_reviews` is polymorphic `(kind, item_id)`
  and `work_reads` is `(kind, work_id)`, both cleared by AFTER DELETE triggers. An FK walk
  finds neither, and the bin then restores a book with a year of spaced-repetition history
  silently reset. The table list is declared, and the migration says why.
- **No CHECK constraints on the open vocabularies.** `media_type` (validated in app code
  since 0006), `status` (0024) and `person_kinds` (0027) deliberately carry no CHECK, which
  is what lets a new kind be added without a schema change. Say so in the header when you
  rely on it.

## Header comment

Every migration opens with a comment saying **why**, including why the obvious alternative
was not taken. That is the part that cannot be recovered from the DDL later.

## Then

```powershell
$env:PATH = "C:\Program Files\Go\bin;" + $env:PATH
go test ./internal/store/
```

Extend `internal/store/store_test.go`: migrating twice is idempotent, and the FTS triggers
fire on insert / update / delete. Record the decision in `docs/PLAN.md` **§3 — The SQLite
Contract: Durability, Locking, Migrations and Deletion** (FTS specifics belong in **§7 —
Search and the Full-Text Index**).

**Gotcha this repo has been bitten by:** SQLite reuses rowids after DELETE, so a test must
not hardcode ids for rows created after a delete.
