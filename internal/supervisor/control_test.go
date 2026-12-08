package supervisor

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// controlFor starts a supervisor with a live control API and returns its base
// URL plus a cleanup. The supervisor is put into the serving state directly so
// the handlers can be exercised without the whole chain.
func controlFor(t *testing.T, mutate func(*Config, *Deps)) (*Supervisor, *controlServer, string) {
	t.Helper()
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		d.ListenControl = testListenControl
		if mutate != nil {
			mutate(c, d)
		}
	})
	cs, err := newControlServer(s, testListenControl, 0)
	if err != nil {
		t.Fatalf("control server: %v", err)
	}
	s.mu.Lock()
	s.control = cs
	s.mu.Unlock()
	go cs.serve(context.Background())
	t.Cleanup(func() { cs.close() })
	base := "http://" + cs.ln.Addr().String()
	return s, cs, base
}

// getJSON performs a GET and decodes the JSON body.
func getJSON(t *testing.T, url string, out any) int {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatalf("decode %s: %v", url, err)
		}
	}
	return res.StatusCode
}

// postStatus performs a POST and returns the status code.
func postStatus(t *testing.T, url string) int {
	t.Helper()
	res, err := http.Post(url, "application/json", nil)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestControlIndexPage(t *testing.T) {
	_, _, base := controlFor(t, nil)
	res, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("index status %d", res.StatusCode)
	}
	if !strings.Contains(string(body), "ATS Co-Driver") || !strings.Contains(string(body), "api/health") {
		t.Fatalf("index page content: %s", body)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("content type %q", ct)
	}
	// Unknown paths 404.
	if code := getJSON(t, base+"/nope", nil); code != 404 {
		t.Fatalf("unknown path status %d", code)
	}
}

func TestControlHealth(t *testing.T) {
	s, _, base := controlFor(t, nil)
	s.mu.Lock()
	s.state = StateWaitingForGame
	s.children[roleSidecar] = &childRun{role: roleSidecar, state: ChildRunning, proc: newFakeChild(7), started: s.deps.Now(), restarts: 2, lastErr: "boom"}
	s.children[roleServer] = &childRun{role: roleServer, state: ChildFailed, proc: newFakeChild(8), lastErr: "crashed"}
	s.mu.Unlock()
	var h Health
	if code := getJSON(t, base+"/api/health", &h); code != 200 {
		t.Fatalf("health status %d", code)
	}
	if h.Schema != schemaHealth || h.State != StateWaitingForGame {
		t.Fatalf("health %+v", h)
	}
	if len(h.Children) != 2 || h.Children[0].PID != 7 || h.Children[0].Restarts != 2 || h.Children[1].State != ChildFailed {
		t.Fatalf("children %+v", h.Children)
	}
	if h.Children[0].UptimeMS < 0 {
		t.Fatalf("uptime %d", h.Children[0].UptimeMS)
	}
	// Non-GET is rejected.
	res, err := http.Post(base+"/api/health", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST health status %d", res.StatusCode)
	}
}

func TestControlSetup(t *testing.T) {
	_, _, base := controlFor(t, nil)
	var out map[string]any
	if code := getJSON(t, base+"/api/setup", &out); code != 200 {
		t.Fatalf("setup status %d", code)
	}
	if _, ok := out["steps"]; !ok {
		t.Fatalf("setup body %+v", out)
	}
	// With a stepper, the five-step document is served verbatim.
	stepper := &fakeStepper{status: []byte(`{"version":"1.0.4","steps":[{"id":"game"}]}`)}
	s, _, base2 := controlFor(t, func(_ *Config, d *Deps) { d.Prepare = stepper })
	if s.setupStatus() == nil {
		t.Fatal("setup status must be available")
	}
	body := getRaw(t, base2+"/api/setup")
	if !strings.Contains(body, `"game"`) {
		t.Fatalf("setup passthrough %q", body)
	}
	res, err := http.Post(base+"/api/setup", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST setup status %d", res.StatusCode)
	}
}

// getRaw performs a GET and returns the body.
func getRaw(t *testing.T, url string) string {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return string(b)
}

func TestControlEvents(t *testing.T) {
	s, cs, base := controlFor(t, nil)
	res, err := http.Get(base + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("content type %q", ct)
	}
	reader := bufio.NewReader(res.Body)
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("read first event: %v", err)
	}
	if !strings.HasPrefix(line, "data: ") {
		t.Fatalf("first line %q", line)
	}
	// A state change pushes another event.
	s.mu.Lock()
	s.state = StateServing
	s.mu.Unlock()
	s.notify()
	_ = res.Body
	deadline := time.Now().Add(2 * time.Second)
	sawUpdate := false
	for time.Now().Before(deadline) {
		l, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		if strings.HasPrefix(l, "data: ") && strings.Contains(l, string(StateServing)) {
			sawUpdate = true
			break
		}
	}
	if !sawUpdate {
		t.Fatal("state change was not pushed over SSE")
	}
	// Closing the server ends the stream.
	cs.close()
}

func TestControlEventsNoFlusher(t *testing.T) {
	_, cs, _ := controlFor(t, nil)
	// A ResponseWriter without Flush must be rejected, not panic.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
	cs.handleEvents(&nonFlushWriter{rec}, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rec.Code)
	}
}

// nonFlushWriter hides the Flusher interface of the wrapped recorder.
type nonFlushWriter struct{ w *httptest.ResponseRecorder }

// Header implements http.ResponseWriter.
func (w *nonFlushWriter) Header() http.Header { return w.w.Header() }

