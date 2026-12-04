package sys

import (
	"errors"
	"testing"
	"unsafe"
)

// These tests cover the two decisions that used to live inside the cgo wrapper. They need no
// Screen Recording permission and run on every platform, so the darwin bridge no longer requires
// an environment exemption for them.

func TestSessionTokenFromStart(t *testing.T) {
	// Success: a token is returned, code forced to 0, message preserved.
	buf := new(int)
	sess, code, msg := sessionTokenFromStart(unsafe.Pointer(buf), 0, "ok")
	if sess == nil {
		t.Fatal("successful start must yield a token")
	}
	if code != 0 || msg != "ok" {
		t.Fatalf("code=%d msg=%q", code, msg)
	}
	if ptr := sessionPtrOf(sess); ptr != unsafe.Pointer(buf) {
		t.Fatalf("token pointer = %v want %v", ptr, unsafe.Pointer(buf))
	}

	// Nil underlying pointer still yields a usable token (adapter maps it to BAD_ARG).
	nanSess, code, _ := sessionTokenFromStart(nil, 0, "")
	if nanSess == nil || code != 0 {
		t.Fatalf("nil pointer token: %v code=%d", nanSess, code)
	}
	if ptr := sessionPtrOf(nanSess); ptr != nil {
		t.Fatalf("nil token pointer = %v", ptr)
	}

	// Error: no token, code and message passed through unchanged.
	bad, code, msg := sessionTokenFromStart(unsafe.Pointer(buf), -2, "denied")
	if bad != nil {
		t.Fatalf("failed start must not yield a token, got %v", bad)
	}
	if code != -2 || msg != "denied" {
		t.Fatalf("code=%d msg=%q", code, msg)
	}
}

func TestSessionTokenOfForeignPointer(t *testing.T) {
	// A token built from an arbitrary pointer reports the native kind.
	tok := sessionTokenOf(nil)
	if tok.nativeSessionToken() != "screencapturekit" {
		t.Fatalf("token kind = %q", tok.nativeSessionToken())
	}
}

func TestFrameFromNative(t *testing.T) {
	copyCalls := 0
	copyBytes := func(p unsafe.Pointer, n int) []byte {
		copyCalls++
		if n != 8 {
			t.Fatalf("copy length = %d want 8", n)
		}
		return []byte{1, 2, 3, 4, 5, 6, 7, 8}
	}

	// Frame present: the bytes are copied and the geometry kept.
	frame := frameFromNative(nil, 8, 640, 415, 2560, 1, copyBytes)
	if copyCalls != 1 {
		t.Fatalf("copy calls = %d", copyCalls)
	}
	if len(frame.data) != 8 || frame.data[0] != 1 || frame.data[7] != 8 {
		t.Fatalf("data = %v", frame.data)
	}
	if frame.width != 640 || frame.height != 415 || frame.stride != 2560 || frame.status != 1 {
		t.Fatalf("frame = %+v", frame)
	}

	// Timeout (no payload): no copy, geometry/status still populated.
	copyCalls = 0
	frame = frameFromNative(nil, 0, 0, 0, 0, 0, copyBytes)
	if copyCalls != 0 {
		t.Fatalf("empty frame must not copy, calls = %d", copyCalls)
	}
	if frame.data != nil {
		t.Fatalf("empty frame data = %v", frame.data)
	}
	if frame.status != 0 {
		t.Fatalf("status = %d", frame.status)
	}

	// Negative length from a broken native record must not copy either.
	copyCalls = 0
	frame = frameFromNative(nil, -1, 1, 1, 4, -3, copyBytes)
	if copyCalls != 0 {
		t.Fatalf("negative length must not copy, calls = %d", copyCalls)
	}
	if frame.status != -3 {
		t.Fatalf("status = %d", frame.status)
	}

	// No copy function supplied: geometry only, no panic.
	frame = frameFromNative(nil, 4, 2, 2, 8, 1, nil)
	if frame.data != nil || frame.stride != 8 {
		t.Fatalf("nil copier frame = %+v", frame)
	}
}

func TestFrameFromNativeErrorCodePreserved(t *testing.T) {
	// A negative status with no payload keeps the code so the adapter can map it to a sentinel.
	frame := frameFromNative(nil, 0, 0, 0, 0, -4, nil)
	if frame.status != -4 {
		t.Fatalf("status = %d want -4", frame.status)
	}
	// We only assert that these two helpers no longer need cgo; the adapter-level mapping is
	// covered by TestDefaultBridgePullError and friends.
	_ = errors.Is
}
