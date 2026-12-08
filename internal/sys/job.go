package sys

// KillOnCloseJob groups children so the OS terminates them when the supervisor
// process dies (JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE on Windows). It is the
// last-resort backstop for kill -9 style deaths where no orderly shutdown code
// runs. On non-Windows platforms it is a no-op because the parent lifeline
// (closed stdin) and the process group already cover that case.
type KillOnCloseJob interface {
	// Assign adds a started process (by PID) to the job. It must be called
	// after the process started: an unstarted pid cannot be opened.
	Assign(pid int) error
	// Close closes the job handle. Children assigned to the job are terminated
	// by the OS when the last handle closes, so the supervisor calls Close only
	// when it is itself exiting. Close is idempotent.
	Close() error
}

// NewKillOnCloseJob creates the job (windows) or a no-op job (other platforms).
// A job is a backstop, not a requirement: callers log a creation error and keep
// running without it.
func NewKillOnCloseJob() (KillOnCloseJob, error) { return newPlatformKillOnCloseJob() }
