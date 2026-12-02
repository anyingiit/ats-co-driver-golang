package base

// W1e/audit2 interface-policy compat declarations (REQ-LIB-029..035/076;
// docs/05-interfaces/libs.ts). These are documented Go equivalents for the
// remaining implementable declarations; behavior delegates to existing helpers.
import "time"

// Preconditions is the Go form of libs Preconditions (checkArgument/checkState).
type Preconditions struct{}

// CheckArgument panics with a LibError when condition is false.
func (Preconditions) CheckArgument(condition bool, msg ...string) {
	if !condition {
		Assert(false, msg...)
	}
}

// CheckState panics with a LibError when condition is false.
func (Preconditions) CheckState(condition bool, msg ...string) {
	if !condition {
		Assert(false, msg...)
	}
}

// UnreachableError is the exported error type for unreachable branches.
type UnreachableError = LibError

// Debounce returns a debounced function: calls within delay are collapsed and
// only the last call runs after the quiet period.
func Debounce(delay Milliseconds, fn func()) func() {
	var timer *time.Timer
	return func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(time.Duration(delay)*time.Millisecond, fn)
	}
}

// FormatLogArg is the log-argument formatter; Go's fmt handles native types
// (including big.Int) without the JS bigint special case, so identity is a
// documented equivalent implementation.
func FormatLogArg(arg any) any { return arg }
