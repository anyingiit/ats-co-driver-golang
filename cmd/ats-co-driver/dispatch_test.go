package main

// Single-switch dispatch tests (ADR-037): `ats-co-driver` with no arguments must
// start the whole supervised chain by default, while `--headless` and
// `--legacy-launcher`/CODRIVER_LEGACY_LAUNCHER keep the pre-supervisor paths.
// The supervisor wiring is injected through the `launcherSuperviseDeps` seam, so
// no child process, browser or port is ever touched.

import (
	"bytes"
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"ats-co-driver/internal/cli"
	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/supervisor"
)

// capturedSupervise records the wiring runSupervise hands to the supervisor.
type capturedSupervise struct {
	code       int
	err        error
	ran        bool
	cfg        supervisor.Config
	deps       supervisor.Deps
	prepareCfg launcher.PrepareConfig
	prepareErr error
	stepper    stepper
}

type fakeSupervisorRun struct {
	code int
	err  error
	ran  *capturedSupervise
}

func (f fakeSupervisorRun) Run(context.Context) (int, error) {
	if f.ran != nil {
		f.ran.ran = true
	}
	return f.code, f.err
}

type fakeStepper struct{ run bool }

func (s *fakeStepper) Run(context.Context) error { s.run = true; return nil }
func (s *fakeStepper) StatusJSON() []byte        { return []byte(`{"steps":[]}`) }
func (s *fakeStepper) SetupAddr() string         { return "127.0.0.1:1" }

// captureSuperviseDeps builds a fully fake supervise wiring (no real child,
// lock, listener, probe or browser) and returns the capture sink.
func captureSuperviseDeps(t *testing.T) (superviseDeps, *capturedSupervise) {
	t.Helper()
	cap := &capturedSupervise{}
	deps := superviseDeps{
		newSupervisor: func(cfg supervisor.Config, sd supervisor.Deps) runner {
			cap.cfg = cfg
			cap.deps = sd
			return fakeSupervisorRun{code: cap.code, err: cap.err, ran: cap}
		},
		prepareSteps: func(cfg launcher.PrepareConfig) (stepper, error) {
			cap.prepareCfg = cfg
			if cap.prepareErr != nil {
				return nil, cap.prepareErr
			}
			cap.stepper = &fakeStepper{}
			return cap.stepper, nil
		},
		spawner:  fakeDispatchSpawner{},
		prober:   fakeDispatchProbe{},
		lock:     func(string) (supervisor.Locker, error) { return fakeDispatchLocker{}, nil },
		listen:   func(int) (net.Listener, error) { return nil, errors.New("dispatch test: listener must not be used") },
		open:     func(string) error { return errors.New("dispatch test: browser must not be opened") },
		pickPort: func(p int) (int, error) { return p, nil },
	}
	return deps, cap
}

type fakeDispatchSpawner struct{}

func (fakeDispatchSpawner) Start(context.Context, supervisor.ChildSpec) (supervisor.Child, error) {
	return nil, errors.New("dispatch test: spawner must not be called")
}

type fakeDispatchProbe struct{}

func (fakeDispatchProbe) Get(context.Context, string) (int, []byte, error) {
	return 0, nil, errors.New("dispatch test: prober must not be called")
}

type fakeDispatchLocker struct{}

func (fakeDispatchLocker) Unlock() error { return nil }

func withLauncherSuperviseDeps(t *testing.T, deps superviseDeps) {
	t.Helper()
	old := launcherSuperviseDeps
	launcherSuperviseDeps = func() superviseDeps { return deps }
	t.Cleanup(func() { launcherSuperviseDeps = old })
}

