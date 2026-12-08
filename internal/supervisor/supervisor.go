package supervisor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ats-co-driver/internal/sys"
)

// Roles of the two supervised children (start order; shutdown is reverse).
const (
	roleSidecar = "sidecar"
	roleServer  = "server"
)

// childOrder is the startup order of the chain.
var childOrder = []string{roleSidecar, roleServer}

// Frozen readiness log lines of the children.
const (
	readyMarkerSidecar = "plugin-sidecar listening"
	readyMarkerServer  = "ready: open"
)

// actionKind is one control-API request folded into the monitor loop.
type actionKind int

const (
	actionRestart actionKind = iota + 1
	actionShutdown
	actionRetry
)

// action is one control request.
type action struct {
	kind actionKind
	role string
}

// exitEvent reports one child exit (gen disambiguates restarts).
type exitEvent struct {
	role string
	gen  uint64
	err  error
}

// childRun is the bookkeeping of one supervised role.
type childRun struct {
	role    string
	spec    ChildSpec
	proc    Child
	exitCh  chan error
	gen     uint64
	started time.Time
	state   ChildState

	// restarts is the lifetime restart count; restartAt keeps the timestamps
	// inside the sliding crash-loop window.
	restarts  int
	restartAt []time.Time
	lastErr   string
	// failures is the consecutive probe-failure count.
	failures int
	// signaled marks a deliberate stop (no restart expected).
	signaled bool
}

// Supervisor is the headless startup chain of the product (ADR-037): preflight,
// plugin sidecar, first-run preparation, dashboard server, health probes with
// backoff restarts, and reverse-order graceful shutdown.
//
// The user-facing contract is one switch: start the binary, close it to stop
// everything. Sidecar, server, ports and order are invisible to the user.
type Supervisor struct {
	cfg  Config
	deps Deps

	startedAt time.Time

	mu          sync.Mutex
	state       State
	children    map[string]*childRun
	changed     chan struct{}
	actions     chan action
	telemetryAt time.Time
	lastSeq     uint64
	notes       []string

	lock    Locker
	control *controlServer
	spawner io.Closer
}

// New creates a supervisor for cfg with injected deps.
func New(cfg Config, deps Deps) *Supervisor {
	cfg = cfg.withDefaults()
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.Sleep == nil {
		deps.Sleep = sleepCtx
	}
	if deps.PickPort == nil {
		deps.PickPort = func(preferred int) (int, error) { return preferred, nil }
	}
	return &Supervisor{
		cfg:      cfg,
		deps:     deps,
		children: map[string]*childRun{},
		changed:  make(chan struct{}, 1),
		actions:  make(chan action, 8),
		state:    StateStarting,
	}
}

// Config returns the effective configuration (defaults applied).
func (s *Supervisor) Config() Config { return s.cfg }

// State returns the current supervisor state.
func (s *Supervisor) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Health returns the control-API health document.
func (s *Supervisor) Health() Health {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.healthLocked()
}

// healthLocked builds the health document (s.mu held).
func (s *Supervisor) healthLocked() Health {
	now := s.deps.Now()
	h := Health{
		Schema:      schemaHealth,
		Version:     s.cfg.VersionString(),
		State:       s.state,
		StartedAt:   nowString(s.startedAt),
		UpdatedAt:   nowString(now),
		PID:         processID(),
		ControlPort: s.cfg.ControlPort,
		ServerPort:  s.cfg.ServerPort,
		SidecarPort: s.cfg.SidecarPort,
		Notes:       append([]string(nil), s.notes...),
		Children:    make([]ChildStatus, 0, len(childOrder)),
	}
	if s.control != nil {
		h.ControlPort = s.control.port()
	}
	for _, role := range childOrder {
		cs := ChildStatus{Name: role, State: ChildStarting}
		if cr := s.children[role]; cr != nil {
			cs.State = cr.state
			cs.Restarts = cr.restarts
			cs.LastError = cr.lastErr
			if cr.proc != nil && (cr.state == ChildRunning || cr.state == ChildRestarting) {
				cs.PID = cr.proc.PID()
				if !cr.started.IsZero() {
					if up := now.Sub(cr.started).Milliseconds(); up > 0 {
						cs.UptimeMS = up
					}
				}
			}
		}
		h.Children = append(h.Children, cs)
	}
	if cr := s.children[roleServer]; cr != nil {
		h.ServerReady = cr.state == ChildRunning && readyClosed(cr.proc)
	}
	if cr := s.children[roleSidecar]; cr != nil && cr.state == ChildRunning {
		h.WaitingForGame = s.telemetryAt.IsZero() || now.Sub(s.telemetryAt) > s.cfg.TelemetryFresh
	}
	return h
}

