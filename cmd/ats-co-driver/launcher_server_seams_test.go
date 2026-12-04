package main

// Windows/termination supervision coverage without a Windows VM.
//
// stop() runs "graceful signal -> wait up to serverStopWait -> force kill ->
// reap". The unix test (TestLauncherServerStop) proves the SIGTERM path with a
// real shell child; these tests inject the two os/exec primitives so the
// timeout+kills branch is exercised on every host, including the windows-latest
// CI lane where a POSIX shell child does not exist. Production behaviour is
// unchanged (the seams default to os.Process.Signal/os.Process.Kill).

import (
	"context"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func withProcessSeams(t *testing.T, sig func(*os.Process, os.Signal) error, kill func(*os.Process) error) {
	t.Helper()
	oldSig, oldKill := signalProcess, killProcess
	signalProcess, killProcess = sig, kill
	t.Cleanup(func() { signalProcess, killProcess = oldSig, oldKill })
}

func TestLauncherServerStopSeams(t *testing.T) {
	// Child ignores the graceful signal: stop must force-kill after the wait
	// and then reap the done channel.
	oldWait := serverStopWait
	serverStopWait = 30 * time.Millisecond
	t.Cleanup(func() { serverStopWait = oldWait })
	oldCmd := launcherServerCmd
	launcherServerCmd = func(string, []string, []string) *exec.Cmd {
		return exec.Command("sh", "-c", "trap '' TERM; sleep 30")
	}
	t.Cleanup(func() { launcherServerCmd = oldCmd })

	var signaled, killed int
	withProcessSeams(t,
		func(p *os.Process, sig os.Signal) error { signaled++; return nil },
		func(p *os.Process) error { killed++; return p.Kill() },
	)
	s := &launcherServer{home: t.TempDir(), port: 1}
	_, exit, err := s.spawn(context.Background(), "")
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	s.stop()
	if signaled != 1 {
		t.Fatalf("graceful signal calls=%d, want 1", signaled)
	}
	if killed != 1 {
		t.Fatalf("force-kill calls=%d, want 1 (child ignored the graceful signal)", killed)
	}
	select {
	case <-exit:
	case <-time.After(5 * time.Second):
		t.Fatal("child not reaped after forced kill")
	}
}

func TestLauncherServerStopSeamSignalError(t *testing.T) {
	// A failing graceful signal (Windows console-interrupt edge case) must not
	// abort supervision: the timeout/kill path still reaps the child.
	oldWait := serverStopWait
	serverStopWait = 30 * time.Millisecond
	t.Cleanup(func() { serverStopWait = oldWait })
	oldCmd := launcherServerCmd
	launcherServerCmd = func(string, []string, []string) *exec.Cmd {
		return exec.Command("sh", "-c", "trap '' TERM; sleep 30")
	}
	t.Cleanup(func() { launcherServerCmd = oldCmd })
	withProcessSeams(t,
		func(*os.Process, os.Signal) error { return os.ErrProcessDone },
		func(p *os.Process) error { return p.Kill() },
	)
	s := &launcherServer{home: t.TempDir(), port: 1}
	_, exit, err := s.spawn(context.Background(), "")
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	s.stop()
	select {
	case <-exit:
	case <-time.After(5 * time.Second):
		t.Fatal("child not reaped after signal error + forced kill")
	}
}

func TestLauncherServerStopSeamGracefulExit(t *testing.T) {
	// The child exits on its own right after the graceful signal: stop must not
	// force-kill (killProcess is wired to fail the test) and returns promptly.
	oldCmd := launcherServerCmd
	launcherServerCmd = func(string, []string, []string) *exec.Cmd {
		return exec.Command("sh", "-c", "sleep 0.05; exit 0")
	}
	t.Cleanup(func() { launcherServerCmd = oldCmd })
	withProcessSeams(t,
		func(p *os.Process, sig os.Signal) error { return nil },
		func(p *os.Process) error { t.Error("force-kill must not run when the child exits in time"); return nil },
	)
	s := &launcherServer{home: t.TempDir(), port: 1}
	_, exit, err := s.spawn(context.Background(), "")
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	time.Sleep(120 * time.Millisecond) // let the child exit before stop()
	start := time.Now()
	s.stop()
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("stop took %v", elapsed)
	}
	select {
	case <-exit:
	case <-time.After(3 * time.Second):
		t.Fatal("child not reaped")
	}
}

func TestLauncherServerStopSeamNoProcess(t *testing.T) {
	// cmd set but Process nil (start never reached): stop is a no-op.
	withProcessSeams(t,
		func(*os.Process, os.Signal) error { t.Error("signal on nil process"); return nil },
		func(*os.Process) error { t.Error("kill on nil process"); return nil },
	)
	s := &launcherServer{cmd: &exec.Cmd{}}
	s.stop()
}

// guard: keep io imported for the seam signatures used by older Go versions.
var _ io.Reader = (*os.File)(nil)
