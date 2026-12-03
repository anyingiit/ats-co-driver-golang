package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

// MaxGameDirBodyBytes is the ADR-003 request body limit.
const MaxGameDirBodyBytes = 64 * 1024

// SetupDeps are the injected callbacks of the setup server.
type SetupDeps struct {
	Status         *Status
	IsAtsDir       func(string) bool
	SaveGameDir    func(string) error
	GameDirPicked  func(string)
	RetryRequested func()
	OpenLogs       func()
	Page           []byte
	Icon           []byte
}

// SetupServer is the setup-page HTTP server.
type SetupServer struct {
	deps SetupDeps
	srv  *http.Server
	ln   net.Listener
}

// NewSetupServer creates a setup server with default page/icon bodies.
func NewSetupServer(deps SetupDeps) *SetupServer {
	if len(deps.Page) == 0 {
		deps.Page = []byte("<!doctype html><html><body>ATS Co-Driver</body></html>")
	}
	if len(deps.Icon) == 0 {
		deps.Icon = []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>")
	}
	return &SetupServer{deps: deps}
}

// Handler returns the setup HTTP handler.
func (s *SetupServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/setup/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(s.deps.Status.JSON())
	})
	mux.HandleFunc("/setup/game-dir", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			s.defaultPage(w)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, MaxGameDirBodyBytes+1))
		if err != nil {
			writeJSON(w, 500, map[string]any{"ok": false, "error": "internal"})
			return
		}
		if len(body) > MaxGameDirBodyBytes {
			writeJSON(w, 413, map[string]any{"ok": false, "error": "body-too-large"})
			return
		}
		var payload struct{ Dir any }
		if err := json.Unmarshal(body, &payload); err != nil {
			writeJSON(w, 400, map[string]any{"ok": false, "error": "invalid-json"})
			return
		}
		dir := ""
		if payload.Dir != nil {
			dir = fmt.Sprint(payload.Dir)
		}
		dir = strings.TrimSpace(dir)
		dir = strings.TrimSuffix(strings.TrimPrefix(dir, "\""), "\"")
		if s.deps.IsAtsDir == nil || !s.deps.IsAtsDir(dir) {
			writeJSON(w, 400, map[string]any{"ok": false})
			return
		}
		if s.deps.SaveGameDir != nil {
			if err := s.deps.SaveGameDir(dir); err != nil {
				writeJSON(w, 500, map[string]any{"ok": false, "error": "internal"})
				return
			}
		}
		if s.deps.GameDirPicked != nil {
			s.deps.GameDirPicked(dir)
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	})
	mux.HandleFunc("/setup/retry", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			s.defaultPage(w)
			return
		}
		if s.deps.RetryRequested != nil {
			s.deps.RetryRequested()
		}
		writeJSON(w, 200, map[string]any{})
	})
	mux.HandleFunc("/setup/open-logs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			s.defaultPage(w)
			return
		}
		if s.deps.OpenLogs != nil {
			s.deps.OpenLogs()
		}
		writeJSON(w, 200, map[string]any{})
	})
	mux.HandleFunc("/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(s.deps.Icon)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { s.defaultPage(w) })
	return mux
}

func (s *SetupServer) defaultPage(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(200)
	_, _ = w.Write(s.deps.Page)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ListenOn serves the setup page on an already-created listener. The launcher
// owns listener creation so --port/--port 0 and test seams stay in one place.
func (s *SetupServer) ListenOn(ln net.Listener) error {
	if ln == nil {
		return errors.New("launcher: nil setup listener")
	}
	if s.ln != nil {
		return errors.New("launcher: setup server already listening")
	}
	s.ln = ln
	s.srv = &http.Server{Handler: s.Handler()}
	go func() { _ = s.srv.Serve(ln) }()
	return nil
}

// Listen starts the setup server on host:port (port 0 picks a free port).
func (s *SetupServer) Listen(host string, port int) error {
	if host == "" {
		host = "127.0.0.1"
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return err
	}
	s.ln = ln
	s.srv = &http.Server{Handler: s.Handler()}
	go func() { _ = s.srv.Serve(ln) }()
	return nil
}

// Addr returns the listening address.
func (s *SetupServer) Addr() string {
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Port returns the actual listening port.
func (s *SetupServer) Port() int {
	if s.ln == nil {
		return 0
	}
	return s.ln.Addr().(*net.TCPAddr).Port
}

// Close stops the server.
func (s *SetupServer) Close() error {
	if s.srv == nil {
		return nil
	}
	return s.srv.Close()
}
