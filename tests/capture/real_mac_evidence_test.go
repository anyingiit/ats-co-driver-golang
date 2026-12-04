package capture

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"ats-co-driver/internal/capture"
	"ats-co-driver/internal/sys"
)

// Evidence is the real-Mac capture validation record written for the module
// report: one live ScreenCaptureKit measurement plus the Go encoder
// throughput measured on the same host.
type Evidence struct {
	Harness       string          `json:"harness"`
	Host          string          `json:"host"`
	OS            string          `json:"os"`
	Arch          string          `json:"arch"`
	MeasuredAt    time.Time       `json:"measuredAt"`
	Live          *LiveEvidence   `json:"live,omitempty"`
	Encoder       *EncodeEvidence `json:"encoder,omitempty"`
	AcceptanceOK  bool            `json:"acceptanceOk"`
	AcceptanceWhy []string        `json:"acceptanceNotes,omitempty"`
}

// LiveEvidence is one real ScreenCaptureKit -> JPEG pipeline measurement.
type LiveEvidence struct {
	Platform      string  `json:"platform"`
	TargetKind    string  `json:"targetKind"`
	Target        string  `json:"target"`
	Frames        int     `json:"frames"`
	Seconds       float64 `json:"seconds"`
	FPS           float64 `json:"fps"`
	AvgFrameBytes int     `json:"avgFrameBytes"`
	MinFrameBytes int     `json:"minFrameBytes"`
	MaxFrameBytes int     `json:"maxFrameBytes"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	JPEGQuality   int     `json:"jpegQuality"`
	Dropped       uint64  `json:"dropped"`
}

// EncodeEvidence is the Go-side encode throughput (BGRA -> RGBA -> JPEG q60).
type EncodeEvidence struct {
	Frames        int     `json:"frames"`
	Seconds       float64 `json:"seconds"`
	FPS           float64 `json:"fps"`
	AvgEncodeMS   float64 `json:"avgEncodeMs"`
	AvgFrameBytes int     `json:"avgFrameBytes"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
}

// TestRealMacCaptureEvidence runs only when CODRIVER_CAMERA_EVIDENCE is set: it
// needs a real WindowServer session and the screen recording permission. It
// measures the production pipeline (ScreenCaptureKit -> capture.Manager JPEG
// encode) and writes the numbers to CODRIVER_CAMERA_EVIDENCE as JSON.
func TestRealMacCaptureEvidence(t *testing.T) {
	out := os.Getenv("CODRIVER_CAMERA_EVIDENCE")
	if out == "" {
		t.Skip("set CODRIVER_CAMERA_EVIDENCE=<path> to run the real-Mac capture validation")
	}
	if testing.Short() {
		t.Skip("real capture validation is skipped in -short mode")
	}
	port := sys.NewScreenCapture()
	if !port.Supported() {
		t.Skip("screen capture unsupported on this host")
	}
	if err := port.Init(); err != nil {
		t.Skipf("capture platform init unavailable: %v", err)
	}

	opts := capture.Options{FPS: 30, TargetWidth: 640, Quality: 60}
	targetKind, targetName := "display", "primary display"
	if want := os.Getenv("CODRIVER_CAMERA_TARGET_APP"); want != "" {
		wins, err := port.Windows()
		if err != nil {
			t.Skipf("window enumeration unavailable: %v", err)
		}
		found := false
		for _, win := range wins {
			if win.App == want && win.OnScreen {
				opts.WindowID = win.ID
				targetName = fmt.Sprintf("%s / %q (%dx%d)", win.App, win.Title, win.Width, win.Height)
				targetKind = "window"
				found = true
				break
			}
		}
		if !found {
			t.Skipf("target window %q not found (is the game running?)", want)
		}
	} else {
		disps, err := port.Displays()
		if err != nil || len(disps) == 0 {
			t.Skip("no shareable display")
		}
		opts.DisplayID = disps[0].ID
		targetName = fmt.Sprintf("display %dx%d", disps[0].Width, disps[0].Height)
	}

	seconds := 6.0
	if v := os.Getenv("CODRIVER_CAMERA_EVIDENCE_SECONDS"); v != "" {
		var f float64
		if _, err := fmt.Sscanf(v, "%f", &f); err == nil && f >= 2 {
			seconds = f
		}
	}

	live := liveCapture(t, port, opts, targetKind, targetName, seconds)
	enc := encoderThroughput(t, 640, 415, 300)

	ev := Evidence{
		Harness:      "tests/capture.TestRealMacCaptureEvidence",
		Host:         hostName(),
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		MeasuredAt:   time.Now().UTC(),
		Live:         live,
		Encoder:      enc,
		AcceptanceOK: true,
	}
	if live != nil {
		if live.FPS < 25 {
			ev.AcceptanceOK = false
			ev.AcceptanceWhy = append(ev.AcceptanceWhy, fmt.Sprintf("live fps %.1f < 25", live.FPS))
		}
		if live.AvgFrameBytes > 40*1024 {
			ev.AcceptanceOK = false
			ev.AcceptanceWhy = append(ev.AcceptanceWhy, fmt.Sprintf("avg frame %d bytes > 40 KB", live.AvgFrameBytes))
		}
	}
	data, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("write evidence: %v", err)
	}
	if live != nil {
		t.Logf("LIVE  target=%s fps=%.1f frames=%d avg=%dB min=%dB max=%dB %dx%d dropped=%d",
			live.Target, live.FPS, live.Frames, live.AvgFrameBytes, live.MinFrameBytes, live.MaxFrameBytes, live.Width, live.Height, live.Dropped)
	}
	if enc != nil {
		t.Logf("ENCODE frames=%d fps=%.0f avg=%.2fms avgSize=%dB %dx%d", enc.Frames, enc.FPS, enc.AvgEncodeMS, enc.AvgFrameBytes, enc.Width, enc.Height)
	}
	if !ev.AcceptanceOK {
		t.Errorf("acceptance failed: %v", ev.AcceptanceWhy)
	}
}

