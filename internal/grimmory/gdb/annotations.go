package gdb

import (
	"context"
	"database/sql"
	"strings"

	"tippani/internal/grimmory"
)

// NotePrefix is put in front of the id of a note from book_notes_v2, so its identity cannot collide with an annotation's
// (the two tables number their rows separately). An annotation from the `annotations` table keeps its plain id, which is
// the id Grimmory's API gives it, so a book whose notes were first staged through the API is not staged twice when the
// database takes over.
const NotePrefix = "note:"

// Annotations is the API client's Annotations, answered from the database: the reader's highlights and notes on one book,
// from `annotations` and from `book_notes_v2`. PDF annotation sets are not read (see Info.PDFSets).
func (s *Source) Annotations(ctx context.Context, bookID string) ([]grimmory.Annotation, error) {
	q, done, err := s.r.read(ctx)
	if err != nil {
		return nil, unavailable(err, s.r.cfg)
	}
	defer done()
	var out []grimmory.Annotation

	if s.has("annotations", "id", "book_id", "user_id", "text") {
		cols := s.schema.present("annotations", []string{"cfi", "note", "color", "style", "chapter_title", "created_at", "updated_at"})
		sel := "SELECT a.id, a.text"
		for _, c := range cols {
			sel += ", a." + c
		}
		sel += " FROM annotations a WHERE a.user_id = ? AND a.book_id = ? ORDER BY a.id"
		rows, err := q.QueryContext(ctx, sel, s.user, bookID)
		if err != nil {
			return nil, &Error{Kind: Failed, Detail: "the annotations could not be read"}
		}
		for rows.Next() {
			vals := make([]sql.NullString, 2+len(cols))
			ptrs := make([]any, len(vals))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				rows.Close()
				return nil, &Error{Kind: Failed, Detail: "the annotations could not be read"}
			}
			a := grimmory.Annotation{ID: vals[0].String, BookID: bookID, Text: vals[1].String}
			for i, c := range cols {
				v := vals[2+i].String
				switch c {
				case "cfi":
					a.CFI = v
				case "note":
					a.Note = v
				case "color":
					a.Color = v
				case "style":
					a.Style = strings.ToLower(strings.TrimSpace(v))
				case "chapter_title":
					a.ChapterTitle = v
				case "created_at":
					a.CreatedAt = isoTime(v)
				case "updated_at":
					a.UpdatedAt = isoTime(v)
				}
			}
			out = append(out, a)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, &Error{Kind: Failed, Detail: "the annotations could not be read"}
		}
	}

	if s.has("book_notes_v2", "id", "book_id", "user_id") {
		cols := s.schema.present("book_notes_v2", []string{"cfi", "selected_text", "note_content", "color", "chapter_title", "created_at", "updated_at"})
		sel := "SELECT n.id"
		for _, c := range cols {
			sel += ", n." + c
		}
		sel += " FROM book_notes_v2 n WHERE n.user_id = ? AND n.book_id = ? ORDER BY n.id"
		rows, err := q.QueryContext(ctx, sel, s.user, bookID)
		if err != nil {
			return nil, &Error{Kind: Failed, Detail: "the notes could not be read"}
		}
		for rows.Next() {
			vals := make([]sql.NullString, 1+len(cols))
			ptrs := make([]any, len(vals))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				rows.Close()
				return nil, &Error{Kind: Failed, Detail: "the notes could not be read"}
			}
			a := grimmory.Annotation{ID: NotePrefix + vals[0].String, BookID: bookID}
			for i, c := range cols {
				v := vals[1+i].String
				switch c {
				case "cfi":
					a.CFI = v
				case "selected_text":
					a.Text = v
				case "note_content":
					a.Note = v
				case "color":
					a.Color = v
				case "chapter_title":
					a.ChapterTitle = v
				case "created_at":
					a.CreatedAt = isoTime(v)
				case "updated_at":
					a.UpdatedAt = isoTime(v)
				}
			}
			out = append(out, a)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, &Error{Kind: Failed, Detail: "the notes could not be read"}
		}
	}
	return out, nil
}

// has says every one of the columns of a table is there.
func (s *Source) has(table string, cols ...string) bool {
	for _, c := range cols {
		if !s.schema.has(table, c) {
			return false
		}
	}
	return true
}

// isoTime turns the database's "2026-12-09 10:20:30" into the "2026-12-09T10:20:30" the API sends, so the two ways give the
// same text. Anything else is returned as it is.
func isoTime(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 19 && s[10] == ' ' {
		return s[:10] + "T" + s[11:]
	}
	return s
}
