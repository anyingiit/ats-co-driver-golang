//go:build linux

package sys

// Linux-only parent-death signal assertion: setPdeathsig must request SIGTERM
// so an orphaned child dies even when the supervisor is kill -9'd (the PR_SET_
// PDEATHSIG backstop behind the stdin lifeline).

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestSetPdeathsigLinux(t *testing.T) {
	attr := &syscall.SysProcAttr{}
	setPdeathsig(attr)
	if attr.Pdeathsig != syscall.SIGTERM {
		t.Fatalf("Pdeathsig = %v, want SIGTERM", attr.Pdeathsig)
	}
	// setSysProcAttr must install it on the child attributes.
	cmd := exec.Command("true")
	setSysProcAttr(cmd, false)
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.Pdeathsig != syscall.SIGTERM {
		t.Fatalf("setSysProcAttr did not request Pdeathsig: %+v", cmd.SysProcAttr)
	}
}
