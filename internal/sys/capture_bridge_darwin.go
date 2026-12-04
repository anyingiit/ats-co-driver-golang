//go:build darwin && cgo

package sys

// The bridge-facing helpers used by defaultNativeBridge. Each one delegates to
// the swappable cgo seam and then to the cgo-free decision helpers, so this
// file stays branch-light and the branches are covered on every platform.

// captureBridgeWindows enumerates shareable windows.
func captureBridgeWindows() ([]CaptureWindow, error) {
	raw, code, msg := cgoListWindows()
	return bridgeWindows(raw, code, msg)
}

// captureBridgeDisplays enumerates shareable displays.
func captureBridgeDisplays() ([]CaptureDisplay, error) {
	raw, code, msg := cgoListDisplays()
	return bridgeDisplays(raw, code, msg)
}

// captureBridgeStart starts a native capture session.
func captureBridgeStart(cfg CaptureStreamConfig) (nativeSession, error) {
	session, code, msg := cgoStartSession(cfg)
	if err := nativeCode(code, msg); err != nil {
		return nil, err
	}
	return session, nil
}

// captureBridgePull pulls one frame and maps the status onto the sink protocol.
func captureBridgePull(sess nativeSession, timeoutMS int) (CaptureFrame, int, error) {
	nf, code, msg := cgoPullSession(sess, timeoutMS)
	return bridgePull(nf, code, msg)
}

// captureBridgeStop stops a native capture session.
func captureBridgeStop(sess nativeSession) error {
	return bridgeStop(cgoStopSession(sess))
}
