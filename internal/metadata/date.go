package metadata

import (
	"regexp"
	"strconv"
	"time"
)

// A supplier's date, as far as it goes: "YYYY", "YYYY-MM" or "YYYY-MM-DD", with whatever follows the day (a time, a zone)
// left unread. Google Books, TMDB, TheTVDB, Letterboxd, Grimmory and an ebook's own metadata all write their dates so.
var supplierDate = regexp.MustCompile(`^\s*(\d{4})(?:-(\d{2})(?:-(\d{2}))?)?(?:[T ].*)?\s*$`)

// MonthDay reads the month and day a supplier's date gives for year: "MM", "MM-DD", or "" when it gives neither.
//
// THE DATE'S OWN YEAR MUST BE year. A month and day belong to one year; put beside another they are a date nobody
// published. And nothing is padded: a supplier that says "1954" or "1954-07" is believed to that precision and no
// further. A month or day the calendar does not have ("00", "13", 30 February) is the same as not said.
func MonthDay(date string, year int) string {
	m := supplierDate.FindStringSubmatch(date)
	if m == nil || m[2] == "" {
		return ""
	}
	if y, _ := strconv.Atoi(m[1]); y == 0 || y != year {
		return ""
	}
	month, _ := strconv.Atoi(m[2])
	if month < 1 || month > 12 {
		return ""
	}
	if m[3] != "" {
		if _, err := time.Parse("2006-01-02", m[1]+"-"+m[2]+"-"+m[3]); err == nil {
			return m[2] + "-" + m[3]
		}
	}
	return m[2]
}

// betterMonthDay is the fuller of two answers about the same year: a day beats a month, a month beats nothing, and the
// first is kept when they are as full as each other.
func betterMonthDay(a, b string) string {
	if len(b) > len(a) {
		return b
	}
	return a
}
