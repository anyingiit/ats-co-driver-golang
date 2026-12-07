package main

// P7 single-switch entry point (ADR-037).
//
// `ats-co-driver` with no arguments (or `ats-co-driver supervise`) starts the
// whole chain through internal/supervisor: preflight, plugin sidecar, first-run
// preparation, dashboard server, health probes and reverse-order shutdown.
//
// The user faces exactly one concept: start it, close it.

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strconv"

	"ats-co-driver/internal/cli"
	"ats-co-driver/internal/launcher"
	"ats-co-driver/internal/platform"
	"ats-co-driver/internal/supervisor"
	"ats-co-driver/internal/sys"
)

// superviseDeps are the composition seams of the supervise command (tests
// inject fakes so no child process or browser is ever started).
type superviseDeps struct {
	newSupervisor func(supervisor.Config, supervisor.Deps) runner
	prepareSteps  func(launcher.PrepareConfig) (stepper, error)
	spawner       supervisor.Spawner
	prober        supervisor.Prober
	lock          supervisor.LockFunc
	listen        func(port int) (net.Listener, error)
	open          supervisor.Opener
	pickPort      supervisor.PickPortFunc
}

// runner is the supervisor subset the command needs.
type runner interface {
	Run(context.Context) (int, error)
}

// stepper is the supervisor.Stepper port.
type stepper = supervisor.Stepper

// superviseDepsDefault is the production wiring.
func superviseDepsDefault() superviseDeps {
	return superviseDeps{
		newSupervisor: func(cfg supervisor.Config, deps supervisor.Deps) runner {
			return supervisor.New(cfg, deps)
		},
		prepareSteps: func(cfg launcher.PrepareConfig) (stepper, error) {
			return launcher.NewPrepareSteps(cfg)
		},
		spawner:  supervisor.NewExecSpawner(stdoutW, stderrW),
		prober:   sysProber{},
		lock:     sysLock,
		listen:   controlListener,
		open:     openBrowser,
		pickPort: pickDashboardPort,
	}
}

// runSupervise starts the whole chain (the single switch).
func runSupervise(ctx context.Context, p cli.Parsed, deps superviseDeps) (int, error) {
	home := flagOr(p, "home", defaultHome())
	programDir := flagOr(p, "program-dir", envOr("CODRIVER_PROGRAM_DIR", ""))
	if programDir == "" {
		programDir = defaultProgramDir()
	}
	serverPort, err := portFlag(p, "port", "CODRIVER_PORT", supervisor.DefaultServerPort)
	if err != nil {
		return 2, err
	}
	controlPort, err := portFlag(p, "control-port", "CODRIVER_CONTROL_PORT", supervisor.DefaultControlPort)
	if err != nil {
		return 2, err
	}
	sidecarPort, err := portFlag(p, "sidecar-port", "CODRIVER_SIDECAR_PORT", supervisor.DefaultSidecarPort)
	if err != nil {
		return 2, err
	}
	skipPrepare := p.Flags["skip-prepare"] == "1" || getenv("CODRIVER_SKIP_PREPARE") != ""
	cfg := supervisor.Config{
		Version:     version,
		Home:        home,
		ProgramDir:  programDir,
		GameDocs:    flagOr(p, "game-docs", envOr("CODRIVER_GAME_DOCS", "")),
		ServerPort:  serverPort,
		ControlPort: controlPort,
		SidecarPort: sidecarPort,
		SidecarIPC:  flagOr(p, "sidecar-ipc", envOr("CODRIVER_PLUGIN_IPC", "")),
		NoBrowser:   p.Flags["no-browser"] == "1" || getenv("CODRIVER_NO_BROWSER") != "",
		NoPlugin:    p.Flags["no-plugin"] == "1" || getenv("CODRIVER_NO_PLUGIN") != "",
		SkipPrepare: skipPrepare,
		Stdout:      stdoutW,
		Stderr:      stderrW,
	}
	sdeps := supervisor.Deps{
		Spawn:         deps.spawner,
		Probe:         deps.prober,
		Lock:          deps.lock,
		ListenControl: deps.listen,
		Open:          deps.open,
		PickPort:      deps.pickPort,
	}
	if !cfg.SkipPrepare {
		steps, perr := deps.prepareSteps(launcher.PrepareConfig{
			Version:    cfg.Version,
			Home:       cfg.Home,
			ProgramDir: cfg.ProgramDir,
			GameDocs:   cfg.GameDocs,
			NoPlugin:   cfg.NoPlugin,
			Stdout:     cfg.Stdout,
			Stderr:     cfg.Stderr,
		})
		if perr != nil {
			return 1, perr
		}
		sdeps.Prepare = steps
	}
	fmt.Fprintf(stdoutW, "\n  ATS Co-Driver %s\n  Keep this window open. Closing it stops Co-Driver and everything it started.\n\n", version)
	code, runErr := deps.newSupervisor(cfg, sdeps).Run(ctx)
	if runErr != nil {
		fmt.Fprintln(stderrW, "ats-co-driver:", runErr)
	}
	return code, runErr
}

// portFlag parses a port flag/env with the default fallback.
func portFlag(p cli.Parsed, flag, env string, def int) (int, error) {
	raw := flagOr(p, flag, envOr(env, ""))
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 65535 {
		return 0, fmt.Errorf("%w: invalid --%s %q", cli.ErrUsage, flag, raw)
	}
	return n, nil
}

// defaultProgramDir resolves the directory holding the binary and plugin/.
func defaultProgramDir() string {
	exe, err := osExecutable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// controlListener binds the control API loopback listener (port 0 = any).
func controlListener(port int) (net.Listener, error) {
	return net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
}

// pickDashboardPort keeps the frozen 8080 default and falls back to a free
// ephemeral port when it is already taken (leftover browser session, a second
// dashboard in development, ...). Port 0 asks for an ephemeral port directly.
func pickDashboardPort(preferred int) (int, error) {
	if preferred == 0 {
		return freePort()
	}
	ln, err := listenTCP("tcp", "127.0.0.1:"+strconv.Itoa(preferred))
	if err == nil {
		_ = ln.Close()
		return preferred, nil
	}
	return freePort()
}

// sysProber implements the supervisor probe port through internal/sys.
type sysProber struct{}

// Get performs one loopback HTTP GET.
func (sysProber) Get(ctx context.Context, url string) (int, []byte, error) {
	return sys.New().Ports().Network.ProbeHTTP(ctx, url)
}

// sysLock implements the supervisor single-instance lock through internal/sys.
func sysLock(path string) (supervisor.Locker, error) {
	l, err := sys.TryLockFile(path)
	if err != nil {
		return nil, err
	}
	return sysLockAdapter{l: l}, nil
}

// sysLockAdapter adapts sys.FileLock to supervisor.Locker.
type sysLockAdapter struct{ l sys.FileLock }

// Unlock releases the lock.
func (a sysLockAdapter) Unlock() error { return a.l.Unlock() }

// openBrowser opens a URL with the host platform runtime.
func openBrowser(url string) error {
	return platform.New(platform.Config{}).OpenBrowser(url)
}

// superviseCommandDeps is the composition seam of the explicit `supervise`
// subcommand: production resolves the real wiring, tests inject fakes.
var superviseCommandDeps = superviseDepsDefault

// runSuperviseCommand is the cli dispatch target for `ats-co-driver supervise`.
func runSuperviseCommand(ctx context.Context, p cli.Parsed) (int, error) {
	return runSupervise(ctx, p, superviseCommandDeps())
}
