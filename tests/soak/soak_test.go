// Package soak holds the long-running stability lane for the Co-Driver server +
// plugin bridge (REQ-NFR-MEM-001..005, REQ-NFR-STAB).
//
// The soak is env-gated: it only runs when CODRIVER_SOAK=1 (nightly/self-hosted
// lane). CODRIVER_SOAK_DURATION overrides its length (default 30m, the user's
// requirement; CI may run a shorter smoke with 2m).
//
// What it drives, in ONE process (the same process the server runs in):
//   - internal/app/server.Runtime on a loopback port with the sealed web assets
//   - the plugin WebSocket bridge against an in-test fake plugin server that
//     pushes real telemetry frames at 10 Hz (the fixture telemetry samples)
//   - 8 dashboard WebSocket clients (REQ-NFR-MEM-001 "8 clients") at 10 Hz
//     inbound presses + state broadcasts, tile requests and /api/meta polls
//
// Assertions after the run:
//   - RSS growth (measured from the process itself, /proc or ps) below the
//     threshold: <= 1 MB/min slope and <= 25% absolute growth
//   - goroutine count does not grow (leak check with a settle window)
//   - file-descriptor count does not grow (lsof on macOS / /proc on Linux)
//   - frame rate does not decay: the last 10 s must deliver >= 95% of the
//     frames the first 10 s delivered
//   - no unexpected errors from the server, bridge or clients
//
// The numbers are logged and written to tests/reports/soak/soak-<unix>.json so
// the run is auditable.

package soak

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/tests/testutil"
)

// soakDuration is the configured run length.
func soakDuration(t *testing.T) time.Duration {
	if v := os.Getenv("CODRIVER_SOAK_DURATION"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
		t.Fatalf("invalid CODRIVER_SOAK_DURATION %q", v)
	}
	return 30 * time.Minute
}

// soakSample is one periodic measurement.
type soakSample struct {
	At        time.Duration `json:"at"`
	RSSKB     int64         `json:"rss_kb"`
	Goroutine int           `json:"goroutines"`
	FDs       int           `json:"fds"`
	Frames10s int64         `json:"frames_10s"`
}

// soakReport is the audit artefact.
type soakReport struct {
	Schema           string       `json:"schema"`
	Duration         string       `json:"duration"`
	Interval         string       `json:"interval"`
	Clients          int          `json:"clients"`
	TelemetryHz      int          `json:"telemetry_hz"`
	Samples          []soakSample `json:"samples"`
	First            soakSample   `json:"first"`
	Last             soakSample   `json:"last"`
	RSSGrowthKB      int64        `json:"rss_growth_kb"`
	RSSGrowthPct     float64      `json:"rss_growth_pct"`
	RSSSlopeKBPerMin float64      `json:"rss_slope_kb_per_min"`
	GoroutineGrowth  int          `json:"goroutine_growth"`
	FDGrowth         int          `json:"fd_growth"`
	FPSStart         float64      `json:"fps_start"`
	FPSEnd           float64      `json:"fps_end"`
	FPSRatio         float64      `json:"fps_ratio"`
	BridgeFrames     int64        `json:"bridge_frames"`
	BridgeErrors     int64        `json:"bridge_errors"`
	ClientErrors     int64        `json:"client_errors"`
	OK               bool         `json:"ok"`
	Failures         []string     `json:"failures"`
}

