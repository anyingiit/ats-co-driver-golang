package sys

// Windows-only supervisor/registry behaviour expressed as platform-neutral
// helpers so the *logic* is testable on every host (the unix lane runs these
// tests too). The files behind the windows build tag delegate here; the
// platformtest* prefix keeps this file out of the other P6 agents' way.
//
// Why: os.Process termination semantics differ on Windows (console interrupt
// instead of SIGTERM, no process groups, no kill(pid, 0)); a Windows VM is not
// needed to prove the orchestration (signal -> wait -> timeout -> kill) is
// correct once the OS primitives are injected. Real Windows behaviour is still
// exercised by the windows-latest CI lane.

import (
	"os"
	"strings"
	"time"
)

// windowsStopHooks are the OS primitives the Windows supervisor needs.
type windowsStopHooks struct {
	signal func(Process) error
	kill   func(Process) error
	wait   func(Process) error
}

// windowsStop sends the graceful console interrupt, waits up to timeout and
// then force-kills. It mirrors the pre-P7 windowsSupervisor.Stop body exactly;
// a nil process is a no-op (defensive, same as unix).
func windowsStop(p Process, timeout time.Duration, h windowsStopHooks) error {
	if p == nil {
		return nil
	}
	_ = h.signal(p)
	done := make(chan struct{})
	go func() { _ = h.wait(p); close(done) }()
	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		_ = h.kill(p)
		return nil
	}
}

// windowsPIDAlive mirrors the pre-P7 windows PIDAlive: a pid is alive when
// OpenProcess (os.FindProcess) succeeds and the console-interrupt signal can be
// delivered. pid <= 0 is never alive.
func windowsPIDAlive(pid int, find func(int) (*os.Process, error), signal func(*os.Process, os.Signal) error) bool {
	if pid <= 0 {
		return false
	}
	p, err := find(pid)
	return err == nil && signal(p, os.Interrupt) == nil
}

// parseRegQueryOutput extracts the "REG_SZ <value>" row from reg.exe query
// output. The value name is matched case-insensitively in the first field and
// the remainder of the row (fields 2..n) is the stored string.
func parseRegQueryOutput(stdout, value string) (string, bool) {
	for _, line := range strings.Split(stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 3 && strings.EqualFold(fields[0], value) {
			return strings.Join(fields[2:], " "), true
		}
	}
	return "", false
}
