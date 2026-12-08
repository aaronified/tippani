package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tippani/internal/olog"
)

// SWAPPING THE DATABASE FILES UNDER A LIVE STORE. Three things do it: a restore
// (Swap, below), Recover and Reset (repair.go). Each used to close and reopen the
// one pool its own way, and with a second pool on the same file (LogDB) that stops
// being safe: a pool left open on a file that has been moved aside goes on writing
// into the moved file, and a pool the swap forgot to reopen answers every write
// with "database is closed" until a restart. So all three run through swapLocked,
// and it is the only code that closes or reopens a pool after Open.

// swapLocked is the body every swap shares. The caller holds logMu for writing and
// then repairMu (store.go gives the order), which is what parks the logbook's
// drainer in LogWrite for the whole swap.
//
// It checkpoints, closes the log pool and then the library pool, runs files with
// nothing open, and reopens both pools on whatever then sits at the path — on
// every exit, a failed files included, because a store left holding closed pools
// fails every request until somebody restarts it.
//
// THE REOPEN NEVER CREATES A FILE (openPools(false): SQLite's mode=rw). A swap
// that left nothing at the path — a move that stopped halfway, a rollback that
// said it put the old file back and did not — fails its reopen and says so. It
// used to skip the reopen when files failed and the path was empty, and to create
// a database whenever files succeeded, so a rollback that reported success over an
// empty path brought the server back on a new empty database while its caller,
// told the old files were back, went on to delete the directory holding them. A
// server that comes back empty after a failed swap looks like a server that lost
// everything; with the pools closed it only looks broken, the error says why, and
// the files are wherever the swap left them. Reset, the one swap whose point is an
// empty database, puts an empty file at the path itself.
//
// Every call counts a generation, failed or not: a failed swap may still have
// moved files, and a consumer that sees a new number only gives up trusting an id
// it noted before, which is the safe mistake.
//
// Nothing here or below it may take logMu or repairMu: the caller holds both, and
// neither is reentrant. That is why Recover's body is recoverLocked, which a
// restore's FTS self-heal reaches from inside Swap.
func (s *Store) swapLocked(files func() error) error {
	defer s.gen.Add(1)
	if err := s.Checkpoint(); err != nil {
		olog.Alertf("[store] pre-swap checkpoint returned: %v (continuing)", err)
	}
	// Log pool first: it is the one a drainer would be writing through, and
	// nothing is — logMu says so — so it closes with nothing in flight.
	if err := s.LogDB.Close(); err != nil {
		olog.Alertf("[store] closing the log pool before the swap returned: %v (continuing)", err)
	}
	if err := s.DB.Close(); err != nil {
		olog.Alertf("[store] closing the library pool before the swap returned: %v (continuing)", err)
	}
	filesErr := files()
	if err := s.openPools(false); err != nil {
		return errors.Join(filesErr, fmt.Errorf("reopen %s after the swap: %w", s.path, err))
	}
	s.forgetSyncCursors()
	return filesErr
}

// forgetSyncCursors ends every phone's incremental sync after a swap (0098,
// ADR-0950). The file now at the path has a sync log of its own — a backup's, as
// it stood when the backup was taken, or a rebuilt one — whose numbers say nothing
// about the cursors phones hold against the file it replaced: a phone past the
// restored file's last number would wait for changes it already has and never hear
// of the rows the restore took away. Clearing sync_state gives every reader a new
// epoch, so the next GET /sync/changes with an old cursor answers "reset" and the
// phone syncs in full once.
//
// Best effort, and it says so: a file from before 0098 has no such table (bringUp's
// migrate then makes an empty one, which is the same answer), and a failure here is
// one log line, because refusing a restore over it would keep the wrong library to
// spare a phone one full sync.
func (s *Store) forgetSyncCursors() {
	if _, err := s.DB.Exec(`DELETE FROM sync_state`); err != nil && !strings.Contains(err.Error(), "no such table") {
		olog.Warnf(olog.CodeSyncState, "[store] could not clear the sync cursors after a swap: %v", err)
	}
}

// ErrNotSwapped is a swap's answer when BeforeSwap's fn could not write what the
// file had to hold before it was replaced: nothing was copied, closed, moved or
// counted, and the server is on the file it was on.
var ErrNotSwapped = errors.New("the database was not swapped")