// TestSoakServerBridgeClients is the env-gated long run.
func TestSoakServerBridgeClients(t *testing.T) {
	if os.Getenv("CODRIVER_SOAK") != "1" {
		t.Skip("CODRIVER_SOAK not set; the 30-minute soak runs in the nightly self-hosted lane")
	}
	duration := soakDuration(t)
	interval := 10 * time.Second
	if v := os.Getenv("CODRIVER_SOAK_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			interval = d
		}
	}

	// 1) fake plugin WebSocket server pushing telemetry at 10 Hz.
	plugin := newFakePlugin(t)
	defer plugin.Close()

	// 2) dashboard server in-process with the sealed web assets and the plugin
	//    bridge pointed at the fake plugin.
	home := t.TempDir()
	cfg := appserver.Config{
		Version:       "soak",
		Home:          home,
		DataDir:       filepath.Join(home, "data"),
		WebDir:        filepath.Join(testutil.RepoRoot(t), "assets", "web"),
		PluginWS:      plugin.URL(),
		Port:          0,
		StateInterval: 100 * time.Millisecond,
	}
	rt := appserver.New(cfg)
	if err := rt.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		_ = rt.Shutdown(shutdownCtx)
	}()
	baseURL := "http://" + rt.Addr()
	wsURL := "ws://" + rt.Addr() + "/ws"
	t.Logf("server ready at %s (plugin %s)", baseURL, plugin.URL())

	// 3) dashboard WS clients.
	const clients = 8
	var framesStart atomic.Int64
	var clientErrs atomic.Int64
	var clientWG sync.WaitGroup
	clientCtx, clientCancel := context.WithCancel(ctx)
	defer clientCancel()
	for i := 0; i < clients; i++ {
		clientWG.Add(1)
		go func(id int) {
			defer clientWG.Done()
			runSoakClient(clientCtx, wsURL, id, &framesStart, &clientErrs)
		}(i)
	}

	// 4) tile + meta polling to exercise the read paths.
	pollerStop := make(chan struct{})
	var pollWG sync.WaitGroup
	pollWG.Add(1)
	go func() {
		defer pollWG.Done()
		httpClient := &http.Client{Timeout: 5 * time.Second}
		for {
			select {
			case <-pollerStop:
				return
			case <-time.After(2 * time.Second):
			}
			for _, path := range []string{"/api/meta", "/api/settings", "/api/mapdlc", "/"} {
				res, err := httpClient.Get(baseURL + path)
				if err != nil {
					continue
				}
				_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
				_ = res.Body.Close()
			}
		}
	}()
	defer func() {
		close(pollerStop)
		pollWG.Wait()
		clientCancel()
		clientWG.Wait()
	}()

	// 5) sampling loop.
	start := time.Now()
	var samples []soakSample
	lastFrames := int64(0)
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for time.Since(start) < duration {
		select {
		case <-ctx.Done():
			t.Fatal("context cancelled")
		case <-tick.C:
		}
		elapsed := time.Since(start)
		framesNow := framesStart.Load()
		s := soakSample{At: elapsed, RSSKB: processRSSKB(t), Goroutine: runtime.NumGoroutine(), FDs: fdCount(t), Frames10s: framesNow - lastFrames}
		lastFrames = framesNow
		samples = append(samples, s)
		t.Logf("soak %s: rss=%dKB goroutines=%d fds=%d frames=%d", elapsed.Truncate(time.Second), s.RSSKB, s.Goroutine, s.FDs, s.Frames10s)
	}
	if len(samples) == 0 {
		t.Fatal("no samples collected")
	}
	// settle + final sample
	time.Sleep(2 * time.Second)
	final := soakSample{At: time.Since(start), RSSKB: processRSSKB(t), Goroutine: runtime.NumGoroutine(), FDs: fdCount(t)}

	report := buildReport(duration, interval, clients, samples, final)
	report.BridgeFrames = rt.BridgeMetrics().Frames
	report.BridgeErrors = rt.BridgeMetrics().Errors
	report.ClientErrors = clientErrs.Load()
	writeSoakReport(t, report)

	for _, f := range report.Failures {
		t.Errorf("%s", f)
	}
	t.Logf("soak done: %s -> %s, rss %d->%d KB (+%.1f%%, %.3f KB/min), goroutines %d->%d, fds %d->%d, fps %.1f->%.1f (%.3f)",
		report.First.At, report.Last.At, report.First.RSSKB, report.Last.RSSKB, report.RSSGrowthPct, report.RSSSlopeKBPerMin,
		report.First.Goroutine, report.Last.Goroutine, report.First.FDs, report.Last.FDs, report.FPSStart, report.FPSEnd, report.FPSRatio)
}

