package translate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A wrapper script that runs the engine without exec leaves it a child of the shell, holding the shell's output open.
func TestAWrapperThatDoesNotExecLeavesNothingWaitingOrRunning(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	wrapper := filepath.Join(dir, "engine.sh")
	script := fmt.Sprintf("#!/bin/sh\n%q \"$@\" &\necho $! > %q\nwait\n", os.Args[0], pidFile)
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRANSLATE_STUB", "1")
	e := New(wrapper, filepath.Join(dir, "models"), func() bool { return true })

	enginePID := func() int {
		b, _ := os.ReadFile(pidFile)
		pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		return pid
	}
	running := func(pid int) bool { // gone, or dead and only waiting to be reaped
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		return err == nil && !strings.Contains(string(b), "State:\tZ")
	}
	t.Cleanup(func() {
		if pid := enginePID(); pid > 0 && running(pid) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})

	done := make(chan error, 1)
	go func() {
		_, err := e.Translate(context.Background(), "bn", "en", "x")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the translation never returned")
	}
	pid := enginePID()
	if pid == 0 {
		t.Fatal("the wrapper never started the engine, so this proves nothing")
	}
	for end := time.Now().Add(5 * time.Second); running(pid); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the engine was left running after the translation returned")
		}
	}
}
