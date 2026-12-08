//go:build windows

package supervisor

// Descriptor-budget control is unix-only; on Windows the pipe-error test is
// skipped because the process handle budget cannot be lowered deterministically.

// limitNoFile reports that the descriptor budget cannot be lowered here.
func limitNoFile(uint64) (struct{}, bool) { return struct{}{}, false }

// restoreNoFile is a no-op on Windows.
func restoreNoFile(struct{}) {}
