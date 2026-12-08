//go:build !windows

package sys

// Unix SysProcAttr assertions: the child must join its own process group and
// the platform parent-death helper must be a no-op off Linux (the Linux-only
// Pdeathsig assertion lives in platformtest_proc_linux_test.go because the
// syscall.SysProcAttr field itself only exists on Linux).

import (
	"os/exec"
	"runtime"
	"syscall"
	"testing"
)

// runtimeGOOSIsLinux lets the shared unix test file skip the Linux-only
// Pdeathsig assertion without a second build-tag split.
func runtimeGOOSIsLinux() bool { return runtime.GOOS == "linux" }

func TestSetSysProcAttrUnix(t *testing.T) {
	for _, hide := range []bool{false, true} {
		cmd := exec.Command("true")
		setSysProcAttr(cmd, hide)
		if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid {
			t.Fatalf("unix Setpgid not set (hide=%v): %+v", hide, cmd.SysProcAttr)
		}
	}
	// hide is a Windows-only hint: accepting it must not disturb the POSIX attrs.
	cmd := exec.Command("true")
	setSysProcAttr(cmd, true)
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid {
		t.Fatalf("unix Setpgid not set with hide: %+v", cmd.SysProcAttr)
	}
	// An existing SysProcAttr must be reused, not replaced.
	cmd2 := exec.Command("true")
	cmd2.SysProcAttr = &syscall.SysProcAttr{}
	setSysProcAttr(cmd2, true)
	if !cmd2.SysProcAttr.Setpgid {
		t.Fatal("pre-set SysProcAttr must be completed")
	}
}

// TestSetPdeathsigOffLinux proves the non-Linux parent-death helper is a safe
// no-op: it must leave the attribute untouched and never panic.
func TestSetPdeathsigOffLinux(t *testing.T) {
	if runtimeGOOSIsLinux() {
		t.Skip("linux uses the real Pdeathsig implementation")
	}
	attr := &syscall.SysProcAttr{}
	setPdeathsig(attr)
	if attr.Setpgid {
		t.Fatal("setPdeathsig must not touch unrelated fields")
	}
}

// TestExecRunnerWiresUnixProcAttr proves Start applied the unix process-group
// attributes.
func TestExecRunnerWiresUnixProcAttr(t *testing.T) {
	r := execRunner{}
	proc, err := r.Start(nil, Spec{Name: "true"})
	if err != nil {
		t.Fatal(err)
	}
	p := proc.(*execProcess)
	if p.cmd.SysProcAttr == nil || !p.cmd.SysProcAttr.Setpgid {
		t.Fatal("unix child must get its own process group")
	}
}
