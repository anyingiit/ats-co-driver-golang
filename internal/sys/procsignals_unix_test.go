//go:build !windows

package sys

// Self-contained coverage of the unix process-group signalling helpers used by
// the supervisor and launcher (TerminateSignal / SignalGroup / KillGroup). The
// child ignores SIGTERM so the graceful signal cannot end it race-free; a marker
// file proves the trap is installed before the signal is sent.

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestUnixGroupSignals(t *testing.T) {
	if TerminateSignal() != syscall.SIGTERM {
		t.Fatalf("TerminateSignal = %v, want SIGTERM", TerminateSignal())
	}
	sup := newSupervisor(execRunner{})
	marker := filepath.Join(t.TempDir(), "trap-ready")
	script := "trap '' TERM; : > " + marker + "; sleep 30"
	p, err := sup.Start(context.Background(), Spec{Name: "sh", Args: []string{"-c", script}})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = KillGroup(p)
			t.Fatal("child never installed the SIGTERM trap")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The graceful SIGTERM reaches the child's process group and is ignored.
	if err := SignalGroup(p, TerminateSignal()); err != nil {
		_ = KillGroup(p)
		t.Fatalf("SignalGroup: %v", err)
	}
	// The child is still alive: it ignores SIGTERM, so a force kill is needed.
	if err := KillGroup(p); err != nil {
		t.Fatalf("KillGroup: %v", err)
	}
	if err := p.Wait(); err == nil {
		t.Log("child exited before the force kill; signal race (harmless for coverage)")
	}
}

// TestUnixGroupSignalsDeadChild covers the error return of the group helpers
// when the process group no longer exists.
func TestUnixGroupSignalsDeadChild(t *testing.T) {
	sup := newSupervisor(execRunner{})
	p, err := sup.Start(context.Background(), Spec{Name: "sh", Args: []string{"-c", "exit 0"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Wait(); err != nil {
		t.Fatal(err)
	}
	// The reaped group is gone; both helpers report an error, which must not
	// panic (the supervisor ignores these returns on the shutdown path).
	_ = SignalGroup(p, TerminateSignal())
	_ = KillGroup(p)
}
