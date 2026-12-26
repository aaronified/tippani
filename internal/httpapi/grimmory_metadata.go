package httpapi

// A book's details, sent to Grimmory and taken back (ADR-0978).
//
// OFF UNTIL THE READER SWITCHES IT ON (grimmory_connections.push_metadata), apart from the reading-state push. For each linked
// book and each field in `gFields` the sync keeps the same three-way compare ADR-0957 uses for reading state, in a row of
// grimmory_pushed: `sent` is what Grimmory held for the field when the row was written, `mine` what Tippani held. Next time
//
//   - Grimmory holds something other than `sent`: Grimmory changed (somebody edited it there), so it WINS: Tippani takes the
//     value and the row is rewritten. This is the one place a pull replaces a value Tippani already had, and it is only ever for
//     a field Tippani itself sent;
//   - Grimmory still holds `sent` and Tippani holds something other than `mine`: Tippani changed, so the new value is sent;
//   - neither: nothing happens. In particular a field Grimmory holds LIMITED (a BCE year it keeps as 1000-01-01) is left as
//     Tippani has it, because what Grimmory returns is exactly `sent`.
//
// A FIELD GRIMMORY CANNOT HOLD FAITHFULLY IS SENT IN ITS NEAREST FORM and the row says why (`limited`): see gFields, where each
// limit is written once, with its source. Tippani keeps the true value. The row is the marker the book's JSON and the info dot
// read.
//
// A field with no row yet is looked at once: Grimmory already holds what would be sent (so a row is made, nothing is sent), or
// the book has nothing to send (nothing happens), or it is sent. WHERE BOTH HOLD DIFFERENT VALUES, TIPPANI'S IS SENT: the
// reader switched on sending their details, and a book Tippani made from Grimmory differs only where the reader edited it. A
// field Grimmory holds empty is filled; a field Tippani has emptied is never emptied there (no clear flag is sent).
//
// A field the Grimmory user LOCKED is left alone, because the write route is the editor's and would overwrite the lock.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"tippani/internal/grimmory"
	"tippani/internal/jobs"
	"tippani/internal/metadata"
)

// Grimmory's column sizes, from its migrations (grimmory-tools/grimmory, backend/src/main/resources/db/migration, read at
// 4b33e3a): title, subtitle, publisher and series_name are VARCHAR(1000) (V19), description is TEXT (V1), the ISBN columns are
// VARCHAR(64) (V19), and a category's name is VARCHAR(255) (V1). Not run against a live MariaDB.
const (
	grimTextMax        = 1000
	grimDescriptionMax = 65535 // MariaDB TEXT counts BYTES
	grimCategoryMax    = 255
	// grimDateFloor is MariaDB's documented DATE range (1000-01-01 to 9999-12-31). The column is a DATE with no year-only,
	// BCE or circa form.
	grimDateFloor = 1000
)

// What a marker's `limited` says, and what the book's JSON calls it. The words an info dot shows are the client's.
const (
	limRange     = "range"     // outside what the column holds: the nearest value was sent
	limLength    = "length"    // cut to the column's size
	limCirca     = "circa"     // Grimmory has no "about"
	limPrecision = "precision" // more digits than Grimmory's number keeps
	limServer    = "server"    // Grimmory answered with a value other than the one sent
)

// gBook is what Tippani holds of the fields that can be sent.
type gBook struct {
	Title, Subtitle, Publisher, Description, Series, ISBN string
	SeriesIndex                                           float64
	Pages, Year                                           int
	Circa                                                 bool
	Genres                                                []string
}

