package gdb

import (
	"errors"
	"fmt"
	"strings"
)

// Kind says why the database could not be used. Every one of them means "use the API instead", with Words as the reason
// in the sync's message.
type Kind int

const (
	// NotConfigured: no database address is set on this server. Not a failure; the API is simply the way.
	NotConfigured Kind = iota + 1
	// Unavailable: the database did not answer (wrong host, refused login, down, timed out).
	Unavailable
	// SchemaMismatch: a table or column Tippani needs is not there, so Grimmory's tables are not the ones this version knows.
	SchemaMismatch
	// NoSuchUser: Grimmory's users table has no one by the name the reader connected with.
	NoSuchUser
	// Failed: a query failed after the database was reached.
	Failed
)

// Error is a failure to read Grimmory's database. It never carries the DSN or the password.
type Error struct {
	Kind   Kind
	Detail string
}

func (e *Error) Error() string { return "grimmory database: " + Words(e) }

// KindOf is the Kind of err, or 0 when it is not a gdb error.
func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return 0
}

// Words says what happened to a reader, in plain words.
func Words(err error) string {
	var e *Error
	if !errors.As(err, &e) {
		return err.Error()
	}
	switch e.Kind {
	case NotConfigured:
		return "no Grimmory database is set up on this server"
	case Unavailable:
		return join("Grimmory's database could not be reached", e.Detail)
	case SchemaMismatch:
		return join("Grimmory's database is not laid out the way this version of Tippani knows", e.Detail)
	case NoSuchUser:
		return join("Grimmory's database has no user by the name you connected with", e.Detail)
	}
	return join("Grimmory's database could not be read", e.Detail)
}

func join(head, detail string) string {
	if strings.TrimSpace(detail) == "" {
		return head
	}
	return fmt.Sprintf("%s (%s)", head, detail)
}
