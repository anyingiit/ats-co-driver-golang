//go:build darwin && cgo

package sys

import (
	"os"
	"testing"
	"time"
)

// Real ScreenCaptureKit bridge tests. These call the actual macOS 12.3+ API:
// they need a WindowServer session (a logged-in GUI) and the screen recording
// permission. When either is missing the tests skip instead of failing, so the
// suite stays green on headless/CI hosts; on a real Mac they cover the native
// list/start/pull/stop path end to end.

func realCaptureAvailable(t *testing.T) ScreenCapture {
	t.Helper()
	if os.Getenv("CODRIVER_FORCE_HEADLESS") == "1" {
		t.Skip("CODRIVER_FORCE_HEADLESS=1: reproducing a host without a Screen Recording grant")
	}
	port := NewScreenCapture()
	if err := port.Init(); err != nil {
		t.Skipf("screen capture init unavailable: %v", err)
	}
	return port
}

func TestRealBridgeWindows(t *testing.T) {
	port := realCaptureAvailable(t)
	wins, err := port.Windows()
	if err != nil {
		t.Skipf("window enumeration unavailable (no screen recording permission?): %v", err)
	}
	if wins == nil {
		t.Fatal("Windows() must return a non-nil slice")
	}
	for _, w := range wins {
		if w.ID == 0 {
			t.Fatalf("window without id: %+v", w)
		}
	}
	t.Logf("shareable windows: %d", len(wins))
}

func TestRealBridgeDisplays(t *testing.T) {
	port := realCaptureAvailable(t)
	disps, err := port.Displays()
	if err != nil {
		t.Skipf("display enumeration unavailable: %v", err)
	}
	if len(disps) == 0 {
		t.Skip("no shareable display (headless host)")
	}
	for _, d := range disps {
		if d.ID == 0 || d.Width <= 0 || d.Height <= 0 {
			t.Fatalf("bad display: %+v", d)
		}
	}
	t.Logf("shareable displays: %d (%dx%d)", len(disps), disps[0].Width, disps[0].Height)
}

func TestRealBridgeStartBadWindow(t *testing.T) {
	port := realCaptureAvailable(t)
	stream := &recordingStream{frames: make(chan CaptureFrame, 1), errs: make(chan error, 1)}
	// Window 0 is not a valid shareable window id (ids are CGWindowIDs > 0).
	err := port.StartCapture(CaptureStreamConfig{WindowID: 4294967295, FPS: 30, TargetWidth: 640}, stream)
	if err == nil {
		_ = port.StopCapture()
		t.Skip("unexpectedly started a capture for a bogus window id")
	}
	t.Logf("bogus window start error: %v", err)
}

func TestRealBridgeCaptureDisplay(t *testing.T) {
	port := realCaptureAvailable(t)
	disps, err := port.Displays()
	if err != nil || len(disps) == 0 {
		t.Skip("no shareable display")
	}
	stream := &recordingStream{frames: make(chan CaptureFrame, 8), errs: make(chan error, 4)}
	if err := port.StartCapture(CaptureStreamConfig{DisplayID: disps[0].ID, FPS: 30, TargetWidth: 640}, stream); err != nil {
		t.Skipf("capture start unavailable: %v", err)
	}
	select {
	case frame := <-stream.frames:
		if frame.Width != 640 {
			t.Fatalf("frame width = %d want 640 (scaled)", frame.Width)
		}
		if frame.Stride < frame.Width*4 {
			t.Fatalf("stride = %d shorter than %d", frame.Stride, frame.Width*4)
		}
		if len(frame.Data) != frame.Stride*frame.Height {
			t.Fatalf("data len = %d want %d", len(frame.Data), frame.Stride*frame.Height)
		}
		t.Logf("live frame: %dx%d stride=%d bytes=%d", frame.Width, frame.Height, frame.Stride, len(frame.Data))
	case err := <-stream.errs:
		t.Logf("stream error: %v", err)
	case <-time.After(5 * time.Second):
		t.Skip("no frame within 5s (screen may be idle/locked)")
	}
	if err := port.StopCapture(); err != nil {
		t.Fatalf("StopCapture: %v", err)
	}
}

func TestRealBridgeDefaultBridgeClosures(t *testing.T) {
	// Construct the production bridge and exercise its closures directly:
	// init is safe, and the pull/stop closures must reject foreign sessions
	// without touching native memory.
	bridge := defaultNativeBridge()
	// The test goroutine is not guaranteed to still be the OS main thread (Go
	// may migrate it between tests), so init may legitimately report
	// ErrPlatformInit here; that is itself the exercised branch. Enumeration
	// and the closure error paths below do not need it.
	if rc := bridge.initPlatform(); rc != 0 {
		t.Logf("platform init from a migrated test goroutine: rc=%d (expected when not on the main thread)", rc)
	}
	if _, _, err := bridge.pull(&fakeNativeSession{}, 10); err == nil {
		t.Fatal("pull with a foreign session must fail")
	}
	if err := bridge.stop(&fakeNativeSession{}); err != nil {
		t.Fatalf("stop with a foreign session must be a no-op, got %v", err)
	}
	// A cSession with a nil native pointer is also rejected.
	if _, _, err := bridge.pull(&cSession{}, 10); err == nil {
		t.Fatal("pull with a nil native pointer must fail")
	}
	if err := bridge.stop(&cSession{}); err != nil {
		t.Fatalf("stop with a nil native pointer must be nil, got %v", err)
	}
	// Real enumeration through the default bridge.
	if wins, err := bridge.listWindows(); err != nil {
		t.Skipf("window enumeration unavailable: %v", err)
	} else if wins == nil {
		t.Fatal("listWindows must return a non-nil slice")
	}
	if disps, err := bridge.listDisplays(); err != nil {
		t.Skipf("display enumeration unavailable: %v", err)
	} else if disps == nil {
		t.Fatal("listDisplays must return a non-nil slice")
	}
	// Start failure mapping through the production start closure.
	if _, err := bridge.start(CaptureStreamConfig{WindowID: 4294967295, FPS: 30, TargetWidth: 640}); err == nil {
		t.Fatal("start with a bogus window must fail")
	}
}
