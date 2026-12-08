package supervisor

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// dialControl is the test ListenControl: it binds a real loopback listener so
// the control-API handlers are exercised over HTTP without exposing a port in
// production tests.
func testListenControl(port int) (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:"+itoa(port))
}

// runSupervisor starts Run in a goroutine and returns the exit channel.
func runSupervisor(s *Supervisor, ctx context.Context) <-chan runResult {
	out := make(chan runResult, 1)
	go func() {
		code, err := s.Run(ctx)
		out <- runResult{code: code, err: err}
	}()
	return out
}

// runResult is one Run outcome.
type runResult struct {
	code int
	err  error
}

// waitState blocks until the supervisor reaches one of the states.
func waitState(t *testing.T, s *Supervisor, states ...State) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	last := s.State()
	for time.Now().Before(deadline) {
		last = s.State()
		for _, want := range states {
			if last == want {
				return
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("state did not reach %v (last seen %s)", states, last)
}

// waitResult reads the run result with a timeout.
func waitResult(t *testing.T, ch <-chan runResult) runResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("supervisor did not return")
		return runResult{}
	}
}

func TestNewAppliesDefaults(t *testing.T) {
	s := New(Config{Home: t.TempDir()}, Deps{})
	cfg := s.Config()
	if cfg.ServerPort != DefaultServerPort || cfg.ControlPort != DefaultControlPort || cfg.SidecarPort != DefaultSidecarPort {
		t.Fatalf("ports: %+v", cfg)
	}
	if cfg.PluginWS != "ws://127.0.0.1:25555/ws" {
		t.Fatalf("plugin ws %q", cfg.PluginWS)
	}
	if cfg.ProbeInterval != DefaultProbeInterval || cfg.ProbeTimeout != DefaultProbeTimeout {
		t.Fatalf("probe config %+v", cfg)
	}
	if cfg.ReadyTimeout != DefaultReadyTimeout || cfg.SidecarReadyTimeout != DefaultSidecarReadyTimeout {
		t.Fatalf("ready config %+v", cfg)
	}
	if cfg.RestartBase != DefaultRestartBase || cfg.RestartMax != DefaultRestartMax || cfg.MaxRestarts != DefaultMaxRestarts {
		t.Fatalf("restart config %+v", cfg)
	}
	if cfg.VersionString() != "dev" {
		t.Fatalf("version %q", cfg.VersionString())
	}
	if got := cfg.ShutdownBudget(); got != 11*time.Second {
		t.Fatalf("shutdown budget %v", got)
	}
}

func TestChainOrder(t *testing.T) {
	if got := Chain(); len(got) != 2 || got[0] != roleSidecar || got[1] != roleServer {
		t.Fatalf("chain %v", got)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		ok   bool
	}{
		{"zero", Config{}, false},
		{"home", Config{Home: "/h"}, true},
		{"bad server port", Config{Home: "/h", ServerPort: -1}, false},
		{"bad control port", Config{Home: "/h", ControlPort: 70000}, false},
		{"bad sidecar port", Config{Home: "/h", SidecarPort: -2}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.cfg.Validate()
			if (err == nil) != c.ok {
				t.Fatalf("validate %+v: %v", c.cfg, err)
			}
		})
	}
}

func TestPhasesIdle(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	// Before Run everything is the zero/default view.
	if s.State() != StateStarting {
		t.Fatalf("initial state %s", s.State())
	}
	h := s.Health()
	if h.Schema != schemaHealth || h.Version != "1.0.4" || len(h.Children) != 2 {
		t.Fatalf("health %+v", h)
	}
	if h.Children[0].State != ChildStarting || h.Children[1].State != ChildStarting {
		t.Fatalf("child defaults %+v", h.Children)
	}
}

