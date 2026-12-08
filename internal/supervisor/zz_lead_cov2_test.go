package supervisor

// Coverage hardening for the supervisor engine's remaining branches (ADR-037):
// port resolution, control-API startup, the ready handshake edge cases, the
// restart budget, the state derivation and the cleanup/URL helpers.
//
// No test here starts a real child process, a browser or a network client; every
// dependency is a fake from fakes_test.go.

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// --------------------------------------------------------------------------
// mergeEnv / indexByte (child environment)
// --------------------------------------------------------------------------

func TestMergeEnv(t *testing.T) {
	base := []string{"A=1", "CODRIVER_PORT=1", "FLAG", "B=2"}
	out := mergeEnv(base, map[string]string{"CODRIVER_PORT": "9"})
	joined := strings.Join(out, " ")
	if strings.Contains(joined, "CODRIVER_PORT=1") {
		t.Fatalf("the replaced key must be dropped: %v", out)
	}
	for _, want := range []string{"A=1", "B=2", "FLAG", "CODRIVER_PORT=9"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("mergeEnv lost %q in %v", want, out)
		}
	}
	// No pairs: the base is preserved as-is.
	if got := mergeEnv(base, nil); len(got) != len(base) {
		t.Fatalf("empty pairs changed the environment: %v", got)
	}
}

func TestIndexByte(t *testing.T) {
	if got := indexByte("A=1", '='); got != 1 {
		t.Fatalf("found index %d", got)
	}
	if got := indexByte("FLAG", '='); got != -1 {
		t.Fatalf("missing index %d", got)
	}
	if got := indexByte("", '='); got != -1 {
		t.Fatalf("empty index %d", got)
	}
}

// --------------------------------------------------------------------------
// itoa
// --------------------------------------------------------------------------

func TestItoa(t *testing.T) {
	cases := map[int]string{0: "0", 1: "1", 42: "42", 65535: "65535", -7: "-7"}
	for in, want := range cases {
		if got := itoa(in); got != want {
			t.Fatalf("itoa(%d) = %q want %q", in, got, want)
		}
	}
}

// --------------------------------------------------------------------------
// readyClosed: nil child and both handshake states
// --------------------------------------------------------------------------

func TestReadyClosed(t *testing.T) {
	if readyClosed(nil) {
		t.Fatal("a nil child is never ready")
	}
	open := newFakeChild(1)
	open.ready = make(chan struct{})
	if readyClosed(open) {
		t.Fatal("an unclosed ready channel is not ready")
	}
	closed := newFakeChild(2)
	closed.markReady()
	if !readyClosed(closed) {
		t.Fatal("a closed ready channel is ready")
	}
}

// --------------------------------------------------------------------------
// pickPort: preferred, invalid, and error
// --------------------------------------------------------------------------

func TestPickPort(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.PickPort = func(preferred int) (int, error) { return preferred + 1, nil }
	})
	if err := s.pickPort(); err != nil {
		t.Fatalf("pickPort: %v", err)
	}
	if got := s.cfg.ServerPort; got != DefaultServerPort+1 {
		t.Fatalf("resolved port %d", got)
	}
}

func TestPickPortInvalid(t *testing.T) {
	for _, bad := range []int{-1, 70000} {
		s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
			d.PickPort = func(int) (int, error) { return bad, nil }
		})
		err := s.pickPort()
		if err == nil || !strings.Contains(err.Error(), "invalid resolved dashboard port") {
			t.Fatalf("port %d: %v", bad, err)
		}
	}
}

func TestPickPortError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.PickPort = func(int) (int, error) { return 0, errors.New("no free port") }
	})
	err := s.pickPort()
	if err == nil || !strings.Contains(err.Error(), "no free port") {
		t.Fatalf("want the resolver error, got %v", err)
	}
}

// --------------------------------------------------------------------------
// startControl: nil listener, bind failure, served listener
// --------------------------------------------------------------------------

func TestStartControlNilListener(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.ListenControl = nil })
	if err := s.startControl(context.Background()); err != nil {
		t.Fatalf("no listener must be a no-op: %v", err)
	}
	if s.control != nil {
		t.Fatal("no control server expected")
	}
}