// Write implements http.ResponseWriter.
func (w *nonFlushWriter) Write(p []byte) (int, error) { return w.w.Write(p) }

// WriteHeader implements http.ResponseWriter.
func (w *nonFlushWriter) WriteHeader(code int) { w.w.WriteHeader(code) }

func TestControlRestart(t *testing.T) {
	s, _, base := controlFor(t, nil)
	// Unknown role.
	if code := postStatus(t, base+"/api/restart/bogus"); code != http.StatusNotFound {
		t.Fatalf("unknown role status %d", code)
	}
	// Not running yet.
	if code := postStatus(t, base+"/api/restart/sidecar"); code != http.StatusConflict {
		t.Fatalf("not running status %d", code)
	}
	// Running: accepted and queued.
	child := newFakeChild(11)
	s.mu.Lock()
	s.children[roleSidecar] = &childRun{role: roleSidecar, state: ChildRunning, proc: child, started: s.deps.Now()}
	s.mu.Unlock()
	if code := postStatus(t, base+"/api/restart/sidecar"); code != http.StatusAccepted {
		t.Fatalf("restart status %d", code)
	}
	select {
	case a := <-s.actions:
		if a.kind != actionRestart || a.role != roleSidecar {
			t.Fatalf("queued action %+v", a)
		}
	case <-time.After(time.Second):
		t.Fatal("restart action was not queued")
	}
	// Non-POST is rejected.
	if code := getJSON(t, base+"/api/restart/sidecar", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET restart status %d", code)
	}
}

func TestControlShutdownAndRetry(t *testing.T) {
	s, _, base := controlFor(t, nil)
	if code := postStatus(t, base+"/api/shutdown"); code != http.StatusAccepted {
		t.Fatalf("shutdown status %d", code)
	}
	select {
	case a := <-s.actions:
		if a.kind != actionShutdown {
			t.Fatalf("queued action %+v", a)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown action was not queued")
	}
	if code := postStatus(t, base+"/api/retry"); code != http.StatusAccepted {
		t.Fatalf("retry status %d", code)
	}
	select {
	case a := <-s.actions:
		if a.kind != actionRetry {
			t.Fatalf("queued action %+v", a)
		}
	case <-time.After(time.Second):
		t.Fatal("retry action was not queued")
	}
	// Non-POST is rejected for both.
	if code := getJSON(t, base+"/api/shutdown", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET shutdown status %d", code)
	}
	if code := getJSON(t, base+"/api/retry", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET retry status %d", code)
	}
}

func TestControlPortFallback(t *testing.T) {
	// Preferred port busy: the control server falls back to an ephemeral port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	busy := ln.Addr().(*net.TCPAddr).Port
	s, _, _, _, _ := newTestSupervisor(t, nil)
	cs, err := newControlServer(s, testListenControl, busy)
	if err != nil {
		t.Fatalf("fallback failed: %v", err)
	}
	defer cs.close()
	if cs.port() == 0 || cs.port() == busy {
		t.Fatalf("expected an ephemeral fallback port, got %d", cs.port())
	}
}

func TestControlPortZeroValue(t *testing.T) {
	var cs *controlServer
	if got := cs.port(); got != 0 {
		t.Fatalf("nil control port %d", got)
	}
	cs.close()
}

func TestNewControlServerNeedsListener(t *testing.T) {
	if _, err := newControlServer(New(Config{Home: t.TempDir()}, Deps{}), nil, 0); err == nil {
		t.Fatal("nil listener must error")
	}
}

func TestControlServeError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var buf syncBuffer
	s.cfg.Stdout = &buf
	cs := &controlServer{s: s, ln: ln, done: make(chan struct{})}
	cs.srv = &http.Server{Handler: cs.Handler()}
	ctx, cancel := context.WithCancel(context.Background())
	// Closing the listener underneath Serve produces a non-ErrServerClosed error
	// that must be logged, not panic.
	go cs.serve(ctx)
	_ = ln.Close()
	cancel()
	cs.close()
}

func TestWriteControlJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeControlJSON(rec, http.StatusTeapot, map[string]any{"ok": true})
	if rec.Code != http.StatusTeapot || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("body %d %q", rec.Code, rec.Body.String())
	}
}

func TestRequestHelpersRejectFullQueue(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	// Fill the action queue.
	for i := 0; i < cap(s.actions); i++ {
		s.actions <- action{kind: actionShutdown}
	}
	if s.requestRestart(roleSidecar) {
		t.Fatal("full queue must reject a restart")
	}
	s.requestStop()
	s.requestRetry()
	if len(s.actions) != cap(s.actions) {
		t.Fatalf("queue length %d", len(s.actions))
	}
}

func TestRequestRestartRejectsNotRunning(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	if s.requestRestart(roleServer) {
		t.Fatal("not-running role must be rejected")
	}
	// A failed child can be restarted manually.
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer, state: ChildFailed, proc: newFakeChild(3)}
	s.mu.Unlock()
	if !s.requestRestart(roleServer) {
		t.Fatal("failed role must be restartable")
	}
}

func TestErrStopRequested(t *testing.T) {
	if errStopRequested.Error() == "" {
		t.Fatal("error text")
	}
	var cle crashLoopError
	cle = crashLoopError{Role: roleSidecar, Restarts: 4}
	if !strings.Contains(cle.Error(), "crash loop") {
		t.Fatalf("crash loop text %q", cle.Error())
	}
	if !errors.Is(errStopRequested, errStopRequested) {
		t.Fatal("errors.Is must see the sentinel")
	}
}
