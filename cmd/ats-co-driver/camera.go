package main

import (
	"os"
	"strconv"

	"ats-co-driver/internal/capture"
	camerasrv "ats-co-driver/internal/server/camera"
	"ats-co-driver/internal/sys"
)

// cameraEnv reads the CODRIVER_CAMERA* environment into capture options.
// Capture is opt-in: an unset/0 CODRIVER_CAMERA_ENABLED keeps it disabled.
func cameraEnv(getenv func(string) string) (capture.Options, bool) {
	opts := capture.DefaultOptions()
	if v := getenv("CODRIVER_CAMERA_FPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			opts.FPS = n
		}
	}
	if v := getenv("CODRIVER_CAMERA_WIDTH"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			opts.TargetWidth = n
		}
	}
	if v := getenv("CODRIVER_CAMERA_QUALITY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			opts.Quality = n
		}
	}
	if v := getenv("CODRIVER_CAMERA_WINDOW_ID"); v != "" {
		if n, err := strconv.ParseUint(v, 10, 32); err == nil {
			opts.WindowID = uint32(n)
		}
	}
	if v := getenv("CODRIVER_CAMERA_DISPLAY_ID"); v != "" {
		if n, err := strconv.ParseUint(v, 10, 32); err == nil {
			opts.DisplayID = uint32(n)
		}
	}
	enabled := getenv("CODRIVER_CAMERA_ENABLED")
	on := enabled == "1" || enabled == "true"
	return opts, on
}

// Test seams: the platform port and the HTTP constructor are injected so the
// construction failure paths are covered without a real capture backend.
var (
	newScreenCapture = sys.NewScreenCapture
	newCameraHTTPSrv = camerasrv.New
)

// newCameraHandler builds the rear-camera HTTP API backed by the platform
// ScreenCapture port. It returns nil when the camera cannot be constructed so
// the server simply serves 404 for /camera/* (the feature is optional).
func newCameraHandler(g getenvFunc) (*camerasrv.Handler, *capture.Manager, error) {
	opts, enabled := cameraEnv(g)
	backend := capture.NewSysBackend(newScreenCapture())
	manager, err := capture.NewManager(capture.Config{Backend: backend, Options: opts, Enabled: enabled})
	if err != nil {
		return nil, nil, err
	}
	handler, err := newCameraHTTPSrv(camerasrv.Config{Manager: manager})
	if err != nil {
		_ = manager.Close()
		return nil, nil, err
	}
	return handler, manager, nil
}

type getenvFunc func(string) string

var osGetenv = os.Getenv
