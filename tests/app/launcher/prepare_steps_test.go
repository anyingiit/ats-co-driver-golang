package launcher_test

// Headless first-run adapter (internal/launcher/prepare.go, ADR-037): the
// supervisor runs the game/plugin/map/voice steps through this adapter instead
// of the interactive launcher's server handoff.
//
// The setup server is started on an ephemeral port (Port 0) and the flow is
// driven with fake steps, so nothing touches the network, the game or a child
// process.

import (
	"context"
	"errors"
	"io"
	"testing"

	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/platform"
)

// prepareConfig is the minimal adapter configuration for a fake home.
func prepareConfig(t *testing.T) launcher.PrepareConfig {
	t.Helper()
	home := t.TempDir()
	return launcher.PrepareConfig{
		Version:    "1.0.4",
		Home:       home,
		ProgramDir: home,
		Port:       0,
		NoPlugin:   true,
		Stdout:     io.Discard,
		Stderr:     io.Discard,
		Runtime:    platform.New(platform.Config{Kind: platform.KindDarwin, Home: home, Exec: prepareFakeExec{}, TempDir: t.TempDir(), ProgramDir: home}),
	}
}

// prepareFakeExec never runs a real command.
type prepareFakeExec struct{}

// Run implements platform.Exec.
func (prepareFakeExec) Run(string, ...string) (string, int, error) { return "", 0, nil }

// prepareFlow returns flow deps whose steps are all fake and succeed.
func prepareFlow(t *testing.T, order *[]string) *launcher.FlowDeps {
	t.Helper()
	gameDir := t.TempDir()
	return &launcher.FlowDeps{
		Status:   launcher.NewStatus("1.0.4"),
		FindGame: func() (string, bool) { *order = append(*order, "game"); return gameDir, true },
		GameDocs: func() string { return t.TempDir() },
		InstallPlugin: func(string) (string, string) {
			*order = append(*order, "plugin")
			return "installed", "Installed"
		},
		PatchControls: func(string) (int, int, string, error) { return 0, 0, "", nil },
		BuildMap:      func(context.Context, string) error { *order = append(*order, "map"); return nil },
		GetVoice: func(context.Context) (string, string) {
			*order = append(*order, "voice")
			return "ok", "Ready"
		},
	}
}

func TestPrepareStepsRunsFlowWithoutHandoff(t *testing.T) {
	var order []string
	cfg := prepareConfig(t)
	cfg.NoPlugin = false
	cfg.Flow = prepareFlow(t, &order)
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatalf("NewPrepareSteps: %v", err)
	}
	if err := steps.Run(context.Background()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(order) != 4 || order[0] != "game" || order[3] != "voice" {
		t.Fatalf("step order %v", order)
	}
	// The adapter serves the five-step status document for the control page.
	if st := steps.StatusJSON(); len(st) == 0 {
		t.Fatal("status document must be available")
	}
	// The setup page address is recorded while the steps run and cleared after.
	if addr := steps.SetupAddr(); addr != "" {
		t.Fatalf("setup address after Stop must be empty, got %q", addr)
	}
}

func TestPrepareStepsStatusAndAddr(t *testing.T) {
	var order []string
	cfg := prepareConfig(t)
	cfg.Flow = prepareFlow(t, &order)
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// StatusJSON is served before and during the run.
	if st := steps.StatusJSON(); len(st) == 0 {
		t.Fatal("status must be available before Run")
	}
	if steps.SetupAddr() != "" {
		t.Fatal("no setup address before Run")
	}
}

func TestPrepareStepsNeedsGameDirThenCancel(t *testing.T) {
	// No game found: the flow waits for the setup page, so cancelling the
	// context must return the context error (clean supervisor shutdown).
	var order []string
	cfg := prepareConfig(t)
	flow := prepareFlow(t, &order)
	flow.FindGame = func() (string, bool) { return "", false }
	cfg.Flow = flow
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = steps.Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestPrepareStepsStepFailure(t *testing.T) {
	// A failed step (map build) must surface as an error so the supervisor can
	// report the failed state instead of starting the server.
	var order []string
	cfg := prepareConfig(t)
	flow := prepareFlow(t, &order)
	flow.BuildMap = func(context.Context, string) error { return errors.New("map build failed") }
	cfg.Flow = flow
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = steps.Run(context.Background())
	if err == nil || err.Error() != "map build failed" {
		t.Fatalf("want the step error, got %v", err)
	}
}

func TestPrepareStepsListenError(t *testing.T) {
	// The setup listener is created by the launcher: an unusable port must be
	// reported as an error, not silently skipped.
	cfg := prepareConfig(t)
	cfg.Port = 1 // privileged port: binding fails unprivileged
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := steps.Run(context.Background()); err == nil {
		t.Fatal("an unbindable setup port must fail the prepare step")
	}
}

func TestPrepareStepsSecondStopIsIdempotent(t *testing.T) {
	var order []string
	cfg := prepareConfig(t)
	cfg.Flow = prepareFlow(t, &order)
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := steps.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A second Stop (for example from the supervisor's cleanup after the run)
	// must be a no-op rather than a double Close panic.
	steps.Stop()
}

func TestPrepareStepsAssemblySucceeds(t *testing.T) {
	cfg := prepareConfig(t)
	steps, err := launcher.NewPrepareSteps(cfg)
	if err != nil {
		t.Fatalf("assembly: %v", err)
	}
	if steps == nil {
		t.Fatal("adapter must not be nil on success")
	}
}
