package search

import (
	"strings"
	"unicode"
)

// Settings search runs over a few dozen short rows in two languages, and the same
// word reaches it spelled more than one way. Fold and SettingsTerms are applied to
// the indexed text AND to the typed query, so the two always meet in one spelling.

// fold rewrites the spellings Bengali keyboards disagree about.
//
// THE THREE NUKTA LETTERS have a precomposed code point and a two-point spelling,
// and Unicode normalisation keeps the two-point one (they are composition
// exclusions), so that is the one kept here. The two-part vowel signs go the other
// way, to their composed form. ZWJ and ZWNJ are dropped: they change how a
// conjunct is drawn, not which word it is, and FTS5 would split a word at them.
var fold = strings.NewReplacer(
	"\u09dc", "\u09a1\u09bc", // ড়
	"\u09dd", "\u09a2\u09bc", // ঢ়
	"\u09df", "\u09af\u09bc", // য়
	"\u09c7\u09be", "\u09cb", // ো
	"\u09c7\u09d7", "\u09cc", // ৌ
	"\u200c", "",
	"\u200d", "",
	"\u2019", "'",
)

// Fold puts text into the one spelling the settings index is built in.
func Fold(s string) string { return fold.Replace(s) }

// The most of a query that is searched: a pasted paragraph is not a setting's name.
const settingsMaxTerms = 12

// SettingsTerms is the typed query as the words worth searching for, folded and
// joined by spaces; "" when there is nothing to search. A word with no letter or
// digit in it ("&", "—") is dropped, because it would match nothing and, joined
// by AND, take every other word's matches with it.
func SettingsTerms(q string) string {
	var out []string
	for _, w := range strings.Fields(Fold(q)) {
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) < 0 {
			continue
		}
		if out = append(out, w); len(out) == settingsMaxTerms {
			break
		}
	}
	return strings.Join(out, " ")
}
