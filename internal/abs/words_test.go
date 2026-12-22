package abs

import (
	"strings"
	"testing"
)

// The same plain answer as Grimmory's: Tippani signs in to Audiobookshelf with its own username and password, so Authelia
// sign-in to Tippani does not carry over, and an Audiobookshelf account with single sign-on only needs a password there.
func TestARefusedSignInSaysWhatAnAccountThatOnlyHasSingleSignOnNeeds(t *testing.T) {
	w := Words(&Error{Kind: Unauthorised})
	for _, want := range []string{
		"did not accept the sign-in",
		"Audiobookshelf username and password",
		"only has single sign-on there needs a password set in Audiobookshelf",
		"Authelia does not change that",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("the words %q lack %q", w, want)
		}
	}
}
