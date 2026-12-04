package sys

import "testing"

func TestCaptureWindowFromNative(t *testing.T) {
	w := captureWindowFromNative(42, 4242, 1440, 900, true, "ATS", "American Truck Simulator")
	want := CaptureWindow{ID: 42, PID: 4242, App: "ATS", Title: "American Truck Simulator", Width: 1440, Height: 900, OnScreen: true}
	if w != want {
		t.Fatalf("window = %+v want %+v", w, want)
	}
	off := captureWindowFromNative(1, 2, 0, 0, false, "", "")
	if off.OnScreen || off.Width != 0 {
		t.Fatalf("window = %+v", off)
	}
}

func TestCaptureDisplayFromNative(t *testing.T) {
	d := captureDisplayFromNative(1, 3024, 1964)
	if d != (CaptureDisplay{ID: 1, Width: 3024, Height: 1964}) {
		t.Fatalf("display = %+v", d)
	}
}