func (s *Server) grimBookOf(uid, id int64) (gBook, error) {
	var b gBook
	var desc, series, isbn sql.NullString
	var idx sql.NullFloat64
	var year sql.NullInt64
	err := s.Store.DB.QueryRow(`SELECT title, subtitle, publisher, description, series, series_index, isbn, pages, published_year, published_circa
		FROM books WHERE id = ? AND user_id = ?`, id, uid).
		Scan(&b.Title, &b.Subtitle, &b.Publisher, &desc, &series, &idx, &isbn, &b.Pages, &year, &b.Circa)
	if err != nil {
		return b, err
	}
	b.Description, b.Series, b.ISBN = strings.TrimSpace(desc.String), strings.TrimSpace(series.String), isbn.String
	b.Title, b.Subtitle, b.Publisher = strings.TrimSpace(b.Title), strings.TrimSpace(b.Subtitle), strings.TrimSpace(b.Publisher)
	b.SeriesIndex, b.Year = idx.Float64, int(year.Int64)
	rows, err := s.Store.DB.Query(`SELECT g.name FROM book_genres bg JOIN genres g ON g.id = bg.genre_id WHERE bg.book_id = ? ORDER BY g.name`, id)
	if err != nil {
		return b, err
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return b, err
		}
		b.Genres = append(b.Genres, n)
	}
	return b, rows.Err()
}

// gField is one field Tippani can send. All the strings are in one form per field: `mine` is Tippani's value as kept in a
// row, `sent` is Grimmory's form of it, and `grim` reads Grimmory's value in that same form.
type gField struct {
	// name is the marker's name (Tippani's own: published_year, series_index, genres) and lock Grimmory's name for its lock.
	name, lock string
	mine       func(b gBook) string
	// repr is the nearest form Grimmory can hold of a value of `mine`, and why it is not the value itself ("" when it is).
	repr func(mine string) (sent, why string)
	// grim reads Grimmory's value, in the form `sent` takes ("" when it holds none).
	grim func(b grimmory.Book) string
	// same says whether two forms are the same value. holds says whether Grimmory's value g already is what `sent` would
	// make it, the first time a field is looked at.
	same, holds func(a, b string) bool
	// wire is the body's key and value for a sent form.
	wire func(sent string) (string, any)
	// take puts Grimmory's value on the book, in the transaction, when Grimmory changed it.
	take func(s *Server, tx *sql.Tx, uid, id int64, g string) error
}

func cut(v string, runes int) (string, bool) {
	r := []rune(v)
	if len(r) <= runes {
		return v, false
	}
	return strings.TrimSpace(string(r[:runes])), true
}

func cutBytes(v string, n int) (string, bool) {
	if len(v) <= n {
		return v, false
	}
	for n > 0 && !utf8.RuneStart(v[n]) {
		n-- // never cut a character in two
	}
	return strings.TrimSpace(v[:n]), true
}

func exact(a, b string) bool { return a == b }

// textField is a one-line text field cut to Grimmory's 1000 characters.
func textField(name, lock, key string, get func(gBook) string, g func(grimmory.Book) string, set func(tx *sql.Tx, uid, id int64, v string) error) gField {
	return gField{name: name, lock: lock,
		mine: func(b gBook) string { return get(b) },
		repr: func(m string) (string, string) {
			if v, was := cut(m, grimTextMax); was {
				return v, limLength
			}
			return m, ""
		},
		grim: g, same: exact, holds: exact,
		wire: func(sent string) (string, any) { return key, sent },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, v string) error { return set(tx, uid, id, v) },
	}
}

func setBookCol(col string, max int) func(*sql.Tx, int64, int64, string) error {
	return func(tx *sql.Tx, uid, id int64, v string) error {
		if max > 0 {
			v, _ = cut(v, max)
		}
		_, err := tx.Exec(`UPDATE books SET `+col+` = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`, v, id, uid)
		return err
	}
}

// yearSent is the date Grimmory is sent for a year, and why it is not the year: a DATE column holds no year before 1000 and no
// BCE year (the nearest it takes is its first day), and no "about".
func yearSent(year int, circa bool) (string, string) {
	if year < grimDateFloor {
		return fmt.Sprintf("%04d-01-01", grimDateFloor), limRange
	}
	why := ""
	if circa {
		why = limCirca
	}
	return fmt.Sprintf("%04d-01-01", year), why
}

func dateYear(d string) int {
	if len(d) < 4 {
		return 0
	}
	y, _ := strconv.Atoi(d[:4])
	return y
}

// grimMonthDay is the month and day in a date Grimmory holds. The first of January is not one: Grimmory's column cannot
// hold a year alone, so a year is kept there as that day (yearSent sends it so), and reading it back as a date would
// invent one.
func grimMonthDay(d string) string {
	if md := metadata.MonthDay(d, dateYear(d)); md != "01-01" {
		return md
	}
	return ""
}

