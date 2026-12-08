package sys

import (
	"errors"
	"sync"
)

// ErrFileLocked reports that another live process holds the OS file lock.
var ErrFileLocked = errors.New("sys: file lock is held by another process")

// errEmptyLockPath reports a TryLockFile call without a lock file path; it is a
// caller bug rather than a platform limitation, so it is not ErrUnsupported.
var errEmptyLockPath = errors.New("sys: lock file path is empty")

// FileLock is a held exclusive OS file lock. The lock is owned by the OS (flock
// on unix, LockFileEx on windows), so a crashed owner releases it automatically;
// there is no stale pid file to clean up.
type FileLock interface {
	// Path is the lock file path passed to TryLockFile.
	Path() string
	// Unlock releases the lock and closes the file. It is idempotent: every
	// call after the first returns nil.
	Unlock() error
}

// TryLockFile takes a non-blocking exclusive lock on path, creating the file
// (0600) and its parent directories when missing. It returns ErrFileLocked when
// another live owner holds the lock, so a second `ats-co-driver` start can hand
// off to the running instance instead of duplicating it.
func TryLockFile(path string) (FileLock, error) {
	return tryLockFile(path, platformLockHooks())
}

// fileLock is the held lock returned by TryLockFile. Unlock is idempotent (the
// second call returns nil) because the supervisor may release the lock on both
// the graceful and the deferred shutdown path.
type fileLock struct {
	path   string
	h      lockHandle
	unlock func(lockHandle) error
	mu     sync.Mutex
	closed bool
}

// Path implements FileLock.
func (f *fileLock) Path() string { return f.path }

// Unlock implements FileLock.
func (f *fileLock) Unlock() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return nil
	}
	f.closed = true
	return releaseLock(f.h, f.unlock)
}
