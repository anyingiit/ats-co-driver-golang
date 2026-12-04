package capture

import (
	"errors"
	"fmt"
	"time"
)

// Limits for Options validation.
const (
	MinFPS         = 1
	MaxFPS         = 60
	MinTargetWidth = 64
	MaxTargetWidth = 4096
	MinQuality     = 1
	MaxQuality     = 100
)

// Default capture parameters: 30 fps, 640 px wide, JPEG quality 60. These are
// the values used by the measured ScreenCaptureKit configuration (29 fps and
// ~16-29 KB per frame at quality 60).
const (
	DefaultFPS         = 30
	DefaultTargetWidth = 640
	DefaultQuality     = 60
)

// Errors returned by the capture module. Callers compare with errors.Is.
var (
	// ErrUnsupported reports that screen capture is not available on this
	// platform/build (e.g. Linux, Windows or a cgo-less darwin binary).
	ErrUnsupported = errors.New("capture: screen capture is not supported on this platform")
	// ErrNotInitialized reports that the platform capture backend was not
	// initialized from the process main thread before it was used.
	ErrNotInitialized = errors.New("capture: platform capture backend is not initialized")
	// ErrInvalidOptions reports out-of-range capture parameters.
	ErrInvalidOptions = errors.New("capture: invalid capture options")
	// ErrClosed reports use of a Manager after Close.
	ErrClosed = errors.New("capture: manager is closed")
	// ErrNoFrame reports that no encoded frame is available yet.
	ErrNoFrame = errors.New("capture: no frame available")
)

// Options are the capture parameters (wire format for the camera API).
type Options struct {
	// FPS is the capture frame rate (1..60).
	FPS int `json:"fps"`
	// TargetWidth is the output width in pixels (64..4096); the height keeps
	// the source aspect ratio.
	TargetWidth int `json:"targetWidth"`
	// Quality is the JPEG quality (1..100).
	Quality int `json:"quality"`
	// WindowID selects a window to capture; 0 means "use DisplayID".
	WindowID uint32 `json:"windowId"`
	// DisplayID selects a whole display when WindowID is 0.
	DisplayID uint32 `json:"displayId"`
}

// DefaultOptions returns the measured production defaults.
func DefaultOptions() Options {
	return Options{FPS: DefaultFPS, TargetWidth: DefaultTargetWidth, Quality: DefaultQuality}
}

// Normalized fills zero values with the defaults. A zero WindowID and
// DisplayID stay zero: choosing the capture source is an explicit user action.
func (o Options) Normalized() Options {
	if o.FPS == 0 {
		o.FPS = DefaultFPS
	}
	if o.TargetWidth == 0 {
		o.TargetWidth = DefaultTargetWidth
	}
	if o.Quality == 0 {
		o.Quality = DefaultQuality
	}
	return o
}

// Validate reports whether the options are usable.
func (o Options) Validate() error {
	switch {
	case o.FPS < MinFPS || o.FPS > MaxFPS:
		return fmt.Errorf("%w: fps %d outside %d..%d", ErrInvalidOptions, o.FPS, MinFPS, MaxFPS)
	case o.TargetWidth < MinTargetWidth || o.TargetWidth > MaxTargetWidth:
		return fmt.Errorf("%w: targetWidth %d outside %d..%d", ErrInvalidOptions, o.TargetWidth, MinTargetWidth, MaxTargetWidth)
	case o.Quality < MinQuality || o.Quality > MaxQuality:
		return fmt.Errorf("%w: quality %d outside %d..%d", ErrInvalidOptions, o.Quality, MinQuality, MaxQuality)
	case o.WindowID != 0 && o.DisplayID != 0:
		return fmt.Errorf("%w: windowId and displayId are mutually exclusive", ErrInvalidOptions)
	}
	return nil
}

// Window is one shareable window as reported by the platform.
type Window struct {
	ID       uint32 `json:"id"`
	PID      int32  `json:"pid"`
	App      string `json:"app"`
	Title    string `json:"title"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	OnScreen bool   `json:"onScreen"`
}

// Display is one shareable display as reported by the platform.
type Display struct {
	ID     uint32 `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// RawFrame is one decoded native frame (BGRA, row-major, Stride bytes/row).
type RawFrame struct {
	Data   []byte
	Width  int
	Height int
	Stride int
	At     time.Time
}

// Encoded is one JPEG frame ready for the wire.
type Encoded struct {
	JPEG   []byte
	Width  int
	Height int
}

// Frame is one encoded frame published by the Manager.
type Frame struct {
	// Seq is a monotonically increasing frame sequence number (1-based).
	Seq uint64
	// JPEG is the encoded frame; callers must not modify it.
	JPEG []byte `json:"-"`
	// Width/Height are the encoded pixel dimensions.
	Width  int `json:"width"`
	Height int `json:"height"`
	// At is the capture timestamp.
	At time.Time `json:"at"`
}

// Status is the observable camera state (served by GET /api/camera).
type Status struct {
	// Enabled reports whether the user enabled capture (persisted intent).
	Enabled bool `json:"enabled"`
	// Running reports whether the native stream is currently active.
	Running bool `json:"running"`
	// Supported reports whether the platform backend can capture at all.
	Supported bool `json:"supported"`
	// Platform is the backend name ("screencapturekit", "unsupported", ...).
	Platform string `json:"platform"`
	// Error is the last fatal capture error, if any.
	Error string `json:"error,omitempty"`
	// FPS is the measured encode rate over the recent window.
	FPS float64 `json:"fps"`
	// Options are the active capture parameters.
	Options Options `json:"options"`
	// Captured/Encoded/EncodeErrors count raw frames, published frames and
	// encoder failures since the manager started.
	Captured     uint64 `json:"captured"`
	Encoded      uint64 `json:"encoded"`
	EncodeErrors uint64 `json:"encodeErrors"`
	// Dropped counts frames dropped by backpressure (ring overflow + slow
	// subscribers).
	Dropped uint64 `json:"dropped"`
	// FrameBytes/FrameWidth/FrameHeight describe the latest encoded frame.
	FrameBytes  int `json:"frameBytes"`
	FrameWidth  int `json:"frameWidth"`
	FrameHeight int `json:"frameHeight"`
	// StartedAt/LastFrameAt are zero until the stream starts / delivers.
	StartedAt   time.Time `json:"startedAt,omitempty"`
	LastFrameAt time.Time `json:"lastFrameAt,omitempty"`
}
