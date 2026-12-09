package gdb

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"tippani/internal/grimmory"

	_ "modernc.org/sqlite"
)

// The tests run the real queries against an in-memory SQLite laid out like Grimmory's tables (only the columns the queries
// know, plus a few it does not), which is the double the repo already has; MariaDB itself was run against the owner's
// server by hand (ADR-0964). Nothing here needs a network.

const ddl = `
CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT, name TEXT);
CREATE TABLE book (id INTEGER PRIMARY KEY, library_id INTEGER, deleted INTEGER DEFAULT 0, read_status TEXT);
CREATE TABLE book_metadata (book_id INTEGER PRIMARY KEY, title TEXT, subtitle TEXT, publisher TEXT, published_date TEXT, description TEXT,
  isbn_13 TEXT, isbn_10 TEXT, page_count INTEGER, language TEXT, rating REAL, series_name TEXT, series_number REAL, narrator TEXT,
  goodreads_rating REAL, goodreads_review_count INTEGER, hardcover_rating REAL, hardcover_review_count INTEGER,
  amazon_rating REAL, amazon_review_count INTEGER);
CREATE TABLE author (id INTEGER PRIMARY KEY, name TEXT);
CREATE TABLE book_metadata_author_mapping (book_id INTEGER, author_id INTEGER, sort_order INTEGER);
CREATE TABLE category (id INTEGER PRIMARY KEY, name TEXT);
CREATE TABLE book_metadata_category_mapping (book_id INTEGER, category_id INTEGER);
CREATE TABLE book_file (id INTEGER PRIMARY KEY, book_id INTEGER, file_name TEXT, file_size_kb INTEGER, is_book INTEGER, book_type TEXT, duration_seconds INTEGER);
CREATE TABLE shelf (id INTEGER PRIMARY KEY, user_id INTEGER, name TEXT);
CREATE TABLE book_shelf_mapping (book_id INTEGER, shelf_id INTEGER);
CREATE TABLE user_book_progress (id INTEGER PRIMARY KEY, user_id INTEGER, book_id INTEGER, read_status TEXT, personal_rating INTEGER,
  epub_progress_percent REAL, pdf_progress_percent REAL, cbx_progress_percent REAL, koreader_progress_percent REAL, kobo_progress_percent REAL);
CREATE TABLE user_book_file_progress (id INTEGER PRIMARY KEY, user_id INTEGER, book_file_id INTEGER, progress_percent REAL);
CREATE TABLE annotations (id INTEGER PRIMARY KEY, user_id INTEGER, book_id INTEGER, cfi TEXT, text TEXT, color TEXT, style TEXT, note TEXT, chapter_title TEXT, created_at TEXT, updated_at TEXT);
CREATE TABLE book_notes_v2 (id INTEGER PRIMARY KEY, user_id INTEGER, book_id INTEGER, cfi TEXT, selected_text TEXT, note_content TEXT, color TEXT, chapter_title TEXT, created_at TEXT, updated_at TEXT);
CREATE TABLE pdf_annotations (id INTEGER PRIMARY KEY, user_id INTEGER, book_id INTEGER, data TEXT);
CREATE TABLE flyway_schema_history (installed_rank INTEGER, version TEXT, success INTEGER);

INSERT INTO users VALUES (1, 'Aro', 'Aro'), (2, 'other', 'Other');
INSERT INTO book VALUES (1, 1, 0, NULL), (2, 2, 0, NULL), (3, 1, 1, NULL);
INSERT INTO book_metadata (book_id, title, publisher, published_date, isbn_13, page_count, language, series_name, series_number, goodreads_rating, hardcover_rating)
  VALUES (1, 'Dune', 'Ace', '1965-08-01', '9780441172719', 412, 'en', 'Dune', 1, 4.3, 4.2);
INSERT INTO book_metadata (book_id, title) VALUES (2, 'Batman'), (3, 'Deleted book');
INSERT INTO author VALUES (1, 'Frank Herbert'), (2, 'Brian Bolland'), (3, 'Alan Moore');
INSERT INTO book_metadata_author_mapping VALUES (1, 1, 0), (2, 2, 1), (2, 3, 0);
INSERT INTO category VALUES (1, 'Science fiction');
INSERT INTO book_metadata_category_mapping VALUES (1, 1);
-- the audiobook has the lowest id, so only the is_book flag puts the epub first
INSERT INTO book_file VALUES (9, 1, 'Dune.m4b', 90000, 0, 'AUDIOBOOK', 75600), (10, 1, 'Dune.epub', 800, 1, 'EPUB', NULL),
  (11, 1, 'Dune-alt.epub', 800, 0, 'EPUB', NULL), (13, 2, 'Batman.cbz', 1200, 1, 'CBX', NULL);
INSERT INTO shelf VALUES (1, 1, 'Favourites'), (2, 2, 'Theirs');
INSERT INTO book_shelf_mapping VALUES (1, 1), (1, 2);
INSERT INTO user_book_progress VALUES (1, 1, 1, 'READING', 9, 33.5, NULL, NULL, 33.5, NULL), (2, 1, 2, 'READ', NULL, NULL, NULL, 100, NULL, NULL),
  (3, 2, 1, 'READ', 3, 99, NULL, NULL, NULL, NULL);
INSERT INTO user_book_file_progress VALUES (1, 1, 9, 12.5);
INSERT INTO annotations VALUES (7, 1, 1, 'epubcfi(/6/4)', 'a line', '#FFAA00', 'HIGHLIGHT', 'my note', 'Chapter 1', '2026-12-01 10:20:30', '2026-12-02 11:00:00'),
  (8, 2, 1, 'epubcfi(/6/8)', 'someone else', '#00FF00', 'highlight', '', '', '2026-12-01 10:20:30', '2026-12-01 10:20:30');
INSERT INTO book_notes_v2 VALUES (7, 1, 1, 'epubcfi(/6/6)', 'a selected line', 'a note on it', '#112233', 'Chapter 2', '2026-12-03 09:00:00', '2026-12-03 09:00:00');
INSERT INTO pdf_annotations VALUES (1, 1, 2, '{}'), (2, 2, 2, '{}');
INSERT INTO flyway_schema_history VALUES (1, '1', 1), (2, '147', 1), (3, '148', 1), (4, '149', 0);
`

