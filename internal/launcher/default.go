package launcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"ats-co-driver/internal/assets"
	"ats-co-driver/internal/platform"
	"ats-co-driver/internal/sys"
)

// Embedded setup-page assets. The clean-room mirror internal/assets/web is
// byte-identical to the P1 sources src/packages/apps/codriver/web (sealed by
// assets/asset-manifest.json); the legacy launcher served the same files.
const (
	SetupPageName = "setup.html"
	SetupIconName = "icon.svg"
)

// ReadAsset reads one embedded web asset (setup page/icon).
func ReadAsset(name string) ([]byte, error) { return fs.ReadFile(assets.Web(), name) }

// DefaultConfig is the composition configuration of NewDefaultLauncher.
//
// The zero value of the optional seam fields selects production behavior: the
// host platform Runtime, net.Listen, the platform browser opener, the real
// /api/connect probe, the default 1800 ms handoff sleep and the real tool
// subprocess execution. Tests inject fakes through the same fields.
type DefaultConfig struct {
	Version    string
	Home       string
	ProgramDir string
	Port       int
	GameDocs   string
	Headless   bool
	NoBrowser  bool
	NoPlugin   bool
	Stdout     io.Writer
	Stderr     io.Writer

	// Test seams (nil = production behavior).
	Runtime      *platform.Runtime
	Listen       func(network, address string) (net.Listener, error)
	OpenBrowser  func(url string) error
	ConnectProbe func(ctx context.Context) (bool, error)
	Sleep        func(ctx context.Context, d time.Duration) error
	Now          func() time.Time
	HTTPClient   *http.Client
	Downloader   *Downloader
	// ExecTool runs one map tool ("tools parser ..." / "tools generator ...")
	// and returns its exit code. Output is written to logPath.
	ExecTool    func(ctx context.Context, argv []string, logPath string) (int, error)
	SpawnServer func(ctx context.Context, gameDocs string) (ready <-chan string, exit <-chan int, err error)
	StopServer  func()
	// P6 Supervisor wiring (nil = NewServerSupervisor(sys.New())); ServerSpec
	// overrides the child command in tests.
	Supervisor *ServerSupervisor
	ServerSpec func() (sys.Spec, error)
	Flow       *FlowDeps
	Setup      *SetupServer
	Logger     *Logger
	ReadAsset  func(name string) ([]byte, error)
}

// DefaultLauncher is the assembled first-run launcher: platform Runtime, setup
// page/HTTP server, five-step FlowDeps and logger (REQ-LAUNCH-FLOW-004).
type DefaultLauncher struct {
	cfg        DefaultConfig
	status     *Status
	runtime    *platform.Runtime
	setup      *SetupServer
	flow       *FlowDeps
	logger     *Logger
	ownsLogger bool

	stdout io.Writer
	clock  func() time.Time

	gameDirPicked  chan string
	retryRequested chan struct{}

	port int
	addr string

	gameDocs     string
	gameDocsOnce sync.Once
	mapUpToDate  bool
	mapBuilt     time.Duration
	lastMapLog   string

	stopFn   func()
	lockPath string

	closeOnce sync.Once
}

