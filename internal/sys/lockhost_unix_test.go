//go:build !windows

package sys

// Host-real coverage of the unix flock backend: the error branches that the
// hook-injected decision tests cannot reach (a path that cannot be opened as a
// lock file, and a flock syscall that fails for a reason other than "busy").

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestOpenLockFileError covers openLockFile's OpenFile failure branch: the
// parent directory exists but the lock path is itself a directory.
func TestOpenLockFileError(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "is-a-directory")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	h, err := openLockFile(target)
	if err == nil {
		_ = h.Close()
		t.Fatal("opening a directory as a lock file must fail")
	}
}

// TestFlockExclusiveGenericError covers the non-EWOULDBLOCK error branch: an
// invalid file descriptor must surface as a plain error, not as errLockBusy
// (otherwise a broken handle would look like "another instance is running").
func TestFlockExclusiveGenericError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "closed.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err = flockExclusive(unixLockHandle{f: f})
	if err == nil {
		t.Fatal("flock on a closed descriptor must fail")
	}
	if errors.Is(err, errLockBusy) {
		t.Fatalf("invalid descriptor must not map to errLockBusy: %v", err)
	}
}

// TestTryLockFileOpenFileFailure covers the OpenFile branch through the real
// TryLockFile entry point.
func TestTryLockFileOpenFileFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dir-lock")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := TryLockFile(target); err == nil {
		t.Fatal("lock on a directory must fail")
	}
}

// TestUnixLockHandleClose covers the handle's Close.
func TestUnixLockHandleClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := (unixLockHandle{f: f}).Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}
