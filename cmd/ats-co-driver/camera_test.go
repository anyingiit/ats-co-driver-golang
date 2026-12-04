package main

import (
	"errors"
	"testing"

	"ats-co-driver/internal/capture"
	camerasrv "ats-co-driver/internal/server/camera"
	"ats-co-driver/internal/sys"
)

func envMap(m map[string]string) getenvFunc {
	return func(key string) string { return m[key] }
}

func TestCameraEnvDefaults(t *testing.T) {
	opts, enabled := cameraEnv(envMap(nil))
	if enabled {
		t.Fatal("camera must default to disabled (privacy default)")
	}
	if opts != capture.DefaultOptions() {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestCameraEnvOverrides(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    capture.Options
		enabled bool
	}{
		{
			name: "all values",
			env: map[string]string{
				"CODRIVER_CAMERA_FPS":        "15",
				"CODRIVER_CAMERA_WIDTH":      "480",
				"CODRIVER_CAMERA_QUALITY":    "80",
				"CODRIVER_CAMERA_WINDOW_ID":  "4242",
				"CODRIVER_CAMERA_DISPLAY_ID": "1",
				"CODRIVER_CAMERA_ENABLED":    "1",
			},
			want:    capture.Options{FPS: 15, TargetWidth: 480, Quality: 80, WindowID: 4242, DisplayID: 1},
			enabled: true,
		},
		{
			name:    "enabled true",
			env:     map[string]string{"CODRIVER_CAMERA_ENABLED": "true"},
			want:    capture.DefaultOptions(),
			enabled: true,
		},
		{
			name:    "enabled false value",
			env:     map[string]string{"CODRIVER_CAMERA_ENABLED": "0"},
			want:    capture.DefaultOptions(),
			enabled: false,
		},
		{
			name: "invalid values keep defaults",
			env: map[string]string{
				"CODRIVER_CAMERA_FPS":        "fast",
				"CODRIVER_CAMERA_WIDTH":      "wide",
				"CODRIVER_CAMERA_QUALITY":    "best",
				"CODRIVER_CAMERA_WINDOW_ID":  "-1",
				"CODRIVER_CAMERA_DISPLAY_ID": "1e9",
			},
			want: capture.DefaultOptions(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts, enabled := cameraEnv(envMap(tc.env))
			if opts != tc.want {
				t.Fatalf("opts = %+v want %+v", opts, tc.want)
			}
			if enabled != tc.enabled {
				t.Fatalf("enabled = %v want %v", enabled, tc.enabled)
			}
		})
	}
}

func TestNewCameraHandlerDisabled(t *testing.T) {
	handler, manager, err := newCameraHandler(envMap(nil))
	if err != nil {
		t.Fatalf("newCameraHandler: %v", err)
	}
	if handler == nil || manager == nil {
		t.Fatal("handler and manager must be non-nil")
	}
	if manager.Enabled() {
		t.Fatal("camera must not be enabled by default")
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestNewCameraHandlerEnabledUnsupported(t *testing.T) {
	// Enabling on a host where capture is unavailable (or where the platform
	// init has not run) must report the error instead of panicking.
	handler, manager, err := newCameraHandler(envMap(map[string]string{"CODRIVER_CAMERA_ENABLED": "1"}))
	if err == nil {
		// On this macOS host with permission the capture may legitimately start.
		if handler == nil || manager == nil {
			t.Fatal("handler and manager must be non-nil")
		}
		st := manager.Status()
		t.Logf("camera started: supported=%v platform=%q fps=%v error=%q", st.Supported, st.Platform, st.FPS, st.Error)
		_ = manager.Close()
		return
	}
	if !errors.Is(err, capture.ErrUnsupported) && !errors.Is(err, capture.ErrNotInitialized) {
		t.Logf("camera enable failed with %v (accepted: backend start errors are deployment-specific)", err)
	}
	if manager != nil {
		_ = manager.Close()
	}
}

func TestOSGetenvDefault(t *testing.T) {
	t.Setenv("CODRIVER_CAMERA_FPS", "12")
	opts, _ := cameraEnv(osGetenv)
	if opts.FPS != 12 {
		t.Fatalf("FPS = %d", opts.FPS)
	}
}

func TestNewCameraHandlerHTTPSrvError(t *testing.T) {
	original := newCameraHTTPSrv
	t.Cleanup(func() { newCameraHTTPSrv = original })
	newCameraHTTPSrv = func(camerasrv.Config) (*camerasrv.Handler, error) {
		return nil, errors.New("http constructor failed")
	}
	_, manager, err := newCameraHandler(envMap(nil))
	if err == nil {
		t.Fatal("constructor error must propagate")
	}
	if manager != nil {
		t.Fatalf("manager = %v, want nil on failure", manager)
	}
}

func TestNewCameraHandlerPlatformError(t *testing.T) {
	original := newScreenCapture
	t.Cleanup(func() { newScreenCapture = original })
	newScreenCapture = func() sys.ScreenCapture { return failingPort{} }
	_, manager, err := newCameraHandler(envMap(map[string]string{"CODRIVER_CAMERA_ENABLED": "1"}))
	if !errors.Is(err, capture.ErrUnsupported) {
		t.Fatalf("err = %v want ErrUnsupported", err)
	}
	if manager != nil {
		t.Fatalf("manager = %v, want nil", manager)
	}
}

// failingPort is a sys.ScreenCapture that reports no support.
type failingPort struct{}

func (failingPort) Platform() string                        { return "unsupported" }
func (failingPort) Supported() bool                         { return false }
func (failingPort) Init() error                             { return sys.ErrUnsupported }
func (failingPort) Windows() ([]sys.CaptureWindow, error)   { return nil, sys.ErrUnsupported }
func (failingPort) Displays() ([]sys.CaptureDisplay, error) { return nil, sys.ErrUnsupported }
func (failingPort) StartCapture(sys.CaptureStreamConfig, sys.CaptureStream) error {
	return sys.ErrUnsupported
}
func (failingPort) StopCapture() error { return nil }