// NewDefaultLauncher assembles the production launcher (or a configurable fake
// for tests): real embedded setup.html/icon.svg, platform Runtime, SetupServer,
// five-step FlowDeps (game/plugin/map/voice/handoff) and logger.
func NewDefaultLauncher(cfg DefaultConfig) (*DefaultLauncher, error) {
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Runtime == nil {
		cfg.Runtime = platform.New(platform.Config{ProgramDir: cfg.ProgramDir})
	}
	if cfg.Home == "" {
		home, err := cfg.Runtime.UserDataDir()
		if err != nil {
			return nil, err
		}
		cfg.Home = home
	}
	if cfg.ProgramDir == "" {
		cfg.ProgramDir = cfg.Runtime.ProgramDir()
	}
	readAsset := cfg.ReadAsset
	if readAsset == nil {
		readAsset = ReadAsset
	}
	page, err := readAsset(SetupPageName)
	if err != nil {
		return nil, fmt.Errorf("launcher: read setup page: %w", err)
	}
	icon, err := readAsset(SetupIconName)
	if err != nil {
		return nil, fmt.Errorf("launcher: read setup icon: %w", err)
	}
	logger := cfg.Logger
	ownsLogger := false
	if logger == nil {
		logger, err = NewLogger(cfg.Home, cfg.Stdout)
		if err != nil {
			return nil, fmt.Errorf("launcher: logger: %w", err)
		}
		ownsLogger = true
	}
	l := &DefaultLauncher{
		cfg:            cfg,
		status:         NewStatus(cfg.Version),
		runtime:        cfg.Runtime,
		logger:         logger,
		ownsLogger:     ownsLogger,
		stdout:         cfg.Stdout,
		clock:          cfg.Now,
		gameDirPicked:  make(chan string, 1),
		retryRequested: make(chan struct{}, 1),
		port:           cfg.Port,
	}
	if cfg.Setup != nil {
		l.setup = cfg.Setup
	} else {
		l.setup = NewSetupServer(SetupDeps{
			Status:   l.status,
			IsAtsDir: func(dir string) bool { return l.runtime.IsAtsDir(dir) },
			SaveGameDir: func(dir string) error {
				return WriteSettings(l.cfg.Home, dir)
			},
			GameDirPicked: func(dir string) {
				select {
				case l.gameDirPicked <- dir:
				default:
				}
			},
			RetryRequested: func() {
				select {
				case l.retryRequested <- struct{}{}:
				default:
				}
			},
			OpenLogs: func() { _ = l.runtime.OpenFolder(filepath.Join(l.cfg.Home, "logs")) },
			Page:     page,
			Icon:     icon,
		})
	}
	if cfg.Flow != nil {
		l.flow = cfg.Flow
	} else {
		l.flow = l.defaultFlow()
	}
	return l, nil
}

// Status returns the five-step setup status document.
func (l *DefaultLauncher) Status() *Status { return l.status }

// SetupServer returns the assembled setup HTTP server.
func (l *DefaultLauncher) SetupServer() *SetupServer { return l.setup }

// FlowDeps returns the assembled five-step flow.
func (l *DefaultLauncher) FlowDeps() *FlowDeps { return l.flow }

// Logger returns the launcher logger.
func (l *DefaultLauncher) Logger() *Logger { return l.logger }

// Addr returns the setup listener address once Run has started it.
func (l *DefaultLauncher) Addr() string { return l.addr }

// Run drives the first-run launcher: banner, already-running probe, setup page,
// five-step flow and server handoff. It returns the server exit code.
func (l *DefaultLauncher) Run(ctx context.Context) (int, error) {
	defer l.Close()
	l.printBanner()
	if l.cfg.Port > 0 && l.alreadyRunning(ctx) {
		l.logger.Log("already running, opening the connect page")
		l.openBrowser("http://localhost:" + strconv.Itoa(l.cfg.Port) + "/connect")
		return 0, nil
	}
	if err := l.startSetup(); err != nil {
		l.setError(err.Error())
		l.logger.Log("ERROR", err)
		return 1, err
	}
	l.writeLock()
	fmt.Fprintf(l.stdout, "setup: open http://%s/\n", l.addr)
	l.openBrowser("http://localhost:" + strconv.Itoa(l.port) + "/")
	code, err := l.flow.Run(ctx)
	l.closeSetup()
	if err != nil {
		if ctx.Err() != nil {
			// SIGINT/SIGTERM: graceful shutdown, exit 0 (REQ-LAUNCH-GO-008).
			l.stopServer()
			return 0, nil
		}
		l.setError(err.Error())
		l.logger.Log("ERROR", err)
		l.stopServer()
		return 1, err
	}
	l.logger.Log("Co-Driver server stopped (exit " + strconv.Itoa(code) + ")")
	return code, nil
}

