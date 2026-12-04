package capture

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/capture"
	camerasrv "ats-co-driver/internal/server/camera"
)

// scriptedBackend is a capture.Backend whose native stream is driven by the
// test: it records lifecycle calls and lets the test push frames and errors.
type scriptedBackend struct {
	name      string
	available bool
	initErr   error
	startErr  error
	stopErr   error
	windows   []capture.Window
	displays  []capture.Display
	winErr    error
	dispErr   error

	mu        sync.Mutex
	initCalls int
	starts    int
	stops     int
	opts      []capture.Options
	sink      capture.FrameSink
}

func newScripted() *scriptedBackend {
	return &scriptedBackend{
		name:      "scripted",
		available: true,
		windows: []capture.Window{
			{ID: 100, PID: 900, App: "American Truck Simulator", Title: "ATS", Width: 1920, Height: 1080, OnScreen: true},
			{ID: 101, PID: 901, App: "Finder", Title: "Documents", Width: 800, Height: 600, OnScreen: true},
		},
		displays: []capture.Display{{ID: 1, Width: 3024, Height: 1964}},
	}
}

func (b *scriptedBackend) Name() string    { return b.name }
func (b *scriptedBackend) Available() bool { return b.available }
func (b *scriptedBackend) Init() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.initCalls++
	return b.initErr
}
func (b *scriptedBackend) Windows() ([]capture.Window, error)   { return b.windows, b.winErr }
func (b *scriptedBackend) Displays() ([]capture.Display, error) { return b.displays, b.dispErr }

func (b *scriptedBackend) Start(opts capture.Options, sink capture.FrameSink) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.starts++
	b.opts = append(b.opts, opts)
	if b.startErr != nil {
		return b.startErr
	}
	b.sink = sink
	return nil
}

func (b *scriptedBackend) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stops++
	if b.stopErr != nil {
		return b.stopErr
	}
	b.sink = nil
	return nil
}

func (b *scriptedBackend) push(frame capture.RawFrame) {
	b.mu.Lock()
	sink := b.sink
	b.mu.Unlock()
	if sink != nil {
		sink.Frame(frame)
	}
}

func (b *scriptedBackend) fail(err error) {
	b.mu.Lock()
	sink := b.sink
	b.mu.Unlock()
	if sink != nil {
		sink.Error(err)
	}
}

func (b *scriptedBackend) counts() (init, starts, stops int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.initCalls, b.starts, b.stops
}

// bgraFrame builds a w x h BGRA frame filled with a gradient.
func bgraFrame(w, h int) capture.RawFrame {
	stride := w * 4
	data := make([]byte, stride*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*stride + x*4
			data[i] = byte(x % 256)
			data[i+1] = byte(y % 256)
			data[i+2] = byte((x + y) % 256)
			data[i+3] = 255
		}
	}
	return capture.RawFrame{Data: data, Width: w, Height: h, Stride: stride}
}

// harness wires a capture.Manager to the camera HTTP API.
type harness struct {
	t       *testing.T
	backend *scriptedBackend
	manager *capture.Manager
	server  *httptest.Server
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	backend := newScripted()
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	handler, err := camerasrv.New(camerasrv.Config{Manager: mgr})
	if err != nil {
		t.Fatalf("camera.New: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(func() {
		srv.Close()
		_ = mgr.Close()
	})
	return &harness{t: t, backend: backend, manager: mgr, server: srv}
}

func (h *harness) get(path string) (*http.Response, []byte) {
	h.t.Helper()
	resp, err := http.Get(h.server.URL + path)
	if err != nil {
		h.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("read %s: %v", path, err)
	}
	return resp, body
}

func (h *harness) put(body string) (*http.Response, map[string]any) {
	h.t.Helper()
	req, err := http.NewRequest(http.MethodPut, h.server.URL+"/api/camera", strings.NewReader(body))
	if err != nil {
		h.t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatalf("PUT: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("read PUT: %v", err)
	}
	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded)
	return resp, decoded
}

func TestCameraDefaultsToDisabled(t *testing.T) {
	h := newHarness(t)
	resp, body := h.get("/api/camera")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var st map[string]any
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatalf("json: %v", err)
	}
	if st["enabled"] != false {
		t.Fatalf("enabled = %v", st["enabled"])
	}
	if st["running"] != false {
		t.Fatalf("running = %v", st["running"])
	}
	if _, starts, _ := h.backend.counts(); starts != 0 {
		t.Fatalf("backend started %d times before opt-in (privacy default)", starts)
	}
}

