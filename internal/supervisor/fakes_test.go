package supervisor

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Test fakes: the whole chain is exercised without spawning a real process,
// opening a browser or touching a port. Production behaviour is wired in
// cmd/ats-co-driver and exercised by the process integration tests.
// ---------------------------------------------------------------------------

// fakeChild is a controllable Child.
type fakeChild struct {
	mu      sync.Mutex
	pid     int
	ready   chan struct{}
	exited  chan struct{}
	waitErr error
	stopped bool
	stopErr error
	// autoReady closes ready immediately when started.
	autoReady bool
	// exitOnStop makes Wait return after Stop.
	exitOnStop bool
}

// newFakeChild returns a child that becomes ready immediately.
func newFakeChild(pid int) *fakeChild {
	return &fakeChild{pid: pid, ready: make(chan struct{}), exited: make(chan struct{}), autoReady: true, exitOnStop: true}
}

// PID implements Child.
func (c *fakeChild) PID() int { return c.pid }

// Ready implements Child.
func (c *fakeChild) Ready() <-chan struct{} { return c.ready }

// Wait implements Child.
func (c *fakeChild) Wait() error {
	<-c.exited
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.waitErr
}

// Exited implements Child.
func (c *fakeChild) Exited() <-chan struct{} { return c.exited }

// MarkerSeen implements Child (the fakes signal ready, so the marker is "seen").
func (c *fakeChild) MarkerSeen() bool { return true }

// Stop implements Child.
func (c *fakeChild) Stop(grace time.Duration) error {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return nil
	}
	c.stopped = true
	err := c.stopErr
	exit := c.exitOnStop
	c.mu.Unlock()
	if exit {
		c.exit(nil)
	}
	return err
}

// exit finishes the child.
func (c *fakeChild) exit(err error) {
	c.mu.Lock()
	c.waitErr = err
	select {
	case <-c.exited:
	default:
		close(c.exited)
	}
	c.mu.Unlock()
}

// markReady closes the ready channel.
func (c *fakeChild) markReady() {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.ready:
	default:
		close(c.ready)
	}
}

// isStopped reports whether Stop was called.
func (c *fakeChild) isStopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

// fakeSpawner hands out children by role from a queue of specs.
type fakeSpawner struct {
	mu       sync.Mutex
	specs    []ChildSpec
	children []*fakeChild
	startErr error
	// startErrAt fails the n-th start (1-based); 0 disables.
	startErrAt int
	starts     int
	closed     bool
	// onStart is called after a successful start.
	onStart func(spec ChildSpec, c *fakeChild)
	// notReady lists roles whose fake child never signals ready on its own.
	notReady map[string]bool
}

// Start implements Spawner.
func (f *fakeSpawner) Start(_ context.Context, spec ChildSpec) (Child, error) {
	f.mu.Lock()
	f.starts++
	n := f.starts
	errAt := f.startErrAt
	err := f.startErr
	onStart := f.onStart
	f.mu.Unlock()
	if errAt > 0 && n == errAt {
		return nil, errors.New("spawn: injected failure")
	}
	if err != nil && errAt == 0 {
		return nil, err
	}
	c := newFakeChild(1000 + n)
	if !f.autoReady(spec.Role) {
		c.autoReady = false
	}
	f.mu.Lock()
	f.specs = append(f.specs, spec)
	f.children = append(f.children, c)
	f.mu.Unlock()
	if c.autoReady {
		c.markReady()
	}
	if onStart != nil {
		onStart(spec, c)
	}
	return c, nil
}

// autoReady reports whether a role becomes ready automatically.
func (f *fakeSpawner) autoReady(role string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.notReady == nil {
		return true
	}
	return !f.notReady[role]
}

// Close implements io.Closer.
func (f *fakeSpawner) Close() error {
	f.mu.Lock()
	f.closed = true
	f.mu.Unlock()
	return nil
}

// lastSpec returns the last started spec.
func (f *fakeSpawner) lastSpec() ChildSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.specs) == 0 {
		return ChildSpec{}
	}
	return f.specs[len(f.specs)-1]
}

// childAt returns the n-th started child (0-based) or nil.
func (f *fakeSpawner) childAt(n int) *fakeChild {
	f.mu.Lock()
	defer f.mu.Unlock()
	if n < 0 || n >= len(f.children) {
		return nil
	}
	return f.children[n]
}

// startCount returns how many children were started.
func (f *fakeSpawner) startCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts
}

// fakeProbe answers probe requests from a scripted map (url → response).
type fakeProbe struct {
	mu      sync.Mutex
	status  int
	body    []byte
	err     error
	calls   int
	lastURL string
	// byURL overrides the default response per URL substring.
	byURL map[string]probeResponse
}

// probeResponse is one scripted probe answer.
type probeResponse struct {
	status int
	body   []byte
	err    error
}

