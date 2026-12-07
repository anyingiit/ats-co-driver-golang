package main

// Child side of the supervisor's parent-death lifeline (ADR-037 §6).
//
// The supervisor starts the dashboard server with a stdin pipe and
// CODRIVER_LIFELINE=1 (internal/supervisor/spawn.go). When the supervisor dies
// -- or closes its end of the pipe during a normal shutdown -- the child's
// stdin reaches EOF, which cancels the server run context and lets the server
// shut down gracefully instead of becoming an orphan.
//
// The watch is opt-in: `ats-co-driver server` started by hand (stdin = the
// terminal or /dev/null) has no CODRIVER_LIFELINE and is unaffected.

import (
	"context"
	"io"
	"os"

	"ats-co-driver/internal/sys"
)

// Test seams over the lifeline primitives: production uses os.Stdin and
// sys.WatchLifeline; getenv is the package seam shared with commands.go. Tests
// inject a fake stdin reader and a recording watcher.
var (
	stdinR        io.Reader = os.Stdin
	lifelineWatch           = sys.WatchLifeline
)

// watchParentLifeline derives a run context that is cancelled when the parent
// process closes the child's stdin. It returns the (possibly derived) context
// and a stop function that cancels it and releases the watcher goroutine;
// callers must always call stop. When the lifeline is not enabled, the context
// is returned unchanged with a no-op stop so hand-run servers are untouched.
func watchParentLifeline(ctx context.Context) (context.Context, func()) {
	if !sys.LifelineEnabled(getenv) || stdinR == nil {
		return ctx, func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := lifelineWatch(stdinR)
	go func() {
		select {
		case <-done:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}