// readyClosed reports whether a child's ready handshake completed.
func readyClosed(p Child) bool {
	if p == nil {
		return false
	}
	select {
	case <-p.Ready():
		return true
	default:
		return false
	}
}

// setState transitions the state and wakes the control-API stream.
func (s *Supervisor) setState(st State) {
	s.mu.Lock()
	if s.state == st {
		s.mu.Unlock()
		return
	}
	s.state = st
	s.mu.Unlock()
	s.notify()
}

// notify wakes the SSE stream (never blocks).
func (s *Supervisor) notify() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

// note appends one user-facing note (deduplicated).
func (s *Supervisor) note(msg string) {
	s.mu.Lock()
	for _, n := range s.notes {
		if n == msg {
			s.mu.Unlock()
			return
		}
	}
	s.notes = append(s.notes, msg)
	s.mu.Unlock()
	s.notify()
}

// Run executes the startup chain until ctx is cancelled or the chain fails.
// A cancelled context is a clean shutdown: code 0, nil error.
func (s *Supervisor) Run(ctx context.Context) (int, error) {
	s.startedAt = s.deps.Now()
	if closer, ok := s.deps.Spawn.(io.Closer); ok {
		s.spawner = closer
	}
	if s.spawner != nil {
		defer func() { _ = s.spawner.Close() }()
	}
	defer s.cleanup()
	if err := s.preflight(); err != nil {
		if errors.Is(err, ErrLocked) {
			s.onSecondLaunch(ctx)
			return 0, nil
		}
		s.setState(StateFailed)
		return 1, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := s.startControl(runCtx); err != nil {
		s.setState(StateFailed)
		return 1, err
	}
	if err := s.pickPort(); err != nil {
		s.setState(StateFailed)
		return 1, err
	}
	if err := s.startSidecar(runCtx); err != nil {
		return s.finishStartup(ctx, err)
	}
	if err := s.prepare(runCtx); err != nil {
		return s.finishStartup(ctx, err)
	}
	if err := s.startServer(runCtx); err != nil {
		return s.finishStartup(ctx, err)
	}
	s.setState(StateServing)
	s.writeSession()
	s.openControlPage()
	if err := s.monitor(runCtx); err != nil {
		s.shutdown()
		s.setState(StateFailed)
		return 1, err
	}
	s.shutdown()
	return 0, nil
}

// finishStartup maps a startup error to the chain's exit: a cancelled context
// is a clean shutdown (code 0), anything else is a failure after the children
// have been stopped in reverse order.
func (s *Supervisor) finishStartup(ctx context.Context, err error) (int, error) {
	cancelled := ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
	s.shutdown()
	if cancelled {
		return 0, nil
	}
	s.setState(StateFailed)
	return 1, err
}

// preflight takes the single-instance lock and cleans leftovers.
func (s *Supervisor) preflight() error {
	if err := s.cfg.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(s.cfg.Home, "run"), 0o755); err != nil {
		return fmt.Errorf("supervisor: create run dir: %w", err)
	}
	// The packaging contract puts the game plugin under <ProgramDir>/plugin; an
	// installation without it cannot work, so fail before spawning anything
	// (the message names every path that was tried).
	if !s.cfg.NoPlugin && !s.cfg.SkipPrepare && s.cfg.ProgramDir != "" {
		if _, err := locatePluginArtifact(s.cfg.ProgramDir, hostGOOS() == "darwin", nil); err != nil {
			return err
		}
	}
	lockFn := s.deps.Lock
	if lockFn == nil {
		lockFn = lockPortable
	}
	l, err := lockFn(filepath.Join(s.cfg.Home, "run", "supervisor.lock"))
	if err != nil {
		// A held OS lock means another instance owns the chain. Accept either the
		// supervisor sentinel or the platform error so a wired-through LockFunc
		// cannot accidentally turn a second launch into a hard failure.
		if errors.Is(err, ErrLocked) || errors.Is(err, sys.ErrFileLocked) {
			return ErrLocked
		}
		return fmt.Errorf("supervisor: lock: %w", err)
	}
	s.lock = l
	janitor(s.cfg.Home)
	return nil
}

