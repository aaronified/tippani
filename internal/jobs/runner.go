package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"tippani/internal/olog"
	"tippani/internal/outbound"
	"tippani/internal/store"
)

// What Enqueue, Stop, Rerun and Exclusive refuse with. The API maps each to its
// status (spec D); the text here is for logs and tests, and the words a reader
// sees are the API's.
var (
	ErrClosed        = errors.New("jobs: the server is shutting down")                             // 503; also one about to be replaced (Retire)
	ErrBusy          = errors.New("jobs: busy (a job, or a restore, reset or update, is running)") // 409
	ErrStale         = errors.New("jobs: the database was swapped since this request began")       // 409, answered like ErrBusy
	ErrAdminOnly     = errors.New("jobs: only an admin can start this kind of job")                // 403
	ErrLimit         = errors.New("jobs: already this many jobs queued or running")                // 429
	ErrNotFound      = errors.New("jobs: no such job")                                             // 404
	ErrNotRerunnable = errors.New("jobs: this job cannot be run again")                            // 409
	ErrUnknownKind   = errors.New("jobs: no such kind of job")                                     // 400
	ErrNoOwner       = errors.New("jobs: a job needs an account to belong to")                     // 400; also an account deleted mid-request, or being deleted (StopOwner)
	ErrTooLarge      = errors.New("jobs: a job's result may be at most 8 MB")                      // the kind's bug
)

// ErrDuplicate is Enqueue's answer when the same owner already has the same kind
// with the same params queued or running: pressing Fill gaps twice on one
// selection is one job, and the second press is told which (409, with ID).
type ErrDuplicate struct{ ID int64 }

func (e *ErrDuplicate) Error() string {
	return fmt.Sprintf("jobs: the same job is already queued or running (#%d)", e.ID)
}

// HoldEnv is the journey tier's test seam, declared here and in the header of
// every file that uses it: TIPPANI_JOBS_HOLD=1 keeps the worker from claiming,
// so every job enqueued stays waiting. A journey runs offline, where every job
// would otherwise finish in milliseconds and there would be no waiting job to
// see. It is honoured ONLY while outbound.Off() — a server that can reach the
// internet ignores it, so the switch cannot quietly stall a real deployment.
//
// TIPPANI_JOBS_HOLD=running is the same switch's other position, for a journey
// that has to see a job RUNNING: the worker claims as it always does, and the
// job it claims is held at its start, before its first step, until a Stop or
// shutdown ends it, while the jobs behind it wait. Offline a job runs in
// milliseconds, so without it nothing on a screen ever counts one running.
// Honoured on the same terms, offline only.
const HoldEnv = "TIPPANI_JOBS_HOLD"

// HoldRunning is HoldEnv's value that holds each claimed job at its start.
const HoldRunning = "running"

func holding() bool { return os.Getenv(HoldEnv) == "1" && outbound.Off() }

func holdingAtStart() bool { return os.Getenv(HoldEnv) == HoldRunning && outbound.Off() }

// MaxResult is the most a job's result may hold (SetResult refuses more). The
// result is read back whole by the job's own screen (a re-verify's preview) and
// kept in one row. A kind whose result grows with what it finds, rather than
// with what it was given, keeps its result under this itself — the re-verify's
// check stops keeping findings once the next would not fit, and says so in its
// log — since a result refused at the end loses everything the job did.
const MaxResult = 8 << 20

// progressEvery is the most often Progress writes: a fill of two thousand items
// is not two thousand writes, and a screen polling once a second sees no less.
const progressEvery = 500 * time.Millisecond

// stopFlushWait is the most a stopped job's finishing write waits for its last
// lines. A person who pressed Stop is watching the row, and FlushWait's two
// seconds is a stuck log's worth of wait, not a Stop's: the row reads stopped
// now, and a line the log had not written yet lands a moment after it, which
// the next poll picks up. Nothing is lost, only no longer waited for.
const stopFlushWait = 100 * time.Millisecond

// Kind is one sort of queued job: what it is called, who may start it, whether a
// finished one can be run again, and what it does.
//
// Run gets the job's own context, never a request's: it outlives the request
// that queued it by design. It is a child of the runner's, so shutdown ends it,
// and Stop ends it the moment Stop is pressed — the owner's "the job cancel button
// must also be the most responsive kill switch", and in the same breath "it still
// shall not break anything". So a run hands the context to every outward call,
// and asks ctx.Err() before each outward step and before every write, and an item
// whose context ended before its write is ABANDONED WHOLE: nothing it fetched is
// written, a file it downloaded is removed, and its database writes, which carry
// no context, are one transaction begun only after the last check, so a write
// that has begun finishes or rolls back whole and a Stop never lands inside one.
//
// It should check j.Stopping() between items and stop when it answers yes, ask it
// again after an item it abandoned, and report each item it finished with
// j.Progress. Stopping's yes is also how the runner tells a job Stop cut short
// from one Stop reached once its last item was written (finish), so a run asks it
// only where it would stop: between items, or after an abandoned one, never after
// the last one done.
//
// Counts, when set, is what the kind's screens read of a result without reading
// the result: a few numbers, and at most a short string (a people fetch's first
// error). SetResult calls it on the result it stores and keeps the answer beside
// it, because every list of jobs carries each job's counts and only the kind
// knows what its result's numbers mean. nil: the kind counts nothing.
type Kind struct {
	Name       string
	AdminOnly  bool
	Rerunnable bool
	Run        func(ctx context.Context, j *Job) error
	Counts     func(result json.RawMessage) map[string]any
}

// Owner is who a job is for, as the request knew them: the account, and the store
// generation read before the account was (store.Generation says why that order).
type Owner struct {
	UserID   int64
	Username string
	IsAdmin  bool
	Gen      uint64
}

// Options tunes a Runner. The zero value is the server's.
type Options struct {
	// PerOwner caps an owner's queued and running jobs (ErrLimit). 0 means 5.
	PerOwner int
	// CancelWait is how long Close waits for a job after cancelling the
	// runner's context, before marking it interrupted. 0 means 1 s.
	CancelWait time.Duration
	// FlushWait bounds the wait for a job's last lines before its finishing
	// write. 0 means 2 s. A job somebody stopped waits stopFlushWait at most,
	// whatever this says.
	FlushWait time.Duration
	// CloseWriteWait bounds how long each write Close makes after its wait —
	// marking the job it gave up on and the waiting ones interrupted — waits for
	// SQLite's write lock when somebody else holds it. 0 means half a second.
	// A write that gives up leaves its rows as they were, and the next start's
	// Boot interrupts them, saying the server restarted; shutdown's budget cannot
	// spare busy_timeout's five seconds for each.
	CloseWriteWait time.Duration
}

