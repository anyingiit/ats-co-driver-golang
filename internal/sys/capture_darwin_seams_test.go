//go:build darwin && cgo

package sys

import (
	"errors"
	"testing"
)

// The cgo seam variables are swapped to drive the adapter's native-error
// branches headless: the real bridge only returns those codes when macOS
// denies permission or a stream dies, which CI cannot force deterministically.

func TestDefaultBridgeWindowError(t *testing.T) {
	withSeams(t, func() {
		cgoListWindows = func() ([]nativeWindow, int, string) { return nil, -2, "denied" }
	})
	if _, err := defaultNativeBridge().listWindows(); !errors.Is(err, ErrPermission) {
		t.Fatalf("err = %v want ErrPermission", err)
	}
}

func TestDefaultBridgeDisplayError(t *testing.T) {
	withSeams(t, func() {
		cgoListDisplays = func() ([]nativeDisplay, int, string) { return nil, -4, "timeout" }
	})
	if _, err := defaultNativeBridge().listDisplays(); !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v want ErrTimeout", err)
	}
}

func TestDefaultBridgeWindowEmpty(t *testing.T) {
	withSeams(t, func() {
		cgoListWindows = func() ([]nativeWindow, int, string) { return nil, 0, "" }
		cgoListDisplays = func() ([]nativeDisplay, int, string) { return nil, 0, "" }
	})
	bridge := defaultNativeBridge()
	wins, err := bridge.listWindows()
	if err != nil || wins == nil || len(wins) != 0 {
		t.Fatalf("windows = %+v err=%v", wins, err)
	}
	disps, err := bridge.listDisplays()
	if err != nil || disps == nil || len(disps) != 0 {
		t.Fatalf("displays = %+v err=%v", disps, err)
	}
}

func TestDefaultBridgeWindowSuccess(t *testing.T) {
	withSeams(t, func() {
		cgoListWindows = func() ([]nativeWindow, int, string) {
			return []nativeWindow{{id: 11, pid: 22, width: 640, height: 480, onScreen: true, app: "ATS", title: "Truck"}}, 0, ""
		}
		cgoListDisplays = func() ([]nativeDisplay, int, string) {
			return []nativeDisplay{{id: 1, width: 3024, height: 1964}}, 0, ""
		}
	})
	bridge := defaultNativeBridge()
	wins, err := bridge.listWindows()
	if err != nil || len(wins) != 1 || wins[0].ID != 11 || wins[0].App != "ATS" || wins[0].Title != "Truck" || !wins[0].OnScreen {
		t.Fatalf("windows = %+v err=%v", wins, err)
	}
	disps, err := bridge.listDisplays()
	if err != nil || len(disps) != 1 || disps[0].Width != 3024 {
		t.Fatalf("displays = %+v err=%v", disps, err)
	}
}

func TestDefaultBridgeStartError(t *testing.T) {
	var got CaptureStreamConfig
	withSeams(t, func() {
		cgoStartSession = func(cfg CaptureStreamConfig) (nativeSession, int, string) {
			got = cfg
			return nil, -2, "denied"
		}
	})
	_, err := defaultNativeBridge().start(CaptureStreamConfig{WindowID: 5, FPS: 30, TargetWidth: 640})
	if !errors.Is(err, ErrPermission) {
		t.Fatalf("err = %v want ErrPermission", err)
	}
	if got.WindowID != 5 || got.FPS != 30 || got.TargetWidth != 640 {
		t.Fatalf("config passed through = %+v", got)
	}
}

func TestDefaultBridgeStartSuccess(t *testing.T) {
	sess := &fakeNativeSession{id: 1}
	withSeams(t, func() {
		cgoStartSession = func(CaptureStreamConfig) (nativeSession, int, string) { return sess, 0, "" }
	})
	got, err := defaultNativeBridge().start(CaptureStreamConfig{WindowID: 1})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if got != nativeSession(sess) {
		t.Fatalf("session = %v", got)
	}
}

