// WHAT THIS FILE KNOWS, declared because a test here may not know the code: the address rules are pure functions and
// the function is the observable unit, so they are called directly.
package abs_test

import (
	"errors"
	"testing"

	"tippani/internal/abs"
)

func TestAnAddressIsNormalisedToItsOrigin(t *testing.T) {
	for in, want := range map[string]string{
		"abs.example.org":             "https://abs.example.org",
		"https://abs.example.org/":    "https://abs.example.org",
		"192.168.1.20:13378":          "https://192.168.1.20:13378",
		"http://192.168.1.20:13378/":  "http://192.168.1.20:13378",
		"https://example.org/abs/api": "https://example.org/abs",
		"  https://example.org/abs/ ": "https://example.org/abs",
	} {
		got, err := abs.NormaliseAddress(in)
		if err != nil || got != want {
			t.Errorf("%q -> %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "   ", "ftp://example.org", "https://", "https://user:pw@example.org", "https://example.org/?x=1"} {
		if _, err := abs.NormaliseAddress(bad); !errors.Is(err, abs.ErrBadAddress) {
			t.Errorf("%q should be refused as an address, got %v", bad, err)
		}
	}
}

func TestPlainHTTPIsAcceptedOnlyOnAPrivateNetworkUnlessTheSwitchSaysOtherwise(t *testing.T) {
	for _, ok := range []string{"http://192.168.1.20:13378", "http://10.0.0.5", "http://127.0.0.1:1234", "http://localhost:80",
		"http://abs.local", "http://nas.lan:13378", "http://172.20.0.2", "http://100.100.1.2", "https://example.org"} {
		if _, err := abs.CheckAddress(ok, false); err != nil {
			t.Errorf("%s should be accepted: %v", ok, err)
		}
	}
	for _, bad := range []string{"http://example.org", "http://8.8.8.8:13378", "http://172.32.0.1"} {
		if _, err := abs.CheckAddress(bad, false); !errors.Is(err, abs.ErrCleartext) {
			t.Errorf("%s should be refused as plain http, got %v", bad, err)
		}
		if _, err := abs.CheckAddress(bad, true); err != nil {
			t.Errorf("%s with the switch on should be accepted: %v", bad, err)
		}
	}
}
