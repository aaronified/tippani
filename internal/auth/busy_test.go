package auth

import (
	"path/filepath"
	"testing"
	"time"

	"tippani/internal/store"
)

// #243: signing a request in must not stand behind a job's writes when there is
// nothing to write.
func TestSigningInARequestDoesNotWaitForAWriterWithNothingToWrite(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.Migrate(); err != nil {
		t.Fatal(err)
	}
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := st.DB.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	must(`INSERT INTO users (id, username, password_hash) VALUES (1, 'a', 'x')`)
	// A session old enough that its expiry sits at the absolute cap, inside the
	// window in which a use slides it forward.
	session, err := Sessions{DB: st.DB}.Create(1)
	if err != nil {
		t.Fatal(err)
	}
	must(`UPDATE sessions SET created_at = datetime('now', '-80 days'), expires_at = datetime('now', '-80 days', '+90 days')`)
	devices := DeviceTokens{DB: st.DB}
	device, err := devices.Create(1, "phone")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := devices.Validate(device); err != nil { // its first use is written
		t.Fatal(err)
	}

	tx, err := st.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	start := time.Now()
	if _, _, _, err := (Sessions{DB: st.DB}).Validate(session); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := devices.Validate(device); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("validating waited %v for the write lock", took)
	}
}
