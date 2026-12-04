// Package capture is the rear-camera end-to-end test suite: it wires the
// capture orchestrator to the camera HTTP API and drives the wire protocol the
// web dashboard consumes (status/switch/window enumeration/snapshot/MJPEG).
//
// The platform ScreenCaptureKit backend is replaced by a scripted fake so the
// full pipeline runs headless and deterministically; the real native backend is
// covered separately by internal/sys's darwin tests plus the manual real-Mac
// validation recorded in the module report.
package capture
