package supervisor

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// seedRunningChild registers a running child and forwards its Wait result into
// the childRun exit channel (exactly what startChild does in production).
func seedRunningChild(s *Supervisor, role string, child *fakeChild, gen uint64) *childRun {
	cr := &childRun{
		role:    role,
		spec:    ChildSpec{Role: role, Name: "/fake/" + role, Args: []string{"serve"}},
		proc:    child,
		exitCh:  make(chan error, 1),
		gen:     gen,
		started: s.deps.Now(),
		state:   ChildRunning,
	}
	s.mu.Lock()
	s.children[role] = cr
	s.mu.Unlock()
	ch := cr.exitCh
	go func() { ch <- child.Wait() }()
	return cr
}

// monitorFor starts the monitor loop only (children already running) so exit
// handling and control actions are exercised without the startup chain.
func monitorFor(t *testing.T, s *Supervisor) (*fakeSpawner, context.CancelFunc, <-chan error) {
	t.Helper()
	spawner := &fakeSpawner{}
	for _, role := range childOrder {
		seedRunningChild(s, role, newFakeChild(100), 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	return spawner, cancel, done
}

func TestMonitorCleanCancel(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	_, cancel, done := monitorFor(t, s)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("clean cancel must return nil: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("monitor did not return")
	}
}

func TestMonitorRestartsServerOnExit(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Millisecond
		c.ProbeInterval = time.Hour
	})
	spawner := &fakeSpawner{}
	s.deps.Spawn = spawner
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Seed a running server whose fake exits on demand.
	server := newFakeChild(200)
	seedRunningChild(s, roleServer, server, 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	// The server exits: the monitor restarts it (fake spawner supplies a child
	// that is immediately ready).
	server.exit(errors.New("server crashed"))
	deadline := time.Now().Add(3 * time.Second)
	for spawner.startCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if spawner.startCount() != 1 {
		t.Fatalf("server was not restarted (starts=%d)", spawner.startCount())
	}
	if spec := spawner.lastSpec(); spec.Role != roleServer {
		t.Fatalf("restarted role %q", spec.Role)
	}
	s.mu.Lock()
	restarts := s.children[roleServer].restarts
	st := s.children[roleServer].state
	s.mu.Unlock()
	if restarts != 1 || st != ChildRunning {
		t.Fatalf("restart bookkeeping: restarts=%d state=%s", restarts, st)
	}
	cancel()
	<-done
}

func TestMonitorDeliberateStopIsNotRestarted(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	spawner := &fakeSpawner{}
	s.deps.Spawn = spawner
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := newFakeChild(201)
	cr := seedRunningChild(s, roleServer, server, 1)
	s.mu.Lock()
	cr.signaled = true
	s.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	server.exit(nil)
	time.Sleep(30 * time.Millisecond)
	if spawner.startCount() != 0 {
		t.Fatal("a deliberately stopped child must not be restarted")
	}
	cancel()
	<-done
}

func TestMonitorStaleGenerationIgnored(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.mu.Lock()
	s.children[roleSidecar] = &childRun{
		role: roleSidecar, proc: newFakeChild(1), exitCh: make(chan error, 1),
		gen: 5, state: ChildRunning,
	}
	s.mu.Unlock()
	// An exit event from an older generation must be ignored.
	if err := s.handleExit(ctx, exitEvent{role: roleSidecar, gen: 4, err: errors.New("old")}); err != nil {
		t.Fatalf("stale generation: %v", err)
	}
	if err := s.handleExit(ctx, exitEvent{role: "unknown", gen: 1}); err != nil {
		t.Fatalf("unknown role: %v", err)
	}
}

func TestMonitorCrashLoopMarksFailedWithControl(t *testing.T) {
	// With a control page the supervisor stays alive and offers Retry.
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.ProbeInterval = time.Hour
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 2
		d.ListenControl = testListenControl
	})
	s.control = &controlServer{s: s}
	crashing := &crashSpawner{}
	s.deps.Spawn = crashing
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seedRunningChild(s, roleSidecar, newFakeChild(300), 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	// Kick the first crash, then crash every restarted child: the chain must
	// stop restarting and reach the failed state instead of looping forever.
	s.mu.Lock()
	first := s.children[roleSidecar].proc.(*fakeChild)
	s.mu.Unlock()
	first.exit(errors.New("boom"))
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for i := 0; i < 16; i++ {
			if child := crashing.childAt(i); child != nil {
				select {
				case <-child.Exited():
				default:
					child.exit(errors.New("boom"))
				}
			}
		}
		if s.State() == StateFailed {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if s.State() != StateFailed {
		t.Fatalf("crash loop must reach failed (got %s)", s.State())
	}
	cancel()
	<-done
}

// crashSpawner hands out ready children that the test crashes on demand.
type crashSpawner struct {
	mu   sync.Mutex
	kids []*fakeChild
}

// Start implements Spawner.
func (c *crashSpawner) Start(_ context.Context, spec ChildSpec) (Child, error) {
	child := newFakeChild(500 + len(c.kids))
	child.markReady()
	c.mu.Lock()
	c.kids = append(c.kids, child)
	c.mu.Unlock()
	return child, nil
}

// childAt returns a spawned child.
func (c *crashSpawner) childAt(n int) *fakeChild {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n >= len(c.kids) {
		return nil
	}
	return c.kids[n]
}

func TestMonitorCrashLoopHeadlessFails(t *testing.T) {
	// Without a control page a crash loop must end the process (headless/CI).
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.ProbeInterval = time.Hour
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 1
	})
	child := newFakeChild(400)
	s.deps.Spawn = &alwaysFailSpawner{}
	seedRunningChild(s, roleServer, child, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	child.exit(errors.New("crash"))
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a headless crash loop must return an error")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("headless crash loop did not end the monitor")
	}
}

