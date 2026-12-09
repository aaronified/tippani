package gdb

// THE ONE FILE IN THIS PACKAGE THAT IS NOT A READ (ADR-0964). When a reader connects Grimmory they may give, once, an
// administrative database login; Tippani uses it here, only here, to make ONE database user of its own and give it SELECT on
// Grimmory's one database and nothing else, and from then on reads with that user alone. The owner asked for it: "Tippani should
// create that automatically when connected with grimmory".
//
// What this file may send, and nothing else, which gdb_test.go checks by reading this file's source:
//
//	DROP USER IF EXISTS 'tippani_ro'@'<host>'
//	CREATE USER 'tippani_ro'@'<host>' IDENTIFIED BY '<long random password>'
//	GRANT SELECT ON `<database>`.* TO 'tippani_ro'@'<host>'
//
// It touches no table of Grimmory's: those are users, privileges and a grant on the database server itself, an administrative
// act on the server and not a write to Grimmory's data. No INSERT, UPDATE, DELETE, ALTER, GRANT OPTION or other privilege is
// anywhere in the package. The admin login is used in memory for this one call: it is never stored, logged, returned or put in
// a message, and a failure is told in words of this file's own, never the driver's, which can carry a host or a user name.
//
// Setting it up again is safe. The user is dropped and made afresh, so a user of that name that somebody had given more
// privileges loses them, the password is new, and the grants are checked afterwards (SHOW GRANTS): anything beyond SELECT on
// the one database and the empty USAGE every user has is a failure, and the user is removed again rather than left.

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// ReadOnlyUser is the name of the database user Tippani makes. Nothing else is ever created.
const ReadOnlyUser = "tippani_ro"

// Admin is the administrative login given once for the setup. It is never stored.
type Admin struct {
	Host     string
	Port     int
	Name     string // Grimmory's database; DefaultName when empty
	User     string
	Password string
	TLS      string
}

// Provisioned is what the setup made: where to read, as whom, and the host part the user was made for (so it can be dropped).
type Provisioned struct {
	Config
	UserHost string
}

// adminConn is the one connection the setup uses. The real one is a *sql.DB; a test supplies a recorder.
type adminConn interface {
	Exec(ctx context.Context, query string, args ...any) error
	// Query returns the first column of every row as text.
	Query(ctx context.Context, query string, args ...any) ([]string, error)
}

// openAdmin opens the administrative connection. It is a variable so a test can supply a recorder.
var openAdmin = func(a Admin) (adminConn, func(), error) {
	mc := mysql.NewConfig()
	mc.User, mc.Passwd = a.User, a.Password
	mc.Net = "tcp"
	port := a.Port
	if port == 0 {
		port = DefaultPort
	}
	mc.Addr = net.JoinHostPort(a.Host, fmt.Sprint(port))
	// The statements above carry names and a password in places a prepared statement has no parameter for, so the driver
	// puts the (quoted, escaped) values in itself.
	mc.InterpolateParams = true
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 20 * time.Second
	mc.WriteTimeout = 10 * time.Second
	if a.TLS != "" {
		mc.TLSConfig = a.TLS
	}
	conn, err := mysql.NewConnector(mc)
	if err != nil {
		return nil, nil, &Error{Kind: Unavailable, Detail: "the database address could not be read"}
	}
	db := sql.OpenDB(conn)
	db.SetMaxOpenConns(1)
	return sqlAdmin{db}, func() { _ = db.Close() }, nil
}

type sqlAdmin struct{ db *sql.DB }

func (s sqlAdmin) Exec(ctx context.Context, query string, args ...any) error {
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}

func (s sqlAdmin) Query(ctx context.Context, query string, args ...any) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v sql.NullString
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v.String)
	}
	return out, rows.Err()
}

var identRE = regexp.MustCompile(`^[A-Za-z0-9_$]{1,64}$`)

// Provision makes the read-only user and returns the login to keep. The admin login is used for this call only.
func Provision(ctx context.Context, a Admin) (Provisioned, error) {
	name := strings.TrimSpace(a.Name)
	if name == "" {
		name = DefaultName
	}
	if !identRE.MatchString(name) {
		return Provisioned{}, &Error{Kind: SchemaMismatch, Detail: "that is not a database name"}
	}
	if strings.TrimSpace(a.Host) == "" || strings.TrimSpace(a.User) == "" {
		return Provisioned{}, &Error{Kind: Unavailable, Detail: "a database host and an administrative login are needed"}
	}
	c, done, err := openAdmin(a)
	if err != nil {
		return Provisioned{}, err
	}
	defer done()
	where := Config{Host: a.Host, Port: a.Port}.Where()

	// The host the new user may come from: the narrowest that works, which is where this very connection comes from.
	seen, err := c.Query(ctx, "SELECT SUBSTRING_INDEX(USER(), '@', -1)")
	if err != nil {
		return Provisioned{}, setupFailure(err, where)
	}
	host := "%"
	if len(seen) == 1 {
		host = HostPattern(seen[0])
	}
	pw, err := randomPassword(32)
	if err != nil {
		return Provisioned{}, &Error{Kind: Failed, Detail: "a password could not be made"}
	}
	grant := "GRANT SELECT ON `" + name + "`.* TO ?@?"
	for _, st := range []struct {
		q    string
		args []any
	}{
		{"DROP USER IF EXISTS ?@?", []any{ReadOnlyUser, host}},
		{"CREATE USER ?@? IDENTIFIED BY ?", []any{ReadOnlyUser, host, pw}},
		{grant, []any{ReadOnlyUser, host}},
	} {
		if err := c.Exec(ctx, st.q, st.args...); err != nil {
			// A half-made user must not be left: remove it, quietly (the original failure is the one to report).
			_ = c.Exec(context.Background(), "DROP USER IF EXISTS ?@?", ReadOnlyUser, host)
			return Provisioned{}, setupFailure(err, where)
		}
	}
	// Nothing but SELECT on that one database, and the USAGE every user has.
	grants, err := c.Query(ctx, "SHOW GRANTS FOR ?@?", ReadOnlyUser, host)
	if err != nil || !onlySelectOn(grants, name) {
		_ = c.Exec(context.Background(), "DROP USER IF EXISTS ?@?", ReadOnlyUser, host)
		if err != nil {
			return Provisioned{}, setupFailure(err, where)
		}
		return Provisioned{}, &Error{Kind: Failed, Detail: "the new user would have had more than read access, so it was removed again"}
	}
	return Provisioned{
		Config:   Config{Host: a.Host, Port: a.Port, Name: name, User: ReadOnlyUser, Password: pw, TLS: a.TLS},
		UserHost: host,
	}, nil
}

