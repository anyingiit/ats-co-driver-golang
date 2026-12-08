package sys

// Process-start flag coverage: the HideWindow -> CreateProcess flags mapping is
// computed by the platform-neutral windowsCreationFlags, so it is proven on
// every host. The OS-specific SysProcAttr assertions live in
// platformtest_proc_unix_test.go (!windows) and platformtest_proc_win_test.go
// (windows), both selected by an explicit build tag so no host lane skips them.

import (
	"context"
	"os"
	"testing"
)

func TestWindowsCreationFlags(t *testing.T) {
	group := uint32(0x00000200) // CREATE_NEW_PROCESS_GROUP
	noWindow := uint32(0x08000000)
	if got := windowsCreationFlags(false); got != group {
		t.Fatalf("visible child flags = %#x, want %#x (new process group only)", got, group)
	}
	if got := windowsCreationFlags(true); got != group|noWindow {
		t.Fatalf("hidden child flags = %#x, want %#x", got, group|noWindow)
	}
	// The hidden flag is a strict superset: falling back to hide=false must only
	// drop CREATE_NO_WINDOW and keep the process group.
	if windowsCreationFlags(true)&^windowsCreationFlags(false) != noWindow {
		t.Fatal("hiding must add exactly CREATE_NO_WINDOW")
	}
	if winCreateNewProcessGroup != group || winCreateNoWindow != noWindow {
		t.Fatal("flag constants drifted from the Windows SDK values")
	}
}

// TestExecRunnerWiresStdin proves Spec.Stdin reaches the exec.Cmd: the child
// reads its standard input from the lifeline pipe.
func TestExecRunnerWiresStdin(t *testing.T) {
	r := execRunner{}
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	defer pw.Close()
	proc, err := r.Start(context.Background(), Spec{Name: "true", Stdin: pr, HideWindow: true})
	if err != nil {
		t.Fatal(err)
	}
	p := proc.(*execProcess)
	if p.cmd.Stdin != pr {
		t.Fatal("Spec.Stdin was not wired to cmd.Stdin")
	}
	if p.cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr must be set by Start")
	}
	_ = pw.Close()
}
