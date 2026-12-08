//go:build !windows

package sys

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func setSysProcAttr(cmd *exec.Cmd, hideWindow bool) {
	_ = hideWindow // POSIX has no console window to hide
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	setPdeathsig(cmd.SysProcAttr)
}

type unixSupervisor struct{ runner CommandRunner }

func newSupervisor(r CommandRunner) Supervisor { return &unixSupervisor{runner: r} }

func (s *unixSupervisor) Start(ctx context.Context, spec Spec) (Process, error) {
	p, err := s.runner.Start(ctx, spec)
	if err != nil {
		return nil, err
	}
	if err := p.Start(); err != nil {
		return nil, err
	}
	return p, nil
}

// TerminateSignal is the graceful termination signal for the host.
func TerminateSignal() os.Signal { return syscall.SIGTERM }

// SignalGroup sends sig to the child's process group (unix) so shell-spawned
// grandchildren are terminated too.
func SignalGroup(p Process, sig os.Signal) error {
	return syscall.Kill(-p.PID(), sig.(syscall.Signal))
}

// KillGroup force-kills the child process group.
func KillGroup(p Process) error { return syscall.Kill(-p.PID(), syscall.SIGKILL) }

// PIDAlive reports whether pid is a live process (unix kill(pid,0)).
func PIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

// Stop sends SIGTERM to the child process group, waits up to timeout, then
// force-kills the group (ADR-026 D-P6-02 unix semantics).
func (s *unixSupervisor) Stop(p Process, timeout time.Duration) error {
	if p == nil {
		return nil
	}
	pid := p.PID()
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		<-done
		return errors.New("sys: process did not exit after SIGTERM; killed")
	}
}

var _ = os.Interrupt