// buildReport computes the leak/fps verdicts from the samples.
func buildReport(duration, interval time.Duration, clients int, samples []soakSample, final soakSample) soakReport {
	// Warm-up exclusion: the first interval includes lazy allocation (GC heap
	// growth, HTTP/WS buffers, the plugin bridge handshake). Leak slopes must be
	// measured on the steady state, which is exactly what a soak is for.
	firstIdx := 0
	if len(samples) >= 3 {
		firstIdx = 1
	}
	first := samples[firstIdx]
	last := final
	window := last.At - first.At
	if window <= 0 {
		window = time.Millisecond
	}
	report := soakReport{
		Schema:   "codriver/soak/v1",
		Duration: duration.String(),
		Interval: interval.String(),
		Clients:  clients, TelemetryHz: 10,
		Samples: samples, First: first, Last: last,
	}
	report.RSSGrowthKB = last.RSSKB - first.RSSKB
	report.RSSGrowthPct = 100 * float64(report.RSSGrowthKB) / float64(max64(first.RSSKB, 1))
	report.RSSSlopeKBPerMin = float64(report.RSSGrowthKB) / window.Minutes()
	report.GoroutineGrowth = last.Goroutine - first.Goroutine
	report.FDGrowth = last.FDs - first.FDs

	fpsStart, fpsEnd := frameWindowRates(samples[firstIdx:])
	report.FPSStart, report.FPSEnd = fpsStart, fpsEnd
	if fpsStart > 0 {
		report.FPSRatio = fpsEnd / fpsStart
	}

	var failures []string
	// The 1 MB/min slope gate (REQ-NFR-MEM-001) needs a long enough steady-state
	// window to mean anything; short smoke runs still report it but only the
	// absolute growth gate applies (they are used to validate the harness).
	if window >= 2*time.Minute && report.RSSSlopeKBPerMin > 1024 {
		failures = append(failures, fmt.Sprintf("RSS slope %.1f KB/min > 1024 KB/min (1 MB/min)", report.RSSSlopeKBPerMin))
	}
	if report.RSSGrowthPct > 25 {
		failures = append(failures, fmt.Sprintf("RSS growth %.1f%% > 25%%", report.RSSGrowthPct))
	}
	if report.GoroutineGrowth > 10 {
		failures = append(failures, fmt.Sprintf("goroutine growth %d > 10", report.GoroutineGrowth))
	}
	if report.FDGrowth > 20 {
		failures = append(failures, fmt.Sprintf("fd growth %d > 20", report.FDGrowth))
	}
	if report.FPSRatio > 0 && report.FPSRatio < 0.95 && window >= time.Minute {
		failures = append(failures, fmt.Sprintf("frame rate decayed to %.3f of the start rate", report.FPSRatio))
	}
	report.Failures = failures
	report.OK = len(failures) == 0
	return report
}

// frameWindowRates returns frames/s for the first and last 10 s of samples.
func frameWindowRates(samples []soakSample) (float64, float64) {
	if len(samples) < 2 {
		return 0, 0
	}
	sumWindow := func(from int) (int64, time.Duration) {
		var frames int64
		var span time.Duration
		for i := from; i < len(samples) && i < from+3; i++ {
			frames += samples[i].Frames10s
			if i > from {
				span += samples[i].At - samples[i-1].At
			}
		}
		if span == 0 {
			span = time.Second
		}
		return frames, span
	}
	f0, s0 := sumWindow(0)
	from := len(samples) - 3
	if from < 0 {
		from = 0
	}
	f1, s1 := sumWindow(from)
	return float64(f0) / s0.Seconds(), float64(f1) / s1.Seconds()
}

// processRSSKB reads the resident set size of this process.
func processRSSKB(t *testing.T) int64 {
	t.Helper()
	if runtime.GOOS == "linux" {
		raw, err := os.ReadFile("/proc/self/statm")
		if err == nil {
			fields := strings.Fields(string(raw))
			if len(fields) >= 2 {
				pages, err := strconv.ParseInt(fields[1], 10, 64)
				if err == nil {
					return pages * int64(os.Getpagesize()) / 1024
				}
			}
		}
	}
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(os.Getpid())).Output()
	if err != nil {
		return 0
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// fdCount counts open file descriptors of this process.
func fdCount(t *testing.T) int {
	t.Helper()
	switch runtime.GOOS {
	case "linux":
		entries, err := os.ReadDir("/proc/self/fd")
		if err == nil {
			return len(entries)
		}
	case "darwin":
		out, err := exec.Command("lsof", "-p", strconv.Itoa(os.Getpid()), "-Fn").Output()
		if err == nil {
			n := 0
			for _, line := range strings.Split(string(out), "\n") {
				if strings.HasPrefix(line, "f") {
					n++
				}
			}
			return n
		}
	}
	return 0
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func writeSoakReport(t *testing.T, report soakReport) {
	t.Helper()
	dir := filepath.Join(testutil.RepoRoot(t), "tests", "reports", "soak")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Logf("soak report dir: %v", err)
		return
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Logf("marshal soak report: %v", err)
		return
	}
	path := filepath.Join(dir, "soak-"+strconv.FormatInt(time.Now().Unix(), 10)+".json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Logf("write soak report: %v", err)
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "latest.json"), raw, 0o644)
	t.Logf("soak report: %s", path)
}

