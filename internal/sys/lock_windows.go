//go:build windows

package sys

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// windowsLockHandle is one open lock file plus the OVERLAPPED structure that
// LockFileEx/UnlockFileEx address the locked byte range with.
type windowsLockHandle struct {
	f  *os.File
	ov windows.Overlapped
}

// Close implements lockHandle.
func (h *windowsLockHandle) Close() error { return h.f.Close() }

// platformLockHooks returns the LockFileEx primitives behind TryLockFile.
func platformLockHooks() lockHooks {
	return lockHooks{open: openLockFile, lock: lockFileExclusive, unlock: unlockFileEx}
}

// openLockFile creates the lock file (0600) and its parent directories and
// opens it read-write without locking it.
func openLockFile(path string) (lockHandle, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	return &windowsLockHandle{f: f}, nil
}

// lockFileExclusive takes a non-blocking exclusive lock on byte zero;
// ERROR_LOCK_VIOLATION is reported as errLockBusy so tryLockFile can map it to
// ErrFileLocked.
func lockFileExclusive(h lockHandle) error {
	wh := h.(*windowsLockHandle)
	err := windows.LockFileEx(
		windows.Handle(wh.f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, &wh.ov,
	)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return errLockBusy
	}
	return err
}

// unlockFileEx releases the locked byte range; releaseLock closes the handle
// afterwards.
func unlockFileEx(h lockHandle) error {
	wh := h.(*windowsLockHandle)
	return windows.UnlockFileEx(windows.Handle(wh.f.Fd()), 0, 1, 0, &wh.ov)
}
