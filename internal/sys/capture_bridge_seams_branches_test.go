//go:build darwin && cgo

package sys

import (
	"testing"
	"unsafe"
)

// These tests cover the remaining cgo-wrapper branches: nil native arrays,
// native start failures and the session token wrapper. They call the real cgo
// functions with inputs that are rejected before any ScreenCaptureKit call, so
// they are safe on headless hosts.

func TestCWindowsNilAndEmpty(t *testing.T) {
	if got := cWindows(nil, 0); got != nil {
		t.Fatalf("nil window array = %v want nil", got)
	}
	if got := cWindows(nil, 3); got != nil {
		t.Fatalf("nil window array with count = %v want nil", got)
	}
}

func TestCDisplaysNilAndEmpty(t *testing.T) {
	if got := cDisplays(nil, 0); got != nil {
		t.Fatalf("nil display array = %v want nil", got)
	}
	if got := cDisplays(nil, 2); got != nil {
		t.Fatalf("nil display array with count = %v want nil", got)
	}
}

func TestSessionOf(t *testing.T) {
	sess := sessionOf(nil)
	if sess == nil {
		t.Fatal("sessionOf must return a token even for a nil native pointer")
	}
	if sess.nativeSessionToken() != "screencapturekit" {
		t.Fatalf("token = %q", sess.nativeSessionToken())
	}
	if ptr := sessionPtrOf(sess); ptr != nil {
		t.Fatalf("nil native session pointer = %v", ptr)
	}
}

func TestCaptureBridgeStartRejectsEmptyConfig(t *testing.T) {
	if _, err := captureBridgeStart(CaptureStreamConfig{}); err == nil {
		t.Fatal("empty config must be rejected by the native bridge")
	}
}

func TestCaptureBridgePullForeignSession(t *testing.T) {
	if _, _, err := captureBridgePull(&fakeNativeSession{}, 1); err == nil {
		t.Fatal("foreign session must be rejected")
	}
}

func TestCaptureBridgeStopForeignSession(t *testing.T) {
	if err := captureBridgeStop(&fakeNativeSession{}); err != nil {
		t.Fatalf("foreign session stop = %v want nil", err)
	}
}

// TestClearSessionPtr covers forgetting the native pointer after a stop, so a double stop can
// never touch freed native memory. The production path only runs inside the cgo stop seam, which
// the headless tests replace, so drive it directly.
func TestClearSessionPtr(t *testing.T) {
	// Foreign session type: must be a no-op.
	clearSessionPtr(sessionOf(nil))
	// Real cSession: the pointer must be cleared.
	cs := &cSession{ptr: unsafe.Pointer(&struct{ x int }{1})}
	if ptr := sessionPtrOf(cs); ptr == nil {
		t.Fatal("expected a non-nil native pointer before clearing")
	}
	clearSessionPtr(cs)
	if ptr := sessionPtrOf(cs); ptr != nil {
		t.Fatalf("pointer not cleared: %v", ptr)
	}
}