func f32(v float64) string { return strconv.FormatFloat(float64(float32(v)), 'f', -1, 32) }

func sortedJoin(names []string) string {
	c := append([]string(nil), names...)
	sort.Slice(c, func(i, j int) bool { return strings.ToLower(c[i]) < strings.ToLower(c[j]) })
	return strings.Join(c, "\x1f")
}

// gFields is every field sent, in the order they are looked at. Authors and the narrator are not here: Tippani keeps them as
// a credit line and as a cast row, and writing either to Grimmory means making author records there. The language is not
// either: Grimmory's own values are not established as codes or words.
var gFields = []gField{
	textField("title", "title", "title", func(b gBook) string { return b.Title }, func(g grimmory.Book) string { return g.Title }, setBookCol("title", 0)),
	textField("subtitle", "subtitle", "subtitle", func(b gBook) string { return b.Subtitle }, func(g grimmory.Book) string { return g.Subtitle }, setBookCol("subtitle", 500)),
	textField("publisher", "publisher", "publisher", func(b gBook) string { return b.Publisher }, func(g grimmory.Book) string { return g.Publisher }, setBookCol("publisher", 200)),
	textField("series", "series_name", "seriesName", func(b gBook) string { return b.Series }, func(g grimmory.Book) string { return g.Series },
		func(tx *sql.Tx, uid, id int64, v string) error {
			_, err := tx.Exec(`UPDATE books SET series = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`, nullable(v), id, uid)
			return err
		}),
	{
		name: "description", lock: "description",
		mine: func(b gBook) string { return b.Description },
		repr: func(m string) (string, string) {
			if v, was := cutBytes(m, grimDescriptionMax); was {
				return v, limLength
			}
			return m, ""
		},
		grim: func(g grimmory.Book) string { return g.Description },
		same: exact, holds: exact,
		wire: func(sent string) (string, any) { return "description", sent },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, v string) error {
			_, err := tx.Exec(`UPDATE books SET description = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`, nullable(v), id, uid)
			return err
		},
	},
	{
		// A year is sent as the first day of it. Grimmory keeps a date, so a day is added that Tippani never had; the year it
		// reads back is the year sent, which is what Tippani compares, and the day is not a limit. What IS a limit is the range
		// and the circa flag, which is why `mine` carries both.
		name: "published_year", lock: "published_date",
		mine: func(b gBook) string {
			if b.Year == 0 {
				return ""
			}
			return fmt.Sprintf("%d|%t", b.Year, b.Circa)
		},
		repr: func(m string) (string, string) {
			y, c, _ := strings.Cut(m, "|")
			year, _ := strconv.Atoi(y)
			return yearSent(year, c == "true")
		},
		grim: func(g grimmory.Book) string { return g.PublishedDate },
		same: exact,
		// Grimmory holding any day of the year Tippani would send is holding it: the first time a field is looked at, a full
		// date there is kept and not replaced by the first of January.
		holds: func(g, sent string) bool { return g != "" && dateYear(g) == dateYear(sent) },
		wire:  func(sent string) (string, any) { return "publishedDate", sent },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, g string) error {
			y := dateYear(g)
			if y == 0 {
				return nil
			}
			// A year Grimmory gives is a plain one: the circa flag was Tippani's, about a value that is gone.
			// A new year brings its own month and day, the whole date as Grimmory holds it; in the same year Grimmory's are
			// taken only where the book has none and the reader never decided it.
			if _, err := tx.Exec(`UPDATE books SET published_md = CASE WHEN published_year IS ? THEN published_md ELSE ? END,
				published_year = ?, published_circa = 0, updated_at = datetime('now') WHERE id = ? AND user_id = ?`,
				y, grimMonthDay(g), y, id, uid); err != nil {
				return err
			}
			_, err := fillWorkDate(tx, uid, "book", id, y, grimMonthDay(g))
			return err
		},
	},
	{
		// Grimmory's series number is a Java Float and a MariaDB FLOAT: about seven significant digits.
		name: "series_index", lock: "series_number",
		mine: func(b gBook) string {
			if b.SeriesIndex <= 0 {
				return ""
			}
			return strconv.FormatFloat(b.SeriesIndex, 'f', -1, 64)
		},
		repr: func(m string) (string, string) {
			v, _ := strconv.ParseFloat(m, 64)
			if f32(v) != m {
				return f32(v), limPrecision
			}
			return m, ""
		},
		grim: func(g grimmory.Book) string {
			if g.SeriesIndex <= 0 {
				return ""
			}
			return f32(g.SeriesIndex)
		},
		same: exact, holds: exact,
		wire: func(sent string) (string, any) { v, _ := strconv.ParseFloat(sent, 64); return "seriesNumber", v },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, g string) error {
			v, _ := strconv.ParseFloat(g, 64)
			_, err := tx.Exec(`UPDATE books SET series_index = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`, nullableFloat(v), id, uid)
			return err
		},
	},
	{
		name: "isbn", lock: "isbn_13",
		mine: func(b gBook) string { return b.ISBN },
		repr: func(m string) (string, string) { return m, "" },
		grim: func(g grimmory.Book) string {
			if n := metadata.NormalizeISBN(g.ISBN); n != "" {
				return n
			}
			return g.ISBN
		},
		same: exact, holds: exact,
		wire: func(sent string) (string, any) { return "isbn13", sent },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, g string) error {
			if metadata.ISBNProblem(g) != "" {
				return nil
			}
			n := metadata.NormalizeISBN(g)
			// The library holds one book per ISBN (idx_books_user_isbn): another book's is not taken.
			_, err := tx.Exec(`UPDATE books SET isbn = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?
				AND NOT EXISTS (SELECT 1 FROM books o WHERE o.user_id = ? AND o.isbn = ? AND o.id <> ?)`, n, id, uid, uid, n, id)
			return err
		},
	},
	{
		name: "pages", lock: "page_count",
		mine: func(b gBook) string { return itoaZeroBlank(b.Pages) },
		repr: func(m string) (string, string) { return m, "" },
		grim: func(g grimmory.Book) string { return itoaZeroBlank(g.Pages) },
		same: exact, holds: exact,
		wire: func(sent string) (string, any) { n, _ := strconv.Atoi(sent); return "pageCount", n },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, g string) error {
			n, _ := strconv.Atoi(g)
			_, err := tx.Exec(`UPDATE books SET pages = ?, updated_at = datetime('now') WHERE id = ? AND user_id = ?`, max(n, 0), id, uid)
			return err
		},
	},
	{
		// Categories replace the book's own (mergeCategories=false), and Grimmory's category name is VARCHAR(255) and UNIQUE
		// without regard to case, so a name that differs only by case is the same category there.
		name: "genres", lock: "categories",
		mine: func(b gBook) string { return sortedJoin(b.Genres) },
		repr: func(m string) (string, string) {
			var out []string
			seen := map[string]bool{}
			why := ""
			for _, n := range strings.Split(m, "\x1f") {
				v, was := cut(n, grimCategoryMax)
				if was {
					why = limLength
				}
				if k := strings.ToLower(v); v != "" && !seen[k] {
					seen[k] = true
					out = append(out, v)
				}
			}
			return sortedJoin(out), why
		},
		grim: func(g grimmory.Book) string { return sortedJoin(g.Genres) },
		same: strings.EqualFold, holds: strings.EqualFold,
		wire: func(sent string) (string, any) { return "categories", strings.Split(sent, "\x1f") },
		take: func(_ *Server, tx *sql.Tx, uid, id int64, g string) error {
			return setGenres(tx, "book", uid, id, strings.Split(g, "\x1f"))
		},
	},
}