// pickPort resolves the dashboard port (free-port fallback when busy).
func (s *Supervisor) pickPort() error {
	port, err := s.deps.PickPort(s.cfg.ServerPort)
	if err != nil {
		return fmt.Errorf("supervisor: dashboard port: %w", err)
	}
	if port < 0 || port > 65535 {
		return fmt.Errorf("supervisor: invalid resolved dashboard port %d", port)
	}
	s.mu.Lock()
	s.cfg.ServerPort = port
	s.mu.Unlock()
	return nil
}

// onSecondLaunch focuses the running instance and returns without spawning
// anything (the single-switch contract: one chain only).
func (s *Supervisor) onSecondLaunch(ctx context.Context) {
	info, ok := readRunInfo(s.cfg.Home)
	if !ok {
		s.logf("Co-Driver is already running.")
		return
	}
	if info.ControlPort <= 0 {
		s.logf("Co-Driver is already running.")
		return
	}
	url := "http://127.0.0.1:" + itoa(info.ControlPort) + "/"
	s.logf("Co-Driver is already running: %s", url)
	if !s.cfg.NoBrowser {
		s.openURL(ctx, url)
	}
}

// startControl binds and serves the control API.
func (s *Supervisor) startControl(ctx context.Context) error {
	if s.deps.ListenControl == nil {
		return nil
	}
	cs, err := newControlServer(s, s.deps.ListenControl, s.cfg.ControlPort)
	if err != nil {
		return fmt.Errorf("supervisor: control listener: %w", err)
	}
	s.mu.Lock()
	s.control = cs
	s.mu.Unlock()
	go cs.serve(ctx)
	return nil
}

// prepare runs the first-run steps when configured.
func (s *Supervisor) prepare(ctx context.Context) error {
	if s.cfg.SkipPrepare || s.deps.Prepare == nil {
		return nil
	}
	return s.deps.Prepare.Run(ctx)
}

// setupStatus returns the first-run status document (nil when not prepared).
func (s *Supervisor) setupStatus() []byte {
	if s.deps.Prepare == nil {
		return nil
	}
	return s.deps.Prepare.StatusJSON()
}

// startSidecar starts the plugin sidecar and waits for its ready line.
func (s *Supervisor) startSidecar(ctx context.Context) error {
	bin, err := locateSidecar(s.cfg.ProgramDir, goosForBinary(), nil)
	if err != nil {
		return err
	}
	ipc := s.cfg.SidecarIPC
	if ipc == "" {
		ipc = defaultSidecarIPC(s.cfg.Home)
	}
	spec := ChildSpec{
		Role:        roleSidecar,
		Name:        bin,
		Args:        sidecarArgs(s.cfg.SidecarPort, ipc),
		Env:         s.childEnv(),
		Dir:         s.cfg.ProgramDir,
		ReadyMarker: readyMarkerSidecar,
		Hide:        true,
	}
	return s.startChild(ctx, spec)
}

// startServer starts the dashboard server child and waits for its ready line.
func (s *Supervisor) startServer(ctx context.Context) error {
	bin, err := s.serverBinary()
	if err != nil {
		return err
	}
	spec := ChildSpec{
		Role:        roleServer,
		Name:        bin,
		Args:        serverChildArgs(),
		Env:         s.serverChildEnv(),
		Dir:         filepath.Dir(bin),
		ReadyMarker: readyMarkerServer,
		Hide:        true,
	}
	return s.startChild(ctx, spec)
}

