//go:build windows

package supervisor

import (
	"io"
	"os"
	"time"
)

// waitStdinEOF blocks until stdin reaches EOF (the supervisor's lifeline).
func waitStdinEOF() {
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// ignoreTerm is a no-op on Windows (no SIGTERM).
func ignoreTerm() {}

// exitAfter keeps the helper alive for a bounded time.
func exitAfter(d time.Duration) { time.Sleep(d) }
