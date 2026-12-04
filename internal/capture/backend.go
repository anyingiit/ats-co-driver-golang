package capture

import (
	"fmt"
	"time"

	"ats-co-driver/internal/sys"
)

// Backend is the platform capture port used by the orchestration layer. It is
// a thin adapter over sys.ScreenCapture (ADR-026): tests inject a fake to cover
// every branch headless, production uses the ScreenCaptureKit implementation.
type Backend interface {
	// Name identifies the backend ("screencapturekit", "unsupported", ...).
	Name() string
	// Available reports whether the platform can capture at all.
	Available() bool
	// Init prepares the platform (must run on the main thread on macOS).
	Init() error
	// Windows lists shareable windows.
	Windows() ([]Window, error)
	// Displays lists shareable displays.
	Displays() ([]Display, error)
	// Start begins streaming raw frames for opts into sink.
	Start(opts Options, sink FrameSink) error
	// Stop ends the active stream (no-op when idle).
	Stop() error
}

// FrameSink receives raw native frames and stream errors.
type FrameSink interface {
	// Frame delivers one raw frame.
	Frame(raw RawFrame)
	// Error reports a fatal stream error.
	Error(err error)
}

// sysBackend adapts the sys.ScreenCapture port to the capture Backend.
type sysBackend struct {
	port sys.ScreenCapture
	now  func() time.Time
}

// NewSysBackend wraps a sys.ScreenCapture port as a capture Backend.
func NewSysBackend(port sys.ScreenCapture) Backend {
	if port == nil {
		port = sys.NewScreenCapture()
	}
	return &sysBackend{port: port, now: time.Now}
}

func (b *sysBackend) Name() string { return b.port.Platform() }

func (b *sysBackend) Available() bool { return b.port.Supported() }

func (b *sysBackend) Init() error { return b.port.Init() }

func (b *sysBackend) Windows() ([]Window, error) {
	wins, err := b.port.Windows()
	if err != nil {
		return nil, err
	}
	out := make([]Window, 0, len(wins))
	for _, w := range wins {
		out = append(out, Window{
			ID:       w.ID,
			PID:      w.PID,
			App:      w.App,
			Title:    w.Title,
			Width:    w.Width,
			Height:   w.Height,
			OnScreen: w.OnScreen,
		})
	}
	return out, nil
}

func (b *sysBackend) Displays() ([]Display, error) {
	list, err := b.port.Displays()
	if err != nil {
		return nil, err
	}
	out := make([]Display, 0, len(list))
	for _, d := range list {
		out = append(out, Display{ID: d.ID, Width: d.Width, Height: d.Height})
	}
	return out, nil
}

func (b *sysBackend) Start(opts Options, sink FrameSink) error {
	if sink == nil {
		return fmt.Errorf("%w: nil frame sink", ErrInvalidOptions)
	}
	return b.port.StartCapture(sys.CaptureStreamConfig{
		WindowID:    opts.WindowID,
		DisplayID:   opts.DisplayID,
		FPS:         opts.FPS,
		TargetWidth: opts.TargetWidth,
	}, &sysSink{sink: sink, now: b.now})
}

func (b *sysBackend) Stop() error { return b.port.StopCapture() }

// sysSink adapts the sys.CaptureStream callback surface to a FrameSink.
type sysSink struct {
	sink FrameSink
	now  func() time.Time
}

func (s *sysSink) OnCaptureFrame(frame sys.CaptureFrame) {
	s.sink.Frame(RawFrame{
		Data:   frame.Data,
		Width:  frame.Width,
		Height: frame.Height,
		Stride: frame.Stride,
		At:     s.now(),
	})
}

func (s *sysSink) OnCaptureError(err error) { s.sink.Error(err) }

var _ Backend = (*sysBackend)(nil)
