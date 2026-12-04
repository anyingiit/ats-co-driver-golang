package sys

// CaptureFrame is one decoded screen-capture frame in BGRA byte order with
// Stride bytes per row. It is the transport type of the ScreenCapture port so
// the capture package (a business package) never imports cgo or native types.
type CaptureFrame struct {
	Data   []byte
	Width  int
	Height int
	Stride int
}

// CaptureWindow is one shareable window reported by the platform.
type CaptureWindow struct {
	ID       uint32
	PID      int32
	App      string
	Title    string
	Width    int
	Height   int
	OnScreen bool
}

// CaptureDisplay is one shareable display reported by the platform.
type CaptureDisplay struct {
	ID     uint32
	Width  int
	Height int
}

// CaptureStream receives native frames and stream errors from a Capture
// backend. Implementations must be safe to call from a native callback
// goroutine.
type CaptureStream interface {
	// OnCaptureFrame delivers one raw frame; the slice is only valid for the
	// duration of the call, callers must copy what they keep.
	OnCaptureFrame(frame CaptureFrame)
	// OnCaptureError reports a fatal stream error.
	OnCaptureError(err error)
}

// CaptureStreamConfig is one capture session request.
type CaptureStreamConfig struct {
	WindowID    uint32
	DisplayID   uint32
	FPS         int
	TargetWidth int
}

// ScreenCapture is the screen capture capability port (ADR-026). Business
// packages depend on this interface; the platform implementation lives in
// files selected by build tags.
type ScreenCapture interface {
	// Platform names the capture backend ("screencapturekit", "unsupported").
	Platform() string
	// Supported reports whether the host can capture screens.
	Supported() bool
	// Init must be called once from the process main thread before any other
	// call on a platform that requires a UI session (darwin).
	Init() error
	// Windows lists shareable windows.
	Windows() ([]CaptureWindow, error)
	// Displays lists shareable displays.
	Displays() ([]CaptureDisplay, error)
	// StartCapture begins streaming into stream.
	StartCapture(cfg CaptureStreamConfig, stream CaptureStream) error
	// StopCapture ends the active stream (no-op when idle).
	StopCapture() error
}
