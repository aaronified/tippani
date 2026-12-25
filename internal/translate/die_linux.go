package translate

import (
	"os/exec"
	"runtime"
	"syscall"
)

// dieWithServer has the kernel kill the engine when this process ends, however it ends. The caller starts cmd and
// waits for it on this goroutine, then calls release.
//
// It also starts cmd in a process group of its own and has a cancel kill the group, so that a wrapper script which
// runs the engine as a child, without exec, does not leave it running (W-318).
func dieWithServer(cmd *exec.Cmd) (release func()) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL, Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	// The kernel sends the signal when the THREAD that started the child ends, so the goroutine keeps its own until then.
	runtime.LockOSThread()
	return runtime.UnlockOSThread
}