func TestRunLauncherDefaultIsSupervised(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "")
	deps, cap := captureSuperviseDeps(t)
	cap.code = 7
	withLauncherSuperviseDeps(t, deps)

	home := t.TempDir()
	code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{
		"home": home, "port": "9123", "control-port": "9124", "sidecar-port": "25566",
	}})
	if err != nil || code != 7 {
		t.Fatalf("default dispatch: code=%d err=%v", code, err)
	}
	if !cap.ran {
		t.Fatal("supervisor must run for the default (no-arg) entry point")
	}
	if cap.cfg.Home != home || cap.cfg.ServerPort != 9123 || cap.cfg.ControlPort != 9124 || cap.cfg.SidecarPort != 25566 {
		t.Fatalf("supervisor config not wired: %+v", cap.cfg)
	}
	if cap.prepareCfg.Home != home {
		t.Fatalf("prepare config not wired: %+v", cap.prepareCfg)
	}
	if cap.deps.Prepare == nil {
		t.Fatal("prepare steps must be handed to the supervisor")
	}
}

func TestRunLauncherDefaultSupervisedErrorPropagates(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "")
	deps, cap := captureSuperviseDeps(t)
	cap.err = errors.New("supervisor boom")
	withLauncherSuperviseDeps(t, deps)
	var errb bytes.Buffer
	stderrW = &errb

	code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{"home": t.TempDir()}})
	if err == nil || code != 0 {
		t.Fatalf("error propagation: code=%d err=%v", code, err)
	}
	if !strings.Contains(errb.String(), "supervisor boom") {
		t.Fatalf("supervisor error not printed: %q", errb.String())
	}
}

func TestRunLauncherLegacyFlag(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	t.Setenv("CODRIVER_PORT", "")
	deps, cap := captureSuperviseDeps(t)
	withLauncherSuperviseDeps(t, deps)
	old := newDefaultLauncher
	newDefaultLauncher = func(launcher.DefaultConfig) (*launcher.DefaultLauncher, error) {
		return nil, errors.New("legacy factory")
	}
	defer func() { newDefaultLauncher = old }()

	code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{
		"legacy-launcher": "1", "home": t.TempDir(),
	}})
	if code != 1 || err == nil || !strings.Contains(err.Error(), "legacy factory") {
		t.Fatalf("legacy flag: code=%d err=%v", code, err)
	}
	if cap.ran {
		t.Fatal("supervisor must not run with --legacy-launcher")
	}
}

func TestRunLauncherLegacyEnv(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CODRIVER_NO_BROWSER", "1")
	t.Setenv("CODRIVER_PORT", "")
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "1")
	deps, cap := captureSuperviseDeps(t)
	withLauncherSuperviseDeps(t, deps)
	old := newDefaultLauncher
	newDefaultLauncher = func(launcher.DefaultConfig) (*launcher.DefaultLauncher, error) {
		return nil, errors.New("legacy env factory")
	}
	defer func() { newDefaultLauncher = old }()

	code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{"home": t.TempDir()}})
	if code != 1 || err == nil || !strings.Contains(err.Error(), "legacy env factory") {
		t.Fatalf("legacy env: code=%d err=%v", code, err)
	}
	if cap.ran {
		t.Fatal("supervisor must not run with CODRIVER_LEGACY_LAUNCHER")
	}
}

func TestRunLauncherHeadlessSkipsSupervisor(t *testing.T) {
	cleanup := withVars(t)
	defer cleanup()
	t.Setenv("CODRIVER_LEGACY_LAUNCHER", "")
	deps, cap := captureSuperviseDeps(t)
	withLauncherSuperviseDeps(t, deps)
	newServerProcess = func(string, []string, []string) (serverProcess, error) {
		return &fakeProc{out: readCloser{strings.NewReader("ready: open http://x\n")}, waitCh: make(chan struct{})}, nil
	}
	code, err := runLauncher(context.Background(), cli.Parsed{Flags: map[string]string{
		"headless": "1", "port": "1234", "home": t.TempDir(),
	}})
	if err != nil || code != 0 {
		t.Fatalf("headless dispatch: code=%d err=%v", code, err)
	}
	if cap.ran {
		t.Fatal("headless must never go through the supervisor")
	}
}
