//go:build windows

package sys

import (
	"context"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/windows"
)

// setSysProcAttr gives the child its own console process group (so the
// supervisor can deliver CTRL_BREAK to that group as a graceful stop) and hides
// its console window when asked. The flag bits come from windowsCreationFlags,
// which is platform-neutral and unit-tested on every host.
func setSysProcAttr(cmd *exec.Cmd, hide bool) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &windows.SysProcAttr{}
	}
	if hide {
		cmd.SysProcAttr.HideWindow = true
	}
	cmd.SysProcAttr.CreationFlags |= windowsCreationFlags(hide)
}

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
// OpenProcess/QueryFullProcessImageName). The branch logic lives in
// platformtest_windows.go so it is covered on every host.
func PIDAlive(pid int) bool {
	return windowsPIDAlive(pid, os.FindProcess, func(p *os.Process, sig os.Signal) error { return p.Signal(sig) })
}

// Stop sends a console interrupt, waits, then kills. The orchestration lives in
// platformtest_windows.go (windowsStop) so the timeout/kill path is covered by
// the fake-hook tests on every platform; a full Job Object implementation
// (JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE) lands in W2.
func (s *windowsSupervisor) Stop(p Process, timeout time.Duration) error {
	return windowsStop(p, timeout, windowsStopHooks{
		signal: func(p Process) error { return p.Signal(os.Interrupt) },
		kill:   func(p Process) error { return p.Kill() },
		wait:   func(p Process) error { return p.Wait() },
	})
}
