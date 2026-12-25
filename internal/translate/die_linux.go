package translate

import (
	"os/exec"
	"runtime"
	"syscall"
)

// dieWithServer has the kernel kill the engine when this process ends, however it ends. The caller starts cmd and
// waits for it on this goroutine, then calls release.
func dieWithServer(cmd *exec.Cmd) (release func()) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	// The kernel sends the signal when the THREAD that started the child ends, so the goroutine keeps its own until then.
	runtime.LockOSThread()
	return runtime.UnlockOSThread
}
