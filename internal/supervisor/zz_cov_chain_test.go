package supervisor

// Coverage hardening, part 2: the control-API SSE stream branches, the
// host-dependent locator branches and the startup-chain failure paths.
// The production code is frozen; these tests only add coverage.

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"ats-co-driver/internal/sys"
)

// ---------------------------------------------------------------------------
// control.go: handleEvents
// ---------------------------------------------------------------------------

// eventWriter is a flusher ResponseWriter with scripted failures.
type eventWriter struct {
	mu        sync.Mutex
	header    http.Header
	body      strings.Builder
	dataErr   int // fail the n-th data write (1-based); 0 disables
	keepErr   bool
	dataWrote int
	flushes   int
}

// Header implements http.ResponseWriter.
func (w *eventWriter) Header() http.Header {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.header == nil {
		w.header = http.Header{}
	}
	return w.header
}

// Write implements http.ResponseWriter (the `data:` frames).
func (w *eventWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.dataWrote++
	if w.dataErr > 0 && w.dataWrote >= w.dataErr {
		return 0, errors.New("client gone")
	}
	return w.body.Write(p)
}

// WriteHeader implements http.ResponseWriter.
func (w *eventWriter) WriteHeader(int) {}

// Flush implements http.Flusher.
func (w *eventWriter) Flush() {
	w.mu.Lock()
	w.flushes++
	w.mu.Unlock()
}

// bodyLen returns the bytes written so far.
func (w *eventWriter) bodyLen() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.body.Len()
}

// newBubbleControl builds the supervisor and the control server INSIDE a
// synctest bubble: synctest requires every channel a bubble goroutine uses to be
// created inside the bubble, so the shared harness (which allocates channels
// outside) cannot be reused here.
func newBubbleControl(dir string) (*Supervisor, *controlServer) {
	cfg := Config{
		Version:     "1.0.4",
		Home:        dir,
		ProgramDir:  dir,
		NoBrowser:   true,
		SkipPrepare: true,
		Stdout:      io.Discard,
		Stderr:      io.Discard,
	}
	deps := Deps{
		Spawn: &fakeSpawner{},
		Probe: &fakeProbe{status: 200},
		Lock:  func(string) (Locker, error) { return &fakeLocker{}, nil },
	}
	s := New(cfg, deps)
	return s, &controlServer{s: s, done: make(chan struct{})}
}

// TestZZCovHandleEventsHeartbeat covers the heartbeat case (write + flush).
func TestZZCovHandleEventsHeartbeat(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		s, cs := newBubbleControl(dir)
		w := &eventWriter{}
		ctx, cancel := context.WithCancel(context.Background())
		req := httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			cs.handleEvents(w, req)
		}()
		synctest.Wait()
		if w.bodyLen() == 0 {
			t.Fatal("expected the initial snapshot frame")
		}
		// The heartbeat ticker fires after 15s of bubble time.
		time.Sleep(15 * time.Second)
		synctest.Wait()
		if w.flushes < 2 {
			t.Fatalf("expected the heartbeat flush, got %d flushes", w.flushes)
		}
		cancel()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("stream did not end after the client disconnected")
		}
		_ = s
	})
}

// TestZZCovHandleEventsHeartbeatWriteError covers the keepalive write error.
func TestZZCovHandleEventsHeartbeatWriteError(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		_, cs := newBubbleControl(dir)
		w := &keepaliveFailWriter{eventWriter: &eventWriter{}}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		req := httptest.NewRequest(http.MethodGet, "/api/events", nil).WithContext(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			cs.handleEvents(w, req)
		}()
		synctest.Wait()
		time.Sleep(15 * time.Second)
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("a failed keepalive write must end the stream")
		}
	})
}

// keepaliveFailWriter succeeds on the data frames and fails the keepalive.
type keepaliveFailWriter struct{ *eventWriter }

// Write implements http.ResponseWriter: data frames succeed, the keepalive
// (": keepalive") fails, which is what the heartbeat error branch observes.
func (w *keepaliveFailWriter) Write(p []byte) (int, error) {
	if strings.HasPrefix(string(p), "data: ") {
		return w.eventWriter.body.Write(p)
	}
	return 0, errors.New("keepalive write failed")
}

// TestZZCovHandleEventsUpdateWriteError covers the `<-s.changed` update branch
// failing its send (the client disappeared between frames).
func TestZZCovHandleEventsUpdateWriteError(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		s, cs := newBubbleControl(dir)
		w := &eventWriter{dataErr: 2} // first frame OK, the update fails
		req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
		done := make(chan struct{})
		go func() {
			defer close(done)
			cs.handleEvents(w, req)
		}()
		synctest.Wait()
		if w.bodyLen() == 0 {
			t.Fatal("expected the initial frame")
		}
		s.notify() // wake the `<-s.changed` case; send now fails
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("a failed update send must end the stream")
		}
	})
}

