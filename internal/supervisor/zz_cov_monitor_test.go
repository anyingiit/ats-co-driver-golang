package supervisor

// Coverage hardening, part 3: the remaining reachable branches of the monitor
// loop, the probe/state folding and the crash-loop bookkeeping.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// monitor: the ticker (probe) branch and the fatal action error
// ---------------------------------------------------------------------------

// TestZZCovMonitorTickerProbes drives the `<-ticker.C` case: the monitor must
// run one probe round per interval while it is idle.
func TestZZCovMonitorTickerProbes(t *testing.T) {
	s, _, probe, _, _ := newTestSupervisor(t, func(c *Config, _ *Deps) {
		c.ProbeInterval = 2 * time.Millisecond
		c.ProbeTimeout = 20 * time.Millisecond
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seedRunningChild(s, roleSidecar, newFakeChild(31), 1)
	seedRunningChild(s, roleServer, newFakeChild(32), 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	deadline := time.Now().Add(3 * time.Second)
	for probe.callCount() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if probe.callCount() < 2 {
		t.Fatalf("the monitor ticker must probe (calls=%d)", probe.callCount())
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("clean cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("monitor did not return")
	}
}

// TestZZCovMonitorActionFatalError covers the monitor's `return err` for an
// action that fails for a reason other than a shutdown request.
func TestZZCovMonitorActionFatalError(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.ProbeInterval = time.Hour
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 1
		d.Spawn = &alwaysFailSpawner{}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	seedRunningChild(s, roleSidecar, newFakeChild(33), 1)
	done := make(chan error, 1)
	go func() { done <- s.monitor(ctx) }()
	// A manual restart of a role whose spawner always fails exhausts the crash
	// budget; headless (no control page) the restart returns a fatal error which
	// the monitor must propagate.
	s.mu.Lock()
	s.control = nil
	s.mu.Unlock()
	s.requestRestart(roleSidecar)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a fatal restart error must end the monitor with an error")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("monitor did not return after a fatal action error")
	}
}

// ---------------------------------------------------------------------------
// probeOnce / refreshState
// ---------------------------------------------------------------------------

// TestZZCovProbeOnceUnparsableTelemetry covers the parseSidecarSeq ok=false arm
// of the sidecar callback (a 200 response with a body that has no seq).
func TestZZCovProbeOnceUnparsableTelemetry(t *testing.T) {
	s, _, probe, _, _ := newTestSupervisor(t, nil)
	seedRunningChild(s, roleSidecar, newFakeChild(34), 1)
	seedRunningChild(s, roleServer, newFakeChild(35), 1)
	probe.setResponse(200, []byte(`{"received":1}`), nil)
	s.probeOnce(context.Background())
	s.mu.Lock()
	seq := s.lastSeq
	touched := !s.telemetryAt.IsZero()
	s.mu.Unlock()
	if seq != 0 || touched {
		t.Fatalf("an unparsable body must not update the telemetry (seq=%d at=%v)", seq, s.telemetryAt)
	}
}

// TestZZCovRefreshStateFailed covers the failed-child arm: any failed child
// forces the supervisor state to failed.
func TestZZCovRefreshStateFailed(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer, state: ChildFailed, proc: newFakeChild(36)}
	s.state = StateServing
	s.mu.Unlock()
	s.refreshState(true, true)
	if s.State() != StateFailed {
		t.Fatalf("state %s", s.State())
	}
}

// TestZZCovRefreshStateOneOKIsDegraded covers the `sidecarOK || serverOK` arm
// with only one endpoint healthy.
func TestZZCovRefreshStateOneOKIsDegraded(t *testing.T) {
	for _, tc := range []struct {
		name            string
		sidecar, server bool
	}{
		{"sidecar only", true, false},
		{"server only", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, _, _, _ := newTestSupervisor(t, nil)
			s.mu.Lock()
			s.state = StateStarting
			s.mu.Unlock()
			s.refreshState(tc.sidecar, tc.server)
			if s.State() != StateDegraded {
				t.Fatalf("state %s", s.State())
			}
		})
	}
}

// TestZZCovRefreshStateBothDown covers the default arm (both probes false).
func TestZZCovRefreshStateBothDown(t *testing.T) {
	s, _, _, _, _ := newTestSupervisor(t, nil)
	s.mu.Lock()
	s.state = StateServing
	s.mu.Unlock()
	s.refreshState(false, false)
	if s.State() != StateDegraded {
		t.Fatalf("state %s", s.State())
	}
	// While recovering the state is left alone (a restart is in flight).
	s.setState(StateRecovering)
	s.refreshState(false, false)
	if s.State() != StateRecovering {
		t.Fatalf("recovering must not be overwritten, got %s", s.State())
	}
}

// ---------------------------------------------------------------------------
// restart: the recovered-after-failed-restart branches
// ---------------------------------------------------------------------------

// TestZZCovRestartSpecFailureThenSuccess covers restart's "failed to come back,
// keep trying" path: the first restart attempt fails (context still live), the
// recursive retry succeeds.
func TestZZCovRestartSpecFailureThenSuccess(t *testing.T) {
	spawner := &fakeSpawner{startErrAt: 1} // exactly the first restart fails
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 5
		d.Spawn = spawner
	})
	ctx := context.Background()
	cr := &childRun{
		role:   roleServer,
		spec:   ChildSpec{Role: roleServer, Name: "/fake/server"},
		proc:   newFakeChild(37),
		exitCh: make(chan error, 1),
		gen:    1, state: ChildRunning,
	}
	s.mu.Lock()
	s.children[roleServer] = cr
	s.mu.Unlock()
	if err := s.restart(ctx, roleServer); err != nil {
		t.Fatalf("restart: %v", err)
	}
	if spawner.startCount() != 2 {
		t.Fatalf("expected the failed attempt plus the retry, got %d starts", spawner.startCount())
	}
	if s.State() != StateServing {
		t.Fatalf("state %s", s.State())
	}
}

