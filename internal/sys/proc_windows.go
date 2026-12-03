//go:build windows

package sys

import (
	"context"
	"os"
	"os/exec"
	"time"
)

func setSysProcAttr(*exec.Cmd) {}

type windowsSupervisor struct{ runner CommandRunner }

func newSupervisor(r CommandRunner) Supervisor { return &windowsSupervisor{runner: r} }

func (s *windowsSupervisor) Start(ctx context.Context, spec Spec) (Process, error) {
	p, err := s.runner.Start(ctx, spec)
	if err != nil {
		return nil, err
	}
	if err := p.Start(); err != nil {
		return nil, err
	}
	return p, nil
}

// Stop sends a console interrupt, waits, then kills. A full Job Object
// implementation (JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE) lands in W2.
func (s *windowsSupervisor) Stop(p Process, timeout time.Duration) error {
	if p == nil {
		return nil
	}
	_ = p.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() { _ = p.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		_ = p.Kill()
		return nil
	}
}
