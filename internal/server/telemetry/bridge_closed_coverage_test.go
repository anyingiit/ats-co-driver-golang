package telemetry

import (
	"context"
	"testing"
	"time"
)

// TestRunClosedDuringReconnectWindow covers the b.closed branch of the
// reconnect wait (P4 W9d coverage closure; mechanical).
func TestRunClosedDuringReconnectWindow(t *testing.T) {
	b := NewBridge("ws://127.0.0.1:1/ws")
	b.SetReconnect(time.Hour)
	done := make(chan struct{})
	go func() {
		b.Run(context.Background())
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for b.Metrics().Errors == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	b.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after Close during reconnect")
	}
}
