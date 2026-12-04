package sys

import (
	"fmt"
	"unsafe"
)

// This file holds every branch of the ScreenCaptureKit bridge that does not
// need cgo. The cgo wrappers in capture_bridge_seams_darwin.go only marshal
// values in and out; all decisions (error mapping, empty results, frame status,
// session lookup) happen here, so they are unit-tested on every platform —
// including headless CI, where a live SCStream is impossible.

// nativeWindow is one raw window record from the bridge.
type nativeWindow struct {
	id       uint32
	pid      int32
	width    int32
	height   int32
	onScreen bool
	app      string
	title    string
}

// nativeDisplay is one raw display record from the bridge.
type nativeDisplay struct {
	id     uint32
	width  int32
	height int32
}

// nativeFrame is one frame pulled from the bridge.
type nativeFrame struct {
	data   []byte
	width  int
	height int
	stride int
	status int
}

// nativeSession is an opaque native capture session. Keeping it an interface
// value (rather than a uintptr) means the Go code never converts a uintptr back
// to unsafe.Pointer, so go vet stays clean; the real bridge stores the typed
// session pointer and tests store their own fake token.
type nativeSession interface {
	// nativeSessionToken identifies the session kind for diagnostics.
	nativeSessionToken() string
}

// cSession is the production token holding the native session pointer. The
// pointer is an unsafe.Pointer so this value type (and the lookup/clear logic
// below) can live outside the cgo file and be covered on every platform.
type cSession struct{ ptr unsafe.Pointer }

func (*cSession) nativeSessionToken() string { return "screencapturekit" }

// sessionPtrOf returns the native pointer of a session token, or nil when the
// token did not come from this bridge. Native calls treat nil as BAD_ARG.
func sessionPtrOf(sess nativeSession) unsafe.Pointer {
	cs, ok := sess.(*cSession)
	if !ok {
		return nil
	}
	return cs.ptr
}

// clearSessionPtr forgets the native pointer after a session is stopped so a
// double stop cannot touch freed native memory.
func clearSessionPtr(sess nativeSession) {
	cs, ok := sess.(*cSession)
	if !ok {
		return
	}
	cs.ptr = nil
}

// convertWindows maps raw window records onto port values.
func convertWindows(raw []nativeWindow) []CaptureWindow {
	wins := make([]CaptureWindow, 0, len(raw))
	for _, it := range raw {
		wins = append(wins, captureWindowFromNative(it.id, it.pid, it.width, it.height, it.onScreen, it.app, it.title))
	}
	return wins
}

// convertDisplays maps raw display records onto port values.
func convertDisplays(raw []nativeDisplay) []CaptureDisplay {
	list := make([]CaptureDisplay, 0, len(raw))
	for _, it := range raw {
		list = append(list, captureDisplayFromNative(it.id, it.width, it.height))
	}
	return list
}

// nativeCode maps an SCK_ERR_* status onto the port's sentinel errors.
func nativeCode(code int, msg string) error {
	switch code {
	case 0: // SCK_OK
		return nil
	case -1: // SCK_ERR_UNAVAILABLE
		return fmt.Errorf("%w: %s", ErrUnsupported, msg)
	case -2: // SCK_ERR_PERMISSION
		return fmt.Errorf("%w: %s", ErrPermission, msg)
	case -4: // SCK_ERR_TIMEOUT
		return fmt.Errorf("%w: %s", ErrTimeout, msg)
	case -5: // SCK_ERR_BAD_ARG
		return fmt.Errorf("%w: %s", ErrInvalidArgument, msg)
	case -7: // SCK_ERR_PLATFORM
		return fmt.Errorf("%w: %s", ErrPlatformInit, msg)
	default: // SCK_ERR_OBJC / SCK_ERR_STREAM / unknown
		return fmt.Errorf("%w: %s", ErrCaptureFailed, msg)
	}
}

// bridgeWindows turns a bridge enumeration result into port values.
func bridgeWindows(raw []nativeWindow, code int, msg string) ([]CaptureWindow, error) {
	if err := nativeCode(code, msg); err != nil {
		return nil, err
	}
	return convertWindows(raw), nil
}

// bridgeDisplays turns a bridge enumeration result into port values.
func bridgeDisplays(raw []nativeDisplay, code int, msg string) ([]CaptureDisplay, error) {
	if err := nativeCode(code, msg); err != nil {
		return nil, err
	}
	return convertDisplays(raw), nil
}

// bridgePull turns a bridge pull result into the sink protocol: 1 = frame,
// 0 = no frame yet, error = stream failure.
func bridgePull(nf nativeFrame, code int, msg string) (CaptureFrame, int, error) {
	if code != 0 && code != 1 {
		return CaptureFrame{}, 0, nativeCode(code, msg)
	}
	if nf.status != 1 {
		return CaptureFrame{}, 0, nil
	}
	return CaptureFrame{Data: nf.data, Width: nf.width, Height: nf.height, Stride: nf.stride}, 1, nil
}

// bridgeStop maps a bridge stop status onto an error.
func bridgeStop(code int) error {
	if code == 0 {
		return nil
	}
	return nativeCode(code, "stop failed")
}
