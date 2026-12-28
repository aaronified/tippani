package httpapi

// THE DATE SWEEP: one press on the Metadata console, a job that walks every work of the reader's that has a year and no
// month and day, and asks for the rest of the date (ADR-0993). The owner: "Once the update lands, do a full sweep on all
// existing works for dates."
//
// ONLY WHAT THE WORK IS ALREADY LINKED TO IS ASKED, by the id it holds: the attached ebook, its Grimmory and
// Audiobookshelf editions, its Google Books volume, its ISBN, its TheTVDB, TMDB or IGDB record. No title is searched for,
// because a title search can answer with another work's date and nobody is here to see that it did.
//
// Which of a work's links can give a date is a fact about what Tippani reads from each, not about the supplier:
//
//	can     the attached EPUB or MOBI, Grimmory, Audiobookshelf, Google Books (volume id or ISBN), TheTVDB, TMDB, IGDB
//	cannot  Open Library and Amazon (ASIN), which are read for the year alone; an IMDb id, which nothing is fetched by;
//	        a PDF or a text file, whose date is not read
//
// IT WRITES THROUGH fillWorkDate AND NOTHING ELSE, so it can put a month and day beside a year and do no more: never over
// one the reader set or cleared, never under another year, never a padded 01. Where a source gives another year, the row
// reports both years and the work is left as it is.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"tippani/internal/abs"
	"tippani/internal/ebook"
	"tippani/internal/grimmory"
	"tippani/internal/importer"
	"tippani/internal/jobs"
	"tippani/internal/metadata"
	"tippani/internal/olog"
	"tippani/internal/outbound"
	"tippani/internal/store"
)

const dateSweepKind = "dates"

// dateSweepPause is the wait between two requests to anybody's server. A sweep of a thousand works is a few thousand
// requests, and a supplier that is asked them as fast as they can be sent answers the later ones with refusals.
const dateSweepPause = 500 * time.Millisecond

// dateSweepGiveUp is how many failures in a row from one source stop it being asked for the rest of the run.
const dateSweepGiveUp = 5

// The outcomes a work can end in, which are also the job's counts.
const (
	dateFilled   = "filled"
	dateNone     = "none"
	dateDisagree = "disagree"
	dateUnlinked = "unlinked"
	dateFailed   = "failed"
)

// datedRow is one work's line in the result. Sources are slugs, which the screen names.
type datedRow struct {
	Type    string `json:"type"` // "book" | "movie"
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Media   string `json:"media,omitempty"` // a movie row's "movie" | "show" | "game"
	Outcome string `json:"outcome"`
	Year    int    `json:"year"`
	MD      string `json:"md,omitempty"`     // what was filled
	Source  string `json:"source,omitempty"` // who gave it, or who disagrees
	// The year, and the month and day where it has one, of a source that disagrees.
	SourceYear int           `json:"source_year,omitempty"`
	SourceMD   string        `json:"source_md,omitempty"`
	Asked      []string      `json:"asked,omitempty"`    // the sources that were asked
	Cannot     []string      `json:"cannot,omitempty"`   // linked, and unable to give a date
	Problems   []dateProblem `json:"problems,omitempty"` // the sources that could not be asked, and why
}

type dateProblem struct {
	Source string `json:"source"`
	Why    string `json:"why"`
}

// datedWorkToAsk is a work the sweep walks: a year, no month and day, and the ids it is linked by.
type datedWorkToAsk struct {
	kind   string // "book" | "movie"
	id     int64
	title  string
	media  string
	year   int
	isbn   string
	asin   string
	google string
	ol     string
	tmdb   int64
	tvdb   int64
	igdb   int64
	imdb   string
}

// dateAnswer is what one source said about a work's date. A year of 0 is nothing said.
type dateAnswer struct {
	year int
	md   string
}

