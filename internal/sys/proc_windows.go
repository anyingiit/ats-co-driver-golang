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

// TerminateSignal is the graceful termination signal for the host (W2 Job
// Object/console-ctrl integration refines this).
func TerminateSignal() os.Signal { return os.Interrupt }

// SignalGroup sends sig to the child (single-process semantics until the W2
// Job Object implementation).
func SignalGroup(p Process, sig os.Signal) error { return p.Signal(sig) }

// KillGroup force-kills the child.
func KillGroup(p Process) error { return p.Kill() }

// PIDAlive reports whether pid is a live process (W2 refines with
// OpenProcess/QueryFullProcessImageName).
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(os.Interrupt) == nil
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
