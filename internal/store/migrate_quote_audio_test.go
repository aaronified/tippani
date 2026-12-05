package store

import (
	"path/filepath"
	"testing"
)

// 0097 gives a book highlight an audiobook position. Highlights that already exist have none, and the upgrade must not
// invent one or disturb what they hold.
func TestMigration0097LeavesExistingHighlightsWithoutAPosition(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	migrateThrough(t, s, 96)

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1)`)
	exec(`INSERT INTO books (id, user_id, title) VALUES (1, 1, 'Dune')`)
	exec(`INSERT INTO annotations (id, book_id, quote, chapter, chapter_no, location, source, dedupe_hash)
	      VALUES (1, 1, 'Fear is the mind-killer', 'Litany', 2, '14', 'manual', 'h1')`)

	if err := s.Migrate(); err != nil {
		t.Fatalf("migrate to head: %v", err)
	}

	var quote, chapter, location, title, endTitle, item string
	var no float64
	var start, end, cno, eno any
	if err := s.DB.QueryRow(`SELECT quote, chapter, chapter_no, location, audio_start, audio_end, audio_chapter_no,
	                                audio_chapter, audio_end_chapter_no, audio_end_chapter, audio_item_id
	                         FROM annotations WHERE id = 1`).
		Scan(&quote, &chapter, &no, &location, &start, &end, &cno, &title, &eno, &endTitle, &item); err != nil {
		t.Fatal(err)
	}
	if quote != "Fear is the mind-killer" || chapter != "Litany" || no != 2 || location != "14" {
		t.Errorf("an old highlight changed: %q %q %v %q", quote, chapter, no, location)
	}
	if start != nil || end != nil || cno != nil || eno != nil || title != "" || endTitle != "" || item != "" {
		t.Errorf("an old highlight gained a position: %v %v %v %v %q %q %q", start, end, cno, eno, title, endTitle, item)
	}
}
