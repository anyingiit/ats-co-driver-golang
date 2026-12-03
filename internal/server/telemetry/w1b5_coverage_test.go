package telemetry

// P6-W1b-5 white-box coverage test: default sys dialer fallback (added test;
// task-206).

import (
	"context"
	"testing"
)

func TestW1b5ServeOnceDefaultDialerFallback(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	b.SetNetwork(nil) // force the sys.New() fallback arm
	if err := b.serveOnce(context.Background()); err == nil {
		t.Fatal("dial to closed port succeeded")
	}
}