// dateAsk is one source of one work: its slug, whether asking it sends a request, and the asking.
type dateAsk struct {
	source  string
	network bool
	// why is set where the source cannot be asked at all (no key, not connected); ask is nil then.
	why string
	ask func(context.Context) (dateAnswer, error)
}

// dateRun is what one run remembers between works.
type dateRun struct {
	uid    int64
	keys   providerKeys
	asked  bool           // a request has gone out, so the next one waits
	failed map[string]int // failures in a row, by source
}

// undatedWorks is uid's works the sweep walks, books then films, shows and games, each in id order. kept is how many more
// have a year and no month and day because the reader set it so, which are left alone and counted.
func (s *Server) undatedWorks(uid int64) (works []datedWorkToAsk, kept int, err error) {
	for _, kind := range []string{"book", "movie"} {
		t := workDateColumns[kind]
		ids := `COALESCE(w.isbn, ''), COALESCE(w.asin, ''), COALESCE(w.google_id, ''), COALESCE(w.openlibrary_id, ''), 0, 0, 0, '', ''`
		if kind == "movie" {
			ids = `'', '', '', '', COALESCE(w.tmdb_id, 0), COALESCE(w.tvdb_id, 0), COALESCE(w.igdb_id, 0), COALESCE(w.imdb_id, ''), w.media_type`
		}
		rows, qerr := s.Store.DB.Query(`SELECT w.id, w.title, w.`+t.year+`,
				EXISTS (SELECT 1 FROM work_field_source f WHERE f.user_id = w.user_id AND f.kind = ? AND f.work_id = w.id
					AND f.field = ? AND f.source = ?), `+ids+`
			FROM `+t.table+` w WHERE w.user_id = ? AND COALESCE(w.`+t.year+`, 0) != 0 AND w.`+t.md+` = '' ORDER BY w.id`,
			kind, t.md, store.SourceManual, uid)
		if qerr != nil {
			return nil, 0, qerr
		}
		defer rows.Close()
		for rows.Next() {
			w := datedWorkToAsk{kind: kind}
			var mine bool
			if err := rows.Scan(&w.id, &w.title, &w.year, &mine, &w.isbn, &w.asin, &w.google, &w.ol,
				&w.tmdb, &w.tvdb, &w.igdb, &w.imdb, &w.media); err != nil {
				return nil, 0, err
			}
			if mine {
				kept++
				continue
			}
			works = append(works, w)
		}
		if err := rows.Err(); err != nil {
			return nil, 0, err
		}
		rows.Close()
	}
	return works, kept, nil
}

// validateDates takes nothing: the sweep is every work of the reader's that needs it, found when it runs.
func validateDates(s *Server, raw json.RawMessage, viewer jobs.Owner) (jobInput, error) {
	var p struct{}
	if err := decodeParams(raw, &p); err != nil {
		return jobInput{}, err
	}
	works, _, err := s.undatedWorks(viewer.UserID)
	if err != nil {
		return jobInput{}, fmt.Errorf("count what the job will walk: %w", err)
	}
	return jobInput{params: map[string]any{}, total: len(works)}, nil
}

func runDates(s *Server, ctx context.Context, j *jobs.Job) error {
	uid := j.Owner().UserID
	keys, err := s.providerKeys()
	if err != nil {
		j.Log(jobs.LevelWarn, "a saved supplier key could not be read, so the lookups ask without it: %v", err)
	}
	works, kept, err := s.undatedWorks(uid)
	if err != nil {
		return err
	}
	j.Log(jobs.LevelInfo, "%d %s with a year and no month and day", len(works), plural(len(works), "work", "works"))
	if kept > 0 {
		j.Log(jobs.LevelInfo, "%d %s left alone: the month and day are as you left them", kept, plural(kept, "work", "works"))
	}
	run := &dateRun{uid: uid, keys: keys, failed: map[string]int{}}
	counts := map[string]int{}
	rows := []datedRow{}
	n := len(works)
	j.Progress(0, n)
	for i, w := range works {
		if !s.goOn(j, i) {
			break
		}
		row, err := s.sweepWork(ctx, run, w)
		if ctx.Err() != nil {
			abandoned(j, itemName(w.kind, w.id, w.title))
			break
		}
		if err != nil {
			return err
		}
		counts[row.Outcome]++
		rows = append(rows, row)
		level, line := dateLine(row)
		j.Log(level, "%s", line)
		j.Progress(i+1, n)
	}
	return j.SetResult(map[string]any{
		dateFilled: counts[dateFilled], dateNone: counts[dateNone], dateDisagree: counts[dateDisagree],
		dateUnlinked: counts[dateUnlinked], dateFailed: counts[dateFailed], "kept": kept, "works": rows,
	})
}

