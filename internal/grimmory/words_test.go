package grimmory

import (
	"strings"
	"testing"
)

// The owner asked why Tippani does not support Authelia, and what happens to a Grimmory account that only has single sign-on.
// The answer has to be in the words a refused sign-in shows: Tippani signs in to Grimmory with a username and password.
func TestARefusedSignInSaysWhatAnAccountThatOnlyHasSingleSignOnNeeds(t *testing.T) {
	w := Words(&Error{Kind: Unauthorised})
	for _, want := range []string{
		"did not accept the sign-in",
		"Grimmory username and password",
		"only has single sign-on in Grimmory needs a password set in Grimmory",
		"Authelia does not change that",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("the words %q lack %q", w, want)
		}
	}
}
