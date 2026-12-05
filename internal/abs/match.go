package abs

import (
	"regexp"
	"sort"
	"strings"
)

// How an ABS item is matched to a book the library already has. Pure, so every rule is tested. These are the app's
// rules (lib/listen/mirror/match.dart), kept the same so the server and the app agree on what is the same book.

var (
	articles   = []string{"the ", "a ", "an "}
	notWord    = regexp.MustCompile(`[^a-z0-9\x{0980}-\x{09FF} ]+`)
	spaces     = regexp.MustCompile(`\s+`)
	creatorSep = regexp.MustCompile(`(?i)\s*(?:,|;|&|\band\b)\s*`)
)

const (
	foldFrom = "àáâãäåçèéêëìíîïñòóôõöùúûüýÿ"
	foldTo   = "aaaaaaceeeeiiiinooooouuuuyy"
)

// Normalise makes a title or a name comparable: lower case, accents folded, punctuation gone, a leading article
// dropped, spaces collapsed.
func Normalise(text string) string {
	from, to := []rune(foldFrom), []rune(foldTo)
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		folded := r
		for i, f := range from {
			if f == r {
				folded = to[i]
				break
			}
		}
		b.WriteRune(folded)
	}
	t := notWord.ReplaceAllString(b.String(), " ")
	t = strings.TrimSpace(spaces.ReplaceAllString(t, " "))
	for _, a := range articles {
		if strings.HasPrefix(t, a) {
			return t[len(a):]
		}
	}
	return t
}

// FirstCreator is the first author of a list as a source writes it ("A, B", "A & B", "A and B"), normalised, with
// the words sorted so "Harari Yuval" and "Yuval Harari" agree.
func FirstCreator(names string) string {
	first := ""
	for _, part := range creatorSep.Split(names, -1) {
		if strings.TrimSpace(part) != "" {
			first = part
			break
		}
	}
	words := strings.Fields(Normalise(first))
	sort.Strings(words)
	return strings.Join(words, " ")
}

// Strength is how sure a match is.
type Strength int

const (
	// None: not the same book.
	None Strength = iota
	// Weak: same title, and one side has no author to compare. Probably the same, not certain, so it is never
	// linked without being asked.
	Weak
	// Strong: same title and same first author. Linked silently.
	Strong
)

// Match compares two books by title and creator.
func Match(title, creator, otherTitle, otherCreator string) Strength {
	t := Normalise(title)
	if t == "" || t != Normalise(otherTitle) {
		return None
	}
	a, b := FirstCreator(creator), FirstCreator(otherCreator)
	if a == "" || b == "" {
		return Weak
	}
	if a == b {
		return Strong
	}
	return None
}
