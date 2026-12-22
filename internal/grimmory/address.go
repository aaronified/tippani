package grimmory

import (
	"os"
	"strings"
)

// AllowPlainHTTPEnv, set to 1, lets a reader connect to a Grimmory over plain http at an address that is not on a private
// network. Off by default: a password and a token would cross the open internet in the clear. The address rules
// themselves (a bare host takes https, plain http only for this machine and private networks) are internal/abs's,
// which the server calls with this switch; they are the same for every server a reader connects.
const AllowPlainHTTPEnv = "TIPPANI_GRIMMORY_ALLOW_HTTP"

// AllowPlainHTTP reads the switch.
func AllowPlainHTTP() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(AllowPlainHTTPEnv))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
