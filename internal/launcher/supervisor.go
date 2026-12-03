package launcher

import (
	"context"
	"errors"
	"time"

	"ats-co-driver/internal/sys"
)

// ProcessSupervisor is the P6 v2 supervisor port used for the server child
// (ADR-026 D-P6-02): unix process group + SIGTERM, Windows Job Object in W2.
type ProcessSupervisor = sys.Supervisor

// NewProcessSupervisor returns the platform supervisor for the host system.
func NewProcessSupervisor(s *sys.System) ProcessSupervisor { return s.Ports().Supervisor }

// ServerSupervisor owns one server child's lifecycle plus its loopback port.
type ServerSupervisor struct {
	system *sys.System
	super  sys.Supervisor
}

// NewServerSupervisor wires the host supervisor and network port.
func NewServerSupervisor(s *sys.System) *ServerSupervisor {
	return &ServerSupervisor{system: s, super: s.Ports().Supervisor}
}

// Start implements sys.Supervisor so the launcher can be injected with fakes.
func (s *ServerSupervisor) Start(ctx context.Context, spec sys.Spec) (sys.Process, error) {
	return s.StartServer(ctx, spec)
}

// Stop implements sys.Supervisor (graceful termination with the given timeout).
func (s *ServerSupervisor) Stop(p sys.Process, timeout time.Duration) error {
	return s.StopServer(p, timeout)
}

// StartServer starts the server child with stdout/stderr wired by spec.
func (s *ServerSupervisor) StartServer(ctx context.Context, spec sys.Spec) (sys.Process, error) {
	if s == nil || s.super == nil {
		return nil, errors.New("launcher: no process supervisor")
	}
	return s.super.Start(ctx, spec)
}

// StopServer gracefully terminates the child and waits up to timeout.
func (s *ServerSupervisor) StopServer(p sys.Process, timeout time.Duration) error {
	if s == nil || s.super == nil {
		return errors.New("launcher: no process supervisor")
	}
	if timeout <= 0 {
		timeout = handoffTermTimeout
	}
	return s.super.Stop(p, timeout)
}

// WaitPortRelease waits until the loopback port can be bound again (server
// exited and released it), or returns ErrPortBusy after timeout.
func (s *ServerSupervisor) WaitPortRelease(port int, timeout time.Duration) error {
	if s == nil || s.system == nil {
		return errors.New("launcher: no system")
	}
	deadline := time.Now().Add(timeout)
	for {
		ln, err := s.system.Ports().Network.ListenLoopback(port)
		if err == nil {
			_ = ln.Close()
			return nil
		}
		if time.Now().After(deadline) {
			return ErrPortBusy
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ErrPortBusy reports the loopback port still being held.
var ErrPortBusy = errors.New("launcher: server port still busy")

// handoffTermTimeout is the P5-frozen graceful termination budget.
const handoffTermTimeout = 5 * time.Second
