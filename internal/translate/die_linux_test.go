package translate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestServerToBeKilled is not a test of its own: it stands in for the server in the test below, in a process of its
// own, and asks for a translation the stub takes a minute over.
func TestServerToBeKilled(t *testing.T) {
	command := os.Getenv("TRANSLATE_PARENT_ENGINE")
	if command == "" {
		t.Skip("only run by TestAKilledServerTakesItsEngineWithIt")
	}
	t.Setenv("TRANSLATE_STUB", "1")
	t.Setenv("STUB_DELAY", "60s")
	e := New(command, t.TempDir(), func() bool { return true })
	_, _ = e.Translate(context.Background(), "bn", "en", "x")
}

func TestAKilledServerTakesItsEngineWithIt(t *testing.T) {
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	engine := filepath.Join(dir, "engine.sh")
	// exec keeps the shell's pid, so the pid written is the engine's own
	script := fmt.Sprintf("#!/bin/sh\necho $$ > %q\nexec %q \"$@\"\n", pidFile, os.Args[0])
	if err := os.WriteFile(engine, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	server := exec.Command(os.Args[0], "-test.run=^TestServerToBeKilled$")
	server.Env = append(os.Environ(), "TRANSLATE_PARENT_ENGINE="+engine, "TMPDIR="+dir)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Process.Kill() }()

	pid := 0
	for end := time.Now().Add(20 * time.Second); pid == 0; time.Sleep(20 * time.Millisecond) {
		b, _ := os.ReadFile(pidFile)
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		if time.Now().After(end) {
			t.Fatal("the engine never started")
		}
	}
	// gone, or dead and only waiting to be reaped
	running := func() bool {
		b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		return err == nil && !strings.Contains(string(b), "State:\tZ")
	}
	if !running() {
		t.Fatal("the engine was not running before the server was killed, so this proves nothing")
	}
	if err := server.Process.Kill(); err != nil { // SIGKILL: nothing in the server gets to clean up
		t.Fatal(err)
	}
	_ = server.Wait()
	for end := time.Now().Add(5 * time.Second); running(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatal("the engine outlived the server that started it")
		}
	}
}
