package store

import (
	"path/filepath"
	"testing"
)

// The 3.23.2 genre pass: IGDB's abbreviation goes from stored names, two names
// that become one are merged, and search's copy of the names follows.
func TestTheGenrePassDropsIGDBsAbbreviations(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO users (id, username, password_hash, is_admin) VALUES (1, 'alice', 'x', 1), (2, 'bob', 'x', 0)`)
	exec(`INSERT INTO movies (id, user_id, title, genre_text) VALUES
	      (1, 1, 'Renamed', 'Adventure Role-playing (rpg)'),
	      (2, 1, 'Both', 'Role-playing Role-playing (rpg)'),
	      (3, 2, 'Bob', 'Turn-based Strategy (tbs) Poetry (Bengali)')`)
	exec(`INSERT INTO genres (id, user_id, name) VALUES
	      (1, 1, 'Role-playing (rpg)'), (2, 1, 'Adventure'), (3, 1, 'role-playing'),
	      (4, 2, 'Turn-based Strategy (tbs)'), (5, 2, 'Poetry (Bengali)')`)
	exec(`INSERT INTO movie_genres (movie_id, genre_id) VALUES (1, 2), (1, 1), (2, 3), (2, 1), (3, 4), (3, 5)`)

	run := func() {
		t.Helper()
		tx, err := s.DB.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if err := dropGenreAbbreviations(tx, OneTimeEnv{}); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	run()
	run() // a second run finds nothing to do

	text := func(q string) string {
		t.Helper()
		var v string
		if err := s.DB.QueryRow(q).Scan(&v); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return v
	}
	for q, want := range map[string]string{
		// alice already had "role-playing", so the two are one row, under its spelling
		`SELECT group_concat(name, '|') FROM (SELECT name FROM genres WHERE user_id = 1 ORDER BY id)`: "Adventure|role-playing",
		`SELECT genre_text FROM movies WHERE id = 1`:                                                  "Adventure role-playing",
		`SELECT genre_text FROM movies WHERE id = 2`:                                                  "role-playing",
		// bob's abbreviation goes and bob's own bracket stays
		`SELECT genre_text FROM movies WHERE id = 3`: "Turn-based Strategy Poetry (Bengali)",
	} {
		if got := text(q); got != want {
			t.Errorf("%s = %q, want %q", q, got, want)
		}
	}
	if got := text(`SELECT count(*) FROM movie_genres WHERE movie_id = 2`); got != "1" {
		t.Errorf("the merged work holds %s genre links, want 1", got)
	}
}
