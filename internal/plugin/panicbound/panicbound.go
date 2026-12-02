package panicbound

// Recover runs f and converts a panic into a recorded error, keeping the
// sidecar alive. It is the Go side of the B2 panic boundary.
func Recover(onPanic func(any)) (fn func()) {
	return func() {
		if r := recover(); r != nil {
			onPanic(r)
		}
	}
}