// Runner is the queue: one job at a time across the server, the rest waiting in
// the order they were started. Queued jobs are rows on the library pool, written
// synchronously like any other small write; their lines go through the Logbook.
//
// THE WORKER is one goroutine at most, started by the call that gives it work
// and gone when there is none. It claims the oldest waiting job, runs it, and
// looks again. The lost-wakeup guard is a mutex over {alive, pending}: whoever
// queues a job sets pending after its row is committed and starts a worker if
// none is alive; the worker clears pending before each look, and exits only if,
// finding nothing, it also finds pending still clear. A job committed before the
// look is found by it; one committed after sets pending, and the worker looks
// again.
type Runner struct {
	st   *store.Store
	lb   *Logbook
	opts Options

	kmu   sync.RWMutex
	kinds map[string]Kind

	// The runner's own context: every job runs under it, and Close cancels it.
	base   context.Context
	cancel context.CancelFunc

	mu        sync.Mutex
	closed    bool
	exclusive int // Exclusive calls in progress
	alive     bool
	pending   bool
	claiming  bool
	// inserts counts the Enqueue calls whose insert is in progress. Enqueue does
	// not hold r.mu across the insert, which waits for SQLite's write lock.
	// insertsDone is closed when the count drops to zero (waitInsertsLocked).
	inserts     int
	insertsDone chan struct{}
	// claimStop is every job a Stop asked for while the worker was claiming, with
	// the line naming who pressed it. The worker applies it to the job it took,
	// before running a step of it, and logs the line there, so the line is in
	// the log before anything the cancelled run says.
	claimStop map[int64]string
	// claimEnded is closed when the claim in progress ends. A Stop waits on it:
	// until the claim is over, nobody can say whether it took the job asked for.
	claimEnded chan struct{}
	running    *Job
	idle       chan struct{} // closed when the current worker exits
	// retireUntil is when Retire's hold ends, if the process has not been
	// replaced by then; the zero time when nothing called it.
	retireUntil time.Time
	// leaving counts, by account, the deletes under way that have stopped its
	// jobs (StopOwner) and not yet ended; Enqueue refuses such an account.
	leaving map[int64]int

	// held is every waiting job a Stop has stopped whose row may still read
	// waiting, by id (held.go says why, and who writes the row). Under its own
	// lock, never taken before mu, so a Stop on a waiting job never waits on an
	// Enqueue whose insert is waiting on somebody's write lock.
	hmu  sync.Mutex
	held map[int64]heldStop

	// secrets are what a job needs and must never be stored: a backup's
	// password. Kept by job id, never on the Job and never in the row, and
	// deleted on every way a job can end. Under their own lock, so a job
	// reading its secret mid-transaction never waits on an Enqueue that is
	// itself waiting on that transaction's write lock.
	smu     sync.Mutex
	secrets map[int64]any

	// afterClaim runs between a claim and the worker taking the lock again, told
	// whether the claim found a job. A test seam and nothing else: the one way to
	// land a Stop or an Enqueue inside that window, which lasts microseconds and
	// which no timing reaches on purpose.
	afterClaim func(found bool)
}

// NewRunner makes the queue. It starts nothing: Boot settles what a previous run
// left behind, and the first Enqueue starts the worker.
func NewRunner(st *store.Store, lb *Logbook, opts Options) *Runner {
	if opts.PerOwner <= 0 {
		opts.PerOwner = 5
	}
	if opts.CancelWait <= 0 {
		opts.CancelWait = time.Second
	}
	if opts.FlushWait <= 0 {
		opts.FlushWait = 2 * time.Second
	}
	if opts.CloseWriteWait <= 0 {
		opts.CloseWriteWait = 500 * time.Millisecond
	}
	base, cancel := context.WithCancel(context.Background())
	r := &Runner{
		st: st, lb: lb, opts: opts,
		kinds: map[string]Kind{}, base: base, cancel: cancel,
		claimStop: map[int64]string{}, secrets: map[int64]any{}, leaving: map[int64]int{},
		held: map[int64]heldStop{}, idle: closedChan(),
	}
	// Every swap of the files writes the Stops this queue holds in memory into
	// the file it moves first (held.go). The store keeps one: the runner made
	// last, which is the one a server runs.
	st.BeforeSwap(r.writeHeldBeforeSwap)
	return r
}

// PerOwner is how many jobs one account may have waiting or running at once:
// the number a press refused with ErrLimit is told.
func (r *Runner) PerOwner() int { return r.opts.PerOwner }

func closedChan() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

// Register adds a kind. It panics on a name out of shape, a nil Run or a second
// registration: each is a mistake in the code that wires the kinds, found at
// start rather than at the first press.
func (r *Runner) Register(k Kind) {
	if !kindShape.MatchString(k.Name) || k.Run == nil {
		panic(fmt.Sprintf("jobs: bad kind %q", k.Name))
	}
	r.kmu.Lock()
	defer r.kmu.Unlock()
	if _, dup := r.kinds[k.Name]; dup {
		panic(fmt.Sprintf("jobs: kind %q registered twice", k.Name))
	}
	r.kinds[k.Name] = k
}

func (r *Runner) kind(name string) (Kind, bool) {
	r.kmu.RLock()
	defer r.kmu.RUnlock()
	k, ok := r.kinds[name]
	return k, ok
}

// Enqueue queues a job for owner and returns its id. params is stored as JSON
// and handed back to Run through j.Params; it must never hold a secret, which
// goes in secret instead and lives only in memory, for Run to read through
// j.Secret. total is the item count the screen shows before the first Progress.
//
// A params object with a from_job member (a job id) also records it in the row's
// from_job column: a re-verify's apply names the check it came from that way, and
// it is the one member of params the runner reads.
func (r *Runner) Enqueue(owner Owner, kind, subject string, params any, total int, secret any) (int64, error) {
	return r.enqueue(context.Background(), owner, kind, subject, params, total, secret, 0, 0)
}

// EnqueueContext is Enqueue with a bound on the wait for a database connection:
// when ctx ends first, the insert gives up and returns ctx's error. A write lock
// held elsewhere is retried as Enqueue retries it (busyRetry, about half a minute
// at most), but not past ctx: no attempt starts once ctx has ended or once its
// deadline is nearer than one busy_timeout, and the lock's error is returned. A
// caller that must answer within a set time still needs its own timer, since a
// write the storage does not finish is not bounded by either (handleScanMount
// has one).
func (r *Runner) EnqueueContext(ctx context.Context, owner Owner, kind, subject string, params any, total int, secret any) (int64, error) {
	return r.enqueue(ctx, owner, kind, subject, params, total, secret, 0, 0)
}

