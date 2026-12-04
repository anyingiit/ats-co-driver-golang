//go:build darwin && cgo

package sys

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeNativeBridge replaces the cgo bridge so every Go-side branch of the
// ScreenCaptureKit adapter is testable headless (the Objective-C layer itself
// is exercised by the manual real-Mac validation).
type fakeNativeBridge struct{ b *nativeBridge }

func newFakeNative() *fakeNativeBridge {
	return &fakeNativeBridge{b: &nativeBridge{}}
}

func (f *fakeNativeBridge) initPlatform(rc int) {
	f.b.initPlatform = func() int { return rc }
}

func TestNativeCodeMapping(t *testing.T) {
	cases := []struct {
		code int
		want error
	}{
		{0, nil},
		{-1, ErrUnsupported},
		{-2, ErrPermission},
		{-4, ErrTimeout},
		{-5, ErrInvalidArgument},
		{-7, ErrPlatformInit},
		{-3, ErrCaptureFailed},
		{-6, ErrCaptureFailed},
		{-99, ErrCaptureFailed},
	}
	for _, tc := range cases {
		err := nativeCode(tc.code, "native message")
		if tc.want == nil {
			if err != nil {
				t.Fatalf("code %d: err = %v want nil", tc.code, err)
			}
			continue
		}
		if !errors.Is(err, tc.want) {
			t.Fatalf("code %d: err = %v want %v", tc.code, err, tc.want)
		}
		if err.Error() == "" || err.Error() == "native message" {
			t.Fatalf("code %d: error must wrap context, got %q", tc.code, err.Error())
		}
	}
}

func TestDarwinScreenCaptureInit(t *testing.T) {
	fake := newFakeNative()
	calls := 0
	fake.b.initPlatform = func() int { calls++; return 0 }
	port := newDarwinScreenCapture(fake.b)
	if port.Platform() != "screencapturekit" || !port.Supported() {
		t.Fatalf("platform=%q supported=%v", port.Platform(), port.Supported())
	}
	if err := port.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := port.Init(); err != nil {
		t.Fatalf("second Init: %v", err)
	}
	if calls != 1 {
		t.Fatalf("init calls = %d want 1 (sync.Once)", calls)
	}
}

func TestDarwinScreenCaptureInitWrongThread(t *testing.T) {
	fake := newFakeNative()
	fake.b.initPlatform = func() int { return -7 }
	port := newDarwinScreenCapture(fake.b)
	if err := port.Init(); !errors.Is(err, ErrPlatformInit) {
		t.Fatalf("err = %v", err)
	}
}

func TestDarwinScreenCaptureEnumeration(t *testing.T) {
	fake := newFakeNative()
	fake.b.listWindows = func() ([]CaptureWindow, error) {
		return []CaptureWindow{{ID: 3, App: "ATS", Width: 100, Height: 50, OnScreen: true}}, nil
	}
	fake.b.listDisplays = func() ([]CaptureDisplay, error) {
		return []CaptureDisplay{{ID: 1, Width: 3024, Height: 1964}}, nil
	}
	port := newDarwinScreenCapture(fake.b)
	wins, err := port.Windows()
	if err != nil || len(wins) != 1 || wins[0].ID != 3 {
		t.Fatalf("windows = %+v err=%v", wins, err)
	}
	disps, err := port.Displays()
	if err != nil || len(disps) != 1 || disps[0].Width != 3024 {
		t.Fatalf("displays = %+v err=%v", disps, err)
	}
}

func TestDarwinScreenCaptureEnumerationErrors(t *testing.T) {
	fake := newFakeNative()
	fake.b.listWindows = func() ([]CaptureWindow, error) { return nil, ErrPermission }
	fake.b.listDisplays = func() ([]CaptureDisplay, error) { return nil, ErrTimeout }
	port := newDarwinScreenCapture(fake.b)
	if _, err := port.Windows(); !errors.Is(err, ErrPermission) {
		t.Fatalf("windows err = %v", err)
	}
	if _, err := port.Displays(); !errors.Is(err, ErrTimeout) {
		t.Fatalf("displays err = %v", err)
	}
}

// fakeNativeSession is the test token for the native session interface.
type fakeNativeSession struct{ id int }

func (*fakeNativeSession) nativeSessionToken() string { return "fake" }

func TestDarwinScreenCaptureStartRequiresStream(t *testing.T) {
	port := newDarwinScreenCapture(newFakeNative().b)
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 1}, nil); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("err = %v", err)
	}
}

