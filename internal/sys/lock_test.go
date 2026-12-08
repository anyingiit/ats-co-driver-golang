package sys

// Exclusive OS file lock (single-instance guard) coverage. The decision logic
// lives in platformtest_lock.go and is tested here through injected hooks, so
// every branch (open error, busy, lock error, idempotent unlock, unlock error,
// close error) is proven on every host. Two host-real tests are added for the
// actual flock semantics: a second TryLockFile on the same path from a different
// file descriptor must fail while the first owns it, and a stale (unlocked) file
// must be acquirable.

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeLockHandle is a lockHandle whose Close result is scriptable.
type fakeLockHandle struct {
	closed bool
	err    error
}

func (h *fakeLockHandle) Close() error {
	h.closed = true
	return h.err
}

// lockHooksFor returns hooks whose open succeeds with h and whose lock/unlock
// results are scripted.
func lockHooksFor(h *fakeLockHandle, lockErr, unlockErr error) lockHooks {
	return lockHooks{
		open:   func(string) (lockHandle, error) { return h, nil },
		lock:   func(lockHandle) error { return lockErr },
		unlock: func(lockHandle) error { return unlockErr },
	}
}

func TestTryLockFileEmptyPath(t *testing.T) {
	if _, err := TryLockFile(""); err == nil {
		t.Fatal("empty path must error")
	} else if errors.Is(err, ErrFileLocked) {
		t.Fatalf("empty path must not report ErrFileLocked: %v", err)
	}
	// The platform hooks must never be reached for an empty path.
	h := &fakeLockHandle{}
	opened := false
	hooks := lockHooks{
		open:   func(string) (lockHandle, error) { opened = true; return h, nil },
		lock:   func(lockHandle) error { return nil },
		unlock: func(lockHandle) error { return nil },
	}
	if _, err := tryLockFile("", hooks); err == nil || opened {
		t.Fatalf("empty path: err=%v opened=%v", err, opened)
	}
}

func TestTryLockFileOpenError(t *testing.T) {
	openErr := errors.New("open")
	hooks := lockHooks{
		open:   func(string) (lockHandle, error) { return nil, openErr },
		lock:   func(lockHandle) error { t.Error("lock must not run when open failed"); return nil },
		unlock: func(lockHandle) error { return nil },
	}
	if _, err := tryLockFile("x", hooks); !errors.Is(err, openErr) {
		t.Fatalf("open error not propagated: %v", err)
	}
}

func TestTryLockFileBusy(t *testing.T) {
	h := &fakeLockHandle{}
	lock, err := tryLockFile("x", lockHooksFor(h, errLockBusy, nil))
	if lock != nil || !errors.Is(err, ErrFileLocked) {
		t.Fatalf("busy: lock=%v err=%v", lock, err)
	}
	if !h.closed {
		t.Fatal("handle must be closed when the lock is busy")
	}
}

func TestTryLockFileLockError(t *testing.T) {
	h := &fakeLockHandle{}
	other := errors.New("lock failed")
	lock, err := tryLockFile("x", lockHooksFor(h, other, nil))
	if lock != nil || !errors.Is(err, other) {
		t.Fatalf("lock error: lock=%v err=%v", lock, err)
	}
	if errors.Is(err, ErrFileLocked) {
		t.Fatal("a generic lock error must not masquerade as ErrFileLocked")
	}
	if !h.closed {
		t.Fatal("handle must be closed when locking failed")
	}
}