// alwaysFailSpawner fails every start.
type alwaysFailSpawner struct{}

// Start implements Spawner.
func (a *alwaysFailSpawner) Start(context.Context, ChildSpec) (Child, error) {
	return nil, errors.New("cannot restart")
}

func TestMonitorRestartAction(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	spawner := &fakeSpawner{}
	s.deps.Spawn = spawner
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sidecar := newFakeChild(600)
	seedRunningChild(s, roleSidecar, sidecar, 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	s.requestRestart(roleSidecar)
	deadline := time.Now().Add(2 * time.Second)
	for spawner.startCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if spawner.startCount() == 0 {
		t.Fatal("manual restart did not start a child")
	}
	if !sidecar.isStopped() {
		t.Fatal("manual restart must stop the old process")
	}
	cancel()
	<-done
}

func TestMonitorShutdownAction(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seedRunningChild(s, roleServer, newFakeChild(700), 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	s.requestStop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown action must end the monitor cleanly: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown action did not end the monitor")
	}
}

func TestMonitorRetryAction(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	spawner := &fakeSpawner{}
	s.deps.Spawn = spawner
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The sidecar is healthy, the server is failed: retry restarts only it.
	seedRunningChild(s, roleSidecar, newFakeChild(800), 1)
	seedRunningChild(s, roleServer, newFakeChild(801), 1)
	s.mu.Lock()
	s.children[roleServer].state = ChildFailed
	s.children[roleServer].restartAt = []time.Time{s.deps.Now()}
	s.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	s.requestRetry()
	deadline := time.Now().Add(2 * time.Second)
	for spawner.startCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if spawner.startCount() != 1 {
		t.Fatalf("retry must restart exactly the failed child (starts=%d)", spawner.startCount())
	}
	if spec := spawner.lastSpec(); spec.Role != roleServer {
		t.Fatalf("retried role %q", spec.Role)
	}
	s.mu.Lock()
	st := s.children[roleServer].state
	restartAt := len(s.children[roleServer].restartAt)
	s.mu.Unlock()
	if st != ChildRunning || restartAt != 0 {
		t.Fatalf("retry state=%s budget=%d", st, restartAt)
	}
	cancel()
	<-done
}

func TestMonitorRetryFailsAgain(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.ProbeInterval = time.Hour })
	s.deps.Spawn = &alwaysFailSpawner{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seedRunningChild(s, roleServer, newFakeChild(900), 1)
	s.mu.Lock()
	s.children[roleServer].state = ChildFailed
	s.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	s.requestRetry()
	deadline := time.Now().Add(2 * time.Second)
	for s.State() != StateFailed && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if s.State() != StateFailed {
		t.Fatalf("failed retry must stay failed (got %s)", s.State())
	}
	cancel()
	<-done
}

func TestHandleActionUnknown(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	if err := s.handleAction(context.Background(), action{kind: 99}, nil); err != nil {
		t.Fatalf("unknown action: %v", err)
	}
}

