// Package gdb reads one reader's books, reading state and annotations straight out of Grimmory's own MariaDB (or MySQL)
// database, instead of asking Grimmory's API for each of them. The decision is ADR-0964 (which amends ADR-0954 point 1):
// the owner said "Always try to directly read the mariadb database", and chose that updates sent back still go through the
// API.
//
// IT ONLY EVER READS. Every statement is a SELECT, asked inside a read-only transaction; the package has no INSERT, UPDATE,
// DELETE, DDL or GRANT anywhere, a test reads its own source to prove it, and the connection is advised to use a database
// user that has SELECT only (see the README). Writes to Grimmory travel through its API, in internal/grimmory, because the
// API is what applies Grimmory's own rules (version columns, the Kobo and KOReader sync state, its caches).
//
// It returns the same grimmory.Book and grimmory.Annotation values the API client does, so nothing in the sync that reads
// them has to know which way they came. Covers are not here: Grimmory keeps them as files, not rows, so they still come
// from the API.
//
// Grimmory's tables are private to Grimmory and change with its releases. A Source is therefore only handed out after the
// tables and columns it needs have been checked (schema.go); when they are not there, or the database does not answer, the
// caller gets an Error whose Words say why and falls back to the API.
package gdb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// queryer is the one thing the queries need: ask a SELECT.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Reader is a connection pool to Grimmory's database.
type Reader struct {
	cfg  Config
	db   *sql.DB
	cols columnLister
	// begin starts a read for one pull. The real one is a read-only transaction; a test double returns the database.
	begin func(ctx context.Context) (queryer, func(), error)
}

// Open prepares the connection. It does not connect: the first read does, and fails with Unavailable if it cannot.
func Open(cfg Config) (*Reader, error) {
	conn, err := mysql.NewConnector(mustParse(cfg.dsnFor()))
	if err != nil {
		return nil, &Error{Kind: Unavailable, Detail: "the database address could not be read"}
	}
	db := sql.OpenDB(conn)
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)
	r := &Reader{cfg: cfg, db: db, cols: mariaColumns{}}
	r.begin = func(ctx context.Context) (queryer, func(), error) {
		tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return nil, nil, err
		}
		return tx, func() { _ = tx.Rollback() }, nil
	}
	return r, nil
}

func mustParse(dsn string) *mysql.Config {
	c, err := mysql.ParseDSN(dsn)
	if err != nil {
		return mysql.NewConfig()
	}
	return c
}

// Close ends the pool.
func (r *Reader) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}

// Where names the database for a message, without the user or the password.
func (r *Reader) Where() string { return r.cfg.Where() }

// Info is what was found out about the database when a Source was made, for the sync's message.
type Info struct {
	// Schema is Grimmory's newest Flyway migration, 0 when it could not be read.
	Schema int
	// Newer says the schema is newer than TestedThrough.
	Newer bool
	// UserID is the reader's id in Grimmory's users table.
	UserID int64
	// PDFSets is how many PDF annotation sets the reader has, which are not read (their shape was never seen on a real
	// server: the one set the owner has is empty).
	PDFSets int
}

// Source is one reader's view of Grimmory's database. It is made once per sync by For and used from one goroutine.
type Source struct {
	r      *Reader
	user   int64
	schema schema
	info   Info
}

// Info is what For found.
func (s *Source) Info() Info { return s.info }

// For checks the database and finds the reader by the name they connected to Grimmory with.
func (r *Reader) For(ctx context.Context, username string) (*Source, error) {
	q, done, err := r.read(ctx)
	if err != nil {
		return nil, unavailable(err, r.cfg)
	}
	defer done()
	sc, err := r.cols.columns(ctx, q)
	if err != nil {
		return nil, unavailable(err, r.cfg)
	}
	if m := sc.missing(); len(m) > 0 {
		return nil, &Error{Kind: SchemaMismatch, Detail: "missing " + describeMissing(m)}
	}
	v := version(ctx, q)
	id, err := userID(ctx, q, username)
	if err != nil {
		return nil, err
	}
	src := &Source{r: r, user: id, schema: sc, info: Info{Schema: v, Newer: v > TestedThrough, UserID: id}}
	src.info.PDFSets = src.countPDF(ctx, q)
	return src, nil
}

// userID finds the reader. The name is matched without regard to case, as Grimmory's own sign-in does.
func userID(ctx context.Context, q queryer, name string) (int64, error) {
	if strings.TrimSpace(name) == "" {
		return 0, &Error{Kind: NoSuchUser, Detail: "no name was given"}
	}
	rows, err := q.QueryContext(ctx, "SELECT id FROM users WHERE LOWER(username) = LOWER(?)", name)
	if err != nil {
		return 0, &Error{Kind: Failed, Detail: "the users could not be read"}
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, &Error{Kind: Failed, Detail: "the users could not be read"}
		}
		ids = append(ids, id)
	}
	switch len(ids) {
	case 0:
		return 0, &Error{Kind: NoSuchUser}
	case 1:
		return ids[0], nil
	}
	// Two accounts that differ only in case: not guessing which is the reader's.
	return 0, &Error{Kind: NoSuchUser, Detail: "two users have that name"}
}

// countPDF counts the reader's PDF annotation sets, 0 when the table is not there. Only a count is read.
func (s *Source) countPDF(ctx context.Context, q queryer) int {
	if !s.schema.has("pdf_annotations", "user_id") {
		return 0
	}
	rows, err := q.QueryContext(ctx, "SELECT COUNT(*) FROM pdf_annotations WHERE user_id = ?", s.user)
	if err != nil {
		return 0
	}
	defer rows.Close()
	n := 0
	if rows.Next() {
		_ = rows.Scan(&n)
	}
	return n
}

// unavailable is an Error for a failure to reach or ask the database. The driver's message can name the host and the user,
// so only a short, fixed reason is kept, never the text of the error.
func unavailable(err error, cfg Config) error {
	reason := "it did not answer"
	var me *mysql.MySQLError
	switch {
	case asMySQL(err, &me):
		switch me.Number {
		case 1045:
			reason = "it refused the user name or password"
		case 1044, 1142, 1143:
			reason = "that user may not read what is needed"
		case 1049:
			reason = "there is no database of that name"
		default:
			reason = fmt.Sprintf("it answered with error %d", me.Number)
		}
	case strings.Contains(strings.ToLower(err.Error()), "timeout") || strings.Contains(strings.ToLower(err.Error()), "deadline"):
		reason = "it took too long to answer"
	case strings.Contains(strings.ToLower(err.Error()), "refused"):
		reason = "the connection was refused"
	}
	return &Error{Kind: Unavailable, Detail: cfg.Where() + ": " + reason}
}

func asMySQL(err error, target **mysql.MySQLError) bool { return errors.As(err, target) }

// read starts one pull. Whatever the connection is, what comes back refuses any statement that is not a SELECT, so a query
// added later that writes fails here at once instead of reaching Grimmory.
func (r *Reader) read(ctx context.Context) (queryer, func(), error) {
	q, done, err := r.begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	return selectOnly{q}, done, nil
}

type selectOnly struct{ q queryer }

func (g selectOnly) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(query)), "SELECT") {
		return nil, &Error{Kind: Failed, Detail: "a statement that is not a SELECT was refused"}
	}
	return g.q.QueryContext(ctx, query, args...)
}
