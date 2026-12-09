package httpapi

// WHERE A GRIMMORY RUN READS FROM (ADR-0964, which amends ADR-0954 point 1). The owner said: "Always try to directly read the
// mariadb database rather than accessing grimmory", and, asked how updates sent back should travel, chose "Read the
// database, write through the API". So a run reads books, reading state and annotations from Grimmory's own database when
// one is set up and can be used, and from the API when not; and every write (a rating, a reading state) goes through the API,
// always, because the API applies Grimmory's own rules and Tippani never writes to Grimmory's tables.
//
// The database is optional and per reader. The reader gives a database administrator login once (grimmory_dbsetup.go); Tippani
// makes a read-only user of its own with it, keeps that user's login on the reader's Grimmory connection, and reads with it
// alone from then on. The reader's own Grimmory account is found in Grimmory's users table by the name they connected with.
// A database that is not set up, whose setup failed, cannot be reached, refuses the login, has no such user or is not laid out
// the way gdb knows is not an error: the run quietly uses the API and the sync's message says which it used and why.
// Covers always come from the API (Grimmory keeps them as files), and so does the sign-in.
//
// TIPPANI_OFFLINE needs no separate rule here: the grimmory.sync job is refused at the gate while it is on, before anything is
// read, so neither the database nor the API is touched.

import (
	"context"
	"errors"
	"fmt"

	"tippani/internal/grimmory"
	"tippani/internal/grimmory/gdb"
	"tippani/internal/jobs"
)

// grimSource is what a run reads books and annotations from. *grimmory.Client is one and a *gdb.Source is the other.
type grimSource interface {
	Books(ctx context.Context, page, size int) (grimmory.BookPage, error)
	Annotations(ctx context.Context, bookID string) ([]grimmory.Annotation, error)
}

// grimDBSource is a reader's view of Grimmory's database.
type grimDBSource interface {
	grimSource
	Info() gdb.Info
}

// realGrimDB opens the reader's view of Grimmory's database with the read-only login Tippani made for itself (grimmory_dbsetup.go).
// A reader who has not set it up, or whose setup failed, gets NotConfigured, which is not an error: the API is the way.
func realGrimDB(ctx context.Context, c *grimConn) (grimDBSource, func(), error) {
	if c.DBState != "ready" || c.DBUser == "" || c.DBHost == "" {
		return nil, nil, &gdb.Error{Kind: gdb.NotConfigured}
	}
	rd, err := gdb.Open(gdb.Config{Host: c.DBHost, Port: c.DBPort, Name: c.DBName, User: c.DBUser, Password: c.DBPassword})
	if err != nil {
		return nil, nil, err
	}
	src, err := rd.For(ctx, c.Username)
	if err != nil {
		_ = rd.Close()
		return nil, nil, err
	}
	return src, func() { _ = rd.Close() }, nil
}

// grimReads reads through the database while it works and through the API from the first time it does not. Once a run has
// given up on the database it does not try it again until the next run: one slow failure per run, not one per book.
type grimReads struct {
	db     grimDBSource
	api    grimSource
	logf   func(level, format string, args ...any)
	where  string
	close  func()
	failed string // why the database was given up on, "" while it is in use
	used   bool   // the database answered at least once
	note   string // why it was not used from the start ("" when it was, or when none is set up)
}

// openReads chooses the source for one run.
func (r *grimRun) openReads(ctx context.Context, conn *grimConn) *grimReads {
	g := &grimReads{api: r.cl, logf: r.logf}
	if r.s.grimDBFor == nil {
		return g
	}
	src, closeDB, err := r.s.grimDBFor(ctx, conn)
	if err != nil {
		if gdb.KindOf(err) == gdb.NotConfigured {
			// Not set up, or the setup failed and the status already says so: the API, with nothing more to say each run.
			return g
		}
		g.note = gdb.Words(err)
		r.logf(jobs.LevelInfo, "Grimmory's database was not used: %s; reading through its API instead", g.note)
		return g
	}
	g.close = closeDB
	g.where = gdb.Config{Host: conn.DBHost, Port: conn.DBPort}.Where()
	g.db = src
	in := src.Info()
	msg := fmt.Sprintf("reading Grimmory's database at %s (schema %d)", g.where, in.Schema)
	if in.Newer {
		msg += fmt.Sprintf(", newer than the %d this version of Tippani was tested on", gdb.TestedThrough)
	}
	r.logf(jobs.LevelInfo, "%s", msg)
	if in.PDFSets > 0 {
		r.logf(jobs.LevelInfo, "%s of PDF annotations are not read from the database yet: their layout has not been seen on a real server", countOf(in.PDFSets, "set", "sets"))
	}
	return g
}

func (g *grimReads) Books(ctx context.Context, page, size int) (grimmory.BookPage, error) {
	if g.db != nil && g.failed == "" {
		p, err := g.db.Books(ctx, page, size)
		if err == nil {
			g.used = true
			return p, nil
		}
		if !g.giveUp(ctx, err) {
			return grimmory.BookPage{}, err
		}
		// The database gave out partway through a walk: start the API's own walk from the page asked for.
		if page > 0 {
			page = 0
		}
	}
	return g.api.Books(ctx, page, size)
}

func (g *grimReads) Annotations(ctx context.Context, bookID string) ([]grimmory.Annotation, error) {
	if g.db != nil && g.failed == "" {
		a, err := g.db.Annotations(ctx, bookID)
		if err == nil {
			g.used = true
			return a, nil
		}
		if !g.giveUp(ctx, err) {
			return nil, err
		}
	}
	return g.api.Annotations(ctx, bookID)
}

// giveUp records why the database is not used for the rest of the run. It says false when the failure is not the database's
// (the run was told to stop), which the caller returns as it is.
func (g *grimReads) giveUp(ctx context.Context, err error) bool {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	g.failed = gdb.Words(err)
	g.logf(jobs.LevelWarn, "Grimmory's database stopped answering: %s; reading through its API for the rest of this run", g.failed)
	return true
}

// source says where the run read from, for its result: "database" or "api", and why not the database when one is set up and
// was not used.
func (g *grimReads) source() (string, string) {
	if g == nil {
		return "api", ""
	}
	switch {
	case g.used && g.failed == "":
		return "database", ""
	case g.used:
		// read through the database, then it gave out and the API finished the run
		return "database", g.failed
	case g.failed != "":
		return "api", g.failed
	}
	return "api", g.note
}

// release ends the reader's connection to the database at the end of a run.
func (g *grimReads) release() {
	if g != nil && g.close != nil {
		g.close()
		g.close = nil
	}
}