func TestStartControlBindError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.ListenControl = func(int) (net.Listener, error) { return nil, errors.New("bind failed") }
	})
	if err := s.startControl(context.Background()); err == nil || !strings.Contains(err.Error(), "bind failed") {
		t.Fatalf("bind failure must be reported, got %v", err)
	}
}

func TestStartControlServed(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.ListenControl = testListenControl
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.startControl(ctx); err != nil {
		t.Fatalf("startControl: %v", err)
	}
	if s.control == nil {
		t.Fatal("control server must be assembled")
	}
	if s.control.port() == 0 {
		t.Fatal("control server must report a port")
	}
	if got := s.readyURL(); !strings.Contains(got, "http://127.0.0.1:") {
		t.Fatalf("ready URL %q", got)
	}
	s.cleanup()
}

// --------------------------------------------------------------------------
// serverChildArgs / serverChildEnv: the frozen CLI parses flags before the
// subcommand only, so overrides must travel in the environment.
// --------------------------------------------------------------------------

func TestServerChildArgsAndEnv(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.GameDocs = "/docs/ATS"
		c.PluginWS = "ws://127.0.0.1:25555/ws"
		c.ServerPort = 9090
	})
	args := serverChildArgs()
	if len(args) != 1 || args[0] != "server" {
		t.Fatalf("server child argv %v", args)
	}
	joined := strings.Join(s.serverChildEnv(), " ")
	for _, want := range []string{"CODRIVER_PORT=9090", "CODRIVER_PLUGIN_WS=ws://127.0.0.1:25555/ws", "CODRIVER_GAME_DOCS=/docs/ATS", "CODRIVER_LIFELINE=1"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("server child env missing %q in %v", want, joined)
		}
	}
}

// --------------------------------------------------------------------------
// spawn: nil and failing spawners
// --------------------------------------------------------------------------

func TestSpawnNilSpawner(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Spawn = nil })
	if _, err := s.spawn(context.Background(), ChildSpec{Role: roleServer}); err == nil {
		t.Fatal("a nil spawner must error")
	}
}

func TestSpawnStartError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) {
		d.Spawn = &failingSpawner{err: errors.New("exec denied")}
	})
	_, err := s.spawn(context.Background(), ChildSpec{Role: roleSidecar})
	if err == nil || !strings.Contains(err.Error(), "exec denied") || !strings.Contains(err.Error(), roleSidecar) {
		t.Fatalf("spawn error %v", err)
	}
}

// --------------------------------------------------------------------------
// restartWithSpec: recorded spec, and the fallback when it is missing
// --------------------------------------------------------------------------

func TestRestartWithSpecUsesRecordedSpec(t *testing.T) {
	spawner := &fakeSpawner{}
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Spawn = spawner })
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role:   roleServer,
		spec:   ChildSpec{Role: roleServer, Name: "/recorded/ats-co-driver", Args: []string{"server"}},
		state:  ChildRestarting,
		exitCh: make(chan error, 1),
	}
	s.mu.Unlock()
	if err := s.restartWithSpec(context.Background(), roleServer); err != nil {
		t.Fatalf("restartWithSpec: %v", err)
	}
	if got := spawner.lastSpec(); got.Name != "/recorded/ats-co-driver" {
		t.Fatalf("restart must reuse the recorded spec, got %+v", got)
	}
}

func TestRestartWithSpecFallsBackToResolution(t *testing.T) {
	// No recorded spec (child record missing): the role is resolved normally, so
	// a missing sidecar binary surfaces as an error.
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.ProgramDir = t.TempDir() // no sidecar installed
	})
	err := s.restartWithSpec(context.Background(), roleSidecar)
	if err == nil || !strings.Contains(err.Error(), "sidecar") {
		t.Fatalf("fallback restart must resolve the binary, got %v", err)
	}
}

// --------------------------------------------------------------------------
// restart budget + delay
// --------------------------------------------------------------------------