// sqliteColumns is the test double for information_schema.
type sqliteColumns struct{}

func (sqliteColumns) columns(ctx context.Context, q queryer) (schema, error) {
	rows, err := q.QueryContext(ctx, "SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p WHERE m.type = 'table'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	s := schema{}
	for rows.Next() {
		var t, c string
		if err := rows.Scan(&t, &c); err != nil {
			return nil, err
		}
		if s[t] == nil {
			s[t] = map[string]bool{}
		}
		s[t][c] = true
	}
	return s, rows.Err()
}

func testReader(t *testing.T, extra ...string) (*Reader, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(ddl); err != nil {
		t.Fatal(err)
	}
	for _, e := range extra {
		if _, err := db.Exec(e); err != nil {
			t.Fatal(err)
		}
	}
	r := &Reader{cfg: Config{Host: "db.test", Port: 3306}, db: db, cols: sqliteColumns{}}
	r.begin = func(ctx context.Context) (queryer, func(), error) { return db, func() {}, nil }
	return r, db
}

func TestForFindsTheReaderWithoutRegardToCaseAndNamesTheSchema(t *testing.T) {
	r, _ := testReader(t)
	src, err := r.For(context.Background(), "aRo")
	if err != nil {
		t.Fatal(err)
	}
	in := src.Info()
	if in.UserID != 1 || in.Schema != 148 || in.Newer {
		t.Fatalf("info = %+v: want user 1, schema 148 (the failed 149 does not count), not newer", in)
	}
	if in.PDFSets != 1 {
		t.Fatalf("PDF sets = %d, want 1 (only the reader's own are counted)", in.PDFSets)
	}
	if _, err := r.For(context.Background(), "nobody"); KindOf(err) != NoSuchUser {
		t.Fatalf("an unknown name: %v", err)
	}
	if _, err := r.For(context.Background(), " "); KindOf(err) != NoSuchUser {
		t.Fatalf("an empty name: %v", err)
	}
}

func TestBooksCarryWhatTheAPIPathCarries(t *testing.T) {
	r, _ := testReader(t)
	src, err := r.For(context.Background(), "aro")
	if err != nil {
		t.Fatal(err)
	}
	p, err := src.Books(context.Background(), 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Last || p.Total != 2 || len(p.Books) != 2 {
		t.Fatalf("page: last=%v total=%d books=%d; want one page of the two books that are not deleted", p.Last, p.Total, len(p.Books))
	}
	if more, _ := src.Books(context.Background(), 1, 100); !more.Last || len(more.Books) != 0 {
		t.Fatalf("a second page must be empty and last: %+v", more)
	}
	dune, comic := p.Books[0], p.Books[1]
	if dune.ID != "1" || dune.LibraryID != "1" || dune.Title != "Dune" || dune.Publisher != "Ace" || dune.Year != 1965 || dune.Pages != 412 ||
		dune.ISBN != "9780441172719" || dune.Language != "en" || dune.Series != "Dune" || dune.SeriesIndex != 1 || !dune.HasMeta {
		t.Fatalf("Dune = %+v", dune)
	}
	if len(dune.Authors) != 1 || dune.Authors[0] != "Frank Herbert" || len(dune.Genres) != 1 || dune.Genres[0] != "Science fiction" {
		t.Fatalf("Dune authors/genres = %v / %v", dune.Authors, dune.Genres)
	}
	// authors in Grimmory's own order, not by id
	if len(comic.Authors) != 2 || comic.Authors[0] != "Alan Moore" || comic.Authors[1] != "Brian Bolland" {
		t.Fatalf("comic authors = %v, want Alan Moore then Brian Bolland", comic.Authors)
	}
	// the primary file first, each format once, the extension from the file's own name
	if len(dune.Files) != 2 || dune.Files[0].Format != "epub" || dune.Files[0].Extension != "epub" || dune.Files[1].Format != "audiobook" || dune.DurationSeconds != 75600 {
		t.Fatalf("Dune files = %+v duration %d", dune.Files, dune.DurationSeconds)
	}
	if !dune.HasAudio() {
		t.Fatal("an audiobook file was not seen as one")
	}
	if len(comic.Files) != 1 || comic.Files[0].Format != "cbx" || comic.Files[0].Extension != "cbz" {
		t.Fatalf("comic files = %+v", comic.Files)
	}
	// the reader's own shelf only
	if len(dune.Shelves) != 1 || dune.Shelves[0] != "Favourites" {
		t.Fatalf("shelves = %v, want only this reader's", dune.Shelves)
	}
}

func TestTheReadersStateComesFromTheirOwnRowsOnly(t *testing.T) {
	r, _ := testReader(t)
	src, _ := r.For(context.Background(), "aro")
	p, _ := src.Books(context.Background(), 0, 100)
	dune, comic := p.Books[0], p.Books[1]
	if dune.ReadStatus != "READING" || !dune.HasPersonalRating || dune.PersonalRating != 9 {
		t.Fatalf("Dune status %q rating %d/%v; the other user's READ and 3 must not leak in", dune.ReadStatus, dune.PersonalRating, dune.HasPersonalRating)
	}
	if !dune.HasTextPercent || dune.TextPercent != 33.5 {
		t.Fatalf("Dune text percent = %v/%v", dune.HasTextPercent, dune.TextPercent)
	}
	if !dune.HasAudioPercent || dune.AudioPercent != 12.5 {
		t.Fatalf("Dune audio percent = %v/%v, want 12.5 from the audiobook file's progress", dune.HasAudioPercent, dune.AudioPercent)
	}
	// NULL is no rating, which is not a rating of 0
	if comic.ReadStatus != "READ" || comic.HasPersonalRating || comic.PersonalRating != 0 || comic.TextPercent != 100 {
		t.Fatalf("comic = status %q rating %d/%v percent %v", comic.ReadStatus, comic.PersonalRating, comic.HasPersonalRating, comic.TextPercent)
	}
}

func TestAProgressRowWithNoStatusIsUnsetAndNoRowIsNoStatus(t *testing.T) {
	r, db := testReader(t, "INSERT INTO book VALUES (4, 1, 0, NULL)", "INSERT INTO book_metadata (book_id, title) VALUES (4, 'Never opened')",
		"INSERT INTO book VALUES (5, 1, 0, NULL)", "INSERT INTO book_metadata (book_id, title) VALUES (5, 'Opened')",
		"INSERT INTO user_book_progress (id, user_id, book_id, read_status) VALUES (9, 1, 5, NULL)")
	_ = db
	src, _ := r.For(context.Background(), "aro")
	p, _ := src.Books(context.Background(), 0, 100)
	got := map[string]string{}
	for _, b := range p.Books {
		got[b.Title] = b.ReadStatus
	}
	if got["Never opened"] != "" || got["Opened"] != "UNSET" {
		t.Fatalf("statuses = %v; no row must be no status and a NULL status must be UNSET", got)
	}
}

func TestAPercentageOutOfRangeIsNotAPosition(t *testing.T) {
	r, db := testReader(t)
	if _, err := db.Exec("UPDATE user_book_progress SET pdf_progress_percent = 140 WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	src, _ := r.For(context.Background(), "aro")
	p, _ := src.Books(context.Background(), 0, 100)
	if p.Books[0].TextPercent != 100 {
		t.Fatalf("a 140 became %v, want it held at 100", p.Books[0].TextPercent)
	}
}

func TestAnOptionalColumnGrimmoryDroppedIsLeftOut(t *testing.T) {
	r, _ := testReader(t, "ALTER TABLE book_metadata DROP COLUMN narrator", "ALTER TABLE book_metadata DROP COLUMN hardcover_review_count", "ALTER TABLE book_file DROP COLUMN duration_seconds")
	src, err := r.For(context.Background(), "aro")
	if err != nil {
		t.Fatalf("a missing optional column refused the database: %v", err)
	}
	p, err := src.Books(context.Background(), 0, 100)
	if err != nil || len(p.Books) != 2 || p.Books[0].Title != "Dune" {
		t.Fatalf("books without the optional columns: %+v err=%v", p.Books, err)
	}
}

func TestAMissingRequiredColumnMeansTheDatabaseIsNotUsed(t *testing.T) {
	r, _ := testReader(t, "ALTER TABLE user_book_progress DROP COLUMN read_status")
	_, err := r.For(context.Background(), "aro")
	if KindOf(err) != SchemaMismatch {
		t.Fatalf("err = %v, want a schema mismatch", err)
	}
	if w := Words(err); !strings.Contains(w, "user_book_progress.read_status") || !strings.Contains(w, "not laid out") {
		t.Fatalf("words = %q", w)
	}
}

func TestANewerSchemaIsUsedAndSaysSo(t *testing.T) {
	r, db := testReader(t)
	if _, err := db.Exec("INSERT INTO flyway_schema_history VALUES (5, '150', 1)"); err != nil {
		t.Fatal(err)
	}
	src, err := r.For(context.Background(), "aro")
	if err != nil {
		t.Fatal(err)
	}
	if in := src.Info(); in.Schema != 150 || !in.Newer {
		t.Fatalf("info = %+v", in)
	}
}

func TestAnnotationsKeepTheirOwnIdsAndNotesAreToldApart(t *testing.T) {
	r, _ := testReader(t)
	src, _ := r.For(context.Background(), "aro")
	got, err := src.Annotations(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d annotations %+v; the other user's row must not be here", len(got), got)
	}
	a, n := got[0], got[1]
	// the plain id is the id Grimmory's API gives the same row, so switching from the API stages nothing twice
	if a.ID != "7" || a.BookID != "1" || a.Text != "a line" || a.Note != "my note" || a.Color != "#FFAA00" || a.Style != "highlight" ||
		a.ChapterTitle != "Chapter 1" || a.CFI != "epubcfi(/6/4)" || a.CreatedAt != "2026-12-01T10:20:30" || a.UpdatedAt != "2026-12-02T11:00:00" {
		t.Fatalf("annotation = %+v", a)
	}
	// the note table numbers its rows on its own, so its id is told apart
	if n.ID != NotePrefix+"7" || n.Text != "a selected line" || n.Note != "a note on it" || n.Color != "#112233" || n.ChapterTitle != "Chapter 2" {
		t.Fatalf("note = %+v", n)
	}
	if none, err := src.Annotations(context.Background(), "2"); err != nil || len(none) != 0 {
		t.Fatalf("a book with none: %+v err=%v", none, err)
	}
}

func TestAMissingNotesTableLeavesTheBooksAndTheAnnotationsRead(t *testing.T) {
	r, _ := testReader(t, "DROP TABLE book_notes_v2")
	src, err := r.For(context.Background(), "aro")
	if err != nil {
		t.Fatal(err)
	}
	got, err := src.Annotations(context.Background(), "1")
	if err != nil || len(got) != 1 || got[0].ID != "7" {
		t.Fatalf("annotations without the notes table: %+v err=%v", got, err)
	}
}

func TestAnUnreachableDatabaseIsUnavailableAndTheWordsHideTheSecrets(t *testing.T) {
	cfg := Config{Host: "127.0.0.1", Port: 1, Name: "grimmory", User: "grimuser", Password: "hunter2secret"}
	r, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	_, err = r.For(context.Background(), "aro")
	if KindOf(err) != Unavailable {
		t.Fatalf("err = %v, want unavailable", err)
	}
	w := Words(err) + " " + err.Error()
	for _, secret := range []string{"hunter2secret", "grimuser"} {
		if strings.Contains(w, secret) {
			t.Fatalf("the words %q give away %q", w, secret)
		}
	}
	if !strings.Contains(w, "127.0.0.1:1") {
		t.Fatalf("the words %q do not say where", w)
	}
	if strings.Contains(cfg.String(), "hunter2secret") || strings.Contains(cfg.String(), "grimuser") {
		t.Fatalf("Config prints its secrets: %q", cfg.String())
	}
}

func TestTheDSNCarriesTheTimeoutsAndTheDefaults(t *testing.T) {
	dsn := Config{Host: "mariadb", User: "ro", Password: "pw"}.dsnFor()
	for _, want := range []string{"timeout=5s", "readTimeout=30s", "/grimmory", "mariadb:3306"} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("dsn lacks %q", want)
		}
	}
}

// TestNothingHereWrites reads this package's own source: no string that begins a statement other than a SELECT, and the
// connection refuses one at run time as well. The guarantee that Tippani never writes to Grimmory's tables is this plus a
// database user that has SELECT only.
func TestNothingHereWrites(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	write := regexp.MustCompile(`(?i)"\s*(insert|update|delete|drop|alter|create|replace|truncate|grant|revoke|call|lock|set)\b`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "setup.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := write.FindString(string(b)); m != "" {
			t.Fatalf("%s holds a string that begins a write statement: %q (only setup.go may, and only the user's own)", f, m)
		}
	}
	r, db := testReader(t)
	q, done, err := r.read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	for _, stmt := range []string{"DELETE FROM book", "  update book set library_id = 9", "DROP TABLE book", "INSERT INTO shelf VALUES (9, 1, 'x')", "GRANT SELECT ON grimmory.* TO x"} {
		if _, err := q.QueryContext(context.Background(), stmt); KindOf(err) != Failed {
			t.Fatalf("%q was not refused: %v", stmt, err)
		}
	}
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM book").Scan(&n); err != nil || n != 3 {
		t.Fatalf("books = %d err=%v; a refused write changed something", n, err)
	}
}