func TestRunChainServesThenShutdown(t *testing.T) {
	s, spawner, probe, locker, opened := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.SkipPrepare = true
		c.NoBrowser = false
	})
	touchSidecar(t, s.Config().ProgramDir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := runSupervisor(s, ctx)
	waitState(t, s, StateWaitingForGame, StateServing)
	// Start order: sidecar first, then server.
	if got := spawner.startCount(); got != 2 {
		t.Fatalf("starts %d", got)
	}
	if spawner.specs[0].Role != roleSidecar || spawner.specs[1].Role != roleServer {
		t.Fatalf("start order %v", spawner.specs)
	}
	if !strings.HasSuffix(spawner.specs[0].Args[1], ":25555") {
		t.Fatalf("sidecar args %v", spawner.specs[0].Args)
	}
	// The page opens right after serving; wait for the open instead of racing it.
	if got := opened.waitFor(t, 1); len(got) != 1 || !strings.Contains(got[0], "http://127.0.0.1:") {
		t.Fatalf("opened %v", got)
	}
	// A probe round reports waiting-for-game (sidecar has no fresh frames yet).
	probe.setResponse(200, []byte(`{"seq":3}`), nil)
	s.probeOnce(ctx)
	if h := s.Health(); h.State != StateServing && h.State != StateWaitingForGame {
		t.Fatalf("health after probe %+v", h)
	}
	cancel()
	r := waitResult(t, done)
	if r.code != 0 || r.err != nil {
		t.Fatalf("exit %+v", r)
	}
	if s.State() != StateStopped {
		t.Fatalf("final state %s", s.State())
	}
	if !locker.wasUnlocked() {
		t.Fatal("lock must be released")
	}
	if !spawner.closed {
		t.Fatal("spawner must be closed")
	}
	// Both children were stopped, server before sidecar.
	if !spawner.children[0].isStopped() || !spawner.children[1].isStopped() {
		t.Fatal("children must be stopped")
	}
}

func TestRunPrepareRunsBeforeServer(t *testing.T) {
	stepper := &fakeStepper{status: []byte(`{"steps":[]}`)}
	s, spawner, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SkipPrepare = false
		d.Prepare = stepper
	})
	touchSidecar(t, s.Config().ProgramDir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := runSupervisor(s, ctx)
	waitState(t, s, StateWaitingForGame, StateServing)
	if !stepper.ran {
		t.Fatal("prepare must run")
	}
	if got := spawner.startCount(); got != 2 {
		t.Fatalf("starts %d", got)
	}
	if st := s.setupStatus(); len(st) == 0 || !strings.Contains(string(st), "steps") {
		t.Fatalf("setup status %q", st)
	}
	cancel()
	waitResult(t, done)
}

func TestRunPrepareFailureStopsChildren(t *testing.T) {
	stepper := &fakeStepper{err: errors.New("map build failed")}
	s, spawner, _, locker, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SkipPrepare = false
		d.Prepare = stepper
	})
	touchSidecar(t, s.Config().ProgramDir)
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "map build failed") {
		t.Fatalf("exit %+v", r)
	}
	if spawner.startCount() != 1 {
		t.Fatalf("server must not start after a failed prepare (starts=%d)", spawner.startCount())
	}
	if !spawner.childAt(0).isStopped() {
		t.Fatal("sidecar must be stopped")
	}
	if !locker.wasUnlocked() {
		t.Fatal("lock must be released")
	}
}

func TestRunPrepareCancelIsCleanExit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stepper := &fakeStepper{}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SkipPrepare = false
		d.Prepare = stepper
	})
	touchSidecar(t, s.Config().ProgramDir)
	d := runSupervisor(s, ctx)
	// Wait for the sidecar to be up, then cancel while prepare blocks.
	waitState(t, s, StateStarting)
	cancel()
	r := waitResult(t, d)
	if r.code != 0 || r.err != nil {
		t.Fatalf("cancelled prepare must exit 0: %+v", r)
	}
}

func TestRunSidecarMissingBinary(t *testing.T) {
	s, _, _, locker, _ := newTestSupervisor(t, nil)
	// An empty program dir has no sidecar: the chain must fail fast instead of
	// hanging on a ready handshake that can never happen.
	if err := os.Remove(filepath.Join(s.Config().ProgramDir, "plugin-sidecar")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := waitResult(t, runSupervisor(s, ctx))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "plugin sidecar not found") {
		t.Fatalf("exit %+v", r)
	}
	if !locker.wasUnlocked() {
		t.Fatal("lock must be released")
	}
}

func TestRunLockHeldSecondLaunch(t *testing.T) {
	s, spawner, _, _, opened := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.NoBrowser = false
		lockFn, _ := fakeLockFunc(ErrLocked)
		d.Lock = lockFn
	})
	home := s.Config().Home
	if err := writeRunInfo(home, RunInfo{PID: 1, ControlPort: 9123, ServerPort: 8080}); err != nil {
		t.Fatal(err)
	}
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 0 || r.err != nil {
		t.Fatalf("second launch must exit 0: %+v", r)
	}
	if spawner.startCount() != 0 {
		t.Fatal("second launch must not spawn children")
	}
	if got := opened.waitFor(t, 1); len(got) != 1 || !strings.Contains(got[0], ":9123") {
		t.Fatalf("second launch must open the running control page: %v", got)
	}
}

