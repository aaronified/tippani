package store

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"tippani/internal/olog"
)

// ftsTables are the external-content FTS5 indexes. Their rows are *derived* from
// the base tables (books, annotations, movies, dialogues, utterances), so a corrupt
// index ("database disk image is malformed") loses nothing recoverable — it can
// always be rebuilt from the content it mirrors.
//
// utterances_fts WAS MISSING FROM THIS LIST, from 0026 until 1.13.1, and the whole
// cost of that is invisible. Every index here is integrity-checked at startup and
// rebuilt when it comes back broken; one that is not listed is simply never checked,
// so a corrupt standalone-quote index survives every restart and search over quotes
// keeps returning wrong or missing rows with nothing in the log to say why. The
// repair path existed and worked — it was just never pointed at this index.
//
// A list like this is the shape that rots: adding a fifth FTS index is two edits and
// only one of them fails a test, so store/schema_test.go now asserts that every
// *_fts table in the schema appears here.
var ftsTables = []string{"books_fts", "annotations_fts", "movies_fts", "dialogues_fts", "utterances_fts"}

// CheckIntegrity runs SQLite's own quick_check over the whole database file and
// logs the outcome to stdout+stderr. "ok" = structurally sound; anything else is
// real page-level corruption, alerted loudly so it can't be missed in the logs.
// FTS *logical* consistency (index vs content) is a separate check — see
// RepairFTS. Returns true when the database passed.
func (s *Store) CheckIntegrity() bool {
	olog.Printf("[integrity] running PRAGMA quick_check on %s", s.path)
	rows, err := s.DB.Query(`PRAGMA quick_check`)
	if err != nil {
		olog.Errorf(olog.CodeStoreIntegrityRun, "[integrity] quick_check could not run (database may be unreadable): %v", err)
		return false
	}
	defer rows.Close()
	var problems []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			continue
		}
		if strings.TrimSpace(line) != "ok" {
			problems = append(problems, line)
		}
	}
	if err := rows.Err(); err != nil {
		olog.Errorf(olog.CodeStoreIntegrityRun, "[integrity] quick_check read error (database may be corrupt): %v", err)
		return false
	}
	if len(problems) == 0 {
		olog.Printf("[integrity] OK — database passed quick_check")
		return true
	}
	olog.Errorf(olog.CodeStoreCorruption, "[integrity] DATABASE CORRUPTION DETECTED — %d problem(s):", len(problems))
	for i, p := range problems {
		if i >= 20 {
			olog.Alertf("[integrity]   … and %d more", len(problems)-20)
			break
		}
		olog.Alertf("[integrity]   %s", p)
	}
	return false
}

// RepairFTS integrity-checks each FTS index at startup and reconstructs any that
// come back broken. First it tries the cheap in-place path (DROP + recreate +
// rebuild — rebuildFTSTable). If that fails, the index is so corrupt that even
// DROP TABLE reads a bad page and errors ("database disk image is malformed"),
// so it escalates ONCE to Recover — a whole-database rebuild that copies the
// intact base tables into a fresh file and lets the triggers repopulate every
// index, never touching the corrupt pages. Data is preserved throughout (the FTS
// indexes are derived). A failure at both levels is logged loudly and the server
// still starts (search on that scope errors until Profile → Reset all data).
//
// It takes both locks up front, the swap lock first (store.go's order), because
// the escalation is a swap and neither lock can be taken once the other is held
// out of order. Boot calls it before anything else is running, so holding the
// swap lock for the whole check costs nobody anything.
func (s *Store) RepairFTS() {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.repairMu.Lock()
	defer s.repairMu.Unlock()
	s.repairFTSLocked()
}

// repairFTSLocked is RepairFTS's body, for a caller already holding logMu and
// repairMu: RepairFTS itself, and a restore's bring-up inside Swap. It escalates
// through recoverLocked for the same reason — a restore whose index needs a whole
// recovery would otherwise wait forever on the locks it is already holding.
func (s *Store) repairFTSLocked() {
	olog.Printf("[fts] checking %d full-text index(es) for corruption", len(ftsTables))
	needRecover := false
	for _, t := range ftsTables {
		if _, err := s.DB.Exec(fmt.Sprintf(`INSERT INTO %s(%s) VALUES('integrity-check')`, t, t)); err == nil {
			olog.Printf("[fts] %s OK", t)
			continue
		} else {
			olog.Alertf("[fts] %s failed integrity-check (%v) — reconstructing from content", t, err)
		}
		if err := s.rebuildFTSTable(t); err != nil {
			olog.Errorf(olog.CodeStoreFTSRebuild, "[fts] %s in-place reconstruction failed: %v", t, err)
			needRecover = true
		} else {
			olog.Printf("[fts] %s reconstructed successfully", t)
		}
	}
	if needRecover {
		olog.Alertf("[fts] an index is too corrupt to rebuild in place — recovering the whole database by rebuilding it from intact content (no data lost)")
		if err := s.recoverLocked(); err != nil {
			olog.Errorf(olog.CodeStoreRecoverFailed, "[fts] database recovery FAILED: %v — search will error until Profile → Reset all data", err)
		} else {
			olog.Printf("[fts] database recovered — all indexes rebuilt from content, no data lost")
		}
	}
}