// enqueue queues a job. self is the id of a running job that is queueing its own
// continuation (0 otherwise): that job is not counted against the duplicate check or the
// owner's limit, because it ends as soon as the new job is in the table.
func (r *Runner) enqueue(ctx context.Context, owner Owner, kind, subject string, params any, total int, secret any, rerunOf, self int64) (int64, error) {
	k, ok := r.kind(kind)
	if !ok {
		return 0, ErrUnknownKind
	}
	if owner.UserID == 0 {
		return 0, ErrNoOwner
	}
	if k.AdminOnly && !owner.IsAdmin {
		return 0, ErrAdminOnly
	}
	p, err := canonicalParams(params)
	if err != nil {
		return 0, fmt.Errorf("jobs: params: %w", err)
	}

	// r.mu IS NOT HELD ACROSS THE INSERT. The insert waits for SQLite's write lock,
	// and on the owner's NAS (3.4.1) a write that did not finish kept that lock. With
	// r.mu held, every Stop, Close and other Enqueue then waited too, with no end.
	// The insert is counted instead (inserts), and Close, Exclusive and StopOwner
	// wait for the count to reach zero, so a job being inserted is in the table
	// before they look at the table.
	r.mu.Lock()
	switch {
	case r.closed, r.retiringLocked():
		r.mu.Unlock()
		return 0, ErrClosed
	case r.exclusive > 0:
		r.mu.Unlock()
		return 0, ErrBusy
	case r.leaving[owner.UserID] > 0:
		r.mu.Unlock()
		return 0, ErrNoOwner
	case owner.Gen != r.st.Generation():
		r.mu.Unlock()
		return 0, ErrStale
	}
	if r.inserts == 0 {
		r.insertsDone = make(chan struct{})
	}
	r.inserts++
	r.mu.Unlock()

	// A HELD LOCK IS RETRIED, as the worker's claim and finish retry it. SQLite's
	// busy wait is not fair: a press that has waited its five seconds is not first
	// in line, and while newer writers kept winning it was answered "database is
	// locked" (the race nightly's 519 of 520). Each attempt is its own
	// transaction, so the account, duplicate and limit checks are asked again.
	// It gives up at Close, when ctx ends, and before an attempt ctx's deadline
	// would leave no time to finish: a caller with an answer due (a Scan press,
	// scanPressWait) gets the lock's error rather than a job queued after it was
	// told none was. The bound is busyRetry's, about half a minute.
	giveUp := func() bool {
		if r.isClosed() || ctx.Err() != nil {
			return true
		}
		dl, ok := ctx.Deadline()
		return ok && time.Until(dl) < store.BusyTimeout+busyCeiling
	}
	var id int64
	err = busyRetry(ctx, busyAttempts, busyBackoff, busyCeiling, giveUp, func() error {
		var ierr error
		id, ierr = r.insert(ctx, owner, kind, cleanSubject(subject), p, total, rerunOf, self, secret)
		return ierr
	})

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.inserts--; r.inserts == 0 {
		close(r.insertsDone)
	}
	// Kicked when the insert refuses, too. A press refused as a duplicate or as
	// one too many is a press on jobs that are already waiting, and if a claim
	// that failed on a locked database left them with no worker, pressing again
	// is what a reader will do and has to be what starts one. A kick with
	// nothing waiting costs a worker that looks once and exits.
	r.kickLocked()
	return id, err
}

// insert checks the account, the duplicate and the limit and inserts, in one
// transaction, so two presses at once cannot both pass either check.
//
// THE ACCOUNT IS CHECKED HERE, BY ID AND NAME, because 0079's trigger only clears
// user_id on the rows that exist when an account is deleted, and users.id is
// reused. A request that resolved its account just before the delete would
// otherwise insert the dead id just after it, and the job would run for whoever
// is given that id next. The main pool's transactions take the write lock at
// BEGIN (_txlock=immediate), so no delete lands between this check and the
// insert, and the trigger covers every delete after it: a user_id on a queued
// row always names the account that queued it, which is what lets the claim
// (execute) and Rerun check the id alone.
//
// The secret, if any, is stored before the commit. A worker can claim the row as
// soon as it is committed, and the run must find its secret then.
func (r *Runner) insert(ctx context.Context, owner Owner, kind, subject, params string, total int, rerunOf, self int64, secret any) (int64, error) {
	tx, err := r.st.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var one int
	switch err := tx.QueryRow(`SELECT 1 FROM users WHERE id = ? AND username = ?`, owner.UserID, owner.Username).Scan(&one); {
	case errors.Is(err, sql.ErrNoRows):
		return 0, ErrNoOwner
	case err != nil:
		return 0, err
	}
	// A job a Stop has stopped is not the same job waiting, nor one of the five,
	// though its row may not say so yet (held.go).
	held := r.heldJSON()
	var dup int64
	err = tx.QueryRow(`SELECT id FROM jobs WHERE user_id = ? AND kind = ? AND params = ?
		AND state IN ('queued', 'running') AND id NOT IN (SELECT value FROM json_each(?)) AND id <> ? ORDER BY id LIMIT 1`,
		owner.UserID, kind, params, held, self).Scan(&dup)
	switch {
	case err == nil:
		return 0, &ErrDuplicate{ID: dup}
	case !errors.Is(err, sql.ErrNoRows):
		return 0, err
	}
	var n int
	if err := tx.QueryRow(`SELECT count(*) FROM jobs WHERE user_id = ? AND state IN ('queued', 'running')
		AND id NOT IN (SELECT value FROM json_each(?)) AND id <> ?`, owner.UserID, held, self).Scan(&n); err != nil {
		return 0, err
	}
	if n >= r.opts.PerOwner {
		return 0, ErrLimit
	}
	res, err := tx.Exec(`INSERT INTO jobs (user_id, username, kind, queued, subject, state, params, total,
		                                   rerun_of, from_job, created_at)
		VALUES (?, ?, ?, 1, ?, 'queued', ?, ?, ?, ?, ?)`,
		owner.UserID, owner.Username, kind, subject, params, max(total, 0),
		nullID(rerunOf), nullID(fromJobOf(params)), time.Now().UnixMilli())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if secret != nil {
		r.smu.Lock()
		r.secrets[id] = secret
		r.smu.Unlock()
	}
	if err := tx.Commit(); err != nil {
		r.forget(id)
		return 0, err
	}
	return id, nil
}

// waitInsertsLocked waits until no Enqueue is inserting a job. It is called with
// r.mu held and returns with it held; it lets go of r.mu while it waits.
func (r *Runner) waitInsertsLocked() {
	for r.inserts > 0 {
		done := r.insertsDone
		r.mu.Unlock()
		<-done
		r.mu.Lock()
	}
}

