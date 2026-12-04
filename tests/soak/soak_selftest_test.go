package soak

// Fast, always-on tests for the soak harness itself. The 30-minute run is
// env-gated (CODRIVER_SOAK=1) and cannot execute in a normal CI pass, so the
// measurement and verdict logic is unit-tested here instead: thresholds,
// warm-up exclusion, frame-rate windowing, RSS/fd readers and the WebSocket
// frame helpers used by the fake plugin and dashboard clients.

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func sampleSeries(n int, rss0, rssStep int64, frames int64) []soakSample {
	out := make([]soakSample, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, soakSample{
			At:        time.Duration(i+1) * 10 * time.Second,
			RSSKB:     rss0 + int64(i)*rssStep,
			Goroutine: 30,
			FDs:       20,
			Frames10s: frames,
		})
	}
	return out
}

func TestBuildReportStable(t *testing.T) {
	samples := sampleSeries(12, 100_000, 0, 400)
	final := soakSample{At: 125 * time.Second, RSSKB: 100_000, Goroutine: 30, FDs: 20}
	rep := buildReport(2*time.Minute, 10*time.Second, 8, samples, final)
	if !rep.OK || len(rep.Failures) != 0 {
		t.Fatalf("stable run must pass: %+v", rep.Failures)
	}
	if rep.RSSGrowthKB != 0 || rep.GoroutineGrowth != 0 || rep.FDGrowth != 0 {
		t.Fatalf("growth: %+v", rep)
	}
	if rep.FPSRatio < 0.99 || rep.FPSRatio > 1.01 {
		t.Fatalf("fps ratio: %v", rep.FPSRatio)
	}
	if rep.First.At != 20*time.Second || rep.Last.At != 125*time.Second {
		t.Fatalf("window: first=%v last=%v", rep.First.At, rep.Last.At)
	}
}

func TestBuildReportWarmupExcluded(t *testing.T) {
	// First sample is the warm-up; steady state starts at sample[1].
	samples := sampleSeries(5, 100_000, 0, 400)
	samples[0].RSSKB = 90_000
	final := soakSample{At: 55 * time.Second, RSSKB: 100_000, Goroutine: 30, FDs: 20}
	rep := buildReport(50*time.Second, 10*time.Second, 8, samples, final)
	if rep.First.RSSKB != 100_000 {
		t.Fatalf("warm-up sample must be excluded, first rss=%d", rep.First.RSSKB)
	}
	if !rep.OK {
		t.Fatalf("unexpected failures: %v", rep.Failures)
	}
}

func TestBuildReportRSSLeak(t *testing.T) {
	// +2 MB/min over a 5-minute window must fail the slope gate.
	samples := sampleSeries(30, 100_000, 341, 400) // 341 KB per 10s ~ 2 MB/min
	final := soakSample{At: 305 * time.Second, RSSKB: 100_000 + 29*341, Goroutine: 30, FDs: 20}
	rep := buildReport(5*time.Minute, 10*time.Second, 8, samples, final)
	if rep.OK {
		t.Fatalf("leak must fail: %+v", rep)
	}
	found := false
	for _, f := range rep.Failures {
		if strings.Contains(f, "RSS slope") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing RSS slope failure: %v", rep.Failures)
	}
}

func TestBuildReportShortRunSkipsSlopeGate(t *testing.T) {
	// Under 2 minutes the slope gate is not meaningful; only absolute growth +
	// leak counters apply. +9% growth over 40s passes.
	samples := sampleSeries(4, 100_000, 3_000, 400)
	final := soakSample{At: 45 * time.Second, RSSKB: 118_000, Goroutine: 30, FDs: 20}
	rep := buildReport(40*time.Second, 10*time.Second, 8, samples, final)
	for _, f := range rep.Failures {
		if strings.Contains(f, "RSS slope") {
			t.Fatalf("short run must not gate the slope: %v", rep.Failures)
		}
	}
	if !rep.OK {
		t.Fatalf("short run should pass: %v", rep.Failures)
	}
}

func TestBuildReportGoroutineAndFDLeaks(t *testing.T) {
	samples := sampleSeries(12, 100_000, 0, 400)
	final := soakSample{At: 125 * time.Second, RSSKB: 100_000, Goroutine: 60, FDs: 60}
	rep := buildReport(2*time.Minute, 10*time.Second, 8, samples, final)
	if rep.OK {
		t.Fatal("goroutine/fd leaks must fail")
	}
	var got []string
	for _, f := range rep.Failures {
		got = append(got, f)
	}
	joined := strings.Join(got, "; ")
	if !strings.Contains(joined, "goroutine growth") || !strings.Contains(joined, "fd growth") {
		t.Fatalf("failures: %v", rep.Failures)
	}
}

func TestBuildReportFPSDecay(t *testing.T) {
	samples := sampleSeries(12, 100_000, 0, 400)
	// The final samples deliver half the frames.
	samples[len(samples)-1].Frames10s = 200
	samples[len(samples)-2].Frames10s = 200
	samples[len(samples)-3].Frames10s = 200
	final := soakSample{At: 125 * time.Second, RSSKB: 100_000, Goroutine: 30, FDs: 20}
	rep := buildReport(2*time.Minute, 10*time.Second, 8, samples, final)
	if rep.OK {
		t.Fatal("fps decay must fail")
	}
	found := false
	for _, f := range rep.Failures {
		if strings.Contains(f, "frame rate decayed") {
			found = true
		}
	}
	if !found {
		t.Fatalf("failures: %v", rep.Failures)
	}
}

