package sys

// Platform-neutral decision logic for the kill-on-close Job Object (Windows
// parent-death backstop). The windows file behind the build tag only supplies
// the CreateJobObject/AssignProcessToJobObject/CloseHandle primitives as hooks;
// the tests inject fakes so the open/assign/close error mapping and the
// idempotent-close/closed-assign rules are proven on every host.
//
// On non-Windows platforms NewKillOnCloseJob returns the no-op implementation
// below so callers (the supervisor spawner) stay platform-neutral.

import (
	"errors"
	"sync"
)

// errJobInvalidPID is returned by Assign for a non-positive pid: Windows would
// open the System Idle Process for pid 0, so reject it up front.
var errJobInvalidPID = errors.New("sys: job assign needs a positive process id")

// errJobClosed is returned by Assign after Close: the job object is gone and a
// late assign would silently do nothing.
var errJobClosed = errors.New("sys: job object is closed")

// jobHooks are the OS primitives behind NewKillOnCloseJob. The opaque job value
// is whatever the platform backend returns from create (Windows: a HANDLE).
type jobHooks struct {
	// create creates the job object and enables
	// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
	create func() (any, error)
	// assign opens pid and assigns it to job; it is responsible for closing any
	// handle it opened itself.
	assign func(job any, pid int) error
	// close closes the job handle.
	close func(job any) error
}

// killOnCloseJobImpl is the shared KillOnCloseJob implementation. Close is
// idempotent so the spawner may close explicitly and again on shutdown.
type killOnCloseJobImpl struct {
	job      any
	assignFn func(any, int) error
	closeFn  func(any) error
	mu       sync.Mutex
	closed   bool
}

// newKillOnCloseJob creates the job through hooks; a create error is returned
// unchanged (callers treat a missing job as a degraded backstop, not a fatal).
func newKillOnCloseJob(h jobHooks) (KillOnCloseJob, error) {
	job, err := h.create()
	if err != nil {
		return nil, err
	}
	return &killOnCloseJobImpl{job: job, assignFn: h.assign, closeFn: h.close}, nil
}

// Assign implements KillOnCloseJob.
func (j *killOnCloseJobImpl) Assign(pid int) error {
	if pid <= 0 {
		return errJobInvalidPID
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return errJobClosed
	}
	return j.assignFn(j.job, pid)
}

// Close implements KillOnCloseJob (idempotent: a second Close returns nil).
func (j *killOnCloseJobImpl) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return nil
	}
	j.closed = true
	return j.closeFn(j.job)
}

// noopKillOnCloseJob is the non-Windows implementation: there is nothing to
// group, so Assign and Close succeed without doing anything.
type noopKillOnCloseJob struct{}

// Assign implements KillOnCloseJob.
func (noopKillOnCloseJob) Assign(int) error { return nil }

// Close implements KillOnCloseJob.
func (noopKillOnCloseJob) Close() error { return nil }

// newNoopKillOnCloseJob returns the no-op job used on non-Windows platforms.
func newNoopKillOnCloseJob() KillOnCloseJob { return noopKillOnCloseJob{} }
