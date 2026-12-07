package launcher

// Internal tests for the headless first-run adapter's defensive branches
// (ADR-037). The public behaviour is covered by
// tests/app/launcher/prepare_steps_test.go; here we reach the zero-value and
// assembly-error paths that need package access or an injected seam.

import (
	"errors"
	"io"
	"testing"

	"ats-co-driver/internal/platform"
)

func TestPrepareStepsStatusJSONNilStatus(t *testing.T) {
	// A zero-value adapter has no status document; the control page must render
	// an empty step list instead of panicking.
	steps := &PrepareSteps{}
	if got := steps.StatusJSON(); got != nil {
		t.Fatalf("nil status must render nothing, got %q", got)
	}
}

func TestPrepareStepsAssemblyAssetError(t *testing.T) {
	// A missing/corrupt embedded setup asset must fail assembly rather than
	// produce an adapter whose setup page cannot be served.
	home := t.TempDir()
	_, err := NewPrepareSteps(PrepareConfig{
		Version:    "1.0.4",
		Home:       home,
		ProgramDir: home,
		Stdout:     io.Discard,
		Runtime:    platform.New(platform.Config{Kind: platform.KindDarwin, Home: home, Exec: &prepareNoExec{}, TempDir: t.TempDir(), ProgramDir: home}),
		ReadAsset:  func(string) ([]byte, error) { return nil, errors.New("asset missing") },
	})
	if err == nil {
		t.Fatal("an unreadable setup asset must fail assembly")
	}
}

func TestPrepareStepsRunStepsWithoutFlow(t *testing.T) {
	// A launcher with no assembled flow cannot run steps: runSteps must return
	// nil rather than dereferencing a nil FlowDeps.
	l := &DefaultLauncher{flow: nil}
	steps := &PrepareSteps{launcher: l}
	if err := steps.runSteps(t.Context()); err != nil {
		t.Fatalf("nil flow: %v", err)
	}
}

// prepareNoExec is a platform Exec that never runs a command.
type prepareNoExec struct{}

// Run implements platform.Exec.
func (prepareNoExec) Run(string, ...string) (string, int, error) { return "", 0, nil }
