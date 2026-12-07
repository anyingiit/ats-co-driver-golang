package supervisor

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// controlServer is the supervisor-owned control API (ADR-037). It runs on its
// own loopback port so the frozen dashboard contract never grows a /health
// endpoint (ADR-002/ADR-013).
type controlServer struct {
	s    *Supervisor
	ln   net.Listener
	srv  *http.Server
	once sync.Once
	done chan struct{}
}

// newControlServer binds the control listener (port 0 picks a free port).
func newControlServer(s *Supervisor, listen func(int) (net.Listener, error), port int) (*controlServer, error) {
	if listen == nil {
		return nil, fmt.Errorf("supervisor: no control listener")
	}
	ln, err := listen(port)
	if err != nil && port != 0 {
		// Preferred port busy: fall back to an ephemeral one (the second-launch
		// handshake reads the actual port from the run record).
		ln, err = listen(0)
	}
	if err != nil {
		return nil, err
	}
	c := &controlServer{s: s, ln: ln, done: make(chan struct{})}
	c.srv = &http.Server{Handler: c.Handler()}
	return c, nil
}

// port returns the actual bound port.
func (c *controlServer) port() int {
	if c == nil || c.ln == nil {
		return 0
	}
	if a, ok := c.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	_, p, err := net.SplitHostPort(c.ln.Addr().String())
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(p)
	return n
}

// serve runs the HTTP server until the listener is closed.
func (c *controlServer) serve(ctx context.Context) {
	go func() {
		select {
		case <-ctx.Done():
			c.close()
		case <-c.done:
		}
	}()
	if err := c.srv.Serve(c.ln); err != nil && err != http.ErrServerClosed {
		c.s.logf("control server: %v", err)
	}
}

// close stops the control server (idempotent, nil-safe).
func (c *controlServer) close() {
	if c == nil {
		return
	}
	c.once.Do(func() {
		if c.done != nil {
			close(c.done)
		}
		if c.srv != nil {
			_ = c.srv.Close()
		}
	})
}

// Handler returns the control API handler (frozen contract, ADR-037 §control).
func (c *controlServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", c.handleIndex)
	mux.HandleFunc("/api/health", c.handleHealth)
	mux.HandleFunc("/api/setup", c.handleSetup)
	mux.HandleFunc("/api/events", c.handleEvents)
	mux.HandleFunc("/api/restart/", c.handleRestart)
	mux.HandleFunc("/api/shutdown", c.handleShutdown)
	mux.HandleFunc("/api/retry", c.handleRetry)
	return mux
}

// handleIndex serves the embedded health page.
func (c *controlServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(indexPage))
}

// handleHealth serves the health document.
func (c *controlServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeControlJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method-not-allowed"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(c.s.Health().JSON())
}

// handleSetup serves the first-run five-step status while it is running.
func (c *controlServer) handleSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeControlJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method-not-allowed"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	if st := c.s.setupStatus(); len(st) > 0 {
		_, _ = w.Write(st)
		return
	}
	_, _ = w.Write([]byte(`{"steps":[]}`))
}

// handleEvents streams health snapshots as Server-Sent Events until the client
// disconnects or the supervisor stops.
func (c *controlServer) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeControlJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "no-flush"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	send := func() bool {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", c.s.Health().JSON()); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}
	if !send() {
		return
	}
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-c.s.changed:
			if !send() {
				return
			}
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-c.done:
			return
		}
	}
}

// handleRestart restarts one child on demand: POST /api/restart/<role>.
func (c *controlServer) handleRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeControlJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method-not-allowed"})
		return
	}
	role := strings.TrimPrefix(r.URL.Path, "/api/restart/")
	if role != roleSidecar && role != roleServer {
		writeControlJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "unknown-role"})
		return
	}
	if !c.s.requestRestart(role) {
		writeControlJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "not-running"})
		return
	}
	writeControlJSON(w, http.StatusAccepted, map[string]any{"ok": true, "role": role})
}

// handleShutdown starts the graceful shutdown: POST /api/shutdown.
func (c *controlServer) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeControlJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method-not-allowed"})
		return
	}
	c.s.requestStop()
	writeControlJSON(w, http.StatusAccepted, map[string]any{"ok": true, "state": string(StateStopping)})
}

// handleRetry leaves the failed state and retries: POST /api/retry.
func (c *controlServer) handleRetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeControlJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method-not-allowed"})
		return
	}
	c.s.requestRetry()
	writeControlJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

// writeControlJSON writes one JSON body with the given status.
func writeControlJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	b, _ := json.Marshal(v)
	_, _ = w.Write(b)
}