func TestRunLockHeldWithoutRunInfo(t *testing.T) {
	var buf syncBuffer
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		lockFn, _ := fakeLockFunc(ErrLocked)
		d.Lock = lockFn
		c.Stdout = &buf
	})
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 0 || r.err != nil {
		t.Fatalf("exit %+v", r)
	}
	if !strings.Contains(buf.String(), "already running") {
		t.Fatalf("expected an already-running message, got %q", buf.String())
	}
}

func TestRunLockError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		lockFn, _ := fakeLockFunc(errors.New("permission denied"))
		d.Lock = lockFn
	})
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "permission denied") {
		t.Fatalf("exit %+v", r)
	}
}

func TestRunNoHome(t *testing.T) {
	s := New(Config{Stdout: io.Discard}, Deps{Spawn: &fakeSpawner{}, Probe: &fakeProbe{}})
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil {
		t.Fatalf("exit %+v", r)
	}
}

func TestRunSidecarExitsBeforeReady(t *testing.T) {
	s, spawner, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		spec := &fakeSpawner{}
		_ = spec
		d.Spawn = &failingSpawner{err: errors.New("exec: no such file")}
	})
	touchSidecar(t, s.Config().ProgramDir)
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "no such file") {
		t.Fatalf("exit %+v", r)
	}
	_ = spawner
}

// failingSpawner always fails to start.
type failingSpawner struct{ err error }

// Start implements Spawner.
func (f *failingSpawner) Start(context.Context, ChildSpec) (Child, error) { return nil, f.err }

func TestRunSidecarNotReadyTimesOut(t *testing.T) {
	spawner := &fakeSpawner{notReady: map[string]bool{roleSidecar: true}}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SidecarReadyTimeout = 20 * time.Millisecond
		c.ShutdownGrace = 10 * time.Millisecond
		d.Spawn = spawner
	})
	touchSidecar(t, s.Config().ProgramDir)
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "did not become ready") {
		t.Fatalf("exit %+v", r)
	}
	if !spawner.childAt(0).isStopped() {
		t.Fatal("timed-out child must be stopped")
	}
}

func TestRunSidecarExitsBeforeReadyViaChild(t *testing.T) {
	// The fake child exits immediately instead of becoming ready.
	spawner := &fakeSpawner{notReady: map[string]bool{roleSidecar: true}, onStart: func(_ ChildSpec, c *fakeChild) {
		c.exit(errors.New("sidecar crashed: bad config"))
	}}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SidecarReadyTimeout = 2 * time.Second
		c.ShutdownGrace = 10 * time.Millisecond
		d.Spawn = spawner
	})
	touchSidecar(t, s.Config().ProgramDir)
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), "exited before ready") {
		t.Fatalf("exit %+v", r)
	}
}

func TestRunServerNotReadyTimesOut(t *testing.T) {
	spawner := &fakeSpawner{notReady: map[string]bool{roleServer: true}}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.ReadyTimeout = 20 * time.Millisecond
		c.ShutdownGrace = 10 * time.Millisecond
		d.Spawn = spawner
	})
	touchSidecar(t, s.Config().ProgramDir)
	r := waitResult(t, runSupervisor(s, context.Background()))
	if r.code != 1 || r.err == nil || !strings.Contains(r.err.Error(), roleServer) {
		t.Fatalf("exit %+v", r)
	}
	// Both children stopped, server before sidecar.
	if !spawner.childAt(0).isStopped() || !spawner.childAt(1).isStopped() {
		t.Fatal("children must be stopped after a failed ready handshake")
	}
}

func TestRunCancelledDuringStartup(t *testing.T) {
	// Cancel while the sidecar ready handshake is pending: clean exit 0.
	ctx, cancel := context.WithCancel(context.Background())
	spawner := &fakeSpawner{notReady: map[string]bool{roleSidecar: true}}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.SidecarReadyTimeout = 5 * time.Second
		c.ShutdownGrace = 10 * time.Millisecond
		d.Spawn = spawner
	})
	touchSidecar(t, s.Config().ProgramDir)
	d := runSupervisor(s, ctx)
	deadline := time.Now().Add(2 * time.Second)
	for spawner.startCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	cancel()
	r := waitResult(t, d)
	if r.code != 0 || r.err != nil {
		t.Fatalf("cancelled startup must exit 0: %+v", r)
	}
}

// syncBuffer is a goroutine-safe buffer for captured output.
type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

// Write implements io.Writer.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns the captured text.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