// gRow is a row of grimmory_pushed.
type gRow struct{ Sent, Mine, Limited string }

// grimPushedRows is every row of one reader, by edition and field.
func (s *Server) grimPushedRows(uid int64) (map[int64]map[string]gRow, error) {
	rows, err := s.Store.DB.Query(`SELECT edition_id, field, sent, mine, limited FROM grimmory_pushed WHERE user_id = ?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]map[string]gRow{}
	for rows.Next() {
		var ed int64
		var f string
		var r gRow
		if err := rows.Scan(&ed, &f, &r.Sent, &r.Mine, &r.Limited); err != nil {
			return nil, err
		}
		if out[ed] == nil {
			out[ed] = map[string]gRow{}
		}
		out[ed][f] = r
	}
	return out, rows.Err()
}

func (s *Server) grimPutPushed(uid, ed, book int64, field string, r gRow) error {
	_, err := s.Store.DB.Exec(`INSERT INTO grimmory_pushed (user_id, edition_id, book_id, field, sent, mine, limited) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(edition_id, field) DO UPDATE SET sent = excluded.sent, mine = excluded.mine, limited = excluded.limited
		WHERE sent IS NOT excluded.sent OR mine IS NOT excluded.mine OR limited IS NOT excluded.limited`,
		uid, ed, book, field, r.Sent, r.Mine, r.Limited)
	return err
}

func (s *Server) grimDropPushed(ed int64, field string) error {
	_, err := s.Store.DB.Exec(`DELETE FROM grimmory_pushed WHERE edition_id = ? AND field = ?`, ed, field)
	return err
}

// metaOff stops the metadata push for the rest of the run and switches it off, with the reason in the reader's words.
func (r *grimRun) metaOff(why string) {
	if r.metaStopped != "" {
		return
	}
	r.metaStopped = why
	if r.res.PushStopped == "" {
		r.res.PushStopped = why
	}
	r.logf(jobs.LevelWarn, "%s", why)
	if _, err := r.s.Store.DB.Exec(`UPDATE grimmory_connections SET push_metadata = 0 WHERE user_id = ?`, r.uid); err != nil {
		r.logf(jobs.LevelWarn, "sending details could not be switched off: %v", err)
	}
}

func (r *grimRun) canPushMeta() bool { return r.pushMeta && r.metaStopped == "" }

// syncMetadata is the compare for every linked edition Grimmory listed in this run.
func (r *grimRun) syncMetadata(ctx context.Context) error {
	if !r.pushMeta {
		return nil
	}
	s := r.s
	eds, err := s.grimStateEditions(r.uid)
	if err != nil {
		return fmt.Errorf("the library could not be read: %w", err)
	}
	rows, err := s.grimPushedRows(r.uid)
	if err != nil {
		return fmt.Errorf("what was sent could not be read: %w", err)
	}
	for _, e := range eds {
		if err := ctx.Err(); err != nil {
			return err
		}
		if r.stopping() {
			r.res.Stopped = true
			return nil
		}
		if !r.canPushMeta() {
			return nil
		}
		it, ok := r.listed[e.ItemID]
		if !ok || !it.HasMeta {
			continue // not listed this run, or listed with no metadata, which cannot be told from a book with none
		}
		if err := r.metaOne(ctx, e, it, rows[e.ID]); err != nil {
			if grimFatal(err) {
				return err
			}
			r.res.Failed++
			r.logf(jobs.LevelWarn, "the details of %q were left as they were: %s", it.Title, grimWords(err))
		}
	}
	return nil
}

// metaSend is one field waiting to be sent.
type metaSend struct {
	f         gField
	sent, why string
	mine      string
}

func (r *grimRun) metaOne(ctx context.Context, e grimStateEdition, it grimmory.Book, have map[string]gRow) error {
	s := r.s
	tb, err := s.grimBookOf(r.uid, e.BookID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var queue []metaSend
	for _, f := range gFields {
		if it.Locked["all"] || it.Locked[f.lock] {
			continue
		}
		mine, g := f.mine(tb), f.grim(it)
		row, has := have[f.name]
		if has && g == "" {
			// Emptied there (or never took): not an edit, and the field is looked at as new, so it is filled again.
			if err := s.grimDropPushed(e.ID, f.name); err != nil {
				return err
			}
			has = false
		}
		if !has {
			if mine == "" {
				continue
			}
			sent, why := f.repr(mine)
			if g != "" && f.holds(g, sent) {
				if err := s.grimPutPushed(r.uid, e.ID, e.BookID, f.name, gRow{g, mine, why}); err != nil {
					return err
				}
				continue
			}
			queue = append(queue, metaSend{f, sent, why, mine})
			continue
		}
		if !f.same(g, row.Sent) {
			// Grimmory changed, alone or with Tippani: it wins.
			if err := r.metaTake(e, f, g, it.Title); err != nil {
				return err
			}
			continue
		}
		if mine == row.Mine {
			continue
		}
		if mine == "" {
			// Emptied here. Grimmory keeps what it holds, and the copy there is no longer a limit on anything.
			if err := s.grimPutPushed(r.uid, e.ID, e.BookID, f.name, gRow{row.Sent, "", ""}); err != nil {
				return err
			}
			continue
		}
		sent, why := f.repr(mine)
		queue = append(queue, metaSend{f, sent, why, mine})
	}
	if len(queue) == 0 || !r.canPushMeta() {
		return nil
	}
	return r.metaSend(ctx, e, it, queue)
}

// metaTake puts Grimmory's value on the book and makes it what both sides agree on.
func (r *grimRun) metaTake(e grimStateEdition, f gField, g, title string) error {
	s := r.s
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f.take(s, tx, r.uid, e.BookID, g); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	tb, err := s.grimBookOf(r.uid, e.BookID)
	if err != nil {
		return err
	}
	// What Tippani holds now is `mine`, whatever it took of Grimmory's value (a cap of its own may have cut it): so the next run
	// does not read that as an edit and send it back over the longer value Grimmory has.
	if err := s.grimPutPushed(r.uid, e.ID, e.BookID, f.name, gRow{g, f.mine(tb), ""}); err != nil {
		return err
	}
	r.res.MetaTaken++
	r.logf(jobs.LevelInfo, "%q: %s was changed in Grimmory, and Grimmory's value is now the book's", title, f.name)
	return nil
}

// metaSend writes the queued fields of one book in one request and checks the answer against what was sent.
func (r *grimRun) metaSend(ctx context.Context, e grimStateEdition, it grimmory.Book, queue []metaSend) error {
	s := r.s
	body := map[string]any{}
	for _, q := range queue {
		k, v := q.f.wire(q.sent)
		body[k] = v
	}
	got, ok, err := r.cl.SetMetadata(ctx, it.ID, body)
	if err != nil {
		if grimFatal(err) {
			return err
		}
		r.metaOff(pushRefused("a book's details", err))
		return nil
	}
	for _, q := range queue {
		sent, why := q.sent, q.why
		if ok {
			if gv := q.f.grim(got); !q.f.same(gv, q.sent) {
				// Grimmory answered with another value than it was sent: that is what it holds, and what Tippani keeps apart.
				sent, why = gv, limServer
			}
		}
		if err := s.grimPutPushed(r.uid, e.ID, e.BookID, q.f.name, gRow{sent, q.mine, why}); err != nil {
			return err
		}
		r.res.MetaSent++
		if why != "" {
			r.res.MetaLimited++
		}
	}
	return nil
}

// grimmoryLimit is a field Grimmory holds in a form other than Tippani's, as the book's JSON carries it.
type grimmoryLimit struct {
	Field string `json:"field"`
	Why   string `json:"why"`
}

// bookGrimmoryLimits maps book id -> the fields Grimmory cannot hold as they are, for the reader's books or the ones named, in
// one query, in a fixed order.
func (s *Server) bookGrimmoryLimits(uid int64, only []int64) (map[int64][]grimmoryLimit, error) {
	q := `SELECT book_id, field, limited FROM grimmory_pushed WHERE user_id = ? AND limited <> ''`
	args := []any{uid}
	if len(only) > 0 {
		q += ` AND book_id IN (` + strings.TrimSuffix(strings.Repeat("?,", len(only)), ",") + `)`
		for _, id := range only {
			args = append(args, id)
		}
	}
	rows, err := s.Store.DB.Query(q+` ORDER BY book_id, field`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64][]grimmoryLimit{}
	seen := map[string]bool{}
	for rows.Next() {
		var id int64
		var l grimmoryLimit
		if err := rows.Scan(&id, &l.Field, &l.Why); err != nil {
			return nil, err
		}
		if k := strconv.FormatInt(id, 10) + l.Field; !seen[k] { // a book held by two editions says a field once
			seen[k] = true
			out[id] = append(out[id], l)
		}
	}
	return out, rows.Err()
}
