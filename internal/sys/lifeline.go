package sys

import (
	"io"
	"strings"
)

// LifelineEnv is the environment variable that opts a child into watching its
// stdin lifeline; the supervisor sets it to "1" on every child it spawns.
const LifelineEnv = "CODRIVER_LIFELINE"

// LifelineEnabled reports whether this process should watch its stdin lifeline.
// The watch is opt-in so `ats-co-driver server` started by hand (stdin = the
// terminal or /dev/null) is unaffected: only "1", "true" and "yes"
// (case-insensitive) opt in; any other value, the empty value and a nil getenv
// report false.
func LifelineEnabled(getenv func(string) string) bool {
	if getenv == nil {
		return false
	}
	switch strings.ToLower(getenv(LifelineEnv)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

// WatchLifeline reads r until EOF (or a read error) and then closes the returned
// channel. A closed stdin means the supervisor died or closed its end of the
// lifeline pipe (even on kill -9 the OS closes the read end when the parent
// dies), so the caller should shut down gracefully. The channel is buffered so a
// late observer still sees it closed, and only this one reader consumes r. A nil
// r closes the channel immediately.
func WatchLifeline(r io.Reader) <-chan struct{} {
	done := make(chan struct{}, 1)
	if r == nil {
		close(done)
		return done
	}
	go func() {
		_, _ = io.Copy(io.Discard, r)
		close(done)
	}()
	return done
}
