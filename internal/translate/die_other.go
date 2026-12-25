//go:build !linux

package translate

import "os/exec"

// dieWithServer does nothing here: only Linux has a parent-death signal. A server that is stopped still cancels the
// request, which kills the engine; one killed outright leaves it running.
func dieWithServer(*exec.Cmd) (release func()) { return func() {} }
