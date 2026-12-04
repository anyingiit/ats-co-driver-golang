//go:build !darwin || !cgo

package sys

import (
	"errors"
	"testing"
)

func TestUnsupportedScreenCapture(t *testing.T) {
	port := NewScreenCapture()
	if port.Platform() != "unsupported" {
		t.Fatalf("platform = %q", port.Platform())
	}
	if port.Supported() {
		t.Fatal("unsupported port must report Supported()=false")
	}
	if err := port.Init(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Init err = %v", err)
	}
	if _, err := port.Windows(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Windows err = %v", err)
	}
	if _, err := port.Displays(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Displays err = %v", err)
	}
	if err := port.StartCapture(CaptureStreamConfig{}, nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("StartCapture err = %v", err)
	}
	if err := port.StopCapture(); err != nil {
		t.Fatalf("StopCapture err = %v", err)
	}
}