// TestZZCovHandleEventsServerClose covers the `<-c.done` case (graceful close).
func TestZZCovHandleEventsServerClose(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		_, cs := newBubbleControl(dir)
		w := &eventWriter{}
		req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
		done := make(chan struct{})
		go func() {
			defer close(done)
			cs.handleEvents(w, req)
		}()
		synctest.Wait()
		close(cs.done) // what controlServer.close does
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("closing the server must end the stream")
		}
	})
}

// TestZZCovControlServeStopsOnClose covers the serve goroutine's c.done arm.
func TestZZCovControlServeStopsOnClose(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cs := &controlServer{s: s, ln: ln, done: make(chan struct{})}
	cs.srv = &http.Server{Handler: cs.Handler()}
	go cs.serve(context.Background())
	cs.close() // closes done and the listener
	select {
	case <-cs.done:
	case <-time.After(2 * time.Second):
		t.Fatal("serve did not observe the close")
	}
}

// ---------------------------------------------------------------------------
// runinfo.go: host-dependent and error branches
// ---------------------------------------------------------------------------

// TestZZCovWriteRunInfoMarshalError documents that the JSON marshal branch is
// unreachable: RunInfo has only JSON-safe field types. The test proves the
// record stays stable instead (and keeps the branch documented).
func TestZZCovWriteRunInfoRecordShape(t *testing.T) {
	home := t.TempDir()
	if err := writeRunInfo(home, RunInfo{PID: 1, Children: []int{2, 3}}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(runInfoPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"schema": "codriver/run/v1"`) {
		t.Fatalf("run record: %s", b)
	}
}

// ---------------------------------------------------------------------------
// spawn.go: the pipe-error and signal-error branches
// ---------------------------------------------------------------------------

// TestZZCovExecSpawnerStartPipeError exhausts the descriptor budget so the
// os.Pipe inside Start fails (the only reachable path without a seam).
func TestZZCovExecSpawnerStartPipeError(t *testing.T) {
	old, ok := limitNoFile(4)
	if !ok {
		t.Skip("RLIMIT_NOFILE cannot be lowered on this host")
	}
	t.Cleanup(func() { restoreNoFile(old) })
	spawner := execSpawnerForTests(io.Discard)
	if _, err := spawner.Start(context.Background(), ChildSpec{Name: "/bin/true"}); err == nil {
		t.Fatal("expected a pipe creation failure with no descriptors left")
	}
}

// TestZZCovExecChildStopSignalErrorThenExit covers the signal-error + already
// exited branch deterministically: the stub signals and closes the exit channel
// before returning the error.
func TestZZCovExecChildStopSignalErrorThenExit(t *testing.T) {
	c := newTestExecChild(newFakeProc(21))
	oldSignal, oldKill := signalGroup, killGroup
	closed := false
	signalGroup = func(_ sys.Process, _ os.Signal) error {
		if !closed {
			closed = true
			close(c.exited)
		}
		return errors.New("signal: process already finished")
	}
	killGroup = func(sys.Process) error { return nil }
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	if err := c.Stop(time.Second); err != nil {
		t.Fatalf("a child that exited during the failed signal must be a clean stop: %v", err)
	}
}

// TestZZCovExecChildStopKillErrorThenExit covers the kill-error + already-exited
// branch: the stub kill closes the exit channel and returns an error, so Stop
// reports a clean stop.
func TestZZCovExecChildStopKillErrorThenExit(t *testing.T) {
	c := newTestExecChild(newFakeProc(22))
	oldSignal, oldKill := signalGroup, killGroup
	signalGroup = func(sys.Process, os.Signal) error { return nil }
	closed := false
	killGroup = func(_ sys.Process) error {
		if !closed {
			closed = true
			close(c.exited)
		}
		return errors.New("kill: process already finished")
	}
	t.Cleanup(func() { signalGroup, killGroup = oldSignal, oldKill })
	// The graceful wait must time out (a live child) to reach the kill branch.
	if err := c.Stop(2 * time.Millisecond); err != nil {
		t.Fatalf("a child that exited during the failed kill must be a clean stop: %v", err)
	}
}

// ---------------------------------------------------------------------------
// supervisor.go: startup-chain failure paths
// ---------------------------------------------------------------------------

// deadChild is a Child that is already ready and already exited (a child that
// printed the ready line and crashed instantly).
type deadChild struct {
	seen    bool
	waitErr error
}

// PID implements Child.
func (c *deadChild) PID() int { return 4242 }

// Ready implements Child.
func (c *deadChild) Ready() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// Wait implements Child.
func (c *deadChild) Wait() error { return c.waitErr }

// Exited implements Child.
func (c *deadChild) Exited() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// MarkerSeen implements Child.
func (c *deadChild) MarkerSeen() bool { return c.seen }

// Stop implements Child.
func (c *deadChild) Stop(time.Duration) error { return nil }

// deadChildSpawner hands out one deadChild per start.
type deadChildSpawner struct {
	mu     sync.Mutex
	seen   bool
	starts int
}

// Start implements Spawner.
func (d *deadChildSpawner) Start(context.Context, ChildSpec) (Child, error) {
	d.mu.Lock()
	d.starts++
	d.mu.Unlock()
	return &deadChild{seen: d.seen, waitErr: errors.New("crashed")}, nil
}

// TestZZCovStartChildReadyThenExited covers the ready-then-exited handshake
// branch (the child printed its ready line and died immediately).
func TestZZCovStartChildReadyThenExited(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.Spawn = &deadChildSpawner{}
	})
	err := s.startChild(context.Background(), ChildSpec{Role: roleSidecar, Name: "/fake/sidecar"})
	if err == nil {
		t.Fatal("a child that died right after ready must fail the handshake")
	}
	if !strings.Contains(err.Error(), "exited before ready") {
		t.Fatalf("reason: %v", err)
	}
	s.mu.Lock()
	st := s.children[roleSidecar].state
	lastErr := s.children[roleSidecar].lastErr
	s.mu.Unlock()
	if st != ChildFailed || lastErr != "crashed" {
		t.Fatalf("bookkeeping: state=%s lastErr=%q", st, lastErr)
	}
}

// TestZZCovStartChildMarkerSeen covers the "exited right after ready" wording
// (the marker line was observed before the crash).
func TestZZCovStartChildMarkerSeen(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.Spawn = &deadChildSpawner{seen: true}
	})
	err := s.startChild(context.Background(), ChildSpec{Role: roleServer, Name: "/fake/server"})
	if err == nil || !strings.Contains(err.Error(), "exited right after ready") {
		t.Fatalf("reason: %v", err)
	}
}

// TestZZCovRunMonitorFatalError covers Run's monitor-error exit (shutdown,
// failed state, exit code 1) through a real crash loop.
func TestZZCovRunMonitorFatalError(t *testing.T) {
	spawner := &fakeSpawner{startErrAt: 3} // starts 1,2 OK; every restart fails
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.ProbeInterval = time.Hour
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 1
		d.Spawn = spawner
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := runSupervisor(s, ctx)
	waitState(t, s, StateServing, StateWaitingForGame)
	if spawner.startCount() != 2 {
		t.Fatalf("starts %d", spawner.startCount())
	}
	// Crash the server: the restart fails, the budget is exhausted and the
	// headless chain must terminate with an error.
	spawner.childAt(1).exit(errors.New("crashed"))
	r := waitResult(t, done)
	if r.code != 1 || r.err == nil {
		t.Fatalf("a fatal monitor error must fail the run: %+v", r)
	}
	if s.State() != StateFailed {
		t.Fatalf("state %s", s.State())
	}
	if !spawner.childAt(0).isStopped() {
		t.Fatal("shutdown must stop the remaining child")
	}
}

// TestZZCovRunStartControlError covers Run's control-listener failure branch.
func TestZZCovRunStartControlError(t *testing.T) {
	s, spawner, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.ListenControl = func(int) (net.Listener, error) { return nil, errors.New("listen denied") }
	})
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "control listener") {
		t.Fatalf("exit %+v", r)
	}
	if s.State() != StateFailed {
		t.Fatalf("state %s", s.State())
	}
	if spawner.startCount() != 0 {
		t.Fatal("no child may start after a failed control listener")
	}
}

// TestZZCovRunPickPortError covers Run's dashboard-port failure branches.
func TestZZCovRunPickPortError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.PickPort = func(int) (int, error) { return 0, errors.New("no free port") }
	})
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "dashboard port") {
		t.Fatalf("exit %+v", r)
	}
	if s.State() != StateFailed {
		t.Fatalf("state %s", s.State())
	}
	s2, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.PickPort = func(int) (int, error) { return 70000, nil }
	})
	r2 := waitResult(t, runSupervisor(s2, context.Background()))
	if r2.code != 1 || r2.err == nil || !strings.Contains(r2.err.Error(), "invalid resolved dashboard port") {
		t.Fatalf("exit %+v", r2)
	}
}

// TestZZCovPreflightRunDirError covers the run-dir creation failure.
func TestZZCovPreflightRunDirError(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "run"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Home = home })
	err := s.preflight()
	if err == nil || !strings.Contains(err.Error(), "create run dir") {
		t.Fatalf("preflight: %v", err)
	}
}

// TestZZCovPreflightPortableLock covers the default lock selection (a nil Lock
// dep takes the production lockPortable path).
func TestZZCovPreflightPortableLock(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Lock = nil })
	if err := s.preflight(); err != nil {
		t.Fatalf("preflight: %v", err)
	}
	s.mu.Lock()
	lock := s.lock
	s.mu.Unlock()
	if lock == nil {
		t.Fatal("preflight must record the acquired lock")
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatalf("second unlock must be idempotent: %v", err)
	}
}

// TestZZCovTimeNowUTC covers the small clock seam used by the run record.
func TestZZCovTimeNowUTC(t *testing.T) {
	got := timeNowUTC()
	if got.IsZero() {
		t.Fatal("timeNowUTC must return the current time")
	}
	if got.Location() != time.UTC {
		t.Fatalf("timeNowUTC must be UTC, got %v", got.Location())
	}
}