// startChild starts one child and waits for its ready handshake.
func (s *Supervisor) startChild(ctx context.Context, spec ChildSpec) error {
	proc, err := s.spawn(ctx, spec)
	if err != nil {
		return err
	}
	s.mu.Lock()
	cr, ok := s.children[spec.Role]
	if !ok {
		cr = &childRun{role: spec.Role}
		s.children[spec.Role] = cr
	}
	cr.spec = spec
	cr.proc = proc
	cr.exitCh = make(chan error, 1)
	cr.gen++
	cr.started = s.deps.Now()
	cr.state = ChildStarting
	cr.failures = 0
	gen := cr.gen
	exitCh := cr.exitCh
	s.mu.Unlock()
	s.notify()
	go func() {
		err := proc.Wait()
		select {
		case exitCh <- err:
		case <-ctx.Done():
		}
	}()
	timer := time.NewTimer(s.readyTimeout(spec.Role))
	defer timer.Stop()
	select {
	case <-proc.Ready():
		// A ready line may arrive together with the child dying (it printed the
		// line, then crashed). Report that as a real failure rather than a
		// healthy child: the handshake is not complete until the child survives.
		select {
		case <-proc.Exited():
			err := proc.Wait()
			s.mu.Lock()
			if cur := s.children[spec.Role]; cur != nil && cur.gen == gen {
				cur.state = ChildFailed
				cur.lastErr = exitText(err)
			}
			s.mu.Unlock()
			s.notify()
			reason := "exited before ready"
			if proc.MarkerSeen() {
				reason = "exited right after ready"
			}
			return fmt.Errorf("supervisor: %s %s: %s", spec.Role, reason, exitText(err))
		default:
		}
		s.mu.Lock()
		if cur := s.children[spec.Role]; cur != nil && cur.gen == gen {
			cur.state = ChildRunning
			cur.failures = 0
		}
		s.mu.Unlock()
		s.notify()
		return nil
	case err := <-exitCh:
		s.mu.Lock()
		if cur := s.children[spec.Role]; cur != nil && cur.gen == gen {
			cur.state = ChildFailed
			cur.lastErr = exitText(err)
		}
		s.mu.Unlock()
		s.notify()
		return fmt.Errorf("supervisor: %s exited before ready: %s", spec.Role, exitText(err))
	case <-timer.C:
		_ = proc.Stop(s.cfg.ShutdownGrace)
		s.mu.Lock()
		if cur := s.children[spec.Role]; cur != nil && cur.gen == gen {
			cur.state = ChildFailed
			cur.lastErr = "did not become ready"
		}
		s.mu.Unlock()
		s.notify()
		return fmt.Errorf("supervisor: %s did not become ready within %s", spec.Role, s.readyTimeout(spec.Role))
	case <-ctx.Done():
		_ = proc.Stop(s.cfg.ShutdownGrace)
		s.mu.Lock()
		if cur := s.children[spec.Role]; cur != nil && cur.gen == gen {
			cur.state = ChildStopped
		}
		s.mu.Unlock()
		s.notify()
		return ctx.Err()
	}
}

// spawn starts a child through the injected spawner.
func (s *Supervisor) spawn(ctx context.Context, spec ChildSpec) (Child, error) {
	if s.deps.Spawn == nil {
		return nil, errors.New("supervisor: no spawner")
	}
	proc, err := s.deps.Spawn.Start(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("supervisor: start %s: %w", spec.Role, err)
	}
	return proc, nil
}

// monitor keeps the chain healthy until ctx is cancelled (clean shutdown) or a
// fatal condition occurs. Control-API actions are folded in here.
func (s *Supervisor) monitor(ctx context.Context) error {
	ticker := time.NewTicker(s.cfg.ProbeInterval)
	defer ticker.Stop()
	exits := make(chan exitEvent, len(childOrder)*2)
	for _, role := range childOrder {
		s.watchExit(ctx, role, exits)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-exits:
			// Handle first, then attach the next watcher: the restart replaces
			// the child and its exit channel, so a watcher registered before the
			// restart would observe the old (already closed) channel forever.
			if err := s.handleExit(ctx, ev); err != nil {
				return err
			}
			s.watchExit(ctx, ev.role, exits)
		case a := <-s.actions:
			if err := s.handleAction(ctx, a, exits); err != nil {
				if errors.Is(err, errStopRequested) {
					return nil
				}
				return err
			}
		case <-ticker.C:
			s.probeOnce(ctx)
		}
	}
}

