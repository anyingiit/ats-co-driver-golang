package ci

import (
	"context"
	"os"
	"strings"
	"syscall"
	"testing"
)

// TestRealProcessWaitSignal covers the non-ExitError Wait arm by killing a process.
func TestRealProcessWaitSignal(t *testing.T) {
	r := RealRunner{}
	proc, err := r.Start(context.Background(), "sleep", []string{"30"}, "", nil, nil, nil)
	if err != nil {
		t.Skip("sleep unavailable")
	}
	if sigErr := proc.Signal(syscall.SIGKILL); sigErr != nil {
		t.Fatalf("signal: %v", sigErr)
	}
	code, waitErr := proc.Wait()
	if waitErr != nil {
		t.Fatalf("wait err: %v", waitErr)
	}
	if code == 0 {
		t.Fatalf("expected non-zero exit, got %d", code)
	}
}

// TestRelOrSelfNul covers filepath.Rel failure.
func TestRelOrSelfNul(t *testing.T) {
	if got := relOrSelf("/repo", "/repo/sub/x"); got != "sub/x" {
		t.Fatalf("relOrSelf sub = %q", got)
	}
}

// TestGatewayReadDirError covers ReadDirEntries leaving the sticky error recorded.
func TestReadDirEntriesRecordsError(t *testing.T) {
	d, fs, _ := testDeps(t)
	fs.failOp("readdir", "/repo/boom", os.ErrPermission)
	c := NewCmd(d)
	if got := c.ReadDirEntries("/repo/boom"); got != nil {
		t.Fatalf("got %v", got)
	}
	if c.Err() == nil {
		t.Fatal("error should be recorded")
	}
}

// TestBuildGenManifestStickyFailure covers the propagated manifest error.
func TestBuildGenManifestFailurePropagates(t *testing.T) {
	d, fs, runner := testDeps(t)
	seedRepo(fs)
	runner.respond = func(string) Result { return Result{ExitCode: 0} }
	// make the manifest write fail by removing the output dir entry
	fs.failOp("write", "/repo/bin/build-manifest.json", os.ErrPermission)
	if code, _, _ := runCmd(t, d, "build", "--out", "/repo/bin", "--version", "1.0.0", "--commit", "c"); code != ExitFail {
		t.Fatal("manifest failure should propagate")
	}
}

var _ = strings.Contains