// canonicalParams is params as JSON with its keys sorted and no spaces, so two
// presses that mean the same job store the same text and the duplicate check can
// compare them. A json.RawMessage (a rerun's stored params) goes through the same
// round trip.
func canonicalParams(params any) (string, error) {
	var raw []byte
	switch p := params.(type) {
	case nil:
		return "{}", nil
	case json.RawMessage:
		raw = p
	default:
		b, err := json.Marshal(p)
		if err != nil {
			return "", err
		}
		raw = b
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// fromJobOf is params' from_job, when it is a positive whole number.
func fromJobOf(params string) int64 {
	var p struct {
		FromJob json.Number `json:"from_job"`
	}
	if json.Unmarshal([]byte(params), &p) != nil {
		return 0
	}
	n, err := p.FromJob.Int64()
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func nullID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

// kickLocked tells the worker there may be work, starting one if none is alive
// and nothing holds it off.
func (r *Runner) kickLocked() {
	r.pending = true
	if r.alive || r.closed || r.exclusive > 0 || r.retiringLocked() {
		return
	}
	r.alive = true
	r.idle = make(chan struct{})
	go r.work(r.idle)
}

// isClosed is whether shutdown has begun: a claim still retrying against a locked
// database stops trying then, since Close interrupts whatever waits.
func (r *Runner) isClosed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closed
}

// work is the worker: claim, run, repeat, and exit when there is nothing to claim.
func (r *Runner) work(idle chan struct{}) {
	defer close(idle)
	for {
		r.mu.Lock()
		if r.closed || r.exclusive > 0 || holding() {
			r.alive = false
			r.mu.Unlock()
			return
		}
		r.pending = false
		r.claiming = true
		r.claimEnded = make(chan struct{})
		r.mu.Unlock()

		var j *Job
		err := busyRetry(context.Background(), busyAttempts, busyBackoff, busyCeiling, r.isClosed, func() error {
			// The rows of the waiting jobs a Stop held first (held.go): the claim
			// is where the worker waits for the lock anyway, and a claim in
			// progress is what Exclusive waits out, so no swap lands between. A
			// lock held elsewhere is retried with the claim; any other failure
			// keeps the marks, which the claim leaves out, for the next writer.
			if err := r.settleHeld(r.st.DB); err != nil && store.IsBusy(err) {
				return err
			}
			// The hold is asked again at the claim itself. The loop's own check
			// comes before the held rows' write and the claim's retries, and a job
			// enqueued in between was claimed past a hold that had just come on.
			// This narrows that gap and cannot close it, since an env read is not
			// a lock. The seam is set before a server starts in real use, so only
			// a test can open the gap at all, and
			// TestTheHoldSeamHoldsOnlyAnOfflineServer closes the rest by flipping
			// the switch inside Exclusive.
			if holding() {
				j = nil
				return nil
			}
			var err error
			j, err = r.claim()
			return err
		})
		if r.afterClaim != nil {
			r.afterClaim(j != nil)
		}

		r.mu.Lock()
		r.claiming = false
		close(r.claimEnded)
		var stopLine string
		stop := false
		if j != nil {
			stopLine, stop = r.claimStop[j.id]
			// A Stop that held the job while the claim was under way (held.go),
			// and has logged its line: it is stopped before its first step.
			if r.unhold(j.gen, j.id) {
				stop = true
			}
		}
		clear(r.claimStop)
		if err != nil {
			// A lock held through every retry, or a write that cannot work. The
			// worker goes, rather than spin on a database that is refusing it;
			// the job stays queued, and the next Enqueue — even one refused as
			// the same job — or the end of an Exclusive starts a worker for it.
			olog.Errorf(olog.CodeJobRecord, "[jobs] claiming the next job: %v", err)
		}
		if j == nil {
			if err == nil && r.pending {
				r.mu.Unlock()
				continue
			}
			r.alive = false
			r.mu.Unlock()
			return
		}
		j.ctx, j.cancel = context.WithCancel(r.base)
		if stop {
			j.stop.Store(true)
			if stopLine != "" {
				j.Log(LevelInfo, "%s", stopLine)
			}
		}
		if j.stop.Load() {
			j.cancel() // stopped before its first step: it takes none
		}
		if r.closed {
			j.shutdown.Store(true) // claimed as Close began: it ends at once, interrupted
		}
		r.running = j
		r.mu.Unlock()

		r.run(j) // finish lets go of the job (release) before it returns
	}
}

// release is the worker letting go of a job whose end is written: its context is
// let go of the runner's, nothing is in hand any more, and WaitOwnerIdle's wait
// is over.
//
// IT IS CALLED THE MOMENT THE END IS IN THE ROW, NOT ONCE THE WORKER IS BACK AT
// THE TOP OF ITS LOOP. The row is what a reader is shown: a screen that reads the
// backup succeeded offers Restore, and a press that lands while the worker is
// still printing the job's line had Exclusive answer "a job is running" over a job
// whose row said it had finished (TestRestoreRoundTrip, failing in CI with the
// safety copy's job reading succeeded one request earlier). Released after the
// write, a Stop finds no job in hand and the row ended, which leaves it as it is,
// and a row left running by a failed write is released too, for Stop to settle.
func (r *Runner) release(j *Job) {
	j.cancel()
	r.mu.Lock()
	r.running = nil
	close(j.over)
	r.mu.Unlock()
}

// claim marks the oldest waiting job running and returns it, or nil when none
// waits. One statement, so a Stop's compare-and-set on the same row either
// lands before it (and there is nothing to claim) or after it (and finds it
// running).
func (r *Runner) claim() (*Job, error) {
	// The generation is read with a claim in progress, which Exclusive waits out
	// before any swap, so it is the generation of the file the claim reads.
	j := &Job{r: r, started: time.Now(), gen: r.st.Generation(), over: make(chan struct{})}
	var stopReq int
	// A job a Stop has held is left out (held.go); one held after this read is
	// stopped by work before its first step.
	err := r.st.DB.QueryRow(`UPDATE jobs SET state = 'running', started_at = ?
		WHERE id = (SELECT id FROM jobs WHERE state = 'queued' AND id NOT IN (SELECT value FROM json_each(?))
		            ORDER BY id LIMIT 1)
		RETURNING id, user_id, username, kind, subject, params, total, stop_requested`,
		j.started.UnixMilli(), r.heldJSON()).
		Scan(&j.id, &j.uid, &j.username, &j.kind, &j.subject, &j.params, &j.total, &stopReq)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	j.stop.Store(stopReq != 0)
	return j, nil
}

// run runs one claimed job to its end and records the end.
func (r *Runner) run(j *Job) {
	r.finish(j, r.execute(j))
}

var (
	errOwnerGone    = errors.New("the account that started this job is gone")
	errNoLongerKind = errors.New("this server no longer knows this kind of job")
	errNoLongerAdmn = errors.New("the account that started this job is no longer an admin")
)

// execute checks the owner and runs the kind, catching a panic.
//
// THE OWNER IS CHECKED BY ID ALONE, not by id and name as the spec first had
// it. A reader may rename themselves while their job waits, and the row keeps
// the name it was started under. The id is enough because insert checked the
// account by id and name in the transaction that added the row, and 0079's
// trigger sets user_id to NULL on every delete after that, in the same
// statement: a user_id still on the row names the account that queued it, never
// whoever is given that id next. A restore interrupts every waiting job as it
// carries them over, so no job from another generation is ever claimed.
func (r *Runner) execute(j *Job) (err error) {
	if !j.uid.Valid {
		return errOwnerGone
	}
	var name string
	var admin bool
	switch err := r.st.DB.QueryRow(`SELECT username, is_admin FROM users WHERE id = ?`, j.uid.Int64).
		Scan(&name, &admin); {
	case errors.Is(err, sql.ErrNoRows):
		return errOwnerGone
	case err != nil:
		return fmt.Errorf("reading the account that started this job: %w", err)
	}
	j.owner = Owner{UserID: j.uid.Int64, Username: name, IsAdmin: admin, Gen: j.gen}
	k, ok := r.kind(j.kind)
	if !ok {
		return errNoLongerKind
	}
	if k.AdminOnly && !admin {
		return errNoLongerAdmn
	}
	// HoldEnv=running: held before its first step, so it has done nothing when
	// the Stop that ends it lands, and ends stopped (or interrupted, at shutdown)
	// as any run cut short on its context does.
	if holdingAtStart() {
		<-j.ctx.Done()
		return j.ctx.Err()
	}
	defer func() {
		if p := recover(); p != nil {
			// The stack goes to the server's log with the code; the job's own
			// error says only where to look.
			olog.Errorf(olog.CodeJobPanic, "[jobs] #%d %s panicked: %v\n%s", j.id, j.kind, p, debug.Stack())
			err = fmt.Errorf("the job stopped on an internal error (%s)", olog.CodeJobPanic)
		}
	}()
	return k.Run(WithRecorder(j.ctx, j), j)
}

// finish records how a job ended. Its last line is logged and flushed first, so
// a screen that sees the job finished finds its whole log already there. A job
// Close gave up on was already marked interrupted, with its line; nothing more is
// written for it but the stdout line.
//
// The finishing write waits out a held lock (busyRetry), and stops waiting if
// Close gives up on the job meanwhile, since that already wrote its end. A write
// that fails even so leaves the row reading running with nothing to end it; the
// server's line then says the end was not recorded, rather than naming a state
// the record does not hold, and Stop settles the row (settleOrphan).
//
// A JOB IS STOPPED ONLY IF IT STOPPED SHORT. Stop cancels the job at once, and
// the item in hand is abandoned whole — but a Stop that lands once the last item
// is written has nothing left to stop: the job did everything it was given, and
// reading stopped — offered again, its finished message already sent, a check's
// complete findings refused a review — would say otherwise. So stopped (or, for a
// shutdown, interrupted) is a job whose run was told to stop (Stopping answered
// yes, between items or after the item it abandoned) or ended on its context; a
// run that was never told did every item, and a job with no items to stop
// between (a backup) ends as its run did.
//
// A STOPPED JOB'S END IS WRITTEN AT ONCE. Its flush waits stopFlushWait at most,
// not FlushWait, so the row a person is watching reads stopped within a moment of
// the press.
func (r *Runner) finish(j *Job, runErr error) {
	j.ended.Store(true)
	short := runErr != nil || j.told.Load()
	state, errText, last, lvl := StateSucceeded, "", "", LevelInfo
	switch {
	case runErr != nil && !(j.stopAsked() && errors.Is(runErr, context.Canceled)):
		state, errText = StateFailed, clean(LevelError, runErr.Error())
		last, lvl = "failed: "+errText, LevelError
	case j.stop.Load() && short:
		state, last = StateStopped, "stopped"
	case j.shutdown.Load() && short:
		// Nobody pressed Stop: the server stopped under it.
		state, last, lvl = StateInterrupted, "the server stopped while this job was running", LevelWarn
	}
	done, total := j.final()
	var recErr error
	if j.abandoned.Load() {
		state = StateInterrupted
	} else {
		if last != "" {
			j.Log(lvl, "%s", last)
		}
		wait := r.opts.FlushWait
		if j.stop.Load() {
			wait = min(wait, stopFlushWait)
		}
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		r.lb.Flush(ctx)
		cancel()
		recErr = busyRetry(context.Background(), busyAttempts, busyBackoff, busyCeiling, j.abandoned.Load, func() error {
			_, err := r.st.DB.Exec(`UPDATE jobs SET state = ?, error = ?, done = ?, total = ?, finished_at = ?
				WHERE id = ? AND state = 'running'`,
				state, errText, done, total, time.Now().UnixMilli(), j.id)
			return err
		})
	}
	r.forget(j.id)
	r.release(j)

	who := j.owner.Username
	if who == "" {
		who = j.username
	}
	dur := took(time.Since(j.started))
	// Named as the export names it (Title), so the line in `docker logs` and
	// the Markdown somebody is handed call the job the same thing.
	name := Title(j.kind, j.subject, total)
	if recErr != nil {
		olog.Errorf(olog.CodeJobRecord, "[jobs] #%d %s for %s could not record its end (it %s in %s, %d/%d), so it reads running until Stop or a restart settles it: %v",
			j.id, name, who, state, dur, done, total, recErr)
		return
	}
	line := fmt.Sprintf("[jobs] #%d %s for %s %s in %s (%d/%d)", j.id, name, who, state, dur, done, total)
	if errText != "" {
		line += ": " + errText
	}
	olog.Printf("%s", line)
}

func took(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(time.Second).String()
}

// forget drops what the runner holds in memory for a job that has ended.
func (r *Runner) forget(ids ...int64) {
	r.smu.Lock()
	defer r.smu.Unlock()
	for _, id := range ids {
		delete(r.secrets, id)
	}
}

// visible says whether viewer may see (and so stop) a job owned by uid: their own,
// or anyone's for an admin. Another reader's job does not exist for them (404).
func visible(viewer Owner, uid sql.NullInt64) bool {
	return viewer.IsAdmin || (uid.Valid && uid.Int64 == viewer.UserID)
}

// Stop stops a job at once: a waiting one before it starts, a running one by
// cancelling its context, so what it has in flight aborts now and the item in
// hand is left untouched (Kind says how a run keeps that promise). A job that has
// already ended is left as it ended. A job the viewer may not see is ErrNotFound.
//
// A WAITING JOB IS STOPPED IN MEMORY FIRST, and its row is written after, when
// SQLite's write lock can be had (held.go): the press is answered at once while
// somebody else's transaction holds that lock, and from the answer on nothing
// claims the job and every read of the queue reads it stopped. The mark cannot
// lose a race with the worker's claim (hold says why): a job the claim got to
// first is stopped as the running job, in memory as well as in its row, where the
// worker, claiming or running it, will see it. A row that reads running with no
// job in the worker's hands is one whose end was never recorded, and it is
// settled (settleOrphan); stopHeldLocked says which is which.
func (r *Runner) Stop(id int64, viewer Owner) error {
	var state string
	var fresh, taken []int64
	// The row is read, and a waiting job marked, with no swap under way (held.go).
	err := r.steady(func(db *sql.DB, gen uint64) error {
		if viewer.Gen != gen {
			return ErrStale
		}
		var uid sql.NullInt64
		switch err := db.QueryRow(`SELECT user_id, state FROM jobs WHERE id = ?`, id).Scan(&uid, &state); {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		}
		if !visible(viewer, uid) {
			return ErrNotFound
		}
		if state != StateQueued {
			return nil
		}
		var err error
		fresh, taken, err = r.hold(db, gen, []int64{id})
		return err
	})
	if err != nil {
		return err
	}
	switch state {
	case StateQueued:
		if len(taken) == 0 {
			if len(fresh) == 1 {
				r.forget(id)
				r.lb.jobLineIn(viewer.Gen, id, LevelInfo, fmt.Sprintf("%s stopped it before it started", viewer.Username))
				r.settleHeldSoon()
			}
			return nil
		}
		// Claimed since its row was read: it is stopped as the running job is.
	case StateRunning:
	default:
		return nil // it has ended, and is left as it ended, with nothing written
	}
	// The job in hand is stopped before anything is written (signalRunning), and
	// its log says who pressed, once.
	//
	// THE LINE SAYS WHO PRESSED, AND NOTHING THE JOB'S END COULD CONTRADICT. A
	// Stop that lands once the last item is written leaves the job succeeded
	// (finish), so a line claiming it was stopped, or that an item was left
	// untouched, would sit in a finished job's log saying otherwise. What became
	// of the item in hand is the kind's to say, and it says it (abandoned, in
	// httpapi), on the item it left.
	pressed := fmt.Sprintf("%s pressed Stop", viewer.Username)
	r.signalRunning(func(j *Job) bool { return j.id == id }, pressed)
	// A claim in progress, which signalRunning leaves alone, is waited out here.
	r.mu.Lock()
	held := r.stopHeldLocked(id, pressed)
	r.mu.Unlock()
	if !held {
		_, err := r.settleOrphan(viewer.Gen, id, fmt.Sprintf("its end was never recorded; %s stopped it, and it is marked interrupted", viewer.Username))
		return err
	}
	// The row's flag, for a claim that reads it; the job itself was stopped above.
	_, err = r.st.DB.Exec(`UPDATE jobs SET stop_requested = 1 WHERE id = ? AND state = 'running'`, id)
	return err
}

// signalRunning stops the job in the worker's hands, if match picks it, before a
// Stop, a Stop all or an account's delete writes anything, and says which job
// that was (0 for none). Stopping it is what stopHeldLocked does to a job it
// finds held (stopLocked): the line naming who pressed, the flag and the cancel.
// The paths after this find the flag already set, so they do not log it again.
//
// THE JOB HEARS A STOP BEFORE THE STOP WRITES. Each of those writes waits for
// SQLite's write lock, and a job can be the one holding it: an import stages its
// whole file in one transaction, and an approval writes each work in one, and
// either asks whether to stop from inside it (between works, before its commit)
// so that a Stop rolls it back whole. Signalled only after its own writes, a Stop
// waited for that transaction to finish by itself — committed, the Stop too late
// for it — or gave up after busy_timeout's five seconds and answered an error.
// Told first, the job rolls back and lets go of the lock, and the writes that
// follow go through. AND ITS CONTEXT IS CANCELLED HERE TOO, at the press rather
// than after the writes (the owner's "most responsive kill switch"): what the run
// has in flight aborts then, not once the writes that follow have had the lock
// and answered. A claim in progress is left to stopHeldLocked, which waits it
// out; the claim is one statement, and no job is in hand until it ends. A job
// whose run is over (ended) is left to finish, as stopHeldLocked leaves it.
func (r *Runner) signalRunning(match func(*Job) bool, line string) (id int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j := r.running
	if r.claiming || j == nil || !match(j) || j.ended.Load() {
		return 0
	}
	r.stopLocked(j, line)
	return j.id
}

// stopLocked stops a job the worker holds, whose run is not over. It is three
// things, in this order: the line naming who pressed it, logged once however
// many presses land; the flag the run's own checks read; and the cancel, which
// aborts whatever the run has in flight. The line goes first so that it is in the
// log ahead of anything the cancelled run says on its way out. Called with r.mu
// held, which is what makes the line once.
func (r *Runner) stopLocked(j *Job, line string) {
	if !j.stop.Load() {
		j.Log(LevelInfo, "%s", line)
	}
	j.stop.Store(true)
	j.cancel()
}

// stopHeldLocked stops the job in the worker's hands, if it is id, and reports
// whether it was held (stopLocked says what stopping it is). A job the worker
// does not hold has ended, whatever its row says, and nothing is kept for it.
//
// A CLAIM IN PROGRESS IS WAITED OUT. Until it ends, the row the claim took reads
// running while the worker has not yet said which job it holds, so a running row
// cannot be told from one left running by a failed finishing write — and taking
// the one for the other would either leave that one running for good or mark the
// job just claimed interrupted as it starts. So the stop goes in claimStop, with
// its line, where the worker applies it before the job's first step if the claim
// took id, and the answer waits for the claim, which is one statement. Called and
// returning with r.mu held; it lets go of it while it waits.
func (r *Runner) stopHeldLocked(id int64, line string) (held bool) {
	for r.claiming {
		if _, asked := r.claimStop[id]; !asked {
			r.claimStop[id] = line
		}
		ended := r.claimEnded
		r.mu.Unlock()
		<-ended
		r.mu.Lock()
	}
	j := r.running
	if j == nil || j.id != id {
		return false
	}
	if j.ended.Load() {
		return true // its run is over and its end is being written: nothing is left to stop
	}
	r.stopLocked(j, line)
	return true
}

// settleOrphan ends a row that reads running although no job is in the worker's
// hands: a job whose finishing write failed past every retry (finish says so on
// stderr). Nothing would ever write its end, and until something does it counts
// toward its owner's five, blocks the same job being started again and stands in
// every waiting job's count ahead — so Stop settles it, as interrupted, as a
// restart would have. The caller has seen that the worker does not hold it, with
// no claim in progress (stopHeldLocked); it cannot come to hold it afterwards,
// because a claim takes only a waiting row, and the compare-and-set leaves a row
// that has since ended alone. It reports whether it settled the row.
func (r *Runner) settleOrphan(gen uint64, id int64, line string) (bool, error) {
	res, err := r.st.DB.Exec(`UPDATE jobs SET state = 'interrupted', finished_at = ? WHERE id = ? AND state = 'running'`,
		time.Now().UnixMilli(), id)
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return false, nil
	}
	r.forget(id)
	r.lb.jobLineIn(gen, id, LevelWarn, line)
	return true, nil
}

// StopAll stops every job the viewer can see, at once: their own, or everyone's
// for an admin (the confirm says so). Waiting jobs are stopped before they start;
// the running one is cancelled as Stop cancels it, its item in hand left
// untouched. It says how many of each. A row left reading running whose end was
// never recorded is settled at once and counted with the waiting ones: like them,
// it has ended by the time this returns.
func (r *Runner) StopAll(viewer Owner) (stopping, stoppedWaiting int, err error) {
	scope, args := "", []any{}
	if !viewer.IsAdmin {
		scope, args = " AND user_id = ?", []any{viewer.UserID}
	}
	return r.stopWhere(&viewer, scope, args, func(j *Job) bool { return visible(viewer, j.uid) },
		fmt.Sprintf("%s stopped it before it started", viewer.Username),
		fmt.Sprintf("%s pressed Stop all", viewer.Username),
		fmt.Sprintf("its end was never recorded; %s stopped every job, and it is marked interrupted", viewer.Username))
}

// StopOwner stops every job of an account that is about to be deleted, at once:
// waiting ones before they start, the running one cancelled as Stop cancels it.
//
// AND THE ACCOUNT STARTS NOTHING MORE until the delete calls release, whichever
// way the delete ends. Between this and the delete's commit the account still
// exists, so a session of theirs still signed in could queue a job, the worker
// could claim it, and it would run on under an id that users.id hands to the
// next account made. Enqueue refuses them (ErrNoOwner) from the moment this is
// called, and this waits for the inserts already in progress, so a job queued an
// instant before is in the table by the time the statements below look, and is
// stopped with the rest. release is never nil, and a second call does nothing.
func (r *Runner) StopOwner(uid int64) (release func(), err error) {
	r.mu.Lock()
	r.leaving[uid]++
	// An insert that passed the check before leaving was raised finishes first,
	// so the statements below find its job.
	r.waitInsertsLocked()
	r.mu.Unlock()
	release = sync.OnceFunc(func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.leaving[uid]--; r.leaving[uid] <= 0 {
			delete(r.leaving, uid)
		}
	})
	_, _, err = r.stopWhere(nil, " AND user_id = ?", []any{uid}, func(j *Job) bool { return j.uid.Valid && j.uid.Int64 == uid },
		"stopped before it started: the account that started it is being deleted",
		"Stop, because the account that started this job is being deleted",
		"its end was never recorded; the account that started it is being deleted, and it is marked interrupted")
	return release, err
}

