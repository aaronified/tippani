package gdb

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// TestedThrough is the newest of Grimmory's own schema migrations (Flyway version) these queries were written against,
// read on the owner's Grimmory v3.5.1 (MariaDB 11.4) on 9 December 2026: version 148, "Add openlibrary provider". A newer
// schema is not refused: it is used when every column below is still there, and the sync's message says it is newer than
// the one tested. What decides is the columns, not the number.
const TestedThrough = 148

// required are the tables and columns without which a book cannot be read. If any is missing the database is not used at
// all and the API is. Optional columns (the next list) are read where they exist and left out where they do not, so a
// Grimmory that dropped one still works.
var required = map[string][]string{
	"book":                           {"id", "library_id"},
	"book_metadata":                  {"book_id", "title"},
	"book_file":                      {"id", "book_id", "book_type"},
	"users":                          {"id", "username"},
	"user_book_progress":             {"user_id", "book_id", "read_status"},
	"book_metadata_author_mapping":   {"book_id", "author_id"},
	"author":                         {"id", "name"},
	"book_metadata_category_mapping": {"book_id", "category_id"},
	"category":                       {"id", "name"},
}

// optional are read when present. The names are the ones read on Grimmory v3.5.1.
var optional = map[string][]string{
	"book":                         {"deleted"},
	"book_metadata":                metadataOptional,
	"book_file":                    {"file_name", "file_size_kb", "is_book", "duration_seconds"},
	"book_metadata_author_mapping": {"sort_order"},
	"user_book_progress":           {"personal_rating", "epub_progress_percent", "pdf_progress_percent", "cbx_progress_percent", "koreader_progress_percent", "kobo_progress_percent"},
}

// metadataOptional are the book_metadata columns, in the order they are asked for. Each rating has a review count beside it.
var metadataOptional = []string{
	"subtitle", "publisher", "published_date", "description", "isbn_13", "isbn_10", "page_count", "language", "rating",
	"series_name", "series_number", "narrator",
	"goodreads_rating", "goodreads_review_count", "hardcover_rating", "hardcover_review_count", "amazon_rating", "amazon_review_count",
	"audible_rating", "audible_review_count", "applebooks_rating", "applebooks_review_count",
	"douban_rating", "douban_review_count", "lubimyczytac_rating", "ranobedb_rating",
	// The locks the Grimmory user set on the fields Tippani can send (ADR-0978): a locked field is not written to.
	"title_locked", "subtitle_locked", "publisher_locked", "published_date_locked", "description_locked", "series_name_locked",
	"series_number_locked", "isbn_13_locked", "page_count_locked", "categories_locked",
}

// annotationTables are what the annotation pull reads. They are checked on their own: a Grimmory without one of them still
// has its books read from the database, and that table's notes come from the API instead.
var annotationTables = map[string][]string{
	"annotations":   {"id", "book_id", "user_id", "text"},
	"book_notes_v2": {"id", "book_id", "user_id"},
}

// schema is which columns each table has.
type schema map[string]map[string]bool

func (s schema) has(table, col string) bool { return s[table][col] }

// columnLister reads the table and column names of the connected database. Grimmory's is information_schema; a test double
// supplies its own.
type columnLister interface {
	columns(ctx context.Context, q queryer) (schema, error)
}

// mariaColumns lists every column of the connected database from information_schema.
type mariaColumns struct{}

func (mariaColumns) columns(ctx context.Context, q queryer) (schema, error) {
	rows, err := q.QueryContext(ctx, "SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE()")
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
		t, c = strings.ToLower(t), strings.ToLower(c)
		if s[t] == nil {
			s[t] = map[string]bool{}
		}
		s[t][c] = true
	}
	return s, rows.Err()
}

// missing lists the required tables and columns that are not there, as "table.column", sorted.
func (s schema) missing() []string {
	var out []string
	for t, cols := range required {
		for _, c := range cols {
			if !s.has(t, c) {
				out = append(out, t+"."+c)
			}
		}
	}
	sort.Strings(out)
	return out
}

// present are the optional columns of a table that exist, in the order asked for.
func (s schema) present(table string, want []string) []string {
	var out []string
	for _, c := range want {
		if s.has(table, c) {
			out = append(out, c)
		}
	}
	return out
}

// version reads Grimmory's newest successful Flyway migration, 0 when the table is not there or cannot be read. It is only
// ever named in a message and never decides anything.
func version(ctx context.Context, q queryer) int {
	rows, err := q.QueryContext(ctx, "SELECT version FROM flyway_schema_history WHERE success = 1")
	if err != nil {
		return 0
	}
	defer rows.Close()
	best := 0
	for rows.Next() {
		var v sql.NullString
		if rows.Scan(&v) != nil {
			return best
		}
		if n, err := strconv.Atoi(strings.TrimSpace(v.String)); err == nil && n > best {
			best = n
		}
	}
	return best
}

func describeMissing(m []string) string {
	if len(m) > 6 {
		return fmt.Sprintf("%s and %d more", strings.Join(m[:6], ", "), len(m)-6)
	}
	return strings.Join(m, ", ")
}
