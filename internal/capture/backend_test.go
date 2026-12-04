package capture

import (
	"errors"
	"testing"
	"time"

	"ats-co-driver/internal/sys"
)

// fakePort is a fake sys.ScreenCapture port.
type fakePort struct {
	platform  string
	supported bool
	initErr   error

	windows  []sys.CaptureWindow
	winErr   error
	displays []sys.CaptureDisplay
	dispErr  error

	startErr error
	stopErr  error
	started  bool
	stopCall int
	config   sys.CaptureStreamConfig
	stream   sys.CaptureStream
}

func (f *fakePort) Platform() string { return f.platform }
func (f *fakePort) Supported() bool  { return f.supported }
func (f *fakePort) Init() error      { return f.initErr }
func (f *fakePort) Windows() ([]sys.CaptureWindow, error) {
	return f.windows, f.winErr
}
func (f *fakePort) Displays() ([]sys.CaptureDisplay, error) {
	return f.displays, f.dispErr
}
func (f *fakePort) StartCapture(cfg sys.CaptureStreamConfig, stream sys.CaptureStream) error {
	if f.startErr != nil {
		return f.startErr
	}
	f.config = cfg
	f.stream = stream
	f.started = true
	return nil
}
func (f *fakePort) StopCapture() error {
	f.stopCall++
	f.started = false
	return f.stopErr
}

func TestNewSysBackendNilUsesHostPort(t *testing.T) {
	backend := NewSysBackend(nil)
	if backend == nil {
		t.Fatal("nil port must fall back to the host port")
	}
	if backend.Name() == "" {
		t.Fatal("Name() must be non-empty")
	}
}

func TestSysBackendDelegation(t *testing.T) {
	port := &fakePort{
		platform:  "fake-port",
		supported: true,
		windows: []sys.CaptureWindow{
			{ID: 5, PID: 42, App: "ATS", Title: "Game", Width: 1280, Height: 720, OnScreen: true},
		},
		displays: []sys.CaptureDisplay{{ID: 1, Width: 3024, Height: 1964}},
	}
	backend := NewSysBackend(port)
	if backend.Name() != "fake-port" || !backend.Available() {
		t.Fatalf("name=%q available=%v", backend.Name(), backend.Available())
	}
	if err := backend.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	wins, err := backend.Windows()
	if err != nil {
		t.Fatalf("Windows: %v", err)
	}
	want := Window{ID: 5, PID: 42, App: "ATS", Title: "Game", Width: 1280, Height: 720, OnScreen: true}
	if len(wins) != 1 || wins[0] != want {
		t.Fatalf("windows = %+v", wins)
	}
	disps, err := backend.Displays()
	if err != nil {
		t.Fatalf("Displays: %v", err)
	}
	if len(disps) != 1 || disps[0] != (Display{ID: 1, Width: 3024, Height: 1964}) {
		t.Fatalf("displays = %+v", disps)
	}
}

func TestSysBackendInitError(t *testing.T) {
	port := &fakePort{initErr: sys.ErrPlatformInit}
	backend := NewSysBackend(port)
	if err := backend.Init(); !errors.Is(err, sys.ErrPlatformInit) {
		t.Fatalf("err = %v", err)
	}
}

func TestSysBackendEnumerationErrors(t *testing.T) {
	port := &fakePort{winErr: errBoom, dispErr: errBoom}
	backend := NewSysBackend(port)
	if _, err := backend.Windows(); !errors.Is(err, errBoom) {
		t.Fatalf("Windows err = %v", err)
	}
	if _, err := backend.Displays(); !errors.Is(err, errBoom) {
		t.Fatalf("Displays err = %v", err)
	}
}

func TestSysBackendEmptyLists(t *testing.T) {
	backend := NewSysBackend(&fakePort{})
	wins, err := backend.Windows()
	if err != nil || wins == nil || len(wins) != 0 {
		t.Fatalf("windows = %+v err=%v", wins, err)
	}
	disps, err := backend.Displays()
	if err != nil || disps == nil || len(disps) != 0 {
		t.Fatalf("displays = %+v err=%v", disps, err)
	}
}

func TestSysBackendStartStop(t *testing.T) {
	port := &fakePort{}
	now := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	backend := &sysBackend{port: port, now: func() time.Time { return now }}

	var frames []RawFrame
	var errs []error
	sink := &recordingSink{onFrame: func(f RawFrame) { frames = append(frames, f) }, onError: func(e error) { errs = append(errs, e) }}
	opts := Options{FPS: 24, TargetWidth: 480, Quality: 70, WindowID: 9}
	if err := backend.Start(opts, sink); err != nil {
		t.Fatalf("Start: %v", err)
	}
	wantCfg := sys.CaptureStreamConfig{WindowID: 9, FPS: 24, TargetWidth: 480}
	if port.config != wantCfg {
		t.Fatalf("config = %+v want %+v", port.config, wantCfg)
	}
	port.stream.OnCaptureFrame(sys.CaptureFrame{Data: []byte{1, 2, 3, 4}, Width: 2, Height: 1, Stride: 8})
	if len(frames) != 1 {
		t.Fatalf("frames = %d", len(frames))
	}
	if frames[0].Width != 2 || frames[0].Height != 1 || frames[0].Stride != 8 || !frames[0].At.Equal(now) {
		t.Fatalf("frame = %+v", frames[0])
	}
	port.stream.OnCaptureError(errBoom)
	if len(errs) != 1 || !errors.Is(errs[0], errBoom) {
		t.Fatalf("errs = %v", errs)
	}
	if err := backend.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if port.stopCall != 1 {
		t.Fatalf("stopCall = %d", port.stopCall)
	}
}

func TestSysBackendStartNilSink(t *testing.T) {
	backend := NewSysBackend(&fakePort{})
	if err := backend.Start(DefaultOptions(), nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("err = %v", err)
	}
}

func TestSysBackendStartError(t *testing.T) {
	backend := NewSysBackend(&fakePort{startErr: sys.ErrPermission})
	sink := &recordingSink{onFrame: func(RawFrame) {}, onError: func(error) {}}
	if err := backend.Start(DefaultOptions(), sink); !errors.Is(err, sys.ErrPermission) {
		t.Fatalf("err = %v", err)
	}
}

func TestSysBackendStopError(t *testing.T) {
	backend := NewSysBackend(&fakePort{stopErr: sys.ErrCaptureFailed})
	if err := backend.Stop(); !errors.Is(err, sys.ErrCaptureFailed) {
		t.Fatalf("err = %v", err)
	}
}

// recordingSink records FrameSink callbacks.
type recordingSink struct {
	onFrame func(RawFrame)
	onError func(error)
}

func (s *recordingSink) Frame(raw RawFrame) { s.onFrame(raw) }
func (s *recordingSink) Error(err error)    { s.onError(err) }