// ReindexFTS force-rebuilds every FTS index from its content table, whether or
// not it currently reports corrupt — the non-destructive fix behind Profile →
// "Rebuild search index". If an index is too corrupt to rebuild in place it
// escalates to Recover (whole-database rebuild from content). Returns the tables
// that could NOT be rebuilt (empty on full success, including after a recovery).
//
// The rebuilds hold repairMu alone and let go of it before the escalation, which
// takes the swap lock and then repairMu again (Recover). Holding repairMu across
// would take the two locks in the wrong order: a restore holds the swap lock and
// then wants repairMu, so a reindex and a restore arriving together would each
// hold the lock the other was waiting for.
func (s *Store) ReindexFTS() []string {
	failed := s.rebuildEveryIndex()
	if len(failed) == 0 {
		olog.Printf("[fts] reindex complete — all indexes rebuilt")
		return nil
	}
	olog.Alertf("[fts] reindex: %d index(es) too corrupt for in-place rebuild (%s) — recovering the whole database from content",
		len(failed), strings.Join(failed, ", "))
	if err := s.Recover(); err != nil {
		olog.Errorf(olog.CodeStoreRecoverFailed, "[fts] reindex: database recovery FAILED: %v", err)
		return failed
	}
	olog.Printf("[fts] reindex: database recovered — all indexes rebuilt from content, no data lost")
	return nil
}

// rebuildEveryIndex is ReindexFTS's in-place half, under repairMu: every index
// rebuilt from its content, and the ones that could not be.
func (s *Store) rebuildEveryIndex() []string {
	s.repairMu.Lock()
	defer s.repairMu.Unlock()
	olog.Printf("[fts] reindex requested — reconstructing all %d index(es)", len(ftsTables))
	var failed []string
	for _, t := range ftsTables {
		if err := s.rebuildFTSTable(t); err != nil {
			olog.Errorf(olog.CodeStoreFTSRebuild, "[fts] reindex: %s in-place rebuild failed: %v", t, err)
			failed = append(failed, t)
		} else {
			olog.Printf("[fts] reindex: %s done", t)
		}
	}
	return failed
}

// RepairIndex reconstructs a single FTS index in place (DROP + recreate + rebuild
// via rebuildFTSTable) under the repair lock. It is the runtime counterpart to the
// startup RepairFTS: the search path calls it when a live query hits
// "database disk image is malformed", because a bare 'rebuild' re-reads the same
// corrupt pages and can't fix page-level damage — dropping and recreating the
// shadow tables discards them instead. Deliberately does NOT escalate to the
// whole-database Recover(): Recover swaps s.DB, which would race in-flight request
// goroutines on the hot path. If the index is too corrupt for even DROP to
// succeed, this returns the error and the caller surfaces it; that rare case is
// fully healed by RepairFTS→Recover on the next (now-clean) restart or by the
// admin "Rebuild search index" action. table must be one of ftsTables.
func (s *Store) RepairIndex(table string) error {
	s.repairMu.Lock()
	defer s.repairMu.Unlock()
	olog.Tracef("[fts] RepairIndex(%s) — runtime in-place reconstruction", table)
	return s.rebuildFTSTable(table)
}