func TestProbeOnceFoldsResults(t *testing.T) {
	s, spawner, probe, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.SkipPrepare = true
		c.TelemetryFresh = time.Millisecond
	})
	touchSidecar(t, s.Config().ProgramDir)
	ctx := context.Background()
	if err := s.startSidecar(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.startServer(ctx); err != nil {
		t.Fatal(err)
	}
	_ = spawner
	// Both endpoints healthy with a moving seq: serving.
	probe.setResponse(200, []byte(`{"seq":1}`), nil)
	s.probeOnce(ctx)
	if h := s.Health(); h.State != StateServing || !h.ServerReady {
		t.Fatalf("serving health %+v", h)
	}
	// Stale telemetry: waiting for game.
	probe.setResponse(200, []byte(`{"seq":1}`), nil)
	s.mu.Lock()
	s.telemetryAt = s.deps.Now().Add(-time.Hour)
	s.mu.Unlock()
	s.probeOnce(ctx)
	if h := s.Health(); h.State != StateWaitingForGame || !h.WaitingForGame {
		t.Fatalf("waiting health %+v", h)
	}
	// Server probe fails: degraded.
	probe.setResponse(500, nil, nil)
	s.probeOnce(ctx)
	if h := s.Health(); h.State != StateDegraded {
		t.Fatalf("degraded health %+v", h)
	}
	// Recover.
	probe.setResponse(200, []byte(`{"seq":2}`), nil)
	s.probeOnce(ctx)
	if h := s.Health(); h.State != StateServing {
		t.Fatalf("recovered health %+v", h)
	}
}

func TestProbeRequiresRunningChild(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	// No children yet: both probes report false.
	s.probeOnce(context.Background())
	if s.State() != StateDegraded {
		t.Fatalf("state %s", s.State())
	}
}

func TestProbeNilProber(t *testing.T) {
	s, spawner, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Probe = nil })
	touchSidecar(t, s.Config().ProgramDir)
	ctx := context.Background()
	if err := s.startSidecar(ctx); err != nil {
		t.Fatal(err)
	}
	_ = spawner
	s.probeOnce(ctx)
	if s.State() != StateDegraded {
		t.Fatalf("state %s", s.State())
	}
}

func TestProbeFailureThreshold(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) { c.UnhealthyThreshold = 2 })
	probe := s.deps.Probe.(*fakeProbe)
	probe.setResponse(0, nil, errors.New("connection refused"))
	s.mu.Lock()
	s.children[roleSidecar] = &childRun{role: roleSidecar, proc: newFakeChild(1), state: ChildRunning}
	s.mu.Unlock()
	ctx := context.Background()
	s.probeOnce(ctx)
	if cr := s.children[roleSidecar]; cr.lastErr != "" {
		t.Fatalf("one failure must not set an error yet: %q", cr.lastErr)
	}
	s.probeOnce(ctx)
	if s.children[roleSidecar].lastErr == "" {
		t.Fatal("threshold must record the probe error")
	}
}

func TestNoteDedupe(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.note("a")
	s.note("a")
	s.note("b")
	s.mu.Lock()
	notes := append([]string(nil), s.notes...)
	s.mu.Unlock()
	if len(notes) != 2 {
		t.Fatalf("notes %v", notes)
	}
}

func TestSidecarStateLostNote(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.ProbeInterval = time.Hour
		c.RestartBase = time.Millisecond
	})
	spawner := &fakeSpawner{}
	s.deps.Spawn = spawner
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sidecar := newFakeChild(950)
	seedRunningChild(s, roleSidecar, sidecar, 1)
	s.mu.Lock()
	s.telemetryAt = s.deps.Now()
	s.mu.Unlock()
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	sidecar.exit(errors.New("sidecar died"))
	deadline := time.Now().Add(2 * time.Second)
	for len(s.Health().Notes) == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	h := s.Health()
	found := false
	for _, n := range h.Notes {
		if strings.Contains(n, "plugin state was lost") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the sidecar state-lost note, got %v", h.Notes)
	}
	cancel()
	<-done
}

func TestResetBudget(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer, restartAt: []time.Time{s.deps.Now()}}
	s.mu.Unlock()
	s.resetBudget(roleServer)
	if len(s.children[roleServer].restartAt) != 0 {
		t.Fatal("budget not reset")
	}
	s.resetBudget("missing") // must not panic
}