func TestProviderRatingsAreReadFromTheColumnsAsTheAPIPathReadsThem(t *testing.T) {
	r, _ := testReader(t, "UPDATE book_metadata SET goodreads_review_count = 1234, hardcover_review_count = 87, amazon_rating = 7.5, amazon_review_count = 9 WHERE book_id = 1")
	src, _ := r.For(context.Background(), "aro")
	p, _ := src.Books(context.Background(), 0, 100)
	got := p.Books[0].ProviderRatings
	// the same input through the API path's own reader
	want := grimmory.ProviderRatingsOf(map[string]any{
		"goodreadsRating": 4.3, "goodreadsReviewCount": 1234.0, "hardcoverRating": 4.2, "hardcoverReviewCount": 87.0, "amazonRating": 7.5, "amazonReviewCount": 9.0,
	})
	if len(got) != 2 || len(got) != len(want) {
		t.Fatalf("got %+v want %+v (an Amazon 7.5 is out of its scale of 5 and is not a rating)", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rating %d: database %+v, API path %+v", i, got[i], want[i])
		}
	}
	if got[0].Provider != "goodreads" || got[0].Value != 4.3 || got[0].Count != 1234 || got[1].Provider != "hardcover" || got[1].Count != 87 {
		t.Fatalf("ratings = %+v", got)
	}
	if none := p.Books[1].ProviderRatings; len(none) != 0 {
		t.Fatalf("a book with no ratings got %+v", none)
	}
}
