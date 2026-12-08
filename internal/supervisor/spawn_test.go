package supervisor

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

func TestExecSpawnerStartAndReady(t *testing.T) {
	// The helper process prints the ready marker, then waits for stdin EOF.
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	ctx := context.Background()
	child, err := spawner.Start(ctx, ChildSpec{
		Role:        roleSidecar,
		Name:        os.Args[0],
		Args:        helperArgs("ready"),
		Env:         append(os.Environ(), "GO_WANT_HELPER=1"),
		ReadyMarker: "plugin-sidecar listening",
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	select {
	case <-child.Ready():
	case <-time.After(10 * time.Second):
		t.Fatal("helper did not report ready")
	}
	if child.PID() <= 0 {
		t.Fatalf("pid %d", child.PID())
	}
	if err := child.Stop(5 * time.Second); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestExecSpawnerStopForceKills(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	child, err := spawner.Start(context.Background(), ChildSpec{
		Role: roleSidecar,
		Name: os.Args[0],
		Args: helperArgs("ready-ignore-term"),
		Env:  append(os.Environ(), "GO_WANT_HELPER=1"),
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := child.Stop(50 * time.Millisecond); err != nil {
		t.Fatalf("force stop: %v", err)
	}
}

func TestExecSpawnerStopAlreadyExited(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	child, err := spawner.Start(context.Background(), ChildSpec{
		Role: roleServer,
		Name: os.Args[0],
		Args: helperArgs("exit-fast"),
		Env:  append(os.Environ(), "GO_WANT_HELPER=1"),
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	_ = child.Wait()
	if err := child.Stop(time.Second); err != nil {
		t.Fatalf("stop after exit: %v", err)
	}
}

func TestExecSpawnerMissingBinary(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	if _, err := spawner.Start(context.Background(), ChildSpec{
		Role: roleServer,
		Name: filepath.Join(t.TempDir(), "does-not-exist"),
	}); err == nil {
		t.Fatal("missing binary must error")
	}
}

func TestExecSpawnerLifelineEOFStopsChild(t *testing.T) {
	// The helper exits 0 on stdin EOF: closing the supervisor side (by killing
	// it) must end the child. Here the test drives the same path explicitly.
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	child, err := spawner.Start(context.Background(), ChildSpec{
		Role: roleServer,
		Name: os.Args[0],
		Args: helperArgs("lifeline"),
		Env:  append(os.Environ(), "GO_WANT_HELPER=1"),
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()
	// Closing the lifeline write end (what the supervisor does when it stops)
	// makes the helper exit.
	_ = child.(*execChild).lifeline.Close()
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("lifeline exit: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("child ignored the lifeline EOF")
	}
}

func TestExecSpawnerChildEnvironment(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	// The helper prints its CODRIVER_LIFELINE value and exits.
	var buf syncBuffer
	spawner.Stdout = &buf
	child, err := spawner.Start(context.Background(), ChildSpec{
		Role:        roleSidecar,
		Name:        os.Args[0],
		Args:        helperArgs("print-lifeline"),
		Env:         append(os.Environ(), "GO_WANT_HELPER=1"),
		ReadyMarker: "CODRIVER_LIFELINE=1",
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	select {
	case <-child.Ready():
	case <-time.After(10 * time.Second):
		t.Fatalf("lifeline env missing; output=%q", buf.String())
	}
	_ = child.Wait()
}

func TestExecChildPumpEOFWithoutMarker(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	t.Cleanup(func() { _ = spawner.Close() })
	// No ready marker: the pump must close ready at EOF/exit so the handshake
	// completes and the caller observes the crash via Wait.
	child, err := spawner.Start(context.Background(), ChildSpec{
		Role:        roleServer,
		Name:        os.Args[0],
		Args:        helperArgs("exit-fast"),
		Env:         append(os.Environ(), "GO_WANT_HELPER=1"),
		ReadyMarker: "never-printed",
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	select {
	case <-child.Ready():
	case <-time.After(10 * time.Second):
		t.Fatal("ready must close at exit")
	}
	_ = child.Wait()
}

func TestExecSpawnerJobLifecycle(t *testing.T) {
	spawner := NewExecSpawner(io.Discard, io.Discard)
	job, err := spawner.killOnCloseJob()
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if job == nil {
		t.Fatal("job must never be nil")
	}
	again, err := spawner.killOnCloseJob()
	if err != nil || again != job {
		t.Fatal("job must be created once")
	}
	if err := spawner.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := spawner.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}

func TestExecSpawnerForTests(t *testing.T) {
	s := execSpawnerForTests(io.Discard)
	if s == nil || s.System == nil {
		t.Fatal("test spawner must carry a system")
	}
}

func TestLocateSidecarWithStatSeam(t *testing.T) {
	// The stat seam covers the "exists but unreadable" branch deterministically.
	calls := 0
	stat := func(string) (os.FileInfo, error) {
		calls++
		return nil, errors.New("stat failed")
	}
	if _, err := locateSidecar("/prog", "darwin", stat); err == nil {
		t.Fatal("stat errors must be reported as not found")
	}
	// 3 candidate names x 2 layout dirs (program dir and its bin/).
	if calls != 6 {
		t.Fatalf("stat calls %d", calls)
	}
}

func TestDefaultSidecarIPC(t *testing.T) {
	home := t.TempDir()
	got := defaultSidecarIPC(home)
	if got == "" {
		t.Fatal("ipc endpoint must not be empty")
	}
	if goosForBinary() != "windows" && !strings.HasPrefix(got, "unix:") {
		t.Fatalf("unix ipc %q", got)
	}
	if !strings.Contains(got, filepath.Base(home)) && goosForBinary() != "windows" {
		t.Fatalf("ipc must live under the home dir: %q", got)
	}
}

func TestLifelineEnvName(t *testing.T) {
	if lifelineEnv != sys.LifelineEnv {
		t.Fatalf("lifeline env drift: %q vs %q", lifelineEnv, sys.LifelineEnv)
	}
}

// helperArgs returns the argv of the helper process.
func helperArgs(mode string) []string {
	return []string{"-test.run=TestHelperProcess", "--", mode}
}

// TestHelperProcess is the re-executed helper used by the spawner tests. It only
// runs when GO_WANT_HELPER=1 is set (the standard Go test-binary helper idiom).
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER") != "1" {
		return
	}
	args := os.Args
	mode := ""
	for i, a := range args {
		if a == "--" && i+1 < len(args) {
			mode = args[i+1]
		}
	}
	switch mode {
	case "ready":
		_, _ = os.Stdout.WriteString("plugin-sidecar listening unix:/tmp/x\n")
		waitStdinEOF()
	case "ready-ignore-term":
		ignoreTerm()
		_, _ = os.Stdout.WriteString("plugin-sidecar listening\n")
		for {
			time.Sleep(time.Second)
		}
	case "print-lifeline":
		_, _ = os.Stdout.WriteString("CODRIVER_LIFELINE=" + os.Getenv(sys.LifelineEnv) + "\n")
	case "lifeline":
		waitStdinEOF()
	case "exit-fast":
		os.Exit(3)
	}
	os.Exit(0)
}
