package store

import (
	"path/filepath"
	"testing"
)

// 0095 gives a book an audiobook state beside its text state. Everything a
// library already holds is the text form, so an upgrade must leave every read as
// 'text' and every audiobook state empty.
func TestMigration0095LeavesExistingRowsAsTheTextForm(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	migrateThrough(t, s, 94)

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`)
	exec(`INSERT INTO books (id, user_id, title, status, progress) VALUES (1, 1, 'Dune', 'reading', 40)`)
	exec(`INSERT INTO movies (id, user_id, title, status, progress) VALUES (1, 1, 'Stalker', 'completed', 100)`)
	exec(`INSERT INTO work_reads (user_id, kind, work_id, started_at, finished_at, outcome)
	      VALUES (1, 'book', 1, '2020', '2020-05', 'finished')`)
	exec(`INSERT INTO work_reads (user_id, kind, work_id, started_at, outcome)
	      VALUES (1, 'book', 1, '2026-01', 'open')`)
	exec(`INSERT INTO work_reads (user_id, kind, work_id, started_at, finished_at, outcome)
	      VALUES (1, 'movie', 1, '2019', '2019', 'finished')`)

	if err := s.Migrate(); err != nil {
		t.Fatalf("migrate to head: %v", err)
	}

	var status, audioStatus string
	var progress, audioProgress int
	if err := s.DB.QueryRow(`SELECT status, progress, audio_status, audio_progress FROM books WHERE id = 1`).
		Scan(&status, &progress, &audioStatus, &audioProgress); err != nil {
		t.Fatal(err)
	}
	if status != "reading" || progress != 40 {
		t.Errorf("text state changed: status=%q progress=%d", status, progress)
	}
	if audioStatus != "" || audioProgress != 0 {
		t.Errorf("audiobook state should start empty: %q %d", audioStatus, audioProgress)
	}

	var n, text int
	if err := s.DB.QueryRow(`SELECT count(*), coalesce(sum(format = 'text'), 0) FROM work_reads`).Scan(&n, &text); err != nil {
		t.Fatal(err)
	}
	if n != 3 || text != 3 {
		t.Errorf("reads = %d, of which text = %d; want 3 and 3", n, text)
	}
}