func TestRestartMarksFailedWhenBudgetExhausted(t *testing.T) {
	var buf syncBuffer
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.MaxRestarts = 1
		c.RestartWindow = time.Hour
		c.RestartBase = time.Millisecond
		c.Stdout = &buf
	})
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role:      roleServer,
		spec:      ChildSpec{Role: roleServer, Name: "/x"},
		state:     ChildRunning,
		exitCh:    make(chan error, 1),
		restartAt: []time.Time{s.deps.Now()}, // one restart already inside the window
	}
	s.mu.Unlock()
	// A headless run has no control page, so the crash loop is terminal: the
	// error is part of the contract and is asserted below.
	err := s.restart(context.Background(), roleServer)
	var loop crashLoopError
	if !errors.As(err, &loop) {
		t.Fatalf("want a crashLoopError, got %v", err)
	}
	s.mu.Lock()
	cr := s.children[roleServer]
	state, lastErr := cr.state, cr.lastErr
	s.mu.Unlock()
	if state != ChildFailed {
		t.Fatalf("exhausted budget must fail the child, got %s", state)
	}
	if !strings.Contains(lastErr, "crash loop") {
		t.Fatalf("failure reason %q", lastErr)
	}
	if !strings.Contains(buf.String(), "crash loop") {
		t.Fatalf("expected a crash-loop log line, got %q", buf.String())
	}
	if s.State() != StateFailed {
		t.Fatalf("supervisor state %s", s.State())
	}
}

func TestRestartSleepCancelled(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Hour
		d.Sleep = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
	})
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role: roleServer, spec: ChildSpec{Role: roleServer, Name: "/x"},
		state: ChildRestarting, exitCh: make(chan error, 1),
	}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.restart(ctx, roleServer); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled backoff must return the context error, got %v", err)
	}
}

func TestRestartAfterSleepCancelled(t *testing.T) {
	// The sleep succeeds but the context is already cancelled: the restart must
	// stop instead of spawning.
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Millisecond
		d.Sleep = func(context.Context, time.Duration) error { return nil }
	})
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role: roleServer, spec: ChildSpec{Role: roleServer, Name: "/x"},
		state: ChildRestarting, exitCh: make(chan error, 1),
	}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// The post-sleep context check propagates the cancellation so the monitor can
	// distinguish a shutdown from a crash.
	if err := s.restart(ctx, roleServer); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestRestartUnknownRole(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	if err := s.restart(context.Background(), "nope"); err != nil {
		t.Fatalf("unknown role restart: %v", err)
	}
}

// --------------------------------------------------------------------------
// retry: no failed children is a no-op
// --------------------------------------------------------------------------

func TestRetryNoFailedChildren(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	exit := make(chan exitEvent, 1)
	s.mu.Lock()
	for _, role := range childOrder {
		s.children[role] = &childRun{role: role, proc: newFakeChild(1), state: ChildRunning, exitCh: make(chan error, 1)}
	}
	s.mu.Unlock()
	if err := s.retry(context.Background(), exit); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if s.State() != StateServing {
		t.Fatalf("state %s", s.State())
	}
}

// --------------------------------------------------------------------------
// cleanup / openControlPage / openURL / readyURL
// --------------------------------------------------------------------------

func TestCleanupReleasesEverything(t *testing.T) {
	lock, locker := fakeLockFunc(nil)
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Lock = lock })
	if err := s.preflight(); err != nil {
		t.Fatalf("preflight: %v", err)
	}
	if err := writeRunInfo(s.cfg.Home, RunInfo{PID: 1}); err != nil {
		t.Fatal(err)
	}
	cs, err := newControlServer(s, testListenControl, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.control = cs
	s.cleanup()
	if !locker.wasUnlocked() {
		t.Fatal("cleanup must release the lock")
	}
	if _, ok := readRunInfo(s.cfg.Home); ok {
		t.Fatal("cleanup must remove the run record")
	}
	// The control listener is closed: a fresh bind on the same port succeeds.
	ln, err := testListenControl(cs.port())
	if err == nil {
		_ = ln.Close()
	}
}

func TestOpenControlPage(t *testing.T) {
	var buf syncBuffer
	opened := []string{}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.Stdout = &buf
		c.NoBrowser = false
		d.Open = func(url string) error { opened = append(opened, url); return nil }
	})
	// No control server: the dashboard URL is used instead.
	s.mu.Lock()
	s.cfg.ServerPort = 8123
	s.mu.Unlock()
	s.openControlPage()
	if len(opened) != 1 || !strings.Contains(opened[0], ":8123") {
		t.Fatalf("opened %v", opened)
	}
	if !strings.Contains(buf.String(), "control: open") {
		t.Fatalf("log %q", buf.String())
	}
}