// liveCapture measures the real ScreenCaptureKit -> manager pipeline.
func liveCapture(t *testing.T, port sys.ScreenCapture, opts capture.Options, kind, name string, seconds float64) *LiveEvidence {
	t.Helper()
	mgr, err := capture.NewManager(capture.Config{Backend: capture.NewSysBackend(port), Options: opts})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer func() { _ = mgr.Close() }()
	sub := mgr.Subscribe(8)
	defer sub.Close()
	if err := mgr.SetEnabled(true); err != nil {
		t.Skipf("capture start unavailable: %v", err)
	}
	start := time.Now()
	deadline := start.Add(time.Duration(seconds * float64(time.Second)))
	var frames, sumBytes, minBytes, maxBytes, width, height int
	minBytes = 1 << 30
	for time.Now().Before(deadline) {
		select {
		case f, open := <-sub.C():
			if !open {
				return nil
			}
			frames++
			n := len(f.JPEG)
			sumBytes += n
			if n < minBytes {
				minBytes = n
			}
			if n > maxBytes {
				maxBytes = n
			}
			width, height = f.Width, f.Height
		case <-time.After(2 * time.Second):
			t.Skip("no frames within 2s (display asleep, locked or capture blocked)")
		}
	}
	elapsed := time.Since(start).Seconds()
	if frames == 0 {
		return nil
	}
	st := mgr.Status()
	return &LiveEvidence{
		Platform:      st.Platform,
		TargetKind:    kind,
		Target:        name,
		Frames:        frames,
		Seconds:       elapsed,
		FPS:           float64(frames) / elapsed,
		AvgFrameBytes: sumBytes / frames,
		MinFrameBytes: minBytes,
		MaxFrameBytes: maxBytes,
		Width:         width,
		Height:        height,
		JPEGQuality:   opts.Quality,
		Dropped:       st.Dropped,
	}
}

// encoderThroughput measures how fast the Go pipeline encodes synthetic frames
// of the given size, isolating the encoder cost from capture cadence.
func encoderThroughput(t *testing.T, width, height, frames int) *EncodeEvidence {
	t.Helper()
	backend := newScripted()
	mgr, err := capture.NewManager(capture.Config{Backend: backend, Options: capture.Options{FPS: 30, TargetWidth: width, Quality: 60}})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer func() { _ = mgr.Close() }()
	if err := mgr.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	sub := mgr.Subscribe(4)
	defer sub.Close()
	raw := bgraFrame(width, height)
	start := time.Now()
	for i := 0; i < frames; i++ {
		backend.push(raw)
		<-sub.C()
	}
	elapsed := time.Since(start).Seconds()
	st := mgr.Status()
	return &EncodeEvidence{
		Frames:        frames,
		Seconds:       elapsed,
		FPS:           float64(frames) / elapsed,
		AvgEncodeMS:   elapsed / float64(frames) * 1000,
		AvgFrameBytes: st.FrameBytes,
		Width:         width,
		Height:        height,
	}
}

func hostName() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}