// watchExit forwards one child's exit into the monitor loop. Watchers of stale
// generations are ignored by the generation check in handleExit.
func (s *Supervisor) watchExit(ctx context.Context, role string, out chan<- exitEvent) {
	s.mu.Lock()
	cr := s.children[role]
	if cr == nil || cr.proc == nil {
		s.mu.Unlock()
		return
	}
	gen := cr.gen
	ch := cr.exitCh
	s.mu.Unlock()
	go func() {
		select {
		case err := <-ch:
			select {
			case out <- exitEvent{role: role, gen: gen, err: err}:
			case <-ctx.Done():
			}
		case <-ctx.Done():
		}
	}()
}

// handleExit restarts a child that exited on its own, honouring the budget.
func (s *Supervisor) handleExit(ctx context.Context, ev exitEvent) error {
	s.mu.Lock()
	cr := s.children[ev.role]
	if cr == nil || cr.gen != ev.gen {
		s.mu.Unlock()
		return nil
	}
	deliberate := cr.signaled || s.state == StateStopping
	lostState := ev.role == roleSidecar && !s.telemetryAt.IsZero()
	cr.lastErr = exitText(ev.err)
	if deliberate {
		s.mu.Unlock()
		return nil
	}
	cr.state = ChildRestarting
	s.mu.Unlock()
	if lostState {
		s.note(noteSidecarStateLost)
	}
	s.notify()
	s.setState(StateRecovering)
	return s.restart(ctx, ev.role)
}

// restart restarts one child with exponential backoff, or marks it failed once
// the crash-loop budget is exhausted.
func (s *Supervisor) restart(ctx context.Context, role string) error {
	now := s.deps.Now()
	s.mu.Lock()
	cr := s.children[role]
	if cr == nil {
		s.mu.Unlock()
		return nil
	}
	kept := cr.restartAt[:0]
	for _, at := range cr.restartAt {
		if now.Sub(at) < s.cfg.RestartWindow {
			kept = append(kept, at)
		}
	}
	cr.restartAt = append(kept, now)
	attempt := len(cr.restartAt)
	cr.restarts++
	restarts := cr.restarts
	s.mu.Unlock()
	if attempt > s.cfg.MaxRestarts {
		s.mu.Lock()
		cr.state = ChildFailed
		cr.lastErr = "crash loop: gave up after " + itoa(attempt-1) + " restarts"
		s.mu.Unlock()
		s.notify()
		s.setState(StateFailed)
		s.logf("%s crash loop: gave up after %d restarts", role, attempt-1)
		if s.control == nil {
			// No control page to offer a manual retry: fail the chain so a
			// headless/CI run terminates instead of hanging.
			return crashLoopError{Role: role, Restarts: attempt - 1}
		}
		return nil
	}
	delay := s.restartDelay(attempt)
	s.logf("%s exited, restarting in %s (attempt %d/%d)", role, delay, attempt, s.cfg.MaxRestarts)
	if err := s.deps.Sleep(ctx, delay); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := s.restartWithSpec(ctx, role)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		// Failed to come back: count it as another crash and keep trying.
		return s.restart(ctx, role)
	}
	s.logf("%s restarted (%d total)", role, restarts)
	s.setState(StateServing)
	return nil
}

// startRole resolves and starts one role by name (first start).
func (s *Supervisor) startRole(ctx context.Context, role string) error {
	if role == roleSidecar {
		return s.startSidecar(ctx)
	}
	return s.startServer(ctx)
}

// restartWithSpec restarts one role with its recorded spec (same argv/env as
// the first start, so restarts never re-resolve paths or drop overrides).
func (s *Supervisor) restartWithSpec(ctx context.Context, role string) error {
	s.mu.Lock()
	cr := s.children[role]
	var spec ChildSpec
	if cr != nil {
		spec = cr.spec
	}
	s.mu.Unlock()
	if spec.Name == "" {
		return s.startRole(ctx, role)
	}
	return s.startChild(ctx, spec)
}