func TestDarwinScreenCaptureStartStopAndPull(t *testing.T) {
	fake := newFakeNative()
	session := &fakeNativeSession{id: 1}
	fake.b.start = func(cfg CaptureStreamConfig) (nativeSession, error) { return session, nil }
	var mu sync.Mutex
	pulls := 0
	var stopped bool
	fake.b.pull = func(sess nativeSession, timeoutMS int) (CaptureFrame, int, error) {
		mu.Lock()
		defer mu.Unlock()
		if stopped {
			return CaptureFrame{}, 0, nil
		}
		pulls++
		if pulls == 1 {
			return CaptureFrame{Data: []byte{1, 2, 3, 4}, Width: 1, Height: 1, Stride: 4}, 1, nil
		}
		return CaptureFrame{}, 0, nil
	}
	fake.b.stop = func(sess nativeSession) error {
		mu.Lock()
		stopped = true
		mu.Unlock()
		return nil
	}
	port := newDarwinScreenCapture(fake.b).(*screenCapture)
	port.pollGap = time.Millisecond

	stream := &recordingStream{frames: make(chan CaptureFrame, 4), errs: make(chan error, 2)}
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 7, FPS: 30, TargetWidth: 640}, stream); err != nil {
		t.Fatalf("StartCapture: %v", err)
	}
	select {
	case frame := <-stream.frames:
		if frame.Width != 1 || len(frame.Data) != 4 {
			t.Fatalf("frame = %+v", frame)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no frame forwarded")
	}
	// A second start while running is rejected.
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 7}, stream); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("second start err = %v", err)
	}
	if err := port.StopCapture(); err != nil {
		t.Fatalf("StopCapture: %v", err)
	}
	// idempotent stop
	if err := port.StopCapture(); err != nil {
		t.Fatalf("second StopCapture: %v", err)
	}
}

func TestDarwinScreenCaptureStartError(t *testing.T) {
	fake := newFakeNative()
	fake.b.start = func(cfg CaptureStreamConfig) (nativeSession, error) { return nil, ErrPermission }
	port := newDarwinScreenCapture(fake.b)
	stream := &recordingStream{frames: make(chan CaptureFrame, 1), errs: make(chan error, 1)}
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 1}, stream); !errors.Is(err, ErrPermission) {
		t.Fatalf("err = %v", err)
	}
}

func TestDarwinScreenCapturePullError(t *testing.T) {
	fake := newFakeNative()
	session := &fakeNativeSession{id: 2}
	fake.b.start = func(cfg CaptureStreamConfig) (nativeSession, error) { return session, nil }
	fake.b.pull = func(sess nativeSession, timeoutMS int) (CaptureFrame, int, error) {
		return CaptureFrame{}, 0, ErrCaptureFailed
	}
	fake.b.stop = func(sess nativeSession) error { return ErrCaptureFailed }
	port := newDarwinScreenCapture(fake.b).(*screenCapture)
	port.pollGap = time.Millisecond
	stream := &recordingStream{frames: make(chan CaptureFrame, 1), errs: make(chan error, 1)}
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 1}, stream); err != nil {
		t.Fatalf("StartCapture: %v", err)
	}
	select {
	case err := <-stream.errs:
		if !errors.Is(err, ErrCaptureFailed) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no error forwarded")
	}
	if err := port.StopCapture(); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("stop err = %v", err)
	}
}

func TestDarwinScreenCaptureDefaultPollGap(t *testing.T) {
	fake := newFakeNative()
	session := &fakeNativeSession{id: 3}
	fake.b.start = func(cfg CaptureStreamConfig) (nativeSession, error) { return session, nil }
	fake.b.pull = func(sess nativeSession, timeoutMS int) (CaptureFrame, int, error) {
		return CaptureFrame{}, 0, nil
	}
	fake.b.stop = func(sess nativeSession) error { return nil }
	port := newDarwinScreenCapture(fake.b).(*screenCapture)
	stream := &recordingStream{frames: make(chan CaptureFrame, 1), errs: make(chan error, 1)}
	if err := port.StartCapture(CaptureStreamConfig{WindowID: 1}, stream); err != nil {
		t.Fatalf("StartCapture: %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := port.StopCapture(); err != nil {
		t.Fatalf("StopCapture: %v", err)
	}
}

// recordingStream captures CaptureStream callbacks.
type recordingStream struct {
	frames chan CaptureFrame
	errs   chan error
}

func (r *recordingStream) OnCaptureFrame(frame CaptureFrame) { r.frames <- frame }
func (r *recordingStream) OnCaptureError(err error)          { r.errs <- err }

// TestNewScreenCaptureConstructsProductionBridge covers the production constructor and the
// default bridge wiring. These lines only run through NewScreenCapture(), which the real
// ScreenCaptureKit tests reach after their permission probe; on a headless CI host that probe
// skips, so without this test the two lines would stay uncovered there.
func TestNewScreenCaptureConstructsProductionBridge(t *testing.T) {
	port := NewScreenCapture()
	if port == nil {
		t.Fatal("NewScreenCapture returned nil")
	}
	if port.Platform() != "screencapturekit" {
		t.Fatalf("platform = %q", port.Platform())
	}
	// The production bridge must be fully wired: every seam non-nil.
	bridge := defaultNativeBridge()
	if bridge.initPlatform == nil || bridge.listWindows == nil || bridge.listDisplays == nil ||
		bridge.start == nil || bridge.pull == nil || bridge.stop == nil {
		t.Fatalf("default bridge has a nil seam: %+v", bridge)
	}
	if sc, ok := newDarwinScreenCapture(bridge).(*screenCapture); !ok || sc.native != bridge {
		t.Fatal("newDarwinScreenCapture must keep the injected bridge")
	}
}
