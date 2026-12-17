package gdb

import (
	"context"
	"database/sql"
	"path"
	"strconv"
	"strings"

	"tippani/internal/grimmory"
)

// Books is the API client's Books, answered from the database: the first page holds every book the reader can see and says
// it is the last, so the sync's walk ends there. page and size are ignored; 522 books are one query, not twenty-seven pages.
func (s *Source) Books(ctx context.Context, page, size int) (grimmory.BookPage, error) {
	if page > 0 {
		return grimmory.BookPage{Last: true}, nil
	}
	books, err := s.loadBooks(ctx)
	if err != nil {
		return grimmory.BookPage{}, err
	}
	return grimmory.BookPage{Books: books, Total: len(books), Last: true}, nil
}

// loadBooks reads the whole library in a handful of queries inside one read-only transaction.
func (s *Source) loadBooks(ctx context.Context) ([]grimmory.Book, error) {
	q, done, err := s.r.read(ctx)
	if err != nil {
		return nil, unavailable(err, s.r.cfg)
	}
	defer done()
	fail := func(what string, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &Error{Kind: Failed, Detail: what + " could not be read"}
	}

	// the books and their metadata
	cols := s.schema.present("book_metadata", metadataOptional)
	sel := "SELECT b.id, b.library_id, m.title"
	for _, c := range cols {
		sel += ", m." + c
	}
	sel += " FROM book b JOIN book_metadata m ON m.book_id = b.id"
	if s.schema.has("book", "deleted") {
		sel += " WHERE b.deleted = 0"
	}
	sel += " ORDER BY b.id"
	rows, err := q.QueryContext(ctx, sel)
	if err != nil {
		return nil, fail("the books", err)
	}
	byID := map[string]*grimmory.Book{}
	var order []string
	for rows.Next() {
		vals := make([]sql.NullString, 3+len(cols))
		ptrs := make([]any, len(vals))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			rows.Close()
			return nil, fail("the books", err)
		}
		m := map[string]string{}
		for i, c := range cols {
			if vals[3+i].Valid {
				m[c] = strings.TrimSpace(vals[3+i].String)
			}
		}
		b := grimmory.Book{ID: vals[0].String, LibraryID: vals[1].String, Title: strings.TrimSpace(vals[2].String), HasMeta: true}
		fillMeta(&b, m)
		byID[b.ID] = &b
		order = append(order, b.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fail("the books", err)
	}

	// authors, in the order Grimmory keeps them
	authSel := "SELECT m.book_id, a.name FROM book_metadata_author_mapping m JOIN author a ON a.id = m.author_id"
	if s.schema.has("book_metadata_author_mapping", "sort_order") {
		authSel += " ORDER BY m.book_id, m.sort_order, a.id"
	} else {
		authSel += " ORDER BY m.book_id, a.id"
	}
	if err := s.pairs(ctx, q, authSel, func(book, name string) {
		if b := byID[book]; b != nil && name != "" {
			b.Authors = append(b.Authors, name)
		}
	}); err != nil {
		return nil, fail("the authors", err)
	}
	if err := s.pairs(ctx, q, "SELECT m.book_id, c.name FROM book_metadata_category_mapping m JOIN category c ON c.id = m.category_id ORDER BY m.book_id, c.id", func(book, name string) {
		if b := byID[book]; b != nil && name != "" {
			b.Genres = append(b.Genres, name)
		}
	}); err != nil {
		return nil, fail("the categories", err)
	}

	// the files: the primary file first, each format once
	fcols := s.schema.present("book_file", []string{"file_name", "file_size_kb", "is_book", "duration_seconds"})
	fsel := "SELECT f.book_id, f.book_type"
	for _, c := range fcols {
		fsel += ", f." + c
	}
	fsel += " FROM book_file f ORDER BY f.book_id"
	if s.schema.has("book_file", "is_book") {
		fsel += ", f.is_book DESC"
	}
	fsel += ", f.id"
	frows, err := q.QueryContext(ctx, fsel)
	if err != nil {
		return nil, fail("the files", err)
	}
	seen := map[string]bool{}
	for frows.Next() {
		vals := make([]sql.NullString, 2+len(fcols))
		ptrs := make([]any, len(vals))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := frows.Scan(ptrs...); err != nil {
			frows.Close()
			return nil, fail("the files", err)
		}
		b := byID[vals[0].String]
		if b == nil {
			continue
		}
		f := grimmory.File{Format: strings.ToLower(strings.TrimSpace(vals[1].String))}
		for i, c := range fcols {
			v := vals[2+i].String
			switch c {
			case "file_name":
				f.FileName = v
				f.Extension = strings.TrimPrefix(strings.ToLower(path.Ext(v)), ".")
			case "file_size_kb":
				f.SizeKB = i64(v)
			case "duration_seconds":
				if f.Format == "audiobook" && b.DurationSeconds == 0 {
					b.DurationSeconds = i64(v)
				}
			}
		}
		if f.Format == "" || seen[b.ID+"/"+f.Format] {
			continue
		}
		seen[b.ID+"/"+f.Format] = true
		b.Files = append(b.Files, f)
	}
	frows.Close()
	if err := frows.Err(); err != nil {
		return nil, fail("the files", err)
	}

	// the shelves this reader put it on, by name
	if s.schema.has("shelf", "name") && s.schema.has("book_shelf_mapping", "shelf_id") {
		if err := s.pairsArg(ctx, q, "SELECT bs.book_id, s.name FROM book_shelf_mapping bs JOIN shelf s ON s.id = bs.shelf_id WHERE s.user_id = ? ORDER BY bs.book_id, s.id", s.user, func(book, name string) {
			if b := byID[book]; b != nil && name != "" {
				b.Shelves = append(b.Shelves, name)
			}
		}); err != nil {
			return nil, fail("the shelves", err)
		}
	}

	// where the reader is with each book
	if err := s.readProgress(ctx, q, byID); err != nil {
		return nil, fail("the reading state", err)
	}

	out := make([]grimmory.Book, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	return out, nil
}

// pairs and pairsArg run a two-column SELECT and hand every row to fn.
func (s *Source) pairs(ctx context.Context, q queryer, query string, fn func(a, b string)) error {
	return s.pairsArg(ctx, q, query, nil, fn)
}

func (s *Source) pairsArg(ctx context.Context, q queryer, query string, arg any, fn func(a, b string)) error {
	var rows *sql.Rows
	var err error
	if arg == nil {
		rows, err = q.QueryContext(ctx, query)
	} else {
		rows, err = q.QueryContext(ctx, query, arg)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a, b sql.NullString
		if err := rows.Scan(&a, &b); err != nil {
			return err
		}
		fn(a.String, strings.TrimSpace(b.String))
	}
	return rows.Err()
}

// readProgress adds the reader's status, rating and how far they are, from user_book_progress and the per-file progress.
func (s *Source) readProgress(ctx context.Context, q queryer, byID map[string]*grimmory.Book) error {
	pcols := s.schema.present("user_book_progress", []string{"personal_rating", "epub_progress_percent", "pdf_progress_percent", "cbx_progress_percent", "koreader_progress_percent", "kobo_progress_percent"})
	sel := "SELECT p.book_id, p.read_status"
	for _, c := range pcols {
		sel += ", p." + c
	}
	sel += " FROM user_book_progress p WHERE p.user_id = ?"
	rows, err := q.QueryContext(ctx, sel, s.user)
	if err != nil {
		return err
	}
	for rows.Next() {
		vals := make([]sql.NullString, 2+len(pcols))
		ptrs := make([]any, len(vals))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			rows.Close()
			return err
		}
		b := byID[vals[0].String]
		if b == nil {
			continue
		}
		// A progress row whose status is NULL is what Grimmory's API calls UNSET (read on the owner's server: two such rows, and
		// the API listed them as UNSET), while a book with no progress row at all has no status, which is not "not started".
		b.ReadStatus = strings.ToUpper(strings.TrimSpace(vals[1].String))
		if !vals[1].Valid || b.ReadStatus == "" {
			b.ReadStatus = "UNSET"
		}
		for i, c := range pcols {
			v := vals[2+i]
			if !v.Valid {
				continue
			}
			if c == "personal_rating" {
				// NULL is no rating, which is not a rating of 0.
				b.PersonalRating, b.HasPersonalRating = int(i64(v.String)), true
				continue
			}
			b.HasTextPercent = true
			b.TextPercent = max(b.TextPercent, clampPercent(f64(v.String)))
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// per-file progress: the audiobook's position, and a text file's where the book row has none
	if !s.schema.has("user_book_file_progress", "progress_percent") || !s.schema.has("user_book_file_progress", "book_file_id") {
		return nil
	}
	frows, err := q.QueryContext(ctx, "SELECT f.book_id, f.book_type, p.progress_percent FROM user_book_file_progress p JOIN book_file f ON f.id = p.book_file_id WHERE p.user_id = ?", s.user)
	if err != nil {
		return nil // an optional table: the book rows already have what they have
	}
	defer frows.Close()
	for frows.Next() {
		var book, typ, pct sql.NullString
		if err := frows.Scan(&book, &typ, &pct); err != nil {
			return err
		}
		b := byID[book.String]
		if b == nil || !pct.Valid {
			continue
		}
		v := clampPercent(f64(pct.String))
		if strings.EqualFold(typ.String, "audiobook") {
			b.HasAudioPercent = true
			b.AudioPercent = max(b.AudioPercent, v)
		} else {
			b.HasTextPercent = true
			b.TextPercent = max(b.TextPercent, v)
		}
	}
	return frows.Err()
}

// fillMeta puts the metadata columns on the book the way the API client does.
func fillMeta(b *grimmory.Book, m map[string]string) {
	b.Subtitle = m["subtitle"]
	b.Publisher = m["publisher"]
	b.Description = m["description"]
	b.ISBN = m["isbn_13"]
	if b.ISBN == "" {
		b.ISBN = m["isbn_10"]
	}
	b.Language = m["language"]
	b.Series = m["series_name"]
	b.SeriesIndex = f64(m["series_number"])
	b.Year = yearOf(m["published_date"])
	if d := m["published_date"]; len(d) >= 10 {
		b.PublishedDate = d[:10]
	}
	for _, f := range grimmory.LockFields() {
		if v := m[grimmory.LockFlag(f)]; v == "1" || strings.EqualFold(v, "true") {
			if b.Locked == nil {
				b.Locked = map[string]bool{}
			}
			b.Locked[f] = true
		}
	}
	b.Pages = int(i64(m["page_count"]))
	b.Narrator = m["narrator"]
	b.Rating = f64(m["rating"])
	b.ProviderRatings = grimmory.ProviderRatingsOf(apiNames(m))
}

// apiNames re-keys the metadata columns the way Grimmory's API names them, so the API path's reading of the provider ratings is
// the one used: goodreads_rating becomes goodreadsRating, goodreads_review_count goodreadsReviewCount, and so on. Only the
// rating and count columns are needed.
func apiNames(m map[string]string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		if !strings.HasSuffix(k, "_rating") && !strings.HasSuffix(k, "_review_count") {
			continue
		}
		parts := strings.Split(k, "_")
		for i := 1; i < len(parts); i++ {
			if parts[i] != "" {
				parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
			}
		}
		out[strings.Join(parts, "")] = f64(v)
	}
	return out
}

// yearOf is the year of "2008-03-04" or "2008", 0 when there is none.
func yearOf(s string) int {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return 0
	}
	n, err := strconv.Atoi(s[:4])
	if err != nil || n < 1 || n > 9999 {
		return 0
	}
	return n
}

func f64(s string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return n
}

func i64(s string) int64 {
	s = strings.TrimSpace(s)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	return int64(f64(s))
}

// clampPercent keeps a percentage in 0 to 100. Grimmory writes 0 to 100 (99.9 on a finished book, read on the owner's
// server); a value outside that is not a position.
func clampPercent(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 100:
		return 100
	}
	return v
}