// WaitOwnerIdle waits until the worker holds no job of account uid, or until ctx
// ends (its error). The delete of an account calls it after StopOwner: a stopped
// run still has to come back — out of a database write it had begun, which
// finishes whole — and until it has it runs as the account's id, which users.id
// hands to the next account made once this one is gone. A claim in progress is
// waited out first, since until it ends nobody can say whose job it took.
func (r *Runner) WaitOwnerIdle(ctx context.Context, uid int64) error {
	for {
		r.mu.Lock()
		if r.claiming {
			ended := r.claimEnded
			r.mu.Unlock()
			select {
			case <-ended:
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		j := r.running
		r.mu.Unlock()
		if j == nil || !j.uid.Valid || j.uid.Int64 != uid {
			return nil
		}
		select {
		case <-j.over:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// stopWhere stops the jobs scope picks, and match picks the same jobs in memory,
// for the job in hand to hear it before any write (signalRunning). Its lines go
// only into the file its statements found the jobs in (gen, below).
//
// asked is the viewer of a Stop all: the file must be the one their request
// began on, and a press made while a swap is under way is refused rather than
// kept waiting (Runner.steady). nil is an account's delete, which waits a swap
// out and stops the jobs of the file it then finds.
func (r *Runner) stopWhere(asked *Owner, scope string, args []any, match func(*Job) bool, waitingLine, runningLine, orphanLine string) (stopping, stoppedWaiting int, err error) {
	// THE WAITING ONES FIRST, IN MEMORY (held.go), which is reads and no write:
	// the press is answered without waiting on somebody else's write lock, and
	// from here no claim takes them, so the running job, stopped next, cannot end
	// and hand the worker one of them before this has stopped it. One the worker
	// took meanwhile is running, and the running rows below find it. Read and
	// marked with no swap under way, as Stop's are.
	var gen uint64
	var fresh []int64
	var holdErr error
	find := func(db *sql.DB, now uint64) error {
		if asked != nil && asked.Gen != now {
			return ErrStale
		}
		gen = now
		queued, err := idsOf(db, `SELECT id FROM jobs WHERE state = 'queued'`+scope+` ORDER BY id`, args...)
		if err != nil {
			return err
		}
		fresh, _, holdErr = r.hold(db, gen, queued)
		return nil
	}
	if asked != nil {
		err = r.steady(find)
	} else {
		err = r.st.Steady(find)
	}
	if err != nil {
		return 0, 0, err
	}
	err = holdErr
	r.forget(fresh...)
	for _, id := range fresh {
		r.lb.jobLineIn(gen, id, LevelInfo, waitingLine)
	}
	stoppedWaiting = len(fresh)
	if err != nil {
		return 0, stoppedWaiting, err
	}
	early := r.signalRunning(match, runningLine)
	if len(fresh) > 0 {
		r.settleHeldSoon()
	}
	// The running rows are read, not written, for the same reason: the job in
	// hand, if it is in the viewer's scope, was stopped in memory just now, and
	// one that is not theirs may be the one holding the lock.
	running, err := r.ids(`SELECT id FROM jobs WHERE state = 'running'`+scope, args...)
	if err != nil {
		return 0, stoppedWaiting, err
	}
	// The job told first may have heard it and ended before that statement
	// looked: it was running when the press came, and it is counted so.
	if early != 0 && !slices.Contains(running, early) {
		stopping++
	}
	var flagged []int64
	for _, id := range running {
		r.mu.Lock()
		held := r.stopHeldLocked(id, runningLine)
		r.mu.Unlock()
		if held {
			stopping++
			flagged = append(flagged, id)
			continue
		}
		settled, err := r.settleOrphan(gen, id, orphanLine)
		if err != nil {
			return stopping, stoppedWaiting, err
		}
		if settled {
			stoppedWaiting++
		}
	}
	// The rows' flag, as Stop sets it. The jobs were stopped above, so a flag that
	// cannot have the lock within heldWriteWait is left unwritten, not waited for.
	if len(flagged) > 0 {
		_ = r.st.WithLockWait(heldWriteWait, func(c *sql.Conn) error {
			_, err := c.ExecContext(context.Background(), `UPDATE jobs SET stop_requested = 1
				WHERE state = 'running' AND id IN (SELECT value FROM json_each(?))`, jsonIDs(flagged))
			return err
		})
	}
	return stopping, stoppedWaiting, nil
}

// ids runs a statement that returns job ids.
func (r *Runner) ids(q string, args ...any) ([]int64, error) {
	return idsOf(r.st.DB, q, args...)
}

// idsOf is ids on any pool or pinned connection: Close's writes run on one whose
// wait for the lock is its own (store.WithLockWait).
func idsOf(db interface {
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
}, q string, args ...any) ([]int64, error) {
	rows, err := db.QueryContext(context.Background(), q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Rerun queues a finished job again, for the viewer: same kind, subject, params
// and item count, a new id, and rerun_of pointing back. Only the job's own owner
// may (an admin sees other readers' jobs, and still may not run them again as
// themselves); anyone else gets ErrNotFound. A kind that is not Rerunnable, or a
// job that ran in its request, is ErrNotRerunnable. AdminOnly is checked against
// the viewer now, not as they were when it first ran. A kind that needs a secret
// (a backup's password) needs it again: nothing kept one.
//
// A JOB A RESTORE CARRIED OVER IS NOT RUN AGAIN, whatever its kind (store.CarriedJob
// says why): its params name the replaced library's rows by id.
func (r *Runner) Rerun(id int64, viewer Owner, secret any) (int64, error) {
	if viewer.Gen != r.st.Generation() {
		return 0, ErrStale
	}
	var uid sql.NullInt64
	var kind, subject, params string
	var total, queued int
	var carried bool
	switch err := r.st.DB.QueryRow(`SELECT user_id, kind, subject, params, total, queued, `+store.CarriedJob+` FROM jobs WHERE id = ?`, id).
		Scan(&uid, &kind, &subject, &params, &total, &queued, &carried); {
	case errors.Is(err, sql.ErrNoRows):
		return 0, ErrNotFound
	case err != nil:
		return 0, err
	}
	if !uid.Valid || uid.Int64 != viewer.UserID {
		return 0, ErrNotFound
	}
	if k, ok := r.kind(kind); !ok || !k.Rerunnable || queued == 0 || carried {
		return 0, ErrNotRerunnable
	}
	return r.enqueue(context.Background(), viewer, kind, subject, json.RawMessage(params), total, secret, id, 0)
}

// Boot settles what the previous run of the server left: every job still waiting
// or running is interrupted, with a line saying so. Nothing resumes on its own —
// a person reruns it. serve() calls it once, after the store is open; the CLI
// commands that open the store beside a live server never do, or they would
// interrupt that server's running job.
func (r *Runner) Boot() error {
	gen := r.st.Generation()
	rows, err := r.st.DB.Query(`UPDATE jobs SET state = 'interrupted', finished_at = ?
		WHERE state IN ('queued', 'running') RETURNING id, started_at IS NOT NULL`, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var wasRunning bool
		if err := rows.Scan(&id, &wasRunning); err != nil {
			return err
		}
		line := "the server restarted while this job was waiting"
		if wasRunning {
			line = "the server restarted while this job was running"
		}
		r.lb.jobLineIn(gen, id, LevelWarn, line)
	}
	return rows.Err()
}

// Close is the queue's part of shutdown. It refuses new jobs, asks the running
// one to stop after the item in hand, and waits for it until ctx ends. Then it
// cancels the runner's context, so the job's outbound calls abort, and waits
// Options.CancelWait more. A job still not back is marked interrupted there and
// then (its goroutine is left to finish on its own; its end is not recorded over
// that). Every waiting job is interrupted. A job ended by shutdown is interrupted,
// not stopped: nobody pressed Stop. Those two writes wait at most
// Options.CloseWriteWait each for a lock held elsewhere, so Close as a whole is
// bounded: ctx, then CancelWait, then twice CloseWriteWait.
func (r *Runner) Close(ctx context.Context) error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	if j := r.running; j != nil {
		j.shutdown.Store(true)
	}
	idle := r.idle
	// No insert starts after closed is set, so this channel covers every insert
	// still in progress.
	inserted := closedChan()
	if r.inserts > 0 {
		inserted = r.insertsDone
	}
	r.mu.Unlock()

	var errs []error
	select {
	case <-idle:
	case <-ctx.Done():
		r.cancel()
		t := time.NewTimer(r.opts.CancelWait)
		select {
		case <-idle:
		case <-t.C:
			errs = append(errs, r.abandon())
		}
		t.Stop()
	}
	r.cancel()
	// An insert still in progress is waited for until ctx ends, so its job is
	// marked interrupted below. One that lands later stays waiting, and the next
	// start's Boot marks it interrupted.
	select {
	case <-inserted:
	case <-ctx.Done():
	}

	gen := r.st.Generation()
	var waiting []int64
	errs = append(errs, r.st.WithLockWait(r.opts.CloseWriteWait, func(c *sql.Conn) error {
		// A waiting job somebody stopped is stopped, not interrupted, though its
		// row may not say so yet (held.go).
		if err := r.settleHeld(c); err != nil {
			return err
		}
		var err error
		waiting, err = idsOf(c, `UPDATE jobs SET state = 'interrupted', finished_at = ? WHERE state = 'queued' RETURNING id`,
			time.Now().UnixMilli())
		return err
	}))
	r.forget(waiting...)
	for _, id := range waiting {
		r.lb.jobLineIn(gen, id, LevelWarn, "the server stopped before this job started")
	}
	return errors.Join(errs...)
}

// abandon marks the job still in the worker's hands interrupted, when shutdown
// can wait for it no longer.
func (r *Runner) abandon() error {
	r.mu.Lock()
	j := r.running
	r.mu.Unlock()
	if j == nil {
		return nil
	}
	j.abandoned.Store(true)
	r.forget(j.id)
	j.Log(LevelWarn, "the server stopped while this job was running, and could not wait for the item in hand")
	done, total := j.final()
	return r.st.WithLockWait(r.opts.CloseWriteWait, func(c *sql.Conn) error {
		_, err := c.ExecContext(context.Background(), `UPDATE jobs SET state = 'interrupted', done = ?, total = ?, finished_at = ?
			WHERE id = ? AND state = 'running'`, done, total, time.Now().UnixMilli(), j.id)
		return err
	})
}

// Exclusive runs fn with the queue held: a restore, a factory reset, a reindex or
// an update, each of which swaps or rewrites the database under whatever is
// running. It refuses with ErrBusy while a job runs; while fn runs, the worker
// claims nothing and Enqueue answers ErrBusy. Afterwards it lets go of the
// secrets of jobs fn ended (a restore interrupts every waiting job) and starts
// the worker if anything is waiting.
//
// A CLAIM IN PROGRESS IS WAITED OUT, NOT REFUSED. The worker looks for a job
// every time it is kicked — after every Enqueue, refused ones included, and
// after every Exclusive — and nearly always finds none. Refusing while it looked
// turned an admin's second maintenance step, pressed just after the first, into
// "a job is running" with nothing running at all. The claim is one statement,
// over in microseconds as a rule; against SQLite's write lock held elsewhere it
// is retried (busyRetry), and the wait can then be the retry's half a minute,
// busy_timeout's five seconds a try included. What it took decides: a job means
// ErrBusy, nothing means fn runs.
func (r *Runner) Exclusive(fn func() error) error {
	r.mu.Lock()
	// An insert in progress is waited out too, so its job is in the table before
	// fn swaps or rewrites the file. Against a lock held elsewhere that is the
	// insert's own retry, as long as the claim's at most.
	for r.claiming || r.inserts > 0 {
		if r.claiming {
			ended := r.claimEnded
			r.mu.Unlock()
			<-ended
			r.mu.Lock()
			continue
		}
		r.waitInsertsLocked()
	}
	switch {
	case r.closed, r.retiringLocked():
		r.mu.Unlock()
		return ErrClosed
	case r.running != nil:
		r.mu.Unlock()
		return ErrBusy
	}
	r.exclusive++
	r.mu.Unlock()
	defer func() {
		r.forgetEnded()
		r.mu.Lock()
		r.exclusive--
		if r.exclusive == 0 {
			r.kickLocked()
		}
		r.mu.Unlock()
	}()
	return fn()
}

// Retire keeps the queue from starting anything for d, as a server about to be
// replaced must: Enqueue and Exclusive answer ErrClosed, no worker is started,
// and a job already waiting stays waiting, for the next process's Boot to
// interrupt with its line. An update calls it once the recreater is launched,
// from inside its Exclusive, so the queue goes from held to retired with no
// moment between in which a job could start and then be cut off mid-item by the
// container's replacement. It must be called there: inside an Exclusive no
// worker is alive (one leaves at the top of its loop while an Exclusive runs),
// so keeping the next one from starting (kickLocked) is all it has to do.
//
// d IS A BOUND, NOT A DELAY. The process normally ends well inside it. One that
// is still here once d has passed was not replaced (a recreater that found no
// newer image exits and leaves this container running), and refusing every job
// until somebody restarts it by hand would be a second failure on top of the
// first. So the hold lapses by itself, with no timer: it is read at each press
// and each look, and the first press after it — an Enqueue, or an Exclusive's end
// — starts the worker for whatever was left waiting.
func (r *Runner) Retire(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.retireUntil = time.Now().Add(d)
}

// retiringLocked is whether Retire's hold is on. Called with r.mu held.
func (r *Runner) retiringLocked() bool { return time.Now().Before(r.retireUntil) }

// forgetEnded drops the secrets of jobs that are no longer waiting or running in
// the database the server is now on, whatever ended them.
func (r *Runner) forgetEnded() {
	r.smu.Lock()
	held := make([]int64, 0, len(r.secrets))
	for id := range r.secrets {
		held = append(held, id)
	}
	r.smu.Unlock()
	var ended []int64
	for _, id := range held {
		var n int
		err := r.st.DB.QueryRow(`SELECT count(*) FROM jobs WHERE id = ? AND state IN ('queued', 'running')`, id).Scan(&n)
		if err == nil && n == 0 {
			ended = append(ended, id)
		}
	}
	r.forget(ended...)
}

// Ahead is how many jobs, anybody's, are waiting or running ahead of job id: the
// "2 jobs ahead" a waiting job shows. A number and not rows, so it tells a reader
// nothing about whose they are.
func (r *Runner) Ahead(id int64) (int, error) {
	var n int
	err := r.st.DB.QueryRow(`SELECT count(*) FROM jobs WHERE state IN ('queued', 'running') AND id < ?
		AND id NOT IN (SELECT value FROM json_each(?))`, id, r.heldJSON()).Scan(&n)
	return n, err
}
