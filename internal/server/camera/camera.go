package camera

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"ats-co-driver/internal/capture"
)

// Config configures the camera HTTP API.
type Config struct {
	// Manager is the capture manager (required).
	Manager *capture.Manager
	// StreamTimeout bounds one MJPEG connection (0 = no bound).
	StreamTimeout time.Duration
	// FrameTimeout bounds the wait for the next frame on a stream (0 = 5s).
	// When it expires the stream ends so clients reconnect instead of hanging.
	FrameTimeout time.Duration
}

// Handler serves the camera API.
type Handler struct {
	manager  *capture.Manager
	timeout  time.Duration
	frameMax time.Duration
}

// New builds the camera HTTP handler.
func New(cfg Config) (*Handler, error) {
	if cfg.Manager == nil {
		return nil, errors.New("camera: nil capture manager")
	}
	frameMax := cfg.FrameTimeout
	if frameMax <= 0 {
		frameMax = 5 * time.Second
	}
	return &Handler{manager: cfg.Manager, timeout: cfg.StreamTimeout, frameMax: frameMax}, nil
}

// Register mounts the camera routes on mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/camera", h.handleStatus)
	mux.HandleFunc("/api/camera/windows", h.handleWindows)
	mux.HandleFunc("/api/camera/displays", h.handleDisplays)
	mux.HandleFunc("/camera/stream", h.handleStream)
	mux.HandleFunc("/camera/snapshot", h.handleSnapshot)
}

// ServeHTTP makes Handler usable as a standalone handler (mount point for the
// dashboard "/camera/" and "/api/camera" prefixes).
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/camera", "/api/camera/":
		h.handleStatus(w, r)
	case "/api/camera/windows", "/api/camera/windows/":
		h.handleWindows(w, r)
	case "/api/camera/displays", "/api/camera/displays/":
		h.handleDisplays(w, r)
	case "/camera/stream", "/camera/stream/":
		h.handleStream(w, r)
	case "/camera/snapshot", "/camera/snapshot/":
		h.handleSnapshot(w, r)
	default:
		http.NotFound(w, r)
	}
}

// request is the PUT /api/camera body. Pointer fields distinguish "absent"
// from "zero".
type request struct {
	Enabled     *bool   `json:"enabled"`
	FPS         *int    `json:"fps"`
	TargetWidth *int    `json:"targetWidth"`
	Quality     *int    `json:"quality"`
	WindowID    *uint32 `json:"windowId"`
	DisplayID   *uint32 `json:"displayId"`
}

// statusResponse is GET/PUT /api/camera.
type statusResponse struct {
	capture.Status
	// Supported mirrors Status.Supported for clients that only look at the
	// top-level camera object.
	PlatformOK bool `json:"platformOk"`
}

func (h *Handler) status() statusResponse {
	st := h.manager.Status()
	return statusResponse{Status: st, PlatformOK: st.Supported}
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, h.status())
	case http.MethodPut:
		h.handleUpdate(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed", nil)
	}
}

func (h *Handler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	var body request
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-json", err)
		return
	}
	opts := h.manager.Options()
	changed := false
	if body.FPS != nil {
		opts.FPS = *body.FPS
		changed = true
	}
	if body.TargetWidth != nil {
		opts.TargetWidth = *body.TargetWidth
		changed = true
	}
	if body.Quality != nil {
		opts.Quality = *body.Quality
		changed = true
	}
	if body.WindowID != nil {
		opts.WindowID = *body.WindowID
		opts.DisplayID = 0
		changed = true
	}
	if body.DisplayID != nil {
		opts.DisplayID = *body.DisplayID
		opts.WindowID = 0
		changed = true
	}
	if changed {
		if err := h.manager.SetOptions(opts); err != nil {
			writeError(w, http.StatusBadRequest, errorCode(err), err)
			return
		}
	}
	if body.Enabled != nil {
		if err := h.manager.SetEnabled(*body.Enabled); err != nil {
			st := h.status()
			writeJSON(w, statusCodeFor(err), map[string]any{"error": errorCode(err), "message": err.Error(), "status": st})
			return
		}
	}
	writeJSON(w, http.StatusOK, h.status())
}

func (h *Handler) handleWindows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed", nil)
		return
	}
	wins, err := h.manager.Backend().Windows()
	if err != nil {
		writeJSON(w, statusCodeFor(err), map[string]any{"error": errorCode(err), "message": err.Error(), "windows": []capture.Window{}})
		return
	}
	if wins == nil {
		wins = []capture.Window{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"windows": wins})
}

func (h *Handler) handleDisplays(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed", nil)
		return
	}
	list, err := h.manager.Backend().Displays()
	if err != nil {
		writeJSON(w, statusCodeFor(err), map[string]any{"error": errorCode(err), "message": err.Error(), "displays": []capture.Display{}})
		return
	}
	if list == nil {
		list = []capture.Display{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"displays": list})
}

// handleSnapshot serves the newest frame as image/jpeg.
func (h *Handler) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed", nil)
		return
	}
	frame, err := h.manager.Latest()
	if err != nil {
		writeError(w, http.StatusNotFound, errorCode(err), err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Camera-Seq", strconv.FormatUint(frame.Seq, 10))
	w.Header().Set("Content-Length", strconv.Itoa(len(frame.JPEG)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(frame.JPEG)
}

func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64*1024))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// jsonMarshal is the JSON encode seam (a marshalling failure is not reachable
// with the response types this package emits, so tests swap it).
var jsonMarshal = json.Marshal

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := jsonMarshal(v)
	if err != nil {
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writeError(w http.ResponseWriter, status int, code string, err error) {
	body := map[string]any{"error": code}
	if err != nil {
		body["message"] = err.Error()
	}
	writeJSON(w, status, body)
}

// statusCodeFor maps capture errors onto HTTP status codes.
func statusCodeFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, capture.ErrUnsupported):
		return http.StatusNotImplemented
	case errors.Is(err, capture.ErrInvalidOptions):
		return http.StatusBadRequest
	case errors.Is(err, capture.ErrClosed):
		return http.StatusGone
	case errors.Is(err, capture.ErrNoFrame):
		return http.StatusNotFound
	case errors.Is(err, capture.ErrNotInitialized):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// errorCode maps capture errors onto stable wire codes.
func errorCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, capture.ErrUnsupported):
		return "not-supported"
	case errors.Is(err, capture.ErrInvalidOptions):
		return "invalid-options"
	case errors.Is(err, capture.ErrClosed):
		return "closed"
	case errors.Is(err, capture.ErrNoFrame):
		return "no-frame"
	case errors.Is(err, capture.ErrNotInitialized):
		return "not-initialized"
	default:
		return "capture-failed"
	}
}

var _ = fmt.Sprintf
var _ sync.Mutex
