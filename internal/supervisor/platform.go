package supervisor

import (
	"errors"
	"os"
	"time"

	"ats-co-driver/internal/sys"
)

// Test seams over process identity and the environment (kept tiny so the
// supervisor stays testable without touching the real process).
var (
	osEnviron  = os.Environ
	processID  = os.Getpid
	timeNowUTC = func() time.Time { return time.Now().UTC() }
)

// lockPortable is the production single-instance OS file lock (ADR-037): the
// kernel drops it when the process dies, so a crash never leaves a stale lock
// that blocks the next start. The platform primitive lives in internal/sys.
func lockPortable(path string) (Locker, error) {
	l, err := sys.TryLockFile(path)
	if err != nil {
		if errors.Is(err, sys.ErrFileLocked) {
			return nil, ErrLocked
		}
		return nil, err
	}
	return sysFileLock{l: l}, nil
}

// sysFileLock adapts sys.FileLock to the supervisor Locker port.
type sysFileLock struct{ l sys.FileLock }

// Unlock releases the lock (idempotent).
func (f sysFileLock) Unlock() error { return f.l.Unlock() }

// writeSession persists the run record of this supervisor (best effort: it is
// diagnostic state used by the janitor and the second-launch handshake).
func (s *Supervisor) writeSession() {
	info := RunInfo{
		PID:         processID(),
		Version:     s.cfg.VersionString(),
		StartedAt:   nowString(s.startedAt),
		ServerPort:  s.cfg.ServerPort,
		SidecarPort: s.cfg.SidecarPort,
	}
	if s.control != nil {
		info.ControlPort = s.control.port()
	}
	s.mu.Lock()
	for _, role := range childOrder {
		if cr := s.children[role]; cr != nil && cr.proc != nil {
			info.Children = append(info.Children, cr.proc.PID())
		}
	}
	s.mu.Unlock()
	if err := writeRunInfo(s.cfg.Home, info); err != nil {
		s.logf("run record: %v", err)
	}
}

// Signal seams over the platform process-group primitives. They are package
// variables so the child-stop escalation is testable without signalling real
// process groups (a fake pid would otherwise address an unrelated group).
var (
	signalGroup = sys.SignalGroup
	killGroup   = sys.KillGroup
)

// shutdownTimeout is the overall shutdown budget (grace per child plus slack).
func shutdownTimeout(grace time.Duration) time.Duration {
	if grace <= 0 {
		grace = DefaultShutdownGrace
	}
	return 2*grace + time.Second
}

// crashLoopError is the terminal error of a headless run when a child
// exhausted its restart budget and no control page exists to offer Retry.
type crashLoopError struct {
	Role     string
	Restarts int
}

// Error implements error.
func (e crashLoopError) Error() string {
	return "supervisor: " + e.Role + " crash loop after " + itoa(e.Restarts) + " restarts"
}