// restartDelay is the exponential backoff for the n-th attempt in the window.
func (s *Supervisor) restartDelay(n int) time.Duration {
	if n < 1 {
		n = 1
	}
	d := s.cfg.RestartBase
	for i := 1; i < n && d < s.cfg.RestartMax; i++ {
		d *= 2
	}
	if d > s.cfg.RestartMax {
		d = s.cfg.RestartMax
	}
	return d
}

// probeOnce probes both children and refreshes the health state.
func (s *Supervisor) probeOnce(ctx context.Context) {
	probeCtx, cancel := context.WithTimeout(ctx, s.cfg.ProbeTimeout)
	defer cancel()
	sidecarOK := s.probe(probeCtx, roleSidecar, s.sidecarStatsURL(), func(body []byte) {
		seq, ok := parseSidecarSeq(body)
		if !ok {
			return
		}
		s.mu.Lock()
		if seq != s.lastSeq {
			s.lastSeq = seq
			s.telemetryAt = s.deps.Now()
		}
		s.mu.Unlock()
	})
	serverOK := s.probe(probeCtx, roleServer, s.serverMetaURL(), nil)
	s.refreshState(sidecarOK, serverOK)
}

// probe performs one endpoint probe and folds the result into the child status.
func (s *Supervisor) probe(ctx context.Context, role, url string, onOK func([]byte)) bool {
	s.mu.Lock()
	cr := s.children[role]
	if cr == nil || cr.state != ChildRunning {
		s.mu.Unlock()
		return false
	}
	s.mu.Unlock()
	if s.deps.Probe == nil {
		return false
	}
	status, body, err := s.deps.Probe.Get(ctx, url)
	ok := err == nil && status == 200
	s.mu.Lock()
	if cur := s.children[role]; cur == cr {
		if ok {
			cr.failures = 0
		} else {
			cr.failures++
			if cr.failures >= s.cfg.UnhealthyThreshold {
				cr.lastErr = probeText(err, status)
			}
		}
	}
	s.mu.Unlock()
	if ok && onOK != nil {
		onOK(body)
	}
	return ok
}

// refreshState derives the supervisor state from the probe results.
func (s *Supervisor) refreshState(sidecarOK, serverOK bool) {
	s.mu.Lock()
	failed := false
	for _, role := range childOrder {
		if cr := s.children[role]; cr != nil && cr.state == ChildFailed {
			failed = true
		}
	}
	telemetryAt := s.telemetryAt
	current := s.state
	s.mu.Unlock()
	if failed {
		s.setState(StateFailed)
		return
	}
	fresh := !telemetryAt.IsZero() && s.deps.Now().Sub(telemetryAt) <= s.cfg.TelemetryFresh
	switch {
	case sidecarOK && serverOK && fresh:
		s.setState(StateServing)
	case sidecarOK && serverOK:
		s.setState(StateWaitingForGame)
	case sidecarOK || serverOK:
		s.setState(StateDegraded)
	default:
		if current != StateRecovering {
			s.setState(StateDegraded)
		}
	}
}

// handleAction performs one control-API request.
func (s *Supervisor) handleAction(ctx context.Context, a action, exits chan exitEvent) error {
	switch a.kind {
	case actionShutdown:
		return errStopRequested
	case actionRestart:
		s.logf("control: restart %s", a.role)
		s.stopChild(a.role)
		s.resetBudget(a.role)
		if err := s.restart(ctx, a.role); err != nil {
			return err
		}
		s.watchExit(ctx, a.role, exits)
		return nil
	case actionRetry:
		return s.retry(ctx, exits)
	}
	return nil
}

// errStopRequested ends the monitor loop cleanly (control-API shutdown).
var errStopRequested = errors.New("supervisor: shutdown requested")

// retry leaves the failed state and restarts the failed children.
func (s *Supervisor) retry(ctx context.Context, exits chan exitEvent) error {
	s.mu.Lock()
	var roles []string
	for _, role := range childOrder {
		cr := s.children[role]
		if cr == nil || cr.state == ChildFailed {
			roles = append(roles, role)
		}
	}
	for _, role := range roles {
		if cr := s.children[role]; cr != nil {
			cr.restartAt = nil
			cr.signaled = false
			cr.state = ChildStarting
		}
	}
	s.notes = nil
	s.mu.Unlock()
	s.notify()
	s.setState(StateRecovering)
	for _, role := range roles {
		if err := s.startRole(ctx, role); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			s.setState(StateFailed)
			return nil
		}
		s.watchExit(ctx, role, exits)
	}
	s.setState(StateServing)
	return nil
}