func TestFrameWindowRates(t *testing.T) {
	if a, b := frameWindowRates(nil); a != 0 || b != 0 {
		t.Fatalf("empty series: %v %v", a, b)
	}
	if a, b := frameWindowRates([]soakSample{{At: time.Second, Frames10s: 100}}); a != 0 || b != 0 {
		t.Fatalf("single sample: %v %v", a, b)
	}
	samples := sampleSeries(4, 0, 0, 100)
	a, b := frameWindowRates(samples)
	// window = 2 intervals = 20s, 2 samples -> 200 frames / 20s = 10/s
	if a != b || a <= 0 {
		t.Fatalf("rates: %v %v", a, b)
	}
}

func TestReadersReportNonZero(t *testing.T) {
	if rss := processRSSKB(t); rss <= 0 {
		t.Fatalf("RSS reader returned %d KB", rss)
	}
	// fd counting needs lsof on macOS / /proc on Linux; both exist on the hosts
	// the soak runs on. If neither is available the helper returns 0 and the
	// report simply has no fd growth (assert that contract, don't fail).
	if fds := fdCount(t); fds < 0 {
		t.Fatalf("fd reader returned %d", fds)
	}
}

func TestSoakDurationEnv(t *testing.T) {
	t.Setenv("CODRIVER_SOAK_DURATION", "2m30s")
	if got := soakDuration(t); got != 150*time.Second {
		t.Fatalf("duration: %v", got)
	}
	t.Setenv("CODRIVER_SOAK_DURATION", "")
	if got := soakDuration(t); got != 30*time.Minute {
		t.Fatalf("default duration: %v", got)
	}
}

func TestMax64(t *testing.T) {
	if max64(3, 5) != 5 || max64(5, 3) != 5 || max64(-1, 0) != 0 {
		t.Fatal("max64")
	}
}

func TestFrameHelpers(t *testing.T) {
	var buf bytes.Buffer
	// short payload
	if err := writeFrame(&buf, 0x1, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if buf.Bytes()[0] != 0x81 || buf.Bytes()[1] != 5 {
		t.Fatalf("short frame header: %v", buf.Bytes()[:2])
	}
	// medium payload (16-bit length)
	buf.Reset()
	payload := make([]byte, 200)
	if err := writeFrame(&buf, 0x2, payload); err != nil {
		t.Fatal(err)
	}
	if buf.Bytes()[1] != 126 {
		t.Fatalf("medium frame length marker: %d", buf.Bytes()[1])
	}
	// masked client frame
	buf.Reset()
	if err := writeMaskedText(&buf, []byte("abc")); err != nil {
		t.Fatal(err)
	}
	if buf.Bytes()[0] != 0x81 || buf.Bytes()[1] != 0x83 {
		t.Fatalf("masked frame header: %v", buf.Bytes()[:2])
	}
	// read it back: server frames are unmasked, so rebuild an unmasked one
	buf.Reset()
	if err := writeFrame(&buf, 0x1, []byte("payload")); err != nil {
		t.Fatal(err)
	}
	op, got, err := readFrame(bufio.NewReader(&buf))
	if err != nil || op != 0x1 || string(got) != "payload" {
		t.Fatalf("readFrame: %v %q %v", op, got, err)
	}
	// 64-bit length frame
	buf.Reset()
	buf.Write([]byte{0x81, 127, 0, 0, 0, 0, 0, 0, 0, 3, 'a', 'b', 'c'})
	op, got, err = readFrame(bufio.NewReader(&buf))
	if err != nil || op != 0x1 || string(got) != "abc" {
		t.Fatalf("readFrame 64-bit: %v %q %v", op, got, err)
	}
	// truncated frame
	if _, _, err := readFrame(bufio.NewReader(bytes.NewReader([]byte{0x81}))); err == nil {
		t.Fatal("truncated frame must error")
	}
}

func TestFakePluginServesHandshakeAndFrames(t *testing.T) {
	plugin := newFakePlugin(t)
	defer plugin.Close()
	if !strings.HasPrefix(plugin.URL(), "ws://127.0.0.1:") {
		t.Fatalf("plugin URL: %s", plugin.URL())
	}
	addr := strings.TrimSuffix(strings.TrimPrefix(plugin.URL(), "ws://"), "/ws")
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("GET /ws HTTP/1.1\r\nHost: " + addr + "\r\n\r\n"))
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil || !strings.Contains(status, "101") {
		t.Fatalf("handshake: %q %v", status, err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	op, payload, err := readFrame(br)
	if err != nil || op != 0x1 || !strings.Contains(string(payload), "truck.speed") {
		t.Fatalf("telemetry frame: %v %q %v", op, payload, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for atomic.LoadInt64(&plugin.frames) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if atomic.LoadInt64(&plugin.frames) == 0 {
		t.Fatal("fake plugin did not count frames")
	}
}

func TestRunSoakClientRejectsBadEndpoint(t *testing.T) {
	var errs atomic.Int64
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	runSoakClient(ctx, "ws://127.0.0.1:1/ws", 0, new(atomic.Int64), &errs)
	if errs.Load() == 0 {
		t.Fatal("unreachable endpoint must be counted as an error")
	}
}

func TestWriteSoakReport(t *testing.T) {
	report := buildReport(time.Minute, 10*time.Second, 8, sampleSeries(3, 1000, 0, 10), soakSample{At: 40 * time.Second, RSSKB: 1000})
	writeSoakReport(t, report)
	// The stable "latest" pointer must exist and decode.
	raw, err := os.ReadFile("../../tests/reports/soak/latest.json")
	if err != nil {
		t.Skipf("soak report dir not writable from this cwd: %v", err)
	}
	if !bytes.Contains(raw, []byte("codriver/soak/v1")) {
		t.Fatalf("report contents: %s", raw[:min(len(raw), 200)])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var _ = runtime.NumGoroutine