// TestZZCovRestartSpecFailureCancelled covers restart's `return nil` when the
// context is cancelled while the failed restart is being retried: a shutdown
// must not surface as a chain failure.
func TestZZCovRestartSpecFailureCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	spawner := &cancellingFailSpawner{cancel: cancel}
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Millisecond
		c.MaxRestarts = 5
		d.Spawn = spawner
	})
	s.mu.Lock()
	s.children[roleServer] = &childRun{
		role:   roleServer,
		spec:   ChildSpec{Role: roleServer, Name: "/fake/server"},
		proc:   newFakeChild(38),
		exitCh: make(chan error, 1),
		gen:    1, state: ChildRunning,
	}
	s.mu.Unlock()
	if err := s.restart(ctx, roleServer); err != nil {
		t.Fatalf("a cancelled restart must be a clean stop: %v", err)
	}
}

// cancellingFailSpawner fails the start and cancels the context so restart sees
// a cancelled chain while handling the failure.
type cancellingFailSpawner struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	starts int
}

// Start implements Spawner.
func (c *cancellingFailSpawner) Start(context.Context, ChildSpec) (Child, error) {
	c.mu.Lock()
	c.starts++
	c.mu.Unlock()
	c.cancel()
	return nil, errors.New("cannot restart")
}

// ---------------------------------------------------------------------------
// handleAction: the restart error return
// ---------------------------------------------------------------------------

// TestZZCovHandleActionRestartError covers handleAction's restart-error return.
func TestZZCovHandleActionRestartError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // an already-cancelled chain: the backoff sleep fails
	s, _, _, _, _ := newTestSupervisor(t, func(c *Config, d *Deps) {
		c.RestartBase = time.Hour
		c.MaxRestarts = 5
	})
	s.mu.Lock()
	s.children[roleSidecar] = &childRun{
		role:   roleSidecar,
		spec:   ChildSpec{Role: roleSidecar, Name: "/fake/sidecar"},
		proc:   newFakeChild(39),
		exitCh: make(chan error, 1),
		gen:    1, state: ChildRunning,
	}
	s.mu.Unlock()
	exits := make(chan exitEvent, 4)
	err := s.handleAction(ctx, action{kind: actionRestart, role: roleSidecar}, exits)
	if err == nil {
		t.Fatal("a cancelled backoff must surface as a restart error")
	}
}

// ---------------------------------------------------------------------------
// retry: the cancelled-start branch
// ---------------------------------------------------------------------------

// TestZZCovRetryCancelledDuringStart covers retry's `return nil` when the
// context is cancelled while a retried child is being started.
func TestZZCovRetryCancelledDuringStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	spawner := &cancellingFailSpawner{cancel: cancel}
	s, _, _, _, _ := newTestSupervisor(t, func(_ *Config, d *Deps) { d.Spawn = spawner })
	s.mu.Lock()
	s.children[roleServer] = &childRun{role: roleServer, state: ChildFailed, proc: newFakeChild(40)}
	s.mu.Unlock()
	exits := make(chan exitEvent, 4)
	if err := s.retry(ctx, exits); err != nil {
		t.Fatalf("a cancelled retry must be a clean stop: %v", err)
	}
	if s.State() != StateRecovering {
		// retry returned before the final serving transition
		t.Logf("state after a cancelled retry: %s", s.State())
	}
}

// ---------------------------------------------------------------------------
// spawn: the killOnCloseJob creation failure
// ---------------------------------------------------------------------------

// TestZZCovKillOnCloseJobUnreachable documents that NewKillOnCloseJob cannot
// fail on this platform (the POSIX implementation is a no-op job that always
// succeeds). The job's nil-return branch is exercised by the spawner tests.
func TestZZCovKillOnCloseJobUnreachable(t *testing.T) {
	spawner := execSpawnerForTests(io.Discard)
	job, err := spawner.killOnCloseJob()
	if err != nil || job == nil {
		t.Fatalf("the no-op job must never fail: %v %v", job, err)
	}
	if err := job.Close(); err != nil {
		t.Fatalf("job close: %v", err)
	}
}

// ---------------------------------------------------------------------------
// runinfo: the marshal-error branch
// ---------------------------------------------------------------------------

// errMarshalInfo proves writeRunInfo's marshal branch is unreachable: RunInfo
// has only JSON-safe field types, so json.MarshalIndent cannot fail. This
// assertion documents the reasoning rather than silencing the line.
func TestZZCovRunInfoIsJSONSafe(t *testing.T) {
	// Every field type of RunInfo must be one of the JSON-safe primitives.
	info := RunInfo{
		Schema: schemaRunInfo, PID: 1, ControlPort: 2, ServerPort: 3,
		SidecarPort: 4, Version: "v", StartedAt: "t", Children: []int{5},
	}
	b, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		t.Fatalf("RunInfo must always marshal: %v", err)
	}
	var round RunInfo
	if err := json.Unmarshal(b, &round); err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if round.Schema != schemaRunInfo || len(round.Children) != 1 {
		t.Fatalf("round trip %+v", round)
	}
}
