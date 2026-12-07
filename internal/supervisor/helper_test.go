//go:build !windows

package supervisor

import (
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// waitStdinEOF blocks until stdin reaches EOF (the supervisor's lifeline).
func waitStdinEOF() {
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// ignoreTerm makes SIGTERM a no-op so Stop must escalate to kill.
func ignoreTerm() {
	signal.Ignore(syscall.SIGTERM)
}

// exitAfter keeps the helper alive for a bounded time.
func exitAfter(d time.Duration) { time.Sleep(d) }