// BeforeSwap has fn run at the start of every swap of the database files — a
// restore, a recovery, a factory reset — before anything is read out of the file
// or moved, with the library pool on it, the logbook's writer parked and every
// Steady read waited out. The queue writes there the waiting jobs a Stop has
// stopped in memory and not yet in their rows (internal/jobs, held.go): after the
// swap nothing reads that memory against this file, and the file lives on as a
// restore's carried journal, a recovery's copy, or the database a failed restore
// puts back. fn must not take the swap lock or wait on the logbook. An error from
// it refuses the swap (ErrNotSwapped).
//
// IT RUNS BEFORE A RECOVERY'S COPY, not at its swap: the copy is what the server
// goes on with, and a row written into the old file after the copy was made is
// written into a file about to be thrown away. A RESTORE'S ROLLBACK DOES NOT RUN
// IT: the file a rollback moves aside is the one the failed restore brought in,
// which nothing was pressed in, and a rollback refused would leave the server on
// it.
func (s *Store) BeforeSwap(fn func(db *sql.DB) error) {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.beforeSwap = fn
}

// beforeSwapLocked runs BeforeSwap's fn, for a swap that holds logMu and repairMu
// and has touched nothing yet.
func (s *Store) beforeSwapLocked() error {
	if s.beforeSwap == nil {
		return nil
	}
	if err := s.beforeSwap(s.DB); err != nil {
		return fmt.Errorf("%w: %w", ErrNotSwapped, err)
	}
	return nil
}

// bringUp readies a database that has just been swapped in exactly as boot readies
// one: migrate forward, integrity-check, FTS self-heal. The caller holds logMu and
// repairMu, so the self-heal runs repairFTSLocked, whose escalation to a whole-file
// recovery (another swap) re-takes neither.
//
// As at boot, a self-heal that fails leaves search broken and is not a failed
// bring-up. Pools it could not reopen are: that recovery is a swap of its own, and
// one that ended with nothing it could open left the store on closed pools, which
// the self-heal only logs. So the pools are asked rather than assumed, and a
// restore on them rolls back instead of running its after step on a closed pool
// and answering "Restore complete" over a server that fails every request.
func (s *Store) bringUp() error {
	if err := s.Migrate(); err != nil {
		return fmt.Errorf("migrate restored database: %w", err)
	}
	s.CheckIntegrity()
	s.repairFTSLocked()
	if err := errors.Join(s.DB.Ping(), s.LogDB.Ping()); err != nil {
		return fmt.Errorf("the database is not open after its self-heal: %w", err)
	}
	return nil
}

// Swap replaces the database files under the live store, for a restore. It holds
// the swap lock from before the first file moves until both pools are open on the
// result, so everything between is one step to anybody else:
//
//   - move puts the new files in place, with both pools closed;
//   - both pools reopen on them, and they are brought up as boot would (bringUp);
//   - after, when given, runs on the new library pool while the logbook's drainer
//     is still parked — the restore carries the job history over here;
//   - when any of those fails, rollback (when given) is handed the failure and puts
//     the previous files back, and they are reopened and brought up the same way.
//     after does not run on them.
//
// A nil error means the new files are live. Any other error means they are not:
// the swap was refused before anything moved (ErrNotSwapped: BeforeSwap's fn
// failed), or the rollback put the old ones back, or — a *RollbackError — it could
// not, and the store holds whatever the failed rollback left.
//
// It replaces the CloseForSwap / ReopenAfterSwap pair, which left the gap between
// them unguarded: the restore's file moves ran with no lock held, and its rollback
// reopened the old files with a second, separate call. Callers holding their own
// *sql.DB (the session store) must re-read Store.DB afterwards, on every exit.
func (s *Store) Swap(move func() error, rollback func(cause error) error, after func(db *sql.DB) error) error {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	s.repairMu.Lock()
	defer s.repairMu.Unlock()

	// Nothing moved when this refuses, so there is nothing to put back.
	if err := s.beforeSwapLocked(); err != nil {
		return err
	}
	err := s.swapLocked(move)
	if err == nil {
		err = s.bringUp()
	}
	if err == nil && after != nil {
		err = after(s.DB)
	}
	if err == nil || rollback == nil {
		return err
	}
	rbErr := s.swapLocked(func() error { return rollback(err) })
	if rbErr == nil {
		rbErr = s.bringUp()
	}
	if rbErr != nil {
		return &RollbackError{Cause: err, Rollback: rbErr}
	}
	return err
}

// RollbackError is Swap's report that the swap failed and putting the previous
// files back failed too. The store is then on whatever the failed rollback left,
// which nothing can vouch for; the restore exits for a clean boot on it.
type RollbackError struct {
	Cause    error // why the swap failed
	Rollback error // why putting the old files back failed
}

func (e *RollbackError) Error() string {
	return fmt.Sprintf("%v; rolling back: %v", e.Cause, e.Rollback)
}

func (e *RollbackError) Unwrap() []error { return []error{e.Cause, e.Rollback} }
