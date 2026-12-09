package gdb

import (
	"net"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
)

// DefaultPort is MariaDB's and MySQL's.
const DefaultPort = 3306

// DefaultName is the database Grimmory's own container creates.
const DefaultName = "grimmory"

// Config is where Grimmory's database is and the read-only login Tippani made for itself (setup.go). It is kept per reader,
// in the Grimmory connection, and is never printed with its password: String is Where.
type Config struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	// TLS is the driver's tls setting: "", "true", "skip-verify" or "preferred". Empty means none, which is right for a
	// database on the same machine or the same private network.
	TLS string
}

// Where names the database for a reader's message: the host and port, never the user or the password.
func (c Config) Where() string {
	if c.Host == "" {
		return "the configured database"
	}
	port := c.Port
	if port == 0 {
		port = DefaultPort
	}
	return net.JoinHostPort(c.Host, strconv.Itoa(port))
}

// String is Where; a Config is never printed with its secrets.
func (c Config) String() string { return c.Where() }

// dsnFor is the driver's own DSN, with the timeouts that keep a dead database from holding a sync.
func (c Config) dsnFor() string {
	mc := mysql.NewConfig()
	mc.User, mc.Passwd = c.User, c.Password
	mc.Net = "tcp"
	mc.Addr = c.Where()
	mc.DBName = c.Name
	if c.Name == "" {
		mc.DBName = DefaultName
	}
	if c.TLS != "" {
		mc.TLSConfig = c.TLS
	}
	mc.Timeout = 5 * time.Second
	mc.ReadTimeout = 30 * time.Second
	mc.WriteTimeout = 10 * time.Second
	// Dates are read as text, and the server's own time zone is left alone.
	mc.ParseTime = false
	return mc.FormatDSN()
}
