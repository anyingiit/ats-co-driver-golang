//go:build !darwin || !cgo

package sys

// NewScreenCapture returns the screen capture port for the host. Screen
// capture is only implemented for macOS (ScreenCaptureKit); every other
// platform gets a stub whose Supported() is false so callers can report a
// clear "not supported here" error instead of panicking.
func NewScreenCapture() ScreenCapture { return unsupportedScreenCapture{} }

type unsupportedScreenCapture struct{}

func (unsupportedScreenCapture) Platform() string { return "unsupported" }
func (unsupportedScreenCapture) Supported() bool  { return false }
func (unsupportedScreenCapture) Init() error      { return ErrUnsupported }
func (unsupportedScreenCapture) Windows() ([]CaptureWindow, error) {
	return nil, ErrUnsupported
}
func (unsupportedScreenCapture) Displays() ([]CaptureDisplay, error) {
	return nil, ErrUnsupported
}
func (unsupportedScreenCapture) StartCapture(CaptureStreamConfig, CaptureStream) error {
	return ErrUnsupported
}
func (unsupportedScreenCapture) StopCapture() error { return nil }