// sweepWork asks one work's linked sources until one gives a month and day of the year the work holds, and writes it.
//
// The error is this server's own (a read or a write that failed); a source's failure is part of the row.
func (s *Server) sweepWork(ctx context.Context, run *dateRun, w datedWorkToAsk) (datedRow, error) {
	row := datedRow{Type: w.kind, ID: w.id, Title: w.title, Media: w.media, Year: w.year}
	asks, cannot, err := s.dateAsks(run, w)
	if err != nil {
		return row, err
	}
	row.Cannot = cannot
	var best, other dateAnswer
	var bestFrom, otherFrom string
	agreed := false
	for _, a := range asks {
		if a.why != "" {
			row.Problems = append(row.Problems, dateProblem{a.source, a.why})
			continue
		}
		if a.network {
			if outbound.Off() {
				row.Problems = append(row.Problems, dateProblem{a.source, "network calls are switched off (" + outbound.EnvVar + ")"})
				continue
			}
			if run.failed[a.source] >= dateSweepGiveUp {
				row.Problems = append(row.Problems, dateProblem{a.source, "not asked: it kept failing earlier in this run"})
				continue
			}
			if run.asked && s.datePause > 0 {
				select {
				case <-ctx.Done():
					return row, nil
				case <-time.After(s.datePause):
				}
			}
			run.asked = true
		}
		got, err := a.ask(ctx)
		if ctx.Err() != nil {
			return row, nil
		}
		row.Asked = append(row.Asked, a.source)
		if err != nil {
			logOutwardFailure(olog.CodeMetaReverifyFetch, err, "[meta] date sweep: %s lookup for %s %d failed: %v", a.source, w.kind, w.id, err)
			run.failed[a.source]++
			if errors.Is(err, metadata.ErrQuota) {
				run.failed[a.source] = dateSweepGiveUp
			}
			row.Problems = append(row.Problems, dateProblem{a.source, dateWhy(err)})
			continue
		}
		run.failed[a.source] = 0
		switch {
		case got.year == w.year && got.md != "":
			// A day ends the asking; a month is kept while a later source is asked for the day.
			if len(got.md) > len(best.md) {
				best, bestFrom = got, a.source
			}
		case got.year == w.year:
			agreed = true
		case got.year != 0 && (other.year == 0 || other.md == "" && got.md != ""):
			other, otherFrom = got, a.source
		}
		if len(best.md) == len("01-02") {
			break
		}
	}

	switch {
	case best.md != "":
		wrote, err := fillWorkDate(s.Store.DB, run.uid, w.kind, w.id, w.year, best.md)
		if err != nil {
			return row, err
		}
		if wrote {
			row.Outcome, row.MD, row.Source = dateFilled, best.md, bestFrom
			return row, nil
		}
		// The reader changed the work while it was being asked about.
		row.Outcome = dateNone
	case other.md != "":
		row.disagrees(other, otherFrom)
	case len(row.Problems) > 0:
		row.Outcome = dateFailed
	case other.year != 0 && !agreed:
		row.disagrees(other, otherFrom)
	case len(asks) == 0:
		row.Outcome = dateUnlinked
	default:
		row.Outcome = dateNone
	}
	return row, nil
}

