package camera

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/capture"
)

type fakeCapture struct {
	available bool
	sink      capture.FrameSink
	windows   []capture.Window
	displays  []capture.Display
	winErr    error
	dispErr   error
	startErr  error
}

func (f *fakeCapture) Name() string    { return "fake" }
func (f *fakeCapture) Available() bool { return f.available }
func (f *fakeCapture) Init() error     { return nil }
func (f *fakeCapture) Windows() ([]capture.Window, error) {
	return f.windows, f.winErr
}
func (f *fakeCapture) Displays() ([]capture.Display, error) {
	return f.displays, f.dispErr
}
func (f *fakeCapture) Start(_ capture.Options, sink capture.FrameSink) error {
	if f.startErr != nil {
		return f.startErr
	}
	f.sink = sink
	return nil
}
func (f *fakeCapture) Stop() error { return nil }

func newTestHandler(t *testing.T, backend *fakeCapture) *Handler {
	t.Helper()
	m, err := capture.NewManager(capture.Config{Backend: backend, RingSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(Config{Manager: m, FrameTimeout: 30 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func frameJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNewAndRouting(t *testing.T) {
	if _, err := New(Config{}); err == nil {
		t.Fatal("nil manager accepted")
	}
	h := newTestHandler(t, &fakeCapture{available: true, windows: []capture.Window{{ID: 1, App: "ATS"}}, displays: []capture.Display{{ID: 2, Width: 100}}})
	mux := http.NewServeMux()
	h.Register(mux)
	for _, path := range []string{"/api/camera", "/api/camera/windows", "/api/camera/displays"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s = %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown route = %d", rec.Code)
	}
	for _, path := range []string{"/api/camera", "/api/camera/windows", "/api/camera/displays", "/camera/snapshot", "/camera/stream"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s POST = %d", path, rec.Code)
		}
	}
}

func TestStatusUpdateAndErrors(t *testing.T) {
	backend := &fakeCapture{available: true}
	h := newTestHandler(t, backend)
	put := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/camera", strings.NewReader(body)))
		return rec
	}
	if rec := put(`{"fps":15,"targetWidth":640,"quality":50,"displayId":3}`); rec.Code != http.StatusOK {
		t.Fatalf("update = %d %s", rec.Code, rec.Body)
	}
	opts := h.manager.Options()
	if opts.FPS != 15 || opts.TargetWidth != 640 || opts.Quality != 50 || opts.DisplayID != 3 || opts.WindowID != 0 {
		t.Fatalf("options = %+v", opts)
	}
	if rec := put(`{"windowId":9}`); rec.Code != http.StatusOK {
		t.Fatalf("window update = %d", rec.Code)
	}
	if opts := h.manager.Options(); opts.WindowID != 9 || opts.DisplayID != 0 {
		t.Fatalf("window options = %+v", opts)
	}
	if rec := put(`{"enabled":true}`); rec.Code != http.StatusOK {
		t.Fatalf("enable = %d", rec.Code)
	}
	if !h.manager.Enabled() {
		t.Fatal("not enabled")
	}
	if rec := put(`{"enabled":false}`); rec.Code != http.StatusOK {
		t.Fatalf("disable = %d", rec.Code)
	}
	if rec := put(`{`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json = %d", rec.Code)
	}
	if rec := put(`{"unknown":1}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field = %d", rec.Code)
	}
	if rec := put(`{"fps":999}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid options = %d", rec.Code)
	}
	unsupported := &fakeCapture{available: false}
	hu := newTestHandler(t, unsupported)
	rec := httptest.NewRecorder()
	hu.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`)))
	if rec.Code != http.StatusNotImplemented || !strings.Contains(rec.Body.String(), "not-supported") {
		t.Fatalf("unsupported = %d %s", rec.Code, rec.Body)
	}
	boom := &fakeCapture{available: true, startErr: errors.New("boom")}
	hb := newTestHandler(t, boom)
	rec = httptest.NewRecorder()
	hb.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/camera", strings.NewReader(`{"enabled":true}`)))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("failed enable = %d", rec.Code)
	}
}

func TestWindowsDisplaysAndSnapshot(t *testing.T) {
	backend := &fakeCapture{available: true, windows: []capture.Window{{ID: 1}}, displays: []capture.Display{{ID: 2}}, winErr: errors.New("boom"), dispErr: errors.New("boom")}
	h := newTestHandler(t, backend)
	for _, path := range []string{"/api/camera/windows", "/api/camera/displays"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "capture-failed") {
			t.Errorf("%s error = %d %s", path, rec.Code, rec.Body)
		}
	}
	backend.winErr, backend.dispErr = nil, nil
	backend.windows, backend.displays = nil, nil
	for _, path := range []string{"/api/camera/windows", "/api/camera/displays"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s = %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camera/snapshot", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("empty snapshot = %d", rec.Code)
	}
	if err := h.manager.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	backend.sink.Frame(capture.RawFrame{Data: solidBGRA(), Width: 4, Height: 4, Stride: 16, At: time.Now()})
	deadline := time.Now().Add(time.Second)
	for {
		if _, err := h.manager.Latest(); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("frame not published")
		}
		time.Sleep(5 * time.Millisecond)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camera/snapshot", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Camera-Seq") != "1" || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("snapshot = %d %v", rec.Code, rec.Header())
	}
	var status map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err == nil {
		t.Fatal("snapshot body is JSON")
	}
	if !bytes.Contains(rec.Body.Bytes(), frameJPEG(t)[:4]) {
		t.Fatal("snapshot not JPEG")
	}
}

func solidBGRA() []byte {
	out := make([]byte, 4*4*4)
	for i := 0; i < len(out); i += 4 {
		out[i], out[i+1], out[i+2], out[i+3] = 10, 20, 200, 255
	}
	return out
}

func TestStreamHelpers(t *testing.T) {
	rec := httptest.NewRecorder()
	h := newTestHandler(t, &fakeCapture{available: true})
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camera/stream", nil))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "multipart/x-mixed-replace") {
		t.Fatalf("timed stream = %d %v", rec.Code, rec.Header())
	}
	if err := writeFrame(rec, capture.Frame{Seq: 2, JPEG: []byte("abc")}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rec.Body.String(), "X-Camera-Seq: 2") || !strings.Contains(rec.Body.String(), "Content-Length: 3") {
		t.Fatalf("frame part = %q", rec.Body)
	}
	if statusCodeFor(capture.ErrUnsupported) != http.StatusNotImplemented || statusCodeFor(capture.ErrClosed) != http.StatusGone || statusCodeFor(capture.ErrNoFrame) != http.StatusNotFound || statusCodeFor(capture.ErrNotInitialized) != http.StatusServiceUnavailable || statusCodeFor(errors.New("x")) != http.StatusInternalServerError || statusCodeFor(nil) != http.StatusOK {
		t.Fatal("statusCodeFor")
	}
	if errorCode(capture.ErrInvalidOptions) != "invalid-options" || errorCode(capture.ErrClosed) != "closed" || errorCode(capture.ErrNoFrame) != "no-frame" || errorCode(capture.ErrNotInitialized) != "not-initialized" || errorCode(errors.New("x")) != "capture-failed" || errorCode(nil) != "" {
		t.Fatal("errorCode")
	}
	old := jsonMarshal
	t.Cleanup(func() { jsonMarshal = old })
	jsonMarshal = func(any) ([]byte, error) { return nil, errors.New("boom") }
	rec = httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]any{"a": 1})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("marshal failure = %d", rec.Code)
	}
}

type noFlush struct {
	header http.Header
	code   int
}

func (n *noFlush) Header() http.Header         { return n.header }
func (n *noFlush) Write(b []byte) (int, error) { return len(b), nil }
func (n *noFlush) WriteHeader(code int)        { n.code = code }

func TestStreamUnsupportedWriter(t *testing.T) {
	h := newTestHandler(t, &fakeCapture{available: true})
	n := &noFlush{header: http.Header{}}
	h.handleStream(n, httptest.NewRequest(http.MethodGet, "/camera/stream", nil))
	if n.code != http.StatusInternalServerError {
		t.Fatalf("no flusher = %d", n.code)
	}
}
