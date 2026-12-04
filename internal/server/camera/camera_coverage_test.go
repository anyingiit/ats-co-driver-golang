package camera

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/capture"
)

// fakeBackend is a capture.Backend for the camera endpoint tests.
type fakeBackend struct {
	name      string
	available bool
	startErr  error
	stopErr   error
	winErr    error
	dispErr   error
	windows   []capture.Window
	displays  []capture.Display

	mu     sync.Mutex
	starts int
	stops  int
	sink   capture.FrameSink
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{
		name:      "fake",
		available: true,
		windows:   []capture.Window{{ID: 7, App: "ATS", Title: "Game", Width: 1280, Height: 720, OnScreen: true}},
		displays:  []capture.Display{{ID: 1, Width: 3024, Height: 1964}},
	}
}

func (f *fakeBackend) Name() string                         { return f.name }
func (f *fakeBackend) Available() bool                      { return f.available }
func (f *fakeBackend) Init() error                          { return nil }
func (f *fakeBackend) Windows() ([]capture.Window, error)   { return f.windows, f.winErr }
func (f *fakeBackend) Displays() ([]capture.Display, error) { return f.displays, f.dispErr }

func (f *fakeBackend) Start(opts capture.Options, sink capture.FrameSink) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	if f.startErr != nil {
		return f.startErr
	}
	f.sink = sink
	return nil
}

func (f *fakeBackend) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	if f.stopErr != nil {
		return f.stopErr
	}
	f.sink = nil
	return nil
}

func (f *fakeBackend) deliver(raw capture.RawFrame) {
	f.mu.Lock()
	sink := f.sink
	f.mu.Unlock()
	if sink != nil {
		sink.Frame(raw)
	}
}

// bgraFrame builds a solid BGRA frame.
func bgraFrame(w, h int) capture.RawFrame {
	stride := w * 4
	data := make([]byte, stride*h)
	for i := 0; i < len(data); i += 4 {
		data[i] = 40
		data[i+1] = 90
		data[i+2] = 160
		data[i+3] = 255
	}
	return capture.RawFrame{Data: data, Width: w, Height: h, Stride: stride}
}

func newTestHandler(t *testing.T) (*Handler, *capture.Manager, *fakeBackend) {
	t.Helper()
	backend := newFakeBackend()
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })
	h, err := New(Config{Manager: mgr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return h, mgr, backend
}

func do(t *testing.T, h http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestNewValidation(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("nil manager must be rejected")
	}
}

func TestStatusDefaultsDisabled(t *testing.T) {
	h, _, backend := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/camera", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if body["enabled"] != false || body["running"] != false {
		t.Fatalf("body = %v", body)
	}
	if body["supported"] != true || body["platformOk"] != true {
		t.Fatalf("body = %v", body)
	}
	if body["platform"] != "fake" {
		t.Fatalf("platform = %v", body["platform"])
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache header = %q", rec.Header().Get("Cache-Control"))
	}
	backend.mu.Lock()
	defer backend.mu.Unlock()
	if backend.starts != 0 {
		t.Fatal("GET must not start capture")
	}
}

func TestStatusMethodNotAllowed(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPost, "/api/camera", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "method-not-allowed" {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateEnableDisable(t *testing.T) {
	h, mgr, backend := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["enabled"] != true || body["running"] != true {
		t.Fatalf("body = %v", body)
	}
	if !mgr.Enabled() {
		t.Fatal("manager must be enabled")
	}
	backend.mu.Lock()
	starts := backend.starts
	backend.mu.Unlock()
	if starts != 1 {
		t.Fatalf("starts = %d", starts)
	}

	rec = do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":false}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["enabled"] != false {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateOptions(t *testing.T) {
	h, mgr, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"fps":15,"targetWidth":480,"quality":80}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	opts := mgr.Options()
	if opts.FPS != 15 || opts.TargetWidth != 480 || opts.Quality != 80 {
		t.Fatalf("options = %+v", opts)
	}
}

func TestUpdateWindowAndDisplaySources(t *testing.T) {
	h, mgr, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"windowId":7}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if opts := mgr.Options(); opts.WindowID != 7 || opts.DisplayID != 0 {
		t.Fatalf("options = %+v", opts)
	}
	rec = do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"displayId":1}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if opts := mgr.Options(); opts.DisplayID != 1 || opts.WindowID != 0 {
		t.Fatalf("options = %+v", opts)
	}
}

