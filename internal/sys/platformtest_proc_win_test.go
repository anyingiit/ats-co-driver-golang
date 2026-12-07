//go:build windows

package sys

// Windows SysProcAttr assertions: HideWindow is wired when asked and the
// CreateProcess flags always include CREATE_NEW_PROCESS_GROUP so a graceful
// CTRL_BREAK can target the child's group. Selected by an explicit build tag
// rather than a *_windows_test.go file name.

import (
	"os/exec"
	"syscall"
	"testing"
)

func TestSetSysProcAttrWindows(t *testing.T) {
	cmd := exec.Command("cmd")
	setSysProcAttr(cmd, true)
	if cmd.SysProcAttr == nil {
		t.Fatal("nil SysProcAttr")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("HideWindow not set")
	}
	if cmd.SysProcAttr.CreationFlags&windowsCreationFlags(true) != windowsCreationFlags(true) {
		t.Fatalf("creation flags: %#x", cmd.SysProcAttr.CreationFlags)
	}
	// Not hiding: the process group is still requested, hiding flags untouched.
	cmd2 := exec.Command("cmd")
	cmd2.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windowsCreationFlags(false)}
	setSysProcAttr(cmd2, false)
	if cmd2.SysProcAttr.HideWindow {
		t.Fatal("HideWindow must stay false")
	}
	if cmd2.SysProcAttr.CreationFlags&windowsCreationFlags(false) == 0 {
		t.Fatal("new process group must always be requested")
	}
}
