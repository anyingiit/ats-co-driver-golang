//go:build !windows

package supervisor

// Descriptor-budget control for the os.Pipe error branch of
// ExecSpawner.Start. On unix the process ulimit is the only deterministic way
// to make os.Pipe fail without a production seam; the host limit is always
// restored by the caller.

import "syscall"

// limitNoFile lowers the descriptor budget to n and returns the previous limit.
// ok is false when the host refuses the change (the test then skips).
func limitNoFile(n uint64) (syscall.Rlimit, bool) {
	var old syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &old); err != nil {
		return old, false
	}
	low := old
	low.Cur = n
	if low.Max < n {
		low.Max = n
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &low); err != nil {
		return old, false
	}
	return old, true
}

// restoreNoFile puts the descriptor budget back.
func restoreNoFile(old syscall.Rlimit) {
	_ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &old)
}