func TestUpdateInvalidJSON(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "invalid-json" {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateUnknownField(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"nope":1}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUpdateInvalidOptions(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"fps":999}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "invalid-options" {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateEnableUnsupported(t *testing.T) {
	backend := newFakeBackend()
	backend.available = false
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer mgr.Close()
	h, err := New(Config{Manager: mgr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "not-supported" {
		t.Fatalf("body = %v", body)
	}
	if _, ok := body["status"]; !ok {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateEnableStartError(t *testing.T) {
	backend := newFakeBackend()
	backend.startErr = errors.New("native failure")
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer mgr.Close()
	h, err := New(Config{Manager: mgr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "capture-failed" {
		t.Fatalf("body = %v", body)
	}
}

func TestUpdateAfterClose(t *testing.T) {
	backend := newFakeBackend()
	mgr, err := capture.NewManager(capture.Config{Backend: backend})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	h, err := New(Config{Manager: mgr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := mgr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	rec := do(t, h, http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`))
	if rec.Code != http.StatusGone {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestWindowsEndpoint(t *testing.T) {
	h, _, backend := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/camera/windows", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Windows []capture.Window `json:"windows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(body.Windows) != 1 || body.Windows[0].ID != 7 {
		t.Fatalf("windows = %+v", body.Windows)
	}

	backend.windows = nil
	rec = do(t, h, http.MethodGet, "/api/camera/windows", nil)
	if !strings.Contains(rec.Body.String(), `"windows":[]`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestWindowsEndpointError(t *testing.T) {
	h, _, backend := newTestHandler(t)
	backend.winErr = errors.New("denied")
	rec := do(t, h, http.MethodGet, "/api/camera/windows", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "capture-failed" {
		t.Fatalf("body = %v", body)
	}
	if _, ok := body["windows"]; !ok {
		t.Fatalf("body = %v", body)
	}
}

func TestWindowsMethodNotAllowed(t *testing.T) {
	h, _, _ := newTestHandler(t)
	if rec := do(t, h, http.MethodPost, "/api/camera/windows", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDisplaysEndpoint(t *testing.T) {
	h, _, backend := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/camera/displays", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Displays []capture.Display `json:"displays"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(body.Displays) != 1 || body.Displays[0].Width != 3024 {
		t.Fatalf("displays = %+v", body.Displays)
	}
	backend.displays = nil
	rec = do(t, h, http.MethodGet, "/api/camera/displays", nil)
	if !strings.Contains(rec.Body.String(), `"displays":[]`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestDisplaysEndpointError(t *testing.T) {
	h, _, backend := newTestHandler(t)
	backend.dispErr = errors.New("denied")
	rec := do(t, h, http.MethodGet, "/api/camera/displays", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, "/api/camera/displays", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestSnapshotNoFrame(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/camera/snapshot", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["error"] != "no-frame" {
		t.Fatalf("body = %v", body)
	}
}

func TestSnapshotWithFrame(t *testing.T) {
	h, mgr, backend := newTestHandler(t)
	if err := mgr.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	backend.deliver(bgraFrame(32, 18))
	rec := do(t, h, http.MethodGet, "/camera/snapshot", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("content type = %q", rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("X-Camera-Seq") != "1" {
		t.Fatalf("seq header = %q", rec.Header().Get("X-Camera-Seq"))
	}
	img, err := jpeg.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 18 {
		t.Fatalf("bounds = %v", img.Bounds())
	}
}

func TestSnapshotMethodNotAllowed(t *testing.T) {
	h, _, _ := newTestHandler(t)
	if rec := do(t, h, http.MethodPost, "/camera/snapshot", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestStreamRequiresFlusher(t *testing.T) {
	h, _, _ := newTestHandler(t)
	w := &noFlushWriter{header: http.Header{}}
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil)
	h.ServeHTTP(w, req)
	if w.code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.code)
	}
	if !strings.Contains(w.body.String(), "stream-unsupported") {
		t.Fatalf("body = %s", w.body.String())
	}
}

func TestStreamMethodNotAllowed(t *testing.T) {
	h, _, _ := newTestHandler(t)
	if rec := do(t, h, http.MethodPost, "/camera/stream", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestStreamDeliversFrames(t *testing.T) {
	h, mgr, backend := newTestHandler(t)
	if err := mgr.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/camera/stream")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "multipart/x-mixed-replace; boundary=camera") {
		t.Fatalf("content type = %q", ct)
	}
	backend.deliver(bgraFrame(16, 9))
	reader := bufio.NewReader(resp.Body)
	var jpegBytes []byte
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "Content-Length: ") {
			n, err := strconv.Atoi(strings.TrimPrefix(line, "Content-Length: "))
			if err != nil {
				t.Fatalf("length: %v", err)
			}
			// Remaining part headers (X-Camera-Seq) then the blank line.
			for {
				next, err := reader.ReadString('\n')
				if err != nil {
					t.Fatalf("read header: %v", err)
				}
				if strings.TrimRight(next, "\r\n") == "" {
					break
				}
			}
			jpegBytes = make([]byte, n)
			if _, err := io.ReadFull(reader, jpegBytes); err != nil {
				t.Fatalf("read jpeg: %v", err)
			}
			break
		}
	}
	if len(jpegBytes) == 0 {
		t.Fatal("no JPEG part received")
	}
	if _, err := jpeg.Decode(bytes.NewReader(jpegBytes)); err != nil {
		t.Fatalf("decode streamed jpeg: %v", err)
	}
}

func TestStreamEndsWithoutFrames(t *testing.T) {
	h, _, _ := newTestHandler(t)
	h.frameMax = 20 * time.Millisecond
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil)
	start := time.Now()
	h.ServeHTTP(rec, req)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("stream took %v, expected to end at the first-frame deadline", elapsed)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestStreamLifetimeTimeout(t *testing.T) {
	h, _, _ := newTestHandler(t)
	h.timeout = 20 * time.Millisecond
	h.frameMax = time.Minute
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil)
	start := time.Now()
	h.ServeHTTP(rec, req)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("stream took %v, expected StreamTimeout to end it", elapsed)
	}
}

func TestStreamClientDisconnect(t *testing.T) {
	h, _, _ := newTestHandler(t)
	h.frameMax = time.Minute
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	h.ServeHTTP(rec, req)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("stream took %v, expected cancellation", elapsed)
	}
}

func TestStreamWriteError(t *testing.T) {
	h, mgr, backend := newTestHandler(t)
	if err := mgr.SetEnabled(true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	h.frameMax = time.Minute
	w := &failingWriteFlusher{header: http.Header{}}
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil)
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(w, req)
		close(done)
	}()
	time.Sleep(10 * time.Millisecond)
	backend.deliver(bgraFrame(8, 8))
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("stream did not stop after a write error")
	}
}

func TestRegisterRoutes(t *testing.T) {
	h, _, _ := newTestHandler(t)
	mux := http.NewServeMux()
	h.Register(mux)
	for _, path := range []string{"/api/camera", "/api/camera/windows", "/api/camera/displays", "/camera/snapshot"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
	}
}

func TestServeHTTPDispatch(t *testing.T) {
	h, _, _ := newTestHandler(t)
	cases := []struct {
		path string
		want int
	}{
		{"/api/camera", http.StatusOK},
		{"/api/camera/", http.StatusOK},
		{"/api/camera/windows", http.StatusOK},
		{"/api/camera/windows/", http.StatusOK},
		{"/api/camera/displays", http.StatusOK},
		{"/api/camera/displays/", http.StatusOK},
		{"/camera/snapshot", http.StatusNotFound},
		{"/camera/snapshot/", http.StatusNotFound},
		{"/camera/unknown", http.StatusNotFound},
	}
	for _, tc := range cases {
		rec := do(t, h, http.MethodGet, tc.path, nil)
		if rec.Code != tc.want {
			t.Fatalf("%s status = %d want %d", tc.path, rec.Code, tc.want)
		}
	}
}

func TestStatusCodesAndCodes(t *testing.T) {
	wrapped := fmt.Errorf("%w: wrapped", capture.ErrUnsupported)
	cases := []struct {
		err  error
		code int
		wire string
	}{
		{nil, http.StatusOK, ""},
		{capture.ErrUnsupported, http.StatusNotImplemented, "not-supported"},
		{capture.ErrInvalidOptions, http.StatusBadRequest, "invalid-options"},
		{capture.ErrClosed, http.StatusGone, "closed"},
		{capture.ErrNoFrame, http.StatusNotFound, "no-frame"},
		{capture.ErrNotInitialized, http.StatusServiceUnavailable, "not-initialized"},
		{errors.New("other"), http.StatusInternalServerError, "capture-failed"},
		{wrapped, http.StatusNotImplemented, "not-supported"},
	}
	for _, tc := range cases {
		if got := statusCodeFor(tc.err); got != tc.code {
			t.Fatalf("statusCodeFor(%v) = %d want %d", tc.err, got, tc.code)
		}
		if got := errorCode(tc.err); got != tc.wire {
			t.Fatalf("errorCode(%v) = %q want %q", tc.err, got, tc.wire)
		}
	}
}

// noFlushWriter is a ResponseWriter without Flush.
type noFlushWriter struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (w *noFlushWriter) Header() http.Header         { return w.header }
func (w *noFlushWriter) Write(b []byte) (int, error) { return w.body.Write(b) }
func (w *noFlushWriter) WriteHeader(status int)      { w.code = status }

// failingWriteFlusher fails every Write.
type failingWriteFlusher struct {
	header http.Header
	code   int
}

func (w *failingWriteFlusher) Header() http.Header       { return w.header }
func (w *failingWriteFlusher) Write([]byte) (int, error) { return 0, errors.New("client gone") }
func (w *failingWriteFlusher) WriteHeader(status int)    { w.code = status }
func (w *failingWriteFlusher) Flush()                    {}

func TestWriteJSONMarshalError(t *testing.T) {
	original := jsonMarshal
	t.Cleanup(func() { jsonMarshal = original })
	jsonMarshal = func(any) ([]byte, error) { return nil, errors.New("unencodable") }
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]any{"a": 1})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "server error") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestStreamEndsWhenSubscriptionCloses(t *testing.T) {
	h, mgr, _ := newTestHandler(t)
	h.frameMax = time.Minute
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/camera/stream", nil)
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(rec, req)
		close(done)
	}()
	time.Sleep(10 * time.Millisecond)
	// Closing the manager closes every subscription channel; the stream loop
	// must observe the closed channel and return.
	if err := mgr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("stream did not stop when the subscription closed")
	}
}
