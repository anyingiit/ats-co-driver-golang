package sys

// Platform-neutral decision logic for the exclusive OS file lock (single
// instance guard). The unix/windows files behind build tags only supply the OS
// primitives as hooks; the tests inject fakes so the locking decisions (open
// error, busy -> ErrFileLocked, lock error, idempotent unlock, close error) are
// proven on every host without needing a second real process. The real
// two-file-descriptor flock path is still exercised by lock_test.go on unix
// hosts.
//
// Naming note: the platformtest* prefix keeps this file distinct from the
// platform implementations and documents that its body is host-independent.

import "errors"

// lockHandle is one open lock file. The platform backend owns the concrete type
// (unix: the *os.File, windows: the file plus its OVERLAPPED).
type lockHandle interface {
	Close() error
}

// lockHooks are the OS primitives behind TryLockFile.
type lockHooks struct {
	// open creates the file (0600) and its parent directories and opens it
	// read-write; it does not lock the file.
	open func(path string) (lockHandle, error)
	// lock takes a non-blocking exclusive lock; it returns errLockBusy when
	// another live owner holds it.
	lock func(h lockHandle) error
	// unlock releases the OS lock; it does not close the handle.
	unlock func(h lockHandle) error
}

// errLockBusy is the internal sentinel for "another live owner holds the lock";
// only tryLockFile knows it, callers see ErrFileLocked.
var errLockBusy = errors.New("sys: lock busy")

// tryLockFile is the platform-neutral TryLockFile decision logic shared by the
// unix and windows implementations.
func tryLockFile(path string, hooks lockHooks) (FileLock, error) {
	if path == "" {
		return nil, errEmptyLockPath
	}
	h, err := hooks.open(path)
	if err != nil {
		return nil, err
	}
	if err := hooks.lock(h); err != nil {
		_ = h.Close()
		if errors.Is(err, errLockBusy) {
			return nil, ErrFileLocked
		}
		return nil, err
	}
	return &fileLock{path: path, h: h, unlock: hooks.unlock}, nil
}

// releaseLock releases the OS lock and then closes the handle; the lock error
// wins because a failed unlock leaves the OS lock state unknown.
func releaseLock(h lockHandle, unlock func(lockHandle) error) error {
	lerr := unlock(h)
	cerr := h.Close()
	if lerr != nil {
		return lerr
	}
	return cerr
}
