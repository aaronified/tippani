package store

import (
	"context"
	"database/sql"
)

// SettingsDoc is one setting as the settings search knows it: its id, its titles
// and the other words a reader might type for it.
type SettingsDoc struct{ ID, Title, Words string }

// SettingsIndex is a full-text index of the app's own settings, held in memory.
//
// NOT A TABLE IN THE LIBRARY. What it holds ships inside the binary and changes
// only with it, so a migration would be a second copy of it on disk that every
// release had to rewrite, and a backup would carry it around.
type SettingsIndex struct{ db *sql.DB }

// OpenSettingsIndex builds the index. The one connection is kept open for as long
// as the index is, because an in-memory database goes when its connection does.
//
// THE TOKENIZER NAMES ITS CATEGORIES. unicode61's default counts letters and
// numbers only, so a Bengali vowel sign ends a word and "সিঙ্ক" is indexed as
// pieces; M* keeps the signs in the word. Trigram was rejected: it cannot match
// a two-letter word such as রং.
func OpenSettingsIndex(ctx context.Context, docs []SettingsDoc) (*SettingsIndex, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	x := &SettingsIndex{db: db}
	if err := x.fill(ctx, docs); err != nil {
		db.Close()
		return nil, err
	}
	return x, nil
}

func (x *SettingsIndex) fill(ctx context.Context, docs []SettingsDoc) error {
	if _, err := x.db.ExecContext(ctx, `CREATE VIRTUAL TABLE settings USING fts5(
		id UNINDEXED, title, words, tokenize="unicode61 categories 'L* M* N* Co'")`); err != nil {
		return err
	}
	for _, d := range docs {
		if _, err := x.db.ExecContext(ctx, `INSERT INTO settings (id, title, words) VALUES (?, ?, ?)`, d.ID, d.Title, d.Words); err != nil {
			return err
		}
	}
	return nil
}

// Match returns the ids an FTS5 expression finds, best first: a word in a title
// counts for more than the same word among the synonyms. The expression must come
// from internal/search; raw input never reaches MATCH.
func (x *SettingsIndex) Match(ctx context.Context, expr string) ([]string, error) {
	rows, err := x.db.QueryContext(ctx,
		`SELECT id FROM settings WHERE settings MATCH ? ORDER BY bm25(settings, 0, 4.0, 1.0), rowid`, expr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Close drops the index.
func (x *SettingsIndex) Close() error { return x.db.Close() }