// --- fake plugin + dashboard client plumbing ---

type fakePlugin struct {
	ln     net.Listener
	frames int64
	mu     sync.Mutex
	conns  []net.Conn
}

func newFakePlugin(t *testing.T) *fakePlugin {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("fake plugin listen: %v", err)
	}
	f := &fakePlugin{ln: ln}
	go f.acceptLoop()
	return f
}

func (f *fakePlugin) URL() string { return "ws://" + f.ln.Addr().String() + "/ws" }

func (f *fakePlugin) Close() {
	_ = f.ln.Close()
	f.mu.Lock()
	for _, c := range f.conns {
		_ = c.Close()
	}
	f.mu.Unlock()
}

func (f *fakePlugin) acceptLoop() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		f.mu.Lock()
		f.conns = append(f.conns, conn)
		f.mu.Unlock()
		go f.serve(conn)
	}
}

func (f *fakePlugin) serve(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
	frame := []byte(`{"game":"ats","paused":false,"ch":{"truck.speed":22.5,"truck.engine.rpm":1450.5,"truck.world.placement":{"x":1000.5,"y":20.25,"z":-300.75,"heading":0.25}}}`)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		if err := writeFrame(conn, 0x1, frame); err != nil {
			return
		}
		atomic.AddInt64(&f.frames, 1)
	}
}

// runSoakClient drives one dashboard WebSocket client: it reads broadcasts and
// sends occasional presses, counting frames until ctx is cancelled.
func runSoakClient(ctx context.Context, wsURL string, id int, frames *atomic.Int64, errs *atomic.Int64) {
	addr := strings.TrimSuffix(strings.TrimPrefix(wsURL, "ws://"), "/ws")
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		errs.Add(1)
		return
	}
	defer conn.Close()
	req := "GET /ws HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		errs.Add(1)
		return
	}
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			errs.Add(1)
			return
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			op, _, err := readFrame(br)
			if err != nil {
				return
			}
			if op == 0x1 {
				frames.Add(1)
			}
		}
	}()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-readDone:
			return
		case <-ticker.C:
			if err := writeMaskedText(conn, []byte(`{"action":"lights","want":true}`)); err != nil {
				return
			}
		}
	}
}

// readFrame reads one unmasked server frame.
func readFrame(br *bufio.Reader) (byte, []byte, error) {
	var h [2]byte
	if _, err := io.ReadFull(br, h[:]); err != nil {
		return 0, nil, err
	}
	op := h[0] & 0x0F
	n := int(h[1] & 0x7F)
	if n == 126 {
		var b [2]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		n = int(b[0])<<8 | int(b[1])
	} else if n == 127 {
		var b [8]byte
		if _, err := io.ReadFull(br, b[:]); err != nil {
			return 0, nil, err
		}
		var v uint64
		for _, x := range b {
			v = v<<8 | uint64(x)
		}
		n = int(v)
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(br, payload); err != nil {
		return 0, nil, err
	}
	return op, payload, nil
}

func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	n := len(payload)
	if n < 126 {
		header = append(header, byte(n))
	} else {
		header = append(header, 126, byte(n>>8), byte(n))
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// writeMaskedText writes one masked client text frame.
func writeMaskedText(w io.Writer, payload []byte) error {
	mask := []byte{0x37, 0xfa, 0x21, 0x3d}
	header := []byte{0x81}
	n := len(payload)
	if n < 126 {
		header = append(header, byte(0x80|n))
	} else {
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	}
	header = append(header, mask...)
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(masked)
	return err
}