// Close releases the setup listener, single-instance lock and log file.
func (l *DefaultLauncher) Close() {
	l.closeOnce.Do(func() {
		l.closeSetup()
		if l.lockPath != "" {
			_ = os.Remove(l.lockPath)
		}
		if l.ownsLogger {
			_ = l.logger.Close()
		}
	})
}

func (l *DefaultLauncher) printBanner() {
	fmt.Fprintf(l.stdout, "\n  ATS Co-Driver %s\n  Keep this window open while you play, closing it stops Co-Driver.\n\n", l.cfg.Version)
}

func (l *DefaultLauncher) alreadyRunning(ctx context.Context) bool {
	probe := l.cfg.ConnectProbe
	if probe == nil {
		p := ConnectProbe{
			Client: &http.Client{Timeout: 1500 * time.Millisecond},
			URL:    "http://127.0.0.1:" + strconv.Itoa(l.cfg.Port) + "/api/connect",
		}
		probe = p.AlreadyRunning
	}
	ok, err := probe(ctx)
	return err == nil && ok
}

func (l *DefaultLauncher) startSetup() error {
	listen := l.cfg.Listen
	if listen == nil {
		listen = net.Listen
	}
	ln, err := listen("tcp", "127.0.0.1:"+strconv.Itoa(l.cfg.Port))
	if err != nil {
		return err
	}
	if err := l.setup.ListenOn(ln); err != nil {
		_ = ln.Close()
		return err
	}
	l.addr = ln.Addr().String()
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		l.port = tcp.Port
	}
	return nil
}

func (l *DefaultLauncher) writeLock() {
	if l.cfg.Home == "" {
		return
	}
	info := LockInfo{PID: os.Getpid(), Port: l.port, Version: l.cfg.Version, Started: l.clock().UTC().Format(time.RFC3339)}
	if _, _, err := AcquireLock(l.cfg.Home, info); err != nil {
		l.logger.Log("ERROR", err)
		return
	}
	l.lockPath = LockPath(l.cfg.Home)
}

func (l *DefaultLauncher) openBrowser(url string) {
	if l.cfg.Headless || l.cfg.NoBrowser {
		return
	}
	open := l.cfg.OpenBrowser
	if open == nil {
		open = l.runtime.OpenBrowser
	}
	if err := open(url); err != nil {
		l.logger.Log("open browser failed:", err)
	}
}

func (l *DefaultLauncher) setError(reason string) {
	if l.status != nil {
		l.status.SetErrorText(reason)
	}
}

func (l *DefaultLauncher) closeSetup() {
	if l.setup != nil {
		_ = l.setup.Close()
	}
}

func (l *DefaultLauncher) stopServer() {
	if l.stopFn != nil {
		l.stopFn()
		l.stopFn = nil
	}
}