// rebuildFTSTable reconstructs one external-content FTS5 index: capture its
// CREATE + sync-trigger DDL from the schema, drop and recreate them (fresh,
// empty shadow tables), then 'rebuild' to repopulate from the base content
// table. Schema-driven — the DDL is read from sqlite_master, so it always
// matches whatever the migrations produced; nothing is hard-coded here. The
// table name comes from the fixed ftsTables list and the DDL from our own
// schema, so the string building is not user-controlled.
func (s *Store) rebuildFTSTable(t string) error {
	var createSQL string
	if err := s.DB.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, t).Scan(&createSQL); err != nil {
		return fmt.Errorf("read %s definition: %w", t, err)
	}
	if strings.TrimSpace(createSQL) == "" {
		return fmt.Errorf("%s: no CREATE statement in schema", t)
	}
	// The sync triggers live ON the base table but name the fts table in their
	// body — capture them so they can be dropped first and restored after.
	type trig struct{ name, sql string }
	var trigs []trig
	rows, err := s.DB.Query(`SELECT name, sql FROM sqlite_master WHERE type='trigger' AND sql LIKE ?`, "%"+t+"%")
	if err != nil {
		return fmt.Errorf("read %s triggers: %w", t, err)
	}
	for rows.Next() {
		var tr trig
		if err := rows.Scan(&tr.name, &tr.sql); err != nil {
			rows.Close()
			return err
		}
		if strings.TrimSpace(tr.sql) != "" {
			trigs = append(trigs, tr)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	olog.Printf("[fts] %s: dropping + recreating (captured %d trigger(s))", t, len(trigs))

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, tr := range trigs {
		if _, err := tx.Exec(`DROP TRIGGER IF EXISTS ` + tr.name); err != nil {
			return fmt.Errorf("drop trigger %s: %w", tr.name, err)
		}
	}
	if _, err := tx.Exec(`DROP TABLE IF EXISTS ` + t); err != nil {
		return fmt.Errorf("drop table %s: %w", t, err)
	}
	if _, err := tx.Exec(createSQL); err != nil {
		return fmt.Errorf("recreate %s: %w", t, err)
	}
	for _, tr := range trigs {
		if _, err := tx.Exec(tr.sql); err != nil {
			return fmt.Errorf("recreate trigger %s: %w", tr.name, err)
		}
	}
	if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s(%s) VALUES('rebuild')`, t, t)); err != nil {
		return fmt.Errorf("rebuild %s index: %w", t, err)
	}
	return tx.Commit()
}

// Recover rebuilds the database into a fresh file, data intact, when an FTS
// index is so corrupt that even DROP TABLE fails on it. It copies every base
// table — but NONE of the FTS index/shadow tables — into a freshly-migrated
// file, and the sync triggers repopulate the indexes from that copied content as
// it lands. Crucially it NEVER reads the corrupt index pages (only the intact
// base tables), so it succeeds where an in-place DROP/rebuild can't. The fresh
// file then atomically replaces the old one and both pools are reopened on it
// (callers holding their own *sql.DB must re-read it).
//
// The job history and the system log are base tables like any other, so they are
// copied with the rest and a recovery keeps them.
func (s *Store) Recover() error {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.repairMu.Lock()
	defer s.repairMu.Unlock()
	return s.recoverLocked()
}

// recoverLocked is Recover's body, for a caller already holding logMu and
// repairMu: Recover itself, and the FTS self-heal (repairFTSLocked), which a
// restore reaches from inside Swap. Holding the swap lock from the first copy to
// the reopen is what keeps the logbook out of the old file after its rows have
// been copied, where anything it wrote would be lost with that file.
func (s *Store) recoverLocked() error {
	// Before the copy, since the copy is what the server goes on with (BeforeSwap).
	if err := s.beforeSwapLocked(); err != nil {
		return err
	}
	old := s.path
	tmp := old + ".recover"
	olog.Alertf("[recover] rebuilding database from intact content into %s", tmp)

	// Which tables to copy: real tables only — skip the fts virtual tables and
	// their %_fts_* shadow tables (rebuilt by triggers), sqlite internals, and the
	// two bookkeeping tables the fresh migrate writes for itself.
	//
	// one_time_passes is excluded for schema_version's exact reason and it is not
	// optional: the temp file is MIGRATED before anything is copied into it, and
	// that migrate runs the one-time passes and records every one. Copying the
	// source's rows on top then collides with the primary key and fails the whole
	// recovery — which is how this line came to be written, with three store tests
	// red.
	//
	// WHAT IT COSTS, precisely: the temp file's migrate sees an empty database, so
	// it runs each pass as a fresh install — which is to say it runs none of them
	// and records them all. A pass that had NOT yet run on the corrupt database is
	// therefore marked as applied without having done its work. That is a real but
	// narrow loss (it needs corruption and a pending upgrade in the same boot),
	// and the reader-visible half survives anyway: what a pass WRITES lands in an
	// ordinary table — `settings` for the 2.2.0 notice — and ordinary tables are
	// exactly what this function copies.
	rows, err := s.DB.Query(`SELECT name FROM sqlite_master WHERE type='table'
		AND name NOT LIKE 'sqlite_%' AND name NOT LIKE '%\_fts' ESCAPE '\'
		AND name NOT LIKE '%\_fts\_%' ESCAPE '\'
		AND name NOT IN ('schema_version', 'one_time_passes')
		ORDER BY name`)
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		tables = append(tables, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	olog.Printf("[recover] copying %d base table(s): %s", len(tables), strings.Join(tables, ", "))

	// Fresh, fully-migrated schema in the temp file (empty tables + empty fts +
	// the sync triggers).
	_, _ = removeWithRetry(tmp)
	_, _ = removeWithRetry(tmp + "-wal")
	_, _ = removeWithRetry(tmp + "-shm")
	fresh, err := openDB(tmp, true)
	if err != nil {
		return fmt.Errorf("open temp db: %w", err)
	}
	freshStore := &Store{DB: fresh, path: tmp}
	if err := freshStore.Migrate(); err != nil {
		fresh.Close()
		_, _ = removeWithRetry(tmp)
		return fmt.Errorf("migrate temp db: %w", err)
	}

	// Copy content in. FK off (the source was already consistent; this avoids
	// insertion-order constraints — job_logs sorts before the jobs it points at);
	// triggers stay ON so the fts indexes fill as rows land. ATTACH reads only the
	// base tables we name — never the corrupt index pages.
	//
	// ONE PINNED CONNECTION, because the pragma and the ATTACH both belong to the
	// connection they run on. This used to run them on the pool and rely on the
	// pool handing the same idle connection back each time, which it does until
	// the day it does not, and then the copies run with foreign keys on against a
	// database that attached nothing.
	copyErr := func() error {
		ctx := context.Background()
		conn, err := fresh.Conn(ctx)
		if err != nil {
			return err
		}
		defer conn.Close()
		if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS old`, old); err != nil {
			return fmt.Errorf("attach old db: %w", err)
		}
		defer conn.ExecContext(ctx, `DETACH DATABASE old`)
		syncLog := false
		for _, t := range tables {
			if t == "sync_changes" {
				syncLog = true
				continue
			}
			q := `INSERT INTO main."` + t + `" SELECT * FROM old."` + t + `"`
			if _, err := conn.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("copy %s: %w", t, err)
			}
		}
		// THE SYNC LOG IS COPIED LAST, AND OVER WHAT THE COPY ITSELF WROTE INTO IT
		// (0098, ADR-0950). Every row copied above fired its table's sync trigger,
		// so the new file's log already holds entries — but in alphabetical order,
		// with foreign keys off, so a highlight copied before its book found no
		// owner and got none. The old file's log is the complete one, tombstones and
		// all; it replaces the partial one whole, and the counter carry below keeps
		// every seq handed out from here higher than any in it.
		if syncLog {
			if _, err := conn.ExecContext(ctx, `DELETE FROM main.sync_changes`); err != nil {
				return fmt.Errorf("clear the sync log the copy wrote: %w", err)
			}
			if _, err := conn.ExecContext(ctx, `INSERT INTO main.sync_changes SELECT * FROM old.sync_changes`); err != nil {
				return fmt.Errorf("copy sync_changes: %w", err)
			}
		}
		// AUTOINCREMENT's counters live in sqlite_sequence, which the list above
		// skips with every sqlite_ table. The copies already lifted each counter to
		// its table's highest id; this lifts it to the old file's, which is higher
		// when the newest rows had been deleted — so a pruned job, or a deleted
		// font, does not lend its id to the next one made.
		for _, q := range []string{
			`UPDATE main.sqlite_sequence AS m
			    SET seq = (SELECT o.seq FROM old.sqlite_sequence o WHERE o.name = m.name)
			  WHERE seq < (SELECT o.seq FROM old.sqlite_sequence o WHERE o.name = m.name)`,
			`INSERT INTO main.sqlite_sequence (name, seq)
			 SELECT o.name, o.seq FROM old.sqlite_sequence o
			  WHERE NOT EXISTS (SELECT 1 FROM main.sqlite_sequence m WHERE m.name = o.name)`,
		} {
			if _, err := conn.ExecContext(ctx, q); err != nil {
				return fmt.Errorf("carry the id counters: %w", err)
			}
		}
		return nil
	}()
	if copyErr != nil {
		fresh.Close()
		_, _ = removeWithRetry(tmp)
		_, _ = removeWithRetry(tmp + "-wal")
		_, _ = removeWithRetry(tmp + "-shm")
		return copyErr
	}
	if err := fresh.Close(); err != nil {
		return fmt.Errorf("close temp db: %w", err)
	}

	// Swap the fresh file in for the old one. swapLocked reopens both pools on
	// whatever is at the path when this returns: the recovered file, or the old
	// one when it could not be replaced, so the server is not left db-less.
	//
	// The old file's sidecars go first, because a -wal left beside the recovered
	// file would be replayed into it as if it were its own. swapLocked's checkpoint,
	// and the last connection's close after it, folded the -wal into the old file,
	// so an old file reopened after a failed promote has lost nothing with it.
	//
	// THE OLD FILE ITSELF IS NEVER DELETED, ONLY RENAMED OVER. Rename replaces its
	// target in one step (POSIX; Go's os.Rename on Windows passes
	// MOVEFILE_REPLACE_EXISTING), so a promote that fails leaves the old file where
	// it was, for swapLocked to reopen. This used to delete it and then rename, and
	// a rename that failed between the two left nothing at the path: the store sat
	// on closed pools, and the next boot made an empty database there, with the
	// library in the .recover file beside it.
	err = s.swapLocked(func() error {
		for _, suffix := range []string{"-wal", "-shm"} {
			if _, err := removeWithRetry(old + suffix); err != nil {
				return fmt.Errorf("remove old %s: %w", old+suffix, err)
			}
		}
		_, _ = removeWithRetry(tmp + "-wal")
		_, _ = removeWithRetry(tmp + "-shm")
		if err := promote(tmp, old); err != nil {
			return fmt.Errorf("promote recovered db: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	olog.Alertf("[recover] done — database rebuilt, all rows preserved")
	return nil
}

// Reset is a factory reset: it deletes the database files and re-initialises an
// empty schema. Deletion is by FILE, not row-by-row — a corrupt FTS index can
// block DELETE/DROP (the sync triggers touch the bad index), and the point is a
// guaranteed-clean slate. Everything is gone afterwards — users, sessions,
// settings, preferences, all library content, the job history and the system log
// — so the app returns to first-run onboarding. Both pools are swapped to the
// fresh file in place; callers holding their own *sql.DB (e.g. the session store)
// must re-read it.
func (s *Store) Reset() error {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.repairMu.Lock()
	defer s.repairMu.Unlock()
	path := s.path
	olog.Alertf("[reset] FACTORY RESET requested — wiping %s and re-initialising an empty database", path)
	if err := s.beforeSwapLocked(); err != nil {
		return err
	}
	// -wal / -shm first, then the main file. removeWithRetry tolerates Windows
	// briefly holding the handle after Close. A delete that fails leaves the main
	// file where it was, and swapLocked reopens it; the checkpoint swapLocked runs
	// first means a -wal already gone took nothing with it.
	err := s.swapLocked(func() error {
		for _, suffix := range []string{"-wal", "-shm", ""} {
			f := path + suffix
			removed, err := removeWithRetry(f)
			if err != nil {
				olog.Errorf(olog.CodeStoreResetDelete, "[reset] could not delete %s: %v — reopening the existing database", f, err)
				return fmt.Errorf("delete %s: %w", f, err)
			}
			if removed {
				olog.Printf("[reset] deleted %s", f)
			}
		}
		// A swap's reopen never creates the file (swapLocked says why), and an
		// empty database is this one's whole point, so it makes the file itself.
		// SQLite opens a zero-length file as an empty database; 0644 is the mode
		// SQLite would have created it with.
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("create the empty database %s: %w", path, err)
		}
		return f.Close()
	})
	if err != nil {
		return err
	}
	if err := s.Migrate(); err != nil {
		return fmt.Errorf("migrate fresh database: %w", err)
	}
	olog.Alertf("[reset] database re-initialised empty — app is back at first-run onboarding")
	return nil
}

// removeWithRetry deletes a file, retrying briefly because Windows can hold the
// handle for a moment after the sqlite connection closes. Reports whether a file
// was actually removed (absent = removed:false, err:nil).
func removeWithRetry(path string) (bool, error) {
	var err error
	for i := 0; i < 10; i++ {
		err = os.Remove(path)
		if err == nil {
			return true, nil
		}
		if os.IsNotExist(err) {
			return false, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false, err
}

// promote puts a recovered database over the old file. It is a variable so a
// test can make it fail: the case it exists for is a rename that fails while the
// file system goes on working, and no real file system can be made to refuse one
// rename and still let the old file be reopened in the same directory. A
// read-only directory refuses the -wal and -shm the reopen needs too.
var promote = renameWithRetry

// renameWithRetry renames from over to, retrying briefly for the same reason
// removeWithRetry does: Windows can hold a handle on the target for a moment
// after the connection closes.
func renameWithRetry(from, to string) error {
	var err error
	for i := 0; i < 10; i++ {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return err
}