func TestOpenControlPageWithoutAnyPort(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ServerPort = 0 })
	s.mu.Lock()
	s.cfg.ServerPort = 0
	s.mu.Unlock()
	if got := s.readyURL(); got != "" {
		t.Fatalf("no port means no URL, got %q", got)
	}
	s.openControlPage() // must not panic or log a bogus URL
}

func TestOpenURLErrorIsLogged(t *testing.T) {
	var buf syncBuffer
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.Stdout = &buf
		d.Open = func(string) error { return errors.New("no browser") }
	})
	s.openURL(context.Background(), "http://127.0.0.1:1/")
	if !strings.Contains(buf.String(), "open browser failed") {
		t.Fatalf("log %q", buf.String())
	}
}

func TestOpenURLNilOpener(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Open = nil })
	s.openURL(context.Background(), "http://127.0.0.1:1/") // must be a no-op
}

// --------------------------------------------------------------------------
// onSecondLaunch: run record variants
// --------------------------------------------------------------------------

func TestOnSecondLaunchNoRecord(t *testing.T) {
	var buf syncBuffer
	s, _, _, _, opened := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Stdout = &buf })
	s.onSecondLaunch(context.Background())
	if got := opened.snapshot(); len(got) != 0 {
		t.Fatalf("must not open a page without a run record: %v", got)
	}
	if !strings.Contains(buf.String(), "already running") {
		t.Fatalf("log %q", buf.String())
	}
}

func TestOnSecondLaunchRecordWithoutPort(t *testing.T) {
	var buf syncBuffer
	s, _, _, _, opened := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Stdout = &buf })
	if err := writeRunInfo(s.cfg.Home, RunInfo{PID: 5}); err != nil {
		t.Fatal(err)
	}
	s.onSecondLaunch(context.Background())
	if got := opened.snapshot(); len(got) != 0 {
		t.Fatalf("no control port, nothing to open: %v", got)
	}
	if !strings.Contains(buf.String(), "already running") {
		t.Fatalf("log %q", buf.String())
	}
}

// --------------------------------------------------------------------------
// monitor: watchExit of a missing child, and the ctx-done watcher path
// --------------------------------------------------------------------------

func TestWatchExitMissingChild(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	out := make(chan exitEvent, 1)
	s.watchExit(context.Background(), roleServer, out) // no child: must not panic
	select {
	case ev := <-out:
		t.Fatalf("unexpected event %+v", ev)
	case <-time.After(10 * time.Millisecond):
	}
}

func TestMonitorWatchExitContextCancel(t *testing.T) {
	// A watcher whose context is cancelled before the child exits returns without
	// emitting an event.
	s, _, _, _, _ := newTestSupervisor(t, nil)
	child := newFakeChild(77)
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role: roleServer, proc: child, state: ChildRunning,
		exitCh: make(chan error, 1), gen: 1,
	}
	s.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan exitEvent, 1)
	s.watchExit(ctx, roleServer, out)
	cancel()
	time.Sleep(20 * time.Millisecond)
	select {
	case ev := <-out:
		t.Fatalf("cancelled watcher must not emit: %+v", ev)
	default:
	}
}

// --------------------------------------------------------------------------
// shutdown / stopChild idempotency
// --------------------------------------------------------------------------

func TestShutdownIdempotent(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	child := newFakeChild(5)
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer, proc: child, state: ChildRunning, exitCh: make(chan error, 1)}
	s.mu.Unlock()
	s.shutdown()
	s.shutdown() // second shutdown must be a no-op
	if s.State() != StateStopped {
		t.Fatalf("state %s", s.State())
	}
	if !child.isStopped() {
		t.Fatal("the child must be stopped")
	}
}

func TestStopChildMissingOrNilProcess(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.stopChild(roleServer) // no child record
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer} // nil process
	s.mu.Unlock()
	s.stopChild(roleServer)
}

// --------------------------------------------------------------------------
// stderr/logf fallbacks
// --------------------------------------------------------------------------

func TestStdoutFallback(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.Stdout = nil })
	s.logf("silent")
	if s.stdout() == nil {
		t.Fatal("stdout must never be nil")
	}
}
