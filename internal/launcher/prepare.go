package launcher

import (
	"context"
	"io"
	"sync"

	"ats-co-driver/internal/platform"
)

// PrepareSteps is the headless first-run adapter used by the supervisor
// (ADR-037): it runs exactly the same five-step flow as the interactive
// launcher (game -> plugin -> map -> voice), but the "server" step is handled
// by the supervisor itself, so PrepareSteps stops after voice preparation.
//
// The setup page keeps serving on 127.0.0.1:<port> while the steps run so the
// user can still pick the game folder when Steam discovery fails.
type PrepareSteps struct {
	launcher *DefaultLauncher
	status   *Status

	mu      sync.Mutex
	addr    string
	stopped bool
}

// PrepareConfig configures the headless first-run adapter.
type PrepareConfig struct {
	Version    string
	Home       string
	ProgramDir string
	Port       int
	GameDocs   string
	NoPlugin   bool
	Stdout     io.Writer
	Stderr     io.Writer

	// Test/customisation seams forwarded to NewDefaultLauncher.
	Flow      *FlowDeps
	Runtime   *platform.Runtime
	ReadAsset func(name string) ([]byte, error)
}

// NewPrepareSteps assembles the headless first-run steps.
func NewPrepareSteps(cfg PrepareConfig) (*PrepareSteps, error) {
	l, err := NewDefaultLauncher(DefaultConfig{
		Version:    cfg.Version,
		Home:       cfg.Home,
		ProgramDir: cfg.ProgramDir,
		Port:       cfg.Port,
		GameDocs:   cfg.GameDocs,
		Headless:   true,
		NoPlugin:   cfg.NoPlugin,
		Stdout:     cfg.Stdout,
		Stderr:     cfg.Stderr,
		Runtime:    cfg.Runtime,
		Flow:       cfg.Flow,
		ReadAsset:  cfg.ReadAsset,
	})
	if err != nil {
		return nil, err
	}
	return &PrepareSteps{launcher: l, status: l.Status()}, nil
}

// Run executes the first-run steps that must happen before the server starts.
//
// Order: game -> plugin -> map -> voice. The five-step status document is kept
// current for the control page.
func (p *PrepareSteps) Run(ctx context.Context) error {
	p.launcher.printBanner()
	if err := p.launcher.startSetup(); err != nil {
		p.launcher.setError(err.Error())
		return err
	}
	p.setAddr(p.launcher.Addr())
	defer p.Stop()
	if err := p.runSteps(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		p.launcher.setError(err.Error())
		p.launcher.stopServer()
		return err
	}
	return nil
}

// runSteps drives the game/plugin/map/voice steps of the launcher flow.
func (p *PrepareSteps) runSteps(ctx context.Context) error {
	deps := p.launcher.FlowDeps()
	if deps == nil {
		return nil
	}
	// The supervisor owns the server: neutralise the handoff step so the flow
	// stops after voice preparation instead of spawning a second server.
	deps.Handoff = func(context.Context) (int, error) { return 0, nil }
	_, err := deps.Run(ctx)
	return err
}

// setAddr records the setup page address.
func (p *PrepareSteps) setAddr(addr string) {
	p.mu.Lock()
	p.addr = addr
	p.mu.Unlock()
}

// SetupAddr returns the setup page address while it is served ("" after Stop).
func (p *PrepareSteps) SetupAddr() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.addr
}

// StatusJSON returns the five-step status document for the control page.
func (p *PrepareSteps) StatusJSON() []byte {
	if p.status == nil {
		return nil
	}
	return p.status.JSON()
}

// Stop closes the setup server and the launcher logger (idempotent).
func (p *PrepareSteps) Stop() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	// The setup page dies with the adapter: clear the advertised address so the
	// control page never links a port that is already closed.
	p.addr = ""
	p.mu.Unlock()
	p.launcher.Close()
}

// handoffTiming documents the legacy 1800 ms handoff that the supervisor
// replaces with an explicit ready handshake.
const handoffTiming = HandoffTiming