// requestRestart queues a restart action; false when the role is not running.
func (s *Supervisor) requestRestart(role string) bool {
	s.mu.Lock()
	cr := s.children[role]
	ok := cr != nil && cr.proc != nil && (cr.state == ChildRunning || cr.state == ChildFailed)
	s.mu.Unlock()
	if !ok {
		return false
	}
	return s.queue(action{kind: actionRestart, role: role})
}

// requestStop queues the graceful shutdown action.
func (s *Supervisor) requestStop() { s.queue(action{kind: actionShutdown}) }

// requestRetry queues the retry action.
func (s *Supervisor) requestRetry() { s.queue(action{kind: actionRetry}) }

// queue enqueues one control action without blocking (false when full).
func (s *Supervisor) queue(a action) bool {
	select {
	case s.actions <- a:
		return true
	default:
		return false
	}
}

// resetBudget clears the crash-loop window of one role (manual restart/retry).
func (s *Supervisor) resetBudget(role string) {
	s.mu.Lock()
	if cr := s.children[role]; cr != nil {
		cr.restartAt = nil
	}
	s.mu.Unlock()
}

// shutdown stops children in reverse start order.
func (s *Supervisor) shutdown() {
	s.setState(StateStopping)
	for i := len(childOrder) - 1; i >= 0; i-- {
		s.stopChild(childOrder[i])
	}
	s.setState(StateStopped)
}

// stopChild gracefully stops one child (idempotent).
func (s *Supervisor) stopChild(role string) {
	s.mu.Lock()
	cr := s.children[role]
	if cr == nil || cr.proc == nil || cr.state == ChildStopped {
		s.mu.Unlock()
		return
	}
	cr.signaled = true
	cr.state = ChildStopped
	proc := cr.proc
	s.mu.Unlock()
	s.notify()
	_ = proc.Stop(s.cfg.ShutdownGrace)
}

// cleanup releases the lock, the control server and the run record.
func (s *Supervisor) cleanup() {
	if s.control != nil {
		s.control.close()
	}
	if s.lock != nil {
		_ = s.lock.Unlock()
	}
	if s.cfg.Home != "" {
		_ = os.Remove(runInfoPath(s.cfg.Home))
	}
}

// openControlPage prints and opens the ready page: the supervisor control page
// when the control API is served, otherwise the dashboard itself (so a run with
// --no-control still tells the user where to look).
func (s *Supervisor) openControlPage() {
	url := s.readyURL()
	if url == "" {
		return
	}
	fmt.Fprintf(s.stdout(), "control: open %s\n", url)
	if s.cfg.NoBrowser {
		return
	}
	s.openURL(context.Background(), url)
}

// readyURL is the page to open when the chain is ready.
func (s *Supervisor) readyURL() string {
	if s.control != nil {
		if p := s.control.port(); p > 0 {
			return "http://127.0.0.1:" + itoa(p) + "/"
		}
	}
	if s.cfg.ServerPort > 0 {
		return "http://127.0.0.1:" + itoa(s.cfg.ServerPort) + "/"
	}
	return ""
}

// openURL opens a URL through the injected opener.
func (s *Supervisor) openURL(_ context.Context, url string) {
	if s.deps.Open == nil {
		return
	}
	if err := s.deps.Open(url); err != nil {
		s.logf("open browser failed: %v", err)
	}
}

// logf writes one supervisor log line.
func (s *Supervisor) logf(format string, args ...any) {
	fmt.Fprintf(s.stdout(), format+"\n", args...)
}

// stdout is the configured writer (never nil).
func (s *Supervisor) stdout() io.Writer {
	if s.cfg.Stdout == nil {
		return io.Discard
	}
	return s.cfg.Stdout
}

