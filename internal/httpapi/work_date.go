package httpapi

// A work's month and day, beside its year (0113, ADR-0993).
//
// THE YEAR STAYS WHERE IT WAS, an integer in published_year or release_year, and every sort, stat and match still reads it.
// published_md and release_md hold the rest of the date: "" (only the year is known), "MM" or "MM-DD". They say nothing
// without their year, so every writer that changes a year drops them in the same statement (keepMonthDay), and a supplier's
// month and day are written by one function (fillWorkDate).

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var workMonthDay = regexp.MustCompile(`^\d{2}(-\d{2})?$`)

// normalizeWorkMD trims and checks the month and day held beside year: "", "MM" or "MM-DD". The same calendar as every
// other date (normalizeDateIn): month 01-12, and a day that month has in that year. A BCE year is asked by its number, as
// there, since February's length repeats every four years on either side.
func normalizeWorkMD(field string, year int, md *string) string {
	*md = strings.TrimSpace(*md)
	if *md == "" {
		return ""
	}
	if year == 0 {
		return field + " needs a year"
	}
	if !workMonthDay.MatchString(*md) {
		return field + " must be MM or MM-DD"
	}
	if m, _ := strconv.Atoi((*md)[:2]); m < 1 || m > 12 {
		return field + " month must be 01-12"
	}
	if len(*md) > 2 {
		if _, err := time.Parse("2006-01-02", fmt.Sprintf("%04d-%s", max(year, -year), *md)); err != nil {
			return field + " is not a real date"
		}
	}
	return ""
}

// workDate is a year with its month and day as one partial date, "-0399-03-04" or "1938-11", and "" where there is no month.
// It is how a re-verify shows the pair and takes it back, so that the month and day never travel without the year they
// belong to.
func workDate(year int, md string) string {
	if year == 0 || md == "" {
		return ""
	}
	sign := ""
	if year < 0 {
		sign, year = "-", -year
	}
	return fmt.Sprintf("%s%04d-%s", sign, year, md)
}

var workDateShape = regexp.MustCompile(`^(-?)(\d{4})-(\d{2}(?:-\d{2})?)$`)

// splitWorkDate reads workDate's form back.
func splitWorkDate(s string) (year int, md string, ok bool) {
	m := workDateShape.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, "", false
	}
	year, _ = strconv.Atoi(m[2])
	if m[1] == "-" {
		year = -year
	}
	md = m[3]
	return year, md, normalizeWorkMD("date", year, &md) == ""
}

type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// The columns of each kind: its table, its year and its month and day.
var workDateColumns = map[string]struct{ table, year, md string }{
	"book":  {"books", "published_year", "published_md"},
	"movie": {"movies", "release_year", "release_md"},
}

// keepMonthDay is the SET clause that goes into the same UPDATE as a new year: the month and day stay where the year is the
// one already held, and are dropped otherwise. Its one argument is the new year, as the year column takes it (nil for none).
// SQLite reads every right-hand side from the row as it was, so the order of the clauses does not matter.
func keepMonthDay(kind string) string {
	c := workDateColumns[kind]
	return c.md + " = CASE WHEN " + c.year + " IS ? THEN " + c.md + " ELSE '' END"
}

// fillWorkDate puts a supplier's month and day beside the year a work already holds, and says whether it did.
//
// THE ONE WRITER OF A LOOKED-UP MONTH AND DAY. Every source comes through here, and a later job over the whole library can
// call it a work at a time, so the rules cannot differ between them:
//   - the supplier's year must be the year the work keeps;
//   - a month or day the work already has is never replaced, whoever gave it;
//   - md is as the supplier gave it, "MM" or "MM-DD", and nothing is padded.
func fillWorkDate(q sqlExecer, uid int64, kind string, id int64, year int, md string) (bool, error) {
	c, ok := workDateColumns[kind]
	if !ok || year == 0 || md == "" || normalizeWorkMD(c.md, year, &md) != "" {
		return false, nil
	}
	res, err := q.Exec(`UPDATE `+c.table+` SET `+c.md+` = ?, updated_at = datetime('now')
		WHERE id = ? AND user_id = ? AND `+c.year+` = ? AND `+c.md+` = ''`, md, id, uid, year)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// dateDiff offers a supplier's month and day in a re-verify, as a field of its own (published_md or release_md) whose value
// is the whole date with its year, "1938-11-10". The year travels with it so that the apply can keep the one rule: the
// month and day are written only where that year is the work's (fillWorkDate).
//
// NOTHING IS OFFERED OVER A DATE THE WORK HAS. It is offered where the work has no month and day, or where the supplier's
// year is another year, in which case taking the year drops the old date and this is the new one's.
func dateDiff(diffs []fieldDiff, field string, year int, md string, freshYear int, freshMD string) []fieldDiff {
	if freshMD == "" || freshYear == 0 || !validYear(freshYear) || (freshYear == year && md != "") {
		return diffs
	}
	return append(diffs, fieldDiff{Field: field, Stored: workDate(year, md), Fresh: workDate(freshYear, freshMD)})
}

var dateFieldYear = map[string]string{"published_md": "published_year", "release_md": "release_year"}

// datesWithTheirYear drops a month and day that would be left without its year by a run that only fills what is empty: the
// work has a year, the supplier says another, so the year is not taken and neither is the date in it.
func datesWithTheirYear(diffs []fieldDiff) []fieldDiff {
	otherYear := map[string]bool{}
	for _, d := range diffs {
		if (d.Field == "published_year" || d.Field == "release_year") && !isEmptyValue(d.Stored) {
			otherYear[d.Field] = true
		}
	}
	kept := make([]fieldDiff, 0, len(diffs))
	for _, d := range diffs {
		if y, dated := dateFieldYear[d.Field]; dated && otherYear[y] {
			continue
		}
		kept = append(kept, d)
	}
	return kept
}

// approvedDate reads the month and day a re-verify apply was told to write, in dateDiff's form. ok is false where the set
// holds none.
func approvedDate(set map[string]json.RawMessage, field string) (year int, md string, ok bool, err error) {
	s, present, err := decodeSet[string](set, field)
	if err != nil || !present {
		return 0, "", false, err
	}
	year, md, good := splitWorkDate(s)
	if !good {
		return 0, "", false, fmt.Errorf("%s must be YYYY-MM or YYYY-MM-DD", field)
	}
	return year, md, true, nil
}

func joinNotes(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}