// DropUser removes the read-only user from the database server, for a reader who is disconnecting Grimmory and gives the
// administrative login again. It is the only other statement this file sends.
func DropUser(ctx context.Context, a Admin, userHost string) error {
	if strings.TrimSpace(a.Host) == "" || strings.TrimSpace(a.User) == "" {
		return &Error{Kind: Unavailable, Detail: "a database host and an administrative login are needed"}
	}
	c, done, err := openAdmin(a)
	if err != nil {
		return err
	}
	defer done()
	if strings.TrimSpace(userHost) == "" {
		userHost = "%"
	}
	if err := c.Exec(ctx, "DROP USER IF EXISTS ?@?", ReadOnlyUser, userHost); err != nil {
		return setupFailure(err, Config{Host: a.Host, Port: a.Port}.Where())
	}
	return nil
}

var ipv4RE = regexp.MustCompile(`^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.\d{1,3}$`)

// HostPattern is the host part the read-only user is made for, given where this connection came from as the database sees
// it. An IPv4 address becomes its own /24 pattern (172.18.0.7 is 172.18.0.%), which is the narrowest that survives a container
// being given another address on the same network. "localhost" stays that. Anything else (a name, an IPv6 address, nothing)
// is "%": still only that user, and only with its long password.
func HostPattern(seen string) string {
	seen = strings.TrimSpace(seen)
	if seen == "localhost" {
		return "localhost"
	}
	if m := ipv4RE.FindStringSubmatch(seen); m != nil {
		return m[1] + "." + m[2] + "." + m[3] + ".%"
	}
	return "%"
}

// onlySelectOn says SHOW GRANTS lists nothing but the empty USAGE and SELECT on the one database.
func onlySelectOn(grants []string, db string) bool {
	if len(grants) == 0 {
		return false
	}
	sel := false
	for _, g := range grants {
		u := strings.ToUpper(strings.TrimSpace(g))
		switch {
		case strings.HasPrefix(u, "GRANT USAGE ON *.* TO") && !strings.Contains(u, "WITH GRANT OPTION"):
		case strings.HasPrefix(u, "GRANT SELECT ON `"+strings.ToUpper(db)+"`.* TO") && !strings.Contains(u, "WITH GRANT OPTION"):
			sel = true
		default:
			return false
		}
	}
	return sel
}

const passwordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"

func randomPassword(n int) (string, error) {
	max := big.NewInt(int64(len(passwordAlphabet)))
	b := make([]byte, n)
	for i := range b {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = passwordAlphabet[v.Int64()]
	}
	return string(b), nil
}

// setupFailure turns a failure of the administrative connection into words of this package's own.
func setupFailure(err error, where string) error {
	var me *mysql.MySQLError
	switch {
	case errors.As(err, &me):
		switch me.Number {
		case 1045:
			return &Error{Kind: Unavailable, Detail: where + ": it refused that login (check the name and the password)"}
		case 1044, 1142, 1227, 1370, 1410:
			return &Error{Kind: Unavailable, Detail: where + ": that login is not allowed to make users, so a login with that right is needed (the database's root user, for example)"}
		case 1049:
			return &Error{Kind: Unavailable, Detail: where + ": there is no database of that name"}
		}
		return &Error{Kind: Unavailable, Detail: fmt.Sprintf("%s: it answered with error %d", where, me.Number)}
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "timeout") || strings.Contains(low, "deadline"):
		return &Error{Kind: Unavailable, Detail: where + ": it took too long to answer"}
	case strings.Contains(low, "refused"):
		return &Error{Kind: Unavailable, Detail: where + ": the connection was refused"}
	case strings.Contains(low, "no such host") || strings.Contains(low, "lookup"):
		return &Error{Kind: Unavailable, Detail: where + ": that host name was not found"}
	}
	return &Error{Kind: Unavailable, Detail: where + ": it did not answer"}
}