// readyTimeout returns the ready budget of one role.
func (s *Supervisor) readyTimeout(role string) time.Duration {
	if role == roleSidecar {
		return s.cfg.SidecarReadyTimeout
	}
	return s.cfg.ReadyTimeout
}

// serverBinary resolves the product executable used for the server child
// (program-dir root for Homebrew/portable, bin/ for the Linux tar.gz layout).
func (s *Supervisor) serverBinary() (string, error) {
	return locateExecutable(s.cfg.ProgramDir, binaryName(), goosForBinary(), nil)
}

// sidecarArgs builds the sidecar child argv with explicit endpoints.
func sidecarArgs(port int, ipc string) []string {
	args := []string{"-http", "127.0.0.1:" + itoa(port)}
	if ipc != "" {
		args = append(args, "-ipc", ipc)
	}
	return args
}

// serverChildArgs is the server child argv. The frozen CLI parses flags before
// the subcommand only (REQ-LAUNCH §13.2), so the child gets `server` alone and
// every override travels in the environment (CODRIVER_*), exactly like the
// legacy handoff did.
func serverChildArgs() []string { return []string{"server"} }

// serverChildEnv is the shared child environment plus the server overrides.
//
// The frozen CLI parses flags before the subcommand only, so every dashboard
// setting travels in the environment. Map paths matter: without sprite/tile/map
// dirs the dashboard 404s /sprites and the map renders without icons, which is
// how the first supervisor build shipped a broken map view.
func (s *Supervisor) serverChildEnv() []string {
	return mergeEnv(s.childEnv(), map[string]string{
		"CODRIVER_PORT":         itoa(s.cfg.ServerPort),
		"CODRIVER_PLUGIN_WS":    s.cfg.PluginWS,
		"CODRIVER_GAME_DOCS":    s.cfg.GameDocs,
		"CODRIVER_SPRITE_DIR":   s.mapPath("sprites"),
		"CODRIVER_TILE_DIR":     s.mapPath("gen"),
		"CODRIVER_MAP_DIR":      s.mapPath("parser"),
		"CODRIVER_GRAPH_DIR":    s.mapPath("gen"),
		"CODRIVER_DATA_DIR":     s.cfg.Home,
		"CODRIVER_WEB_DIR":      s.cfg.WebDir,
		"CODRIVER_MAPLIBRE_DIR": s.cfg.MapLibreDir,
	})
}

// mapPath resolves a path under <Home>/map, or "" when no home is configured
// (tests and the serve-only path keep their previous behaviour).
func (s *Supervisor) mapPath(sub string) string {
	if s.cfg.Home == "" {
		return ""
	}
	return filepath.Join(s.cfg.Home, "map", sub)
}

// childEnv is the environment shared by all children, including the lifeline
// opt-in so an orphaned child exits when its stdin closes.
func (s *Supervisor) childEnv() []string {
	env := append([]string(nil), osEnviron()...)
	if s.cfg.Home != "" {
		env = append(env, "CODRIVER_HOME="+s.cfg.Home)
	}
	if s.cfg.ProgramDir != "" {
		env = append(env, "CODRIVER_PROGRAM_DIR="+s.cfg.ProgramDir)
	}
	env = append(env, lifelineEnv+"=1")
	return env
}

// lifelineEnv is the child-side lifeline switch (internal/sys owns the name).
var lifelineEnv = "CODRIVER_LIFELINE"

// sidecarStatsURL is the sidecar liveness/readiness endpoint.
func (s *Supervisor) sidecarStatsURL() string {
	return "http://127.0.0.1:" + itoa(s.cfg.SidecarPort) + "/stats"
}

// serverMetaURL is the dashboard readiness endpoint.
func (s *Supervisor) serverMetaURL() string {
	return "http://127.0.0.1:" + itoa(s.cfg.ServerPort) + "/api/meta"
}

// sleepCtx sleeps until d elapses or ctx is cancelled.
func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// exitText renders a child exit for logs and the health document.
func exitText(err error) string {
	if err == nil {
		return "exit 0"
	}
	return err.Error()
}

// probeText renders one failed probe.
func probeText(err error, status int) string {
	if err != nil {
		return err.Error()
	}
	return "HTTP " + itoa(status)
}
