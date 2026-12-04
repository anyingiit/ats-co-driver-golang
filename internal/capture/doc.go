// Package capture is the rear-camera capture module: it streams a screen
// region (the game window by default) as low-latency JPEG frames for the web
// dashboard rear-view mirror (REQ-UIAPI camera extension).
//
// Architecture (ADR-026): the orchestration layer in this package is pure Go
// and platform independent. The only platform-specific part is the Backend,
// selected by build tags:
//
//   - platform_darwin.go  (darwin && cgo)  ScreenCaptureKit (macOS 12.3+)
//   - platform_stub.go    (!darwin || !cgo) returns ErrUnsupported
//
// Everything that can be tested headless lives in this package and is covered
// by unit tests: options validation, the frame ring buffer, backpressure/frame
// dropping, the BGRA->RGBA + JPEG encoder, the capture manager state machine
// and error propagation. The platform backend is a thin adapter over the cgo
// bridge (sck_bridge.h/sck_bridge.c); its Go side maps native results/errors
// onto the types below and is exercised through injectable native call seams.
//
// Privacy: capture is opt-in. A Manager starts disabled, performs no native
// call (not even window enumeration) until it is explicitly enabled, and stops
// the native stream as soon as it is disabled.
package capture
