//go:build !windows

package sys

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// unixLockHandle is one open lock file. flock(2) locks belong to the open file
// description, so this handle owns the lock until it is unlocked and closed.
type unixLockHandle struct{ f *os.File }

// Close implements lockHandle.
func (h unixLockHandle) Close() error { return h.f.Close() }

// platformLockHooks returns the flock(2) primitives behind TryLockFile.
func platformLockHooks() lockHooks {
	return lockHooks{open: openLockFile, lock: flockExclusive, unlock: flockUnlock}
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
	return unixLockHandle{f: f}, nil
}

// flockExclusive takes a non-blocking exclusive flock; EWOULDBLOCK/EAGAIN is
// reported as errLockBusy so tryLockFile can map it to ErrFileLocked.
func flockExclusive(h lockHandle) error {
	f := h.(unixLockHandle).f
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return errLockBusy
		}
		return err
	}
	return nil
}

// flockUnlock releases the flock; releaseLock closes the handle afterwards.
func flockUnlock(h lockHandle) error {
	f := h.(unixLockHandle).f
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