func TestDefaultBridgePullTimeoutAndFrame(t *testing.T) {
	sess := &fakeNativeSession{id: 2}
	withSeams(t, func() {
		cgoPullSession = func(s nativeSession, timeoutMS int) (nativeFrame, int, string) {
			return nativeFrame{status: 0}, 0, ""
		}
	})
	bridge := defaultNativeBridge()
	frame, status, err := bridge.pull(sess, 10)
	if err != nil || status != 0 || len(frame.Data) != 0 {
		t.Fatalf("frame=%+v status=%d err=%v", frame, status, err)
	}
	withSeams(t, func() {
		cgoPullSession = func(s nativeSession, timeoutMS int) (nativeFrame, int, string) {
			return nativeFrame{data: []byte{9, 8, 7, 6}, width: 1, height: 1, stride: 4, status: 1}, 1, ""
		}
	})
	bridge = defaultNativeBridge()
	frame, status, err = bridge.pull(sess, 10)
	if err != nil || status != 1 || frame.Width != 1 || frame.Height != 1 || frame.Stride != 4 || len(frame.Data) != 4 {
		t.Fatalf("frame=%+v status=%d err=%v", frame, status, err)
	}
}

func TestDefaultBridgePullError(t *testing.T) {
	withSeams(t, func() {
		cgoPullSession = func(s nativeSession, timeoutMS int) (nativeFrame, int, string) {
			return nativeFrame{}, -3, "stream died"
		}
	})
	if _, _, err := defaultNativeBridge().pull(&fakeNativeSession{}, 10); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultBridgeStopBranches(t *testing.T) {
	withSeams(t, func() {
		cgoStopSession = func(s nativeSession) int { return 0 }
	})
	if err := defaultNativeBridge().stop(&fakeNativeSession{}); err != nil {
		t.Fatalf("stop: %v", err)
	}
	withSeams(t, func() {
		cgoStopSession = func(s nativeSession) int { return -6 }
	})
	if err := defaultNativeBridge().stop(&fakeNativeSession{}); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("stop err = %v", err)
	}
}

func TestCGoSeamWrappersCallable(t *testing.T) {
	// Exercise the real cgo wrappers through the default bridge; they are the
	// only Go code that touches native memory. Every call must return a
	// well-formed result even without screen recording permission.
	if rc := cgoInitPlatform(); rc != 0 && rc != -7 {
		t.Fatalf("unexpected init code %d", rc)
	}
	if _, code, msg := cgoListWindows(); code != 0 && code != -2 {
		t.Logf("list windows native code %d (%s)", code, msg)
	}
	if _, code, msg := cgoListDisplays(); code != 0 && code != -2 {
		t.Logf("list displays native code %d (%s)", code, msg)
	}
	if sess, code, _ := cgoStartSession(CaptureStreamConfig{}); code == 0 || sess != nil {
		t.Fatal("empty config must be rejected by the bridge")
	}
	// A foreign session token has no native pointer, so the bridge rejects the
	// pull with SCK_ERR_BAD_ARG; no native memory is touched.
	if _, code, _ := cgoPullSession(&fakeNativeSession{}, 1); code != -5 {
		t.Fatalf("foreign session pull code = %d want SCK_ERR_BAD_ARG (-5)", code)
	}
	if code := cgoStopSession(&fakeNativeSession{}); code != 0 {
		t.Fatalf("foreign session stop code = %d", code)
	}
}

// withSeams snapshots and restores all cgo seam variables.
func withSeams(t *testing.T, patch func()) {
	t.Helper()
	origInit, origWin, origDisp := cgoInitPlatform, cgoListWindows, cgoListDisplays
	origStart, origPull, origStop := cgoStartSession, cgoPullSession, cgoStopSession
	t.Cleanup(func() {
		cgoInitPlatform, cgoListWindows, cgoListDisplays = origInit, origWin, origDisp
		cgoStartSession, cgoPullSession, cgoStopSession = origStart, origPull, origStop
	})
	patch()
}
