// WHAT THIS FILE KNOWS, declared because a test here may not know the code: the matching rules are pure functions and
// the function is the observable unit (a date parser's tests are the same shape), so they are called directly. The
// cases are the app's own (test/listen/match_test.dart there), so the two agree on what is the same book.
package abs_test

import (
	"testing"

	"tippani/internal/abs"
)

func TestTitlesCompareWithoutCasePunctuationAccentsOrALeadingArticle(t *testing.T) {
	same := [][2]string{
		{"The Hobbit", "hobbit"},
		{"Sapiens: A Brief History", "Sapiens - A Brief History!"},
		{"Les Misérables", "les miserables"},
		{"An  Abundance   of Katherines", "Abundance of Katherines"},
	}
	for _, c := range same {
		if abs.Normalise(c[0]) != abs.Normalise(c[1]) {
			t.Errorf("%q and %q should compare equal: %q vs %q", c[0], c[1], abs.Normalise(c[0]), abs.Normalise(c[1]))
		}
	}
	if abs.Normalise("The Hobbit") == abs.Normalise("The Hobbit Companion") {
		t.Error("different titles compared equal")
	}
	if abs.Normalise("আমার বই") == "" {
		t.Error("a Bengali title folded to nothing")
	}
}

func TestAuthorsCompareByFirstAuthorWithTheWordsInAnyOrder(t *testing.T) {
	if abs.FirstCreator("Harari Yuval Noah") != abs.FirstCreator("Yuval Noah Harari") {
		t.Error("word order should not matter")
	}
	if abs.FirstCreator("Terry Pratchett & Neil Gaiman") != abs.FirstCreator("Pratchett Terry") {
		t.Error("only the first author counts")
	}
	if abs.FirstCreator("Neil Gaiman and Terry Pratchett") == abs.FirstCreator("Terry Pratchett") {
		t.Error("the first author of the list is Neil Gaiman")
	}
	if abs.FirstCreator("  ") != "" {
		t.Error("blank has no author")
	}
}

func TestSameTitleAndAuthorIsStrongSameTitleWithNoAuthorIsWeakAnythingElseIsNone(t *testing.T) {
	cases := []struct {
		title, creator, otherTitle, otherCreator string
		want                                     abs.Strength
	}{
		{"Sapiens", "Yuval Noah Harari", "sapiens", "Harari Yuval Noah", abs.Strong},
		{"Sapiens", "", "Sapiens", "Yuval Noah Harari", abs.Weak},
		{"Sapiens", "Yuval Noah Harari", "Sapiens", "", abs.Weak},
		{"Sapiens", "Yuval Noah Harari", "Sapiens", "Someone Else", abs.None},
		{"Sapiens", "Yuval Noah Harari", "Homo Deus", "Yuval Noah Harari", abs.None},
		{"", "Yuval Noah Harari", "", "Yuval Noah Harari", abs.None},
	}
	for _, c := range cases {
		if got := abs.Match(c.title, c.creator, c.otherTitle, c.otherCreator); got != c.want {
			t.Errorf("Match(%q,%q,%q,%q) = %v, want %v", c.title, c.creator, c.otherTitle, c.otherCreator, got, c.want)
		}
	}
}