func TestCameraEnableStreamsFrames(t *testing.T) {
	h := newHarness(t)
	resp, st := h.put(`{"enabled":true,"fps":30,"targetWidth":640,"quality":60,"windowId":100}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%v", resp.StatusCode, st)
	}
	if st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	_, starts, _ := h.backend.counts()
	if starts != 1 {
		t.Fatalf("starts = %d", starts)
	}

	// The default options reach the backend verbatim.
	h.backend.mu.Lock()
	opts := h.backend.opts[0]
	h.backend.mu.Unlock()
	if opts.FPS != 30 || opts.TargetWidth != 640 || opts.Quality != 60 || opts.WindowID != 100 {
		t.Fatalf("backend options = %+v", opts)
	}

	// One frame -> snapshot + status counters + MJPEG part.
	h.backend.push(bgraFrame(64, 36))
	snapResp, snapBody := h.get("/camera/snapshot")
	if snapResp.StatusCode != http.StatusOK {
		t.Fatalf("snapshot status = %d", snapResp.StatusCode)
	}
	if ct := snapResp.Header.Get("Content-Type"); ct != "image/jpeg" {
		t.Fatalf("snapshot content type = %q", ct)
	}
	if snapResp.Header.Get("X-Camera-Seq") != "1" {
		t.Fatalf("snapshot seq = %q", snapResp.Header.Get("X-Camera-Seq"))
	}
	img, err := jpeg.Decode(bytes.NewReader(snapBody))
	if err != nil {
		t.Fatalf("snapshot decode: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 36 {
		t.Fatalf("snapshot bounds = %v", img.Bounds())
	}

	_, statusBody := h.get("/api/camera")
	var status map[string]any
	_ = json.Unmarshal(statusBody, &status)
	if status["captured"].(float64) != 1 || status["encoded"].(float64) != 1 {
		t.Fatalf("status counters = %v", status)
	}
	if status["frameBytes"].(float64) <= 0 {
		t.Fatalf("frameBytes = %v", status["frameBytes"])
	}
}

func TestCameraConfigurableOptions(t *testing.T) {
	h := newHarness(t)
	resp, body := h.put(`{"fps":15,"targetWidth":320,"quality":35}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d body=%v", resp.StatusCode, body)
	}
	opts := h.manager.Options()
	if opts.FPS != 15 || opts.TargetWidth != 320 || opts.Quality != 35 {
		t.Fatalf("options = %+v", opts)
	}
	// Invalid parameters are rejected with a stable wire code.
	resp, body = h.put(`{"fps":999}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if body["error"] != "invalid-options" {
		t.Fatalf("error = %v", body["error"])
	}
}

func TestCameraWindowSelection(t *testing.T) {
	h := newHarness(t)
	resp, body := h.get("/api/camera/windows")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var payload struct {
		Windows []capture.Window `json:"windows"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(payload.Windows) != 2 {
		t.Fatalf("windows = %+v", payload.Windows)
	}
	var game *capture.Window
	for i := range payload.Windows {
		if payload.Windows[i].App == "American Truck Simulator" {
			game = &payload.Windows[i]
		}
	}
	if game == nil || game.ID != 100 {
		t.Fatalf("game window = %+v", game)
	}
	// Selecting it starts a stream for that window.
	resp, st := h.put(fmt.Sprintf(`{"enabled":true,"windowId":%d}`, game.ID))
	if resp.StatusCode != http.StatusOK || st["running"] != true {
		t.Fatalf("status = %d body=%v", resp.StatusCode, st)
	}
	h.backend.mu.Lock()
	opts := h.backend.opts[len(h.backend.opts)-1]
	h.backend.mu.Unlock()
	if opts.WindowID != 100 {
		t.Fatalf("windowId = %d", opts.WindowID)
	}
}

func TestCameraDisplaySelection(t *testing.T) {
	h := newHarness(t)
	resp, body := h.get("/api/camera/displays")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var payload struct {
		Displays []capture.Display `json:"displays"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(payload.Displays) != 1 || payload.Displays[0].Width != 3024 {
		t.Fatalf("displays = %+v", payload.Displays)
	}
	resp, st := h.put(`{"enabled":true,"displayId":1}`)
	if resp.StatusCode != http.StatusOK || st["running"] != true {
		t.Fatalf("status = %d body=%v", resp.StatusCode, st)
	}
}

func TestCameraSwitchOffStopsStream(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	resp, st := h.put(`{"enabled":false}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if st["enabled"] != false || st["running"] != false {
		t.Fatalf("status = %v", st)
	}
	_, _, stops := h.backend.counts()
	if stops != 1 {
		t.Fatalf("stops = %d", stops)
	}
}

func TestCameraBackpressureDropsFrames(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	// A subscriber that never reads must not block the producer; frames are
	// dropped instead. Subscribe directly to observe the drop counter.
	sub := h.manager.Subscribe(1)
	defer sub.Close()
	for i := 0; i < 10; i++ {
		h.backend.push(bgraFrame(16, 9))
	}
	if drops := sub.Drops(); drops == 0 {
		t.Fatal("slow subscriber must report dropped frames (backpressure)")
	}
}

func TestCameraEncodeErrorPropagation(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	// A malformed native frame is counted as an encode error, not a panic.
	h.backend.push(capture.RawFrame{Data: []byte{1}, Width: 0, Height: 0, Stride: 4})
	_, body := h.get("/api/camera")
	var status map[string]any
	_ = json.Unmarshal(body, &status)
	if status["encodeErrors"].(float64) != 1 {
		t.Fatalf("encodeErrors = %v", status["encodeErrors"])
	}
	if status["encoded"].(float64) != 0 {
		t.Fatalf("encoded = %v", status["encoded"])
	}
}

func TestCameraStreamErrorPropagation(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	h.backend.fail(fmt.Errorf("native stream died"))
	_, body := h.get("/api/camera")
	var status map[string]any
	_ = json.Unmarshal(body, &status)
	if msg, ok := status["error"].(string); !ok || !strings.Contains(msg, "stream died") {
		t.Fatalf("status.error = %v", status["error"])
	}
}

func TestCameraUnsupportedPlatform(t *testing.T) {
	backend := newScripted()
	backend.available = false
	backend.name = "unsupported"
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer mgr.Close()
	handler, err := camerasrv.New(camerasrv.Config{Manager: mgr})
	if err != nil {
		t.Fatalf("camera.New: %v", err)
	}
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/camera")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	var status map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&status)
	_ = resp.Body.Close()
	if status["supported"] != false || status["platform"] != "unsupported" {
		t.Fatalf("status = %v", status)
	}

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/camera", strings.NewReader(`{"enabled":true}`))
	presp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	defer presp.Body.Close()
	if presp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("enable status = %d want 501 on unsupported platforms", presp.StatusCode)
	}
	var errBody map[string]any
	_ = json.NewDecoder(presp.Body).Decode(&errBody)
	if errBody["error"] != "not-supported" {
		t.Fatalf("error = %v", errBody["error"])
	}
}

func TestCameraMJPEGStreamProtocol(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	resp, err := http.Get(h.server.URL + "/camera/stream")
	if err != nil {
		t.Fatalf("stream get: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "multipart/x-mixed-replace; boundary=camera" {
		t.Fatalf("content type = %q", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("cache control = %q", cc)
	}

	// The stream subscription buffers 2 frames and drops the oldest when the
	// reader is behind, so push frames one at a time and read each part.
	reader := bufio.NewReader(resp.Body)
	var lastSeq uint64
	for part := 0; part < 3; part++ {
		h.backend.push(bgraFrame(32, 18))
		frame, seq, err := readPart(reader)
		if err != nil {
			t.Fatalf("part %d: %v", part, err)
		}
		if seq <= lastSeq {
			t.Fatalf("part %d seq = %d, want strictly increasing after %d", part, seq, lastSeq)
		}
		lastSeq = seq
		img, err := jpeg.Decode(bytes.NewReader(frame))
		if err != nil {
			t.Fatalf("part %d decode: %v", part, err)
		}
		if img.Bounds().Dx() != 32 {
			t.Fatalf("part %d width = %d", part, img.Bounds().Dx())
		}
	}
}

// readPart reads one multipart part and returns its JPEG payload and seq.
// The wire format is "--camera\r\n<headers>\r\n\r\n<JPEG>\r\n" repeated, so
// boundary lines and the blank separator after each body are skipped.
func readPart(r *bufio.Reader) ([]byte, uint64, error) {
	var length int
	var seq uint64
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, 0, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			// Blank line terminates the part headers; the JPEG body follows
			// (only when a Content-Length header announced it).
			if length <= 0 {
				continue
			}
			body := make([]byte, length)
			if _, err := io.ReadFull(r, body); err != nil {
				return nil, 0, err
			}
			return body, seq, nil
		}
		if strings.HasPrefix(line, "--") {
			continue
		}
		if strings.HasPrefix(line, "Content-Length: ") {
			if _, err := fmt.Sscanf(line, "Content-Length: %d", &length); err != nil {
				return nil, 0, err
			}
		}
		if strings.HasPrefix(line, "X-Camera-Seq: ") {
			if _, err := fmt.Sscanf(line, "X-Camera-Seq: %d", &seq); err != nil {
				return nil, 0, err
			}
		}
	}
}

// streamBoundary mirrors camera's multipart boundary (protocol constant).
const streamBoundary = "camera"

func TestCameraSnapshotBeforeFirstFrame(t *testing.T) {
	h := newHarness(t)
	resp, body := h.get("/camera/snapshot")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var payload map[string]any
	_ = json.Unmarshal(body, &payload)
	if payload["error"] != "no-frame" {
		t.Fatalf("error = %v", payload["error"])
	}
}

func TestCameraRateReportedInStatus(t *testing.T) {
	h := newHarness(t)
	if _, st := h.put(`{"enabled":true}`); st["running"] != true {
		t.Fatalf("running = %v", st["running"])
	}
	// Simulate a ~30 fps stream: 6 frames 33 ms apart.
	for i := 0; i < 6; i++ {
		h.backend.push(bgraFrame(16, 9))
		time.Sleep(33 * time.Millisecond)
	}
	_, body := h.get("/api/camera")
	var status map[string]any
	_ = json.Unmarshal(body, &status)
	fps, _ := status["fps"].(float64)
	if fps < 20 || fps > 40 {
		t.Fatalf("fps = %v want ~30", fps)
	}
}