func (r *datedRow) disagrees(a dateAnswer, source string) {
	r.Outcome, r.Source, r.SourceYear, r.SourceMD = dateDisagree, source, a.year, a.md
}

// dateAsks is a work's linked sources, the reader's own first, and the links it has that can give no date.
func (s *Server) dateAsks(run *dateRun, w datedWorkToAsk) (asks []dateAsk, cannot []string, err error) {
	if w.kind == "movie" {
		asks = s.screenDateAsks(run, w)
		if w.imdb != "" {
			cannot = append(cannot, "imdb")
		}
		return asks, cannot, nil
	}

	var format, path, origin, mountID string
	switch err := s.Store.DB.QueryRow(`SELECT format, path, origin, mount_id FROM work_sources
		WHERE user_id = ? AND subject = 'book' AND subject_id = ? AND role = 'text' AND pruned_at = '' AND path != ''`,
		run.uid, w.id).Scan(&format, &path, &origin, &mountID); {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, nil, err
	case format == importer.SourceFormatEPUB || format == importer.SourceFormatMOBI:
		asks = append(asks, dateAsk{source: format, ask: func(context.Context) (dateAnswer, error) {
			return s.fileDate(format, path, origin, mountID)
		}})
	default:
		cannot = append(cannot, format)
	}

	grim, err := s.linkedItems("grimmory_editions", run.uid, w.id)
	if err != nil {
		return nil, nil, err
	}
	for _, item := range grim {
		a := dateAsk{source: "grimmory", network: true}
		c, err := s.grimConnOf(run.uid)
		switch {
		case err != nil:
			return nil, nil, err
		case c == nil:
			a.why = "not connected"
		case c.NeedsLogin:
			a.why = "needs you to sign in again"
		default:
			a.ask = func(ctx context.Context) (dateAnswer, error) {
				b, err := s.grimClientFor(c).Book(ctx, item)
				if err != nil {
					return dateAnswer{}, err
				}
				return dateAnswer{dateYear(b.PublishedDate), grimMonthDay(b.PublishedDate)}, nil
			}
		}
		asks = append(asks, a)
	}

	shelf, err := s.linkedItems("abs_editions", run.uid, w.id)
	if err != nil {
		return nil, nil, err
	}
	for _, item := range shelf {
		a := dateAsk{source: "abs", network: true}
		c, err := s.absConnOf(run.uid)
		switch {
		case err != nil:
			return nil, nil, err
		case c == nil:
			a.why = "not connected"
		case c.NeedsLogin:
			a.why = "needs you to sign in again"
		default:
			a.ask = func(ctx context.Context) (dateAnswer, error) {
				d, err := s.absClientFor(c).Item(ctx, item)
				if err != nil {
					return dateAnswer{}, err
				}
				// ABS holds a year and a date apart. The date counts only where the two agree, as a sync reads it.
				year := d.Year
				if year == 0 {
					year = dateYear(d.PublishedDate)
				}
				return dateAnswer{year, metadata.MonthDay(d.PublishedDate, year)}, nil
			}
		}
		asks = append(asks, a)
	}

	if w.google != "" {
		asks = append(asks, dateAsk{source: "google", network: true, ask: func(ctx context.Context) (dateAnswer, error) {
			c, err := s.googleVolume(ctx, w.google, run.keys.googleBooks)
			s.recordAsk(ctx, faultAreaBooks, "google", one(c != nil), "", err)
			if err != nil || c == nil {
				return dateAnswer{}, err
			}
			return dateAnswer{c.PublishedYear, c.PublishedMD}, nil
		}})
	}
	if isbn := metadata.NormalizeISBN(w.isbn); isbn != "" {
		asks = append(asks, dateAsk{source: "isbn", network: true, ask: func(ctx context.Context) (dateAnswer, error) {
			found, err := s.googleISBN(ctx, isbn, run.keys.googleBooks)
			s.recordAsk(ctx, faultAreaBooks, "google", len(found), "", err)
			if err != nil {
				return dateAnswer{}, err
			}
			return bestAnswer(found, w.year), nil
		}})
	}
	if w.ol != "" {
		cannot = append(cannot, "openlibrary")
	}
	if w.asin != "" {
		cannot = append(cannot, "amazon")
	}
	return asks, cannot, nil
}

