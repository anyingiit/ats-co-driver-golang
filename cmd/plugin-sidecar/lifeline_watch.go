package main

// Child side of the supervisor's L2 parent-death lifeline (ADR-037 §6).
//
// The supervisor gives every child a stdin pipe and sets CODRIVER_LIFELINE=1
// (internal/supervisor/spawn.go). When the supervisor dies -- or closes its end
// of the pipe during a normal shutdown -- the child's stdin reaches EOF. This
// file turns that EOF into a signal-context cancellation so the sidecar exits
// gracefully (HTTP server shutdown, exit code 0) instead of becoming an orphan.
//
// The watch is opt-in: a sidecar started by hand (stdin = the terminal or
// /dev/null) has no CODRIVER_LIFELINE and keeps its previous behaviour.

import (
	"context"
	"io"
	"os"

	"ats-co-driver/internal/sys"
)

// Test seams over the lifeline primitives: production uses os.Getenv/os.Stdin
// and sys.WatchLifeline. Tests inject the env function, a fake stdin reader and
// a recording watcher so no real pipe is needed.
var (
	lifelineGetenv func(string) string = os.Getenv
	lifelineStdin  io.Reader           = os.Stdin
	lifelineWatch                      = sys.WatchLifeline
)

// watchLifeline starts the child-side lifeline using the process environment
// and real stdin.
func watchLifeline(stop context.CancelFunc) {
	watchLifelineWith(stop, lifelineGetenv, lifelineStdin)
}

// watchLifelineWith cancels stop when stdin reaches EOF, but only when the
// supervisor opted this process in via CODRIVER_LIFELINE=1. A nil stdin means
// there is no lifeline to watch (hand-run sidecar), so nothing is started.
func watchLifelineWith(stop context.CancelFunc, getenv func(string) string, stdin io.Reader) {
	if stop == nil || !sys.LifelineEnabled(getenv) || stdin == nil {
		return
	}
	done := lifelineWatch(stdin)
	go func() {
		<-done
		stop()
	}()
}
