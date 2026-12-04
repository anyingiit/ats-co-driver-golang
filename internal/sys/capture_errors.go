package sys

import "errors"

// Screen capture port errors shared by every platform implementation.
var (
	// ErrPermission reports that the OS denied the screen recording permission.
	ErrPermission = errors.New("sys: screen recording permission denied")
	// ErrTimeout reports that a native screen capture operation timed out.
	ErrTimeout = errors.New("sys: screen capture timed out")
	// ErrInvalidArgument reports a bad capture request (missing window, ...).
	ErrInvalidArgument = errors.New("sys: invalid screen capture argument")
	// ErrCaptureFailed reports a generic native screen capture failure.
	ErrCaptureFailed = errors.New("sys: screen capture failed")
	// ErrPlatformInit reports that platform capture init did not run on the
	// main thread (ScreenCaptureKit requires a WindowServer connection).
	ErrPlatformInit = errors.New("sys: screen capture platform init failed")
)