// fileDate is the date an attached ebook says of itself, read from the upload or through the library folder's mount.
func (s *Server) fileDate(format, path, origin, mountID string) (dateAnswer, error) {
	var data []byte
	var err error
	if origin == "mount" {
		data, err = s.readMountedSource(mountID, path)
	} else {
		data, err = s.readSourceFile(path)
	}
	if err != nil {
		return dateAnswer{}, errDateFile
	}
	read := ebook.ReadMeta
	if format == importer.SourceFormatMOBI {
		read = ebook.ReadMOBIMeta
	}
	m, err := read(data)
	if err != nil {
		return dateAnswer{}, errDateFile
	}
	return dateAnswer{m.Year, ebookMonthDay(m.Date, m.Year)}, nil
}

// bestAnswer is the edition among an ISBN's that says most about year: one of that year with a day, then with a month,
// then of that year at all, then whichever says a year.
func bestAnswer(found []metadata.BookCandidate, year int) dateAnswer {
	var best dateAnswer
	for _, c := range found {
		a := dateAnswer{c.PublishedYear, c.PublishedMD}
		if a.year == year && (best.year != year || len(a.md) > len(best.md)) || best.year == 0 {
			best = a
		}
	}
	return best
}

// screenDateAsks is a film's, show's or game's records, TheTVDB first as everywhere else (preferredSourceFor).
func (s *Server) screenDateAsks(run *dateRun, w datedWorkToAsk) (asks []dateAsk) {
	add := func(source, area string, known bool, ask func(context.Context) (*metadata.MovieDetails, error)) {
		a := dateAsk{source: source, network: true}
		if !known {
			a.why = "no key is saved in Settings › Connections"
		} else {
			a.ask = func(ctx context.Context) (dateAnswer, error) {
				d, err := ask(ctx)
				s.recordAsk(ctx, area, source, one(d != nil), "", err)
				if err != nil || d == nil {
					return dateAnswer{}, err
				}
				return dateAnswer{d.ReleaseYear, d.ReleaseMD}, nil
			}
		}
		asks = append(asks, a)
	}
	area := faultAreaFilms
	if w.media == "game" {
		area = faultAreaGames
	}
	if w.tvdb != 0 {
		tvdb, _ := s.resolveTVDB()
		id := strconv.FormatInt(w.tvdb, 10)
		add("tvdb", area, tvdb != nil, func(ctx context.Context) (*metadata.MovieDetails, error) {
			if w.media == "show" {
				return tvdb.SeriesDetails(ctx, id)
			}
			return tvdb.MovieDetails(ctx, id)
		})
	}
	if w.tmdb != 0 {
		tmdb, _ := s.resolveTMDB()
		add("tmdb", area, tmdb != nil, func(ctx context.Context) (*metadata.MovieDetails, error) {
			if w.media == "show" {
				return tmdb.DetailsTV(ctx, w.tmdb)
			}
			return tmdb.Details(ctx, w.tmdb)
		})
	}
	if w.igdb != 0 {
		igdb, _ := s.resolveIGDB()
		add("igdb", faultAreaGames, igdb != nil, func(ctx context.Context) (*metadata.MovieDetails, error) {
			return igdb.Details(ctx, strconv.FormatInt(w.igdb, 10))
		})
	}
	return asks
}

