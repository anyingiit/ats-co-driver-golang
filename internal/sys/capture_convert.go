package sys

// captureWindowFromNative converts the raw window fields into a port value.
// It is shared by the darwin cgo adapter and its tests, and stays cgo-free so
// the conversion rules are covered on every platform.
func captureWindowFromNative(id uint32, pid int32, width, height int32, onScreen bool, app, title string) CaptureWindow {
	return CaptureWindow{
		ID:       id,
		PID:      pid,
		App:      app,
		Title:    title,
		Width:    int(width),
		Height:   int(height),
		OnScreen: onScreen,
	}
}

// captureDisplayFromNative converts the raw display fields into a port value.
func captureDisplayFromNative(id uint32, width, height int32) CaptureDisplay {
	return CaptureDisplay{ID: id, Width: int(width), Height: int(height)}
}