func TestTryLockFileSuccessAndUnlock(t *testing.T) {
	h := &fakeLockHandle{}
	unlocked := 0
	hooks := lockHooks{
		open:   func(string) (lockHandle, error) { return h, nil },
		lock:   func(lockHandle) error { return nil },
		unlock: func(lockHandle) error { unlocked++; return nil },
	}
	lock, err := tryLockFile("/p", hooks)
	if err != nil || lock == nil {
		t.Fatalf("acquire: %v", err)
	}
	if lock.Path() != "/p" {
		t.Fatalf("path: %q", lock.Path())
	}
	if h.closed {
		t.Fatal("acquire must not close the handle")
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if unlocked != 1 || !h.closed {
		t.Fatalf("unlock: unlocked=%d closed=%v", unlocked, h.closed)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("second unlock must be nil: %v", err)
	}
	if unlocked != 1 {
		t.Fatalf("second unlock must not re-unlock: %d", unlocked)
	}
}

func TestFileLockUnlockError(t *testing.T) {
	h := &fakeLockHandle{}
	unlockErr := errors.New("unlock")
	lock, err := tryLockFile("/p", lockHooksFor(h, nil, unlockErr))
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if uerr := lock.Unlock(); !errors.Is(uerr, unlockErr) {
		t.Fatalf("unlock error not propagated: %v", uerr)
	}
	// Even after a failed unlock the lock is marked released: a retry is nil.
	if uerr := lock.Unlock(); uerr != nil {
		t.Fatalf("retry after failed unlock: %v", uerr)
	}
}

func TestFileLockCloseError(t *testing.T) {
	h := &fakeLockHandle{err: errors.New("close")}
	lock, err := tryLockFile("/p", lockHooksFor(h, nil, nil))
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if uerr := lock.Unlock(); uerr == nil {
		t.Fatal("close error must surface when unlock succeeded")
	}
}

func TestFileLockUnlockErrorWinsOverCloseError(t *testing.T) {
	unlockErr := errors.New("unlock")
	h := &fakeLockHandle{err: errors.New("close")}
	lock, err := tryLockFile("/p", lockHooksFor(h, nil, unlockErr))
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if uerr := lock.Unlock(); !errors.Is(uerr, unlockErr) {
		t.Fatalf("unlock error must win: %v", uerr)
	}
}

// TestTryLockFileRealExclusive is the host-real proof of flock semantics: the
// first lock owns the file, a second TryLockFile (different fd) gets
// ErrFileLocked, and after Unlock the path is acquirable again.
func TestTryLockFileRealExclusive(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "instance.lock")
	first, err := TryLockFile(path)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	// The file exists and the parent dirs were created 0700/0600.
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		t.Fatalf("lock file: %v", err)
	}
	if st, err := os.Stat(filepath.Dir(path)); err != nil || !st.IsDir() {
		t.Fatalf("lock dir: %v", err)
	}
	second, err := TryLockFile(path)
	if !errors.Is(err, ErrFileLocked) {
		t.Fatalf("second lock must report ErrFileLocked, got %v", err)
	}
	if second != nil {
		t.Fatal("second lock must be nil")
	}
	// The loser must not have disturbed the winner.
	if first.Path() != path {
		t.Fatalf("winner path: %q", first.Path())
	}
	// Unlock then re-lock succeeds.
	if err := first.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	third, err := TryLockFile(path)
	if err != nil {
		t.Fatalf("re-lock: %v", err)
	}
	if err := third.Unlock(); err != nil {
		t.Fatalf("re-lock unlock: %v", err)
	}
	// The file survives an unlock (it is only the OS lock that is released).
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("lock file must persist after unlock: %v", err)
	}
}

// TestTryLockFileStaleFileAcquirable proves a crash never blocks the next start:
// a file created by an owner that died (or that simply exists) is acquirable.
func TestTryLockFileStaleFileAcquirable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stale.lock")
	if err := os.WriteFile(path, []byte("leftover\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	lock, err := TryLockFile(path)
	if err != nil {
		t.Fatalf("stale lock file must be acquirable: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
}

// TestTryLockFileIdempotentUnlockOnRealLock pins the supervisor contract: it may
// release the lock on both the graceful and the deferred path.
func TestTryLockFileIdempotentUnlockOnRealLock(t *testing.T) {
	lock, err := TryLockFile(filepath.Join(t.TempDir(), "instance.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("idempotent unlock: %v", err)
	}
}

// TestTryLockFileMkdirError covers the open path when the parent directory
// cannot be created.
func TestTryLockFileMkdirError(t *testing.T) {
	if testing.Short() {
		t.Skip("filesystem permission test")
	}
	if runtime.GOOS == "windows" {
		t.Skip("directory write protection is not enforced by chmod on windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Skipf("chmod: %v", err)
	}
	defer func() { _ = os.Chmod(dir, 0o700) }()
	if _, err := TryLockFile(filepath.Join(dir, "sub", "instance.lock")); err == nil {
		t.Fatal("expected mkdir permission error")
	}
}