// Get implements Prober.
func (p *fakeProbe) Get(_ context.Context, url string) (int, []byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	p.lastURL = url
	for sub, r := range p.byURL {
		if contains(url, sub) {
			return r.status, r.body, r.err
		}
	}
	if p.err != nil {
		return 0, nil, p.err
	}
	return p.status, p.body, nil
}

// callCount returns the number of probes served.
func (p *fakeProbe) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

// setResponse rewrites the default probe answer.
func (p *fakeProbe) setResponse(status int, body []byte, err error) {
	p.mu.Lock()
	p.status, p.body, p.err = status, body, err
	p.mu.Unlock()
}

// contains is a strings.Contains helper kept dependency-free.
func contains(s, sub string) bool {
	if sub == "" {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// fakeLocker records lock acquisition.
type fakeLocker struct {
	mu       sync.Mutex
	unlocked bool
	err      error
}

// Unlock implements Locker.
func (l *fakeLocker) Unlock() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.unlocked = true
	return l.err
}

// wasUnlocked reports whether Unlock ran.
func (l *fakeLocker) wasUnlocked() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.unlocked
}

// fakeLockFunc returns a LockFunc that fails with the given error (nil = ok).
func fakeLockFunc(err error) (LockFunc, *fakeLocker) {
	l := &fakeLocker{}
	return func(string) (Locker, error) {
		if err != nil {
			return nil, err
		}
		return l, nil
	}, l
}

// fakeStepper records first-run preparation.
type fakeStepper struct {
	err       error
	ran       bool
	status    []byte
	addr      string
	startedCh chan struct{}
}

// Run implements Stepper.
func (f *fakeStepper) Run(ctx context.Context) error {
	f.ran = true
	if f.startedCh != nil {
		close(f.startedCh)
	}
	if f.err != nil {
		return f.err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

// StatusJSON implements Stepper.
func (f *fakeStepper) StatusJSON() []byte { return f.status }

// SetupAddr implements Stepper.
func (f *fakeStepper) SetupAddr() string { return f.addr }

// newTestSupervisor builds a supervisor with fakes and a temp home.
// openedRecorder records browser opens from the supervisor goroutine. The chain
// opens the page asynchronously right after reaching serving, so readers must not
// touch a bare slice: it is both a data race and a timing flake.
type openedRecorder struct {
	mu   sync.Mutex
	urls []string
}

// Open records one URL.
func (r *openedRecorder) Open(url string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.urls = append(r.urls, url)
	return nil
}

// snapshot returns a copy of the recorded URLs.
func (r *openedRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.urls...)
}

// waitFor blocks until n URLs have been recorded or the deadline passes.
func (r *openedRecorder) waitFor(t *testing.T, n int) []string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if got := r.snapshot(); len(got) >= n {
			return got
		}
		time.Sleep(time.Millisecond)
	}
	return r.snapshot()
}

func newTestSupervisor(t *testing.T, mutate func(*Config, *Deps)) (*Supervisor, *fakeSpawner, *fakeProbe, *fakeLocker, *openedRecorder) {
	t.Helper()
	home := t.TempDir()
	cfg := Config{
		Version:     "1.0.4",
		Home:        home,
		ProgramDir:  home,
		NoBrowser:   true,
		SkipPrepare: true,
		Stdout:      io.Discard,
		Stderr:      io.Discard,
	}
	// Every layout the locators inspect must look like an installation: the
	// production spawner is never reached (fakes are injected), but the binary
	// resolution is part of the chain and must find the product executables.
	touchSidecar(t, home)
	touchProduct(t, home)
	touchPluginArtifact(t, home)
	spawner := &fakeSpawner{}
	probe := &fakeProbe{status: 200, body: []byte(`{"seq":1}`)}
	lockFn, locker := fakeLockFunc(nil)
	opened := &openedRecorder{}
	deps := Deps{
		Spawn: spawner,
		Probe: probe,
		Lock:  lockFn,
		Open:  opened.Open,
	}
	if mutate != nil {
		mutate(&cfg, &deps)
	}
	return New(cfg, deps), spawner, probe, locker, opened
}

// touchPluginArtifact writes the packaged game plugin under <dir>/plugin so the
// preflight installation check passes (the real layout the formula/tar.gz/ZIP
// produce).
func touchPluginArtifact(t *testing.T, dir string) {
	t.Helper()
	pluginDir := filepath.Join(dir, "plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "ats_codriver.dll"
	switch hostGOOS() {
	case "darwin":
		name = "ats_codriver.dylib"
	case "linux":
		name = "ats_codriver.so"
	}
	if err := os.WriteFile(filepath.Join(pluginDir, name), []byte("shim"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// touchProduct writes the product executable into a program dir.
func touchProduct(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, binaryName()), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// touchSidecar writes a sidecar binary into the program dir.
func touchSidecar(t *testing.T, dir string) {
	t.Helper()
	name := "plugin-sidecar"
	if goosForBinary() == "windows" {
		name = "plugin-sidecar.exe"
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}