// linkedItems is the ids of the server editions linked to a book, in the order they were linked.
func (s *Server) linkedItems(table string, uid, bookID int64) ([]string, error) {
	rows, err := s.Store.DB.Query(`SELECT item_id FROM `+table+` WHERE user_id = ? AND book_id = ? AND state = 'linked' ORDER BY id`,
		uid, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

var errDateFile = errors.New("the attached file could not be read")

var supplierStatus = regexp.MustCompile(`status (\d{3})`)

// dateWhy is why a source could not be asked, in words that follow its name.
//
// NEVER THE ERROR'S OWN TEXT: a request's URL can carry the server's API key, and this is kept and shown to the reader.
func dateWhy(err error) string {
	switch {
	case errors.Is(err, errDateFile):
		return "could not be read"
	case errors.Is(err, outbound.ErrOffline):
		return "network calls are switched off (" + outbound.EnvVar + ")"
	case errors.Is(err, metadata.ErrQuota):
		return "its shared daily quota is used up: add a key in Settings › Connections"
	}
	switch {
	case grimmory.KindOf(err) == grimmory.Unauthorised || abs.KindOf(err) == abs.Unauthorised:
		return "did not accept the sign-in"
	case grimmory.KindOf(err) == grimmory.NotFound || abs.KindOf(err) == abs.NotFound:
		return "no longer has that book"
	case grimmory.KindOf(err) == grimmory.Timeout || abs.KindOf(err) == abs.Timeout:
		return "took too long to answer"
	case grimmory.KindOf(err) == grimmory.Network || abs.KindOf(err) == abs.Network:
		return "could not be reached"
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		if ue.Timeout() {
			return "took too long to answer"
		}
		return "could not be reached"
	}
	text := err.Error()
	if m := supplierStatus.FindStringSubmatch(text); m != nil {
		switch m[1] {
		case "401", "403":
			return "refused the key"
		case "404":
			return "has no record under that id"
		case "429":
			return "asked us to slow down"
		}
		return "answered with an error (status " + m[1] + ")"
	}
	if strings.Contains(text, "not found") {
		return "has no record under that id"
	}
	return "the lookup failed"
}

// dateSourceName is a source as the job's log names it.
func dateSourceName(slug string) string {
	switch slug {
	case "epub":
		return "the attached EPUB"
	case "mobi":
		return "the attached MOBI"
	case "grimmory":
		return "Grimmory"
	case "abs":
		return "Audiobookshelf"
	case "google":
		return "Google Books"
	case "isbn":
		return "Google Books by ISBN"
	case "tvdb":
		return "TheTVDB"
	case "tmdb":
		return "TMDB"
	case "igdb":
		return "IGDB"
	case "openlibrary":
		return "Open Library"
	case "amazon":
		return "Amazon"
	case "imdb":
		return "IMDb"
	}
	return slug
}

// dateLine is the log's line for one work.
func dateLine(r datedRow) (level, line string) {
	name := itemName(r.Type, r.ID, r.Title)
	switch r.Outcome {
	case dateFilled:
		return jobs.LevelInfo, fmt.Sprintf("%s — filled %s from %s", name, workDate(r.Year, r.MD), dateSourceName(r.Source))
	case dateDisagree:
		return jobs.LevelWarn, fmt.Sprintf("%s — year disagrees: yours is %d, %s says %d; nothing changed",
			name, r.Year, dateSourceName(r.Source), r.SourceYear)
	case dateUnlinked:
		return jobs.LevelInfo, name + " — nothing it is linked to gives a date"
	case dateFailed:
		why := make([]string, len(r.Problems))
		for i, p := range r.Problems {
			why[i] = dateSourceName(p.Source) + ": " + p.Why
		}
		return jobs.LevelWarn, name + " — could not fetch: " + strings.Join(why, "; ")
	}
	var asked []string
	for _, a := range r.Asked {
		if n := dateSourceName(a); !slices.Contains(asked, n) {
			asked = append(asked, n)
		}
	}
	if len(asked) == 0 {
		return jobs.LevelInfo, name + " — no date found"
	}
	return jobs.LevelInfo, name + " — no date found (asked " + strings.Join(asked, ", ") + ")"
}