// defaultFlow wires the real five execution steps (REQ-LAUNCH-FLOW-004).
func (l *DefaultLauncher) defaultFlow() *FlowDeps {
	d := &FlowDeps{
		Status: l.status,
		FindGame: func() (string, bool) {
			saved := ReadSettings(l.cfg.Home).GameDir
			return l.runtime.FindGameDir(saved, platform.DefaultSteamLookup, l.logger.Logf)
		},
		WaitGameDir: func(ctx context.Context) (string, error) {
			select {
			case dir := <-l.gameDirPicked:
				return dir, nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
		GameDocs:       l.resolveGameDocs,
		BuildMap:       l.buildMap,
		ExplainFailure: ExplainFailure,
		WaitRetry: func(ctx context.Context) error {
			select {
			case <-l.retryRequested:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		GetVoice:  l.ensureVoice,
		Handoff:   l.handoff,
		Log:       func(msg string) { l.logger.Log(msg) },
		MapDetail: l.mapDetail,
	}
	if !l.cfg.NoPlugin {
		d.InstallPlugin = l.installPlugin
		d.PatchControls = l.patchControls
	}
	return d
}

func (l *DefaultLauncher) resolveGameDocs() string {
	l.gameDocsOnce.Do(func() {
		if l.cfg.GameDocs != "" {
			l.gameDocs = l.cfg.GameDocs
			return
		}
		if dir, err := l.runtime.DefaultGameDocs(); err == nil {
			l.gameDocs = dir
		}
	})
	return l.gameDocs
}

func (l *DefaultLauncher) installPlugin(gameDir string) (string, string) {
	src := filepath.Join(l.cfg.ProgramDir, "plugin", l.runtime.PluginArtifactName())
	state, detail, err := l.runtime.InstallPlugin(gameDir, src, l.logger.Logf)
	switch state {
	case platform.PluginUpToDateStatus:
		detail = "Already installed"
		l.rememberPlugin(gameDir)
	case platform.PluginInstalled:
		if l.runtime.IsMac() {
			detail = "Installed. If macOS asks whether Co-Driver may change the game, choose Allow"
		} else {
			detail = "Installed, the game asks once about \"advanced SDK features\": choose OK"
		}
		l.rememberPlugin(gameDir)
	case platform.PluginInstalledElevated:
		detail = "Installed (with administrator permission)"
		l.rememberPlugin(gameDir)
	case platform.PluginBlocked:
		detail = "The game is running, close it and start Co-Driver again to update the plugin"
	case platform.PluginFailed:
		if errors.Is(err, fs.ErrPermission) {
			if l.runtime.IsMac() {
				detail = "macOS blocked access to the game folder. Allow Co-Driver under System Settings > Privacy & Security > App Management, then start Co-Driver again."
			} else if dir, derr := l.runtime.PluginInstallDir(gameDir); derr == nil {
				detail = "Couldn't copy the plugin. Copy \"" + src + "\" into \"" + dir + "\" by hand."
			}
		} else if err != nil {
			detail = err.Error()
		}
	}
	return state, detail
}

func (l *DefaultLauncher) rememberPlugin(gameDir string) {
	dst, err := l.runtime.PluginInstallPath(gameDir)
	if err != nil {
		l.logger.Log("plugin path failed:", err)
		return
	}
	if err := l.runtime.RememberPlugin(filepath.Join(l.cfg.Home, "plugin-paths.txt"), dst); err != nil {
		l.logger.Log("plugin list failed:", err)
	}
}

func (l *DefaultLauncher) patchControls(gameDocs string) (int, int, string, error) {
	files := l.runtime.ControlsFiles(gameDocs)
	rep, err := l.runtime.PatchControls(files, l.logger.Logf)
	if err != nil {
		// REQ-LAUNCH-PLUGIN-009: log and continue, never fail the start.
		l.logger.Log("controls check failed:", err)
		return 0, 0, "", nil
	}
	return rep.Fixed, rep.Profiles, rep.Skipped, nil
}

func (l *DefaultLauncher) buildMap(ctx context.Context, gameDir string) error {
	mapDir := filepath.Join(l.cfg.Home, "map")
	if ready, _ := MapReady(mapDir, gameDir, l.cfg.Version); ready {
		l.mapUpToDate = true
		l.mapBuilt = 0
		return nil
	}
	l.mapUpToDate = false
	started := l.clock()
	err := BuildMap(ctx, MapBuildDeps{
		MapDir:  mapDir,
		GameDir: gameDir,
		Builder: l.cfg.Version,
		RunTool: l.runTool,
		Log:     l.logger.Logf,
	})
	if err != nil {
		// Point the reported log file at the one this launcher actually wrote.
		var be *MapBuildError
		if errors.As(err, &be) && l.lastMapLog != "" {
			be.LogFile = l.lastMapLog
		}
		l.lastMapLog = ""
		return err
	}
	l.mapBuilt = l.clock().Sub(started)
	return nil
}

func (l *DefaultLauncher) mapDetail() string {
	if l.mapUpToDate {
		return "Up to date"
	}
	if l.mapBuilt > 0 {
		return "Built in " + fmt.Sprintf("%.1f", l.mapBuilt.Minutes()) + " min"
	}
	return "Up to date"
}

func (l *DefaultLauncher) runTool(ctx context.Context, script string, args []string, _ func(string)) error {
	label := phaseLabel(script, args)
	logPath := filepath.Join(l.cfg.Home, "logs", "map-"+label+".log")
	l.lastMapLog = logPath
	argv := append([]string{"tools", script}, args...)
	code, err := l.execTool(ctx, argv, logPath)
	if err != nil || code != 0 {
		return &MapBuildError{Label: label, Err: err, ExitCode: code, LogFile: logPath}
	}
	return nil
}

func (l *DefaultLauncher) execTool(ctx context.Context, argv []string, logPath string) (int, error) {
	if l.cfg.ExecTool != nil {
		return l.cfg.ExecTool(ctx, argv, logPath)
	}
	self, err := launcherExecutable()
	if err != nil {
		return -1, err
	}
	var out io.Writer = io.Discard
	var file *os.File
	if mkErr := os.MkdirAll(filepath.Dir(logPath), 0o755); mkErr != nil {
		l.logger.Log("map log dir failed:", mkErr)
	} else if f, ferr := os.OpenFile(logPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644); ferr == nil {
		file = f
		out = f
	} else {
		// CLEANUP-LAUNCH-016: a log write failure must not block the build.
		l.logger.Log("map log open failed:", ferr)
	}
	cmd := launcherCommandContext(ctx, self, argv...)
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.Env = mergeEnv(map[string]string{
		"NO_COLOR":            "1",
		"FORCE_COLOR":         "0",
		"CODRIVER_NATIVE_DIR": filepath.Join(l.cfg.ProgramDir, "native"),
		// Map-phase tools must emit the P1 product file names (graph.json ->
		// <map>-graph.json, map.geojson -> {ats,ets2}.geojson) and accept the
		// launcher short flags; the standalone CLI keeps its P4 contract.
		"CODRIVER_LAUNCHER_TOOLS": "1",
	})
	runErr := cmd.Run()
	if file != nil {
		_ = file.Close()
	}
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			return ee.ExitCode(), runErr
		}
		return -1, runErr
	}
	return 0, nil
}

func (l *DefaultLauncher) ensureVoice(ctx context.Context) (string, string) {
	dl := Downloader{}
	if l.cfg.Downloader != nil {
		dl = *l.cfg.Downloader
	}
	if dl.Client == nil {
		dl.Client = l.cfg.HTTPClient
	}
	return EnsureVoice(ctx, filepath.Join(l.cfg.Home, "voice"), dl)
}

func (l *DefaultLauncher) handoff(ctx context.Context) (int, error) {
	return Handoff(ctx, HandoffDeps{
		Sleep:      l.cfg.Sleep,
		CloseSetup: l.closeSetup,
		SpawnServer: func(ctx context.Context) (<-chan string, <-chan int, error) {
			if l.cfg.SpawnServer == nil {
				return l.spawnServerViaSupervisor(ctx)
			}
			ready, exit, err := l.cfg.SpawnServer(ctx, l.resolveGameDocs())
			if err != nil {
				return nil, nil, err
			}
			l.stopFn = l.cfg.StopServer
			return ready, exit, nil
		},
		OnReady: func(string) { l.status.SetStep("server", StepOK, "Running", nil) },
		// -1: no handoff timeout (REQ-LAUNCH-SERVER-005 keeps waiting).
		Timeout: -1,
	})
}

var (
	launcherExecutable     = os.Executable
	launcherCommandContext = exec.CommandContext
)

func phaseLabel(script string, args []string) string {
	if script == "parser" {
		return "parse"
	}
	if len(args) > 0 {
		switch args[0] {
		case "graph", "map":
			return args[0]
		case "spritesheet":
			return "icons"
		}
	}
	return script
}

// mergeEnv returns the process environment with the given keys replaced.
func mergeEnv(pairs map[string]string) []string {
	env := os.Environ()
	out := make([]string, 0, len(env)+len(pairs))
	for _, entry := range env {
		key := entry
		if i := strings.IndexByte(entry, '='); i >= 0 {
			key = entry[:i]
		}
		if _, ok := pairs[key]; ok {
			continue
		}
		out = append(out, entry)
	}
	for k, v := range pairs {
		out = append(out, k+"="+v)
	}
	return out
}
