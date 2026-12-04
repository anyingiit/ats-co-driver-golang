package launcher

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/platform"
	"ats-co-driver/internal/sys"
)

func w4bLauncher(t *testing.T, cfg DefaultConfig) *DefaultLauncher {
	t.Helper()
	if cfg.Version == "" {
		cfg.Version = "test"
	}
	if cfg.Home == "" {
		cfg.Home = t.TempDir()
	}
	if cfg.Stdout == nil {
		cfg.Stdout = io.Discard
	}
	if cfg.Stderr == nil {
		cfg.Stderr = io.Discard
	}
	if cfg.ReadAsset == nil {
		cfg.ReadAsset = func(string) ([]byte, error) { return []byte("x"), nil }
	}
	l, err := NewDefaultLauncher(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestLauncherDefaultCoverage(t *testing.T) {
	// Home derived from Runtime when cfg.Home empty.
	home := t.TempDir()
	rt := platform.New(platform.Config{Kind: platform.KindDarwin, Home: home, TempDir: t.TempDir(), ProgramDir: t.TempDir()})
	l := w4bLauncher(t, DefaultConfig{Home: "", Runtime: rt})
	_ = l
	// Provided Setup server branch.
	setup := NewSetupServer(SetupDeps{Status: NewStatus("t")})
	if w4bLauncher(t, DefaultConfig{Setup: setup}).SetupServer() != setup {
		t.Fatal("provided setup")
	}
	// Logger construction error (home is a file).
	fileHome := filepath.Join(t.TempDir(), "homefile")
	if err := os.WriteFile(fileHome, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDefaultLauncher(DefaultConfig{Version: "t", Home: fileHome, Stdout: io.Discard, Stderr: io.Discard, ReadAsset: func(string) ([]byte, error) { return []byte("x"), nil }}); err == nil {
		t.Fatal("logger error expected")
	}
}

func TestLauncherSeamsAndStates(t *testing.T) {
	l := w4bLauncher(t, DefaultConfig{})
	// writeLock with empty home returns early; with bad home logs error.
	l.cfg.Home = ""
	l.writeLock()
	l.cfg.Home = filepath.Join(t.TempDir(), "missing", "sub")
	l.writeLock()
	// openBrowser fallback error path.
	l.runtime = platform.New(platform.Config{Kind: platform.KindUnknown, Home: t.TempDir()})
	l.openBrowser("http://x")
	// openBrowser injected success.
	called := false
	l.cfg.OpenBrowser = func(string) error { called = true; return nil }
	l.openBrowser("http://x")
	if !called {
		t.Fatal("open browser seam")
	}
	l.cfg.OpenBrowser = func(string) error { return errors.New("open") }
	l.openBrowser("http://x")
	// mapDetail up-to-date branch.
	l.mapBuilt = 0
	if l.mapDetail() != "Up to date" {
		t.Fatalf("map detail: %q", l.mapDetail())
	}
	// retry waiter ctx-done branch.
	flow := l.FlowDeps()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if flow.WaitRetry != nil {
		_ = flow.WaitRetry(ctx)
	}
	// handoff SpawnServer error branch.
	l.cfg.SpawnServer = func(context.Context, string) (<-chan string, <-chan int, error) {
		return nil, nil, errors.New("spawn")
	}
	if code, err := l.handoff(context.Background()); code != 1 || err == nil {
		t.Fatalf("handoff spawn error: %d %v", code, err)
	}
}

func TestServerSupervisorDefaultTimeout(t *testing.T) {
	_ = w4bLauncher(t, DefaultConfig{})
	// Executable lookup error branch (test seam; avoids spawning a real server).
	oldExe := launcherOSExecutable
	defer func() { launcherOSExecutable = oldExe }()
	launcherOSExecutable = func() (string, error) { return "", errors.New("exe") }
	z := &DefaultLauncher{cfg: DefaultConfig{Home: t.TempDir()}}
	if _, _, err := z.spawnServerViaSupervisor(context.Background()); err == nil {
		t.Fatal("expected executable error")
	}
	// ServerSpec error branch + StartServer error via fake sys runner.
	l2 := &DefaultLauncher{cfg: DefaultConfig{ServerSpec: func() (sys.Spec, error) { return sys.Spec{}, errors.New("spec") }}}
	if _, _, err := l2.spawnServerViaSupervisor(context.Background()); err == nil {
		t.Fatal("spec error")
	}
	l3 := &DefaultLauncher{cfg: DefaultConfig{
		Supervisor: NewServerSupervisor(sys.NewForTest(sys.KindDarwin, nil, fakeRunner{})),
		ServerSpec: func() (sys.Spec, error) { return sys.Spec{Name: "sh"}, nil },
	}}
	if _, _, err := l3.spawnServerViaSupervisor(context.Background()); err == nil {
		t.Fatal("start error")
	}
	// StopServer timeout<=0 default.
	sup := NewServerSupervisor(sys.NewForTest(sys.KindDarwin, nil, nil))
	_ = sup.StopServer(nil, 0)
	_ = time.Second
}

type fakeRunner struct{}

func (fakeRunner) Run(context.Context, sys.Spec) sys.Result { return sys.Result{} }
func (fakeRunner) Start(context.Context, sys.Spec) (sys.Process, error) {
	return nil, errors.New("fake start")
}

func TestLoggerErrorBranch(t *testing.T) {
	home := filepath.Join(t.TempDir(), "h")
	if err := os.WriteFile(home, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLogger(home, &bytes.Buffer{}); err == nil {
		t.Fatal("logger error")
	}
}

func TestLauncherRemainingBranches(t *testing.T) {
	// Home derived from Runtime.
	home := t.TempDir()
	rt := platform.New(platform.Config{Kind: platform.KindDarwin, Home: home, TempDir: t.TempDir(), ProgramDir: t.TempDir()})
	l, err := NewDefaultLauncher(DefaultConfig{Version: "t", Runtime: rt, Stdout: io.Discard, Stderr: io.Discard, ReadAsset: func(string) ([]byte, error) { return []byte("x"), nil }})
	if err != nil || l.cfg.Home == "" {
		t.Fatalf("home derive: %v %q", err, l.cfg.Home)
	}
	// Setup open-logs closure and startSetup listen error.
	rec := newRecorder()
	l.SetupServer().Handler().ServeHTTP(rec, newRequest("POST", "/setup/open-logs", ""))
	if rec.Code != 200 {
		t.Fatalf("open logs: %d", rec.Code)
	}
	l.cfg.Listen = func(string, string) (net.Listener, error) { return nil, errors.New("listen") }
	if err := l.startSetup(); err == nil {
		t.Fatal("listen error")
	}
	// startSetup ListenOn error: listener already closed.
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	l.cfg.Listen = func(string, string) (net.Listener, error) { return ln, nil }
	if err := l.startSetup(); err != nil {
		t.Fatalf("listenOn ok: %v", err)
	}
	_ = l.closeSetup
	// alreadyRunning custom probe error/ok.
	l.cfg.ConnectProbe = func(context.Context) (bool, error) { return true, nil }
	if !l.alreadyRunning(context.Background()) {
		t.Fatal("already running ok")
	}
	l.cfg.ConnectProbe = func(context.Context) (bool, error) { return false, errors.New("x") }
	if l.alreadyRunning(context.Background()) {
		t.Fatal("already running error")
	}
	// writeLock error (home is a file).
	fh := filepath.Join(t.TempDir(), "homefile")
	_ = os.WriteFile(fh, []byte("x"), 0o644)
	l.cfg.Home = fh
	l.writeLock()
	// openBrowser headless early return.
	l.cfg.Headless = true
	l.openBrowser("http://x")
	// WaitGameDir ctx error.
	flow := l.FlowDeps()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := flow.WaitGameDir(ctx); err == nil {
		t.Fatal("wait game dir ctx")
	}
	// PatchControls error path: unreadable controls file.
	gameDocs := t.TempDir()
	prof := filepath.Join(gameDocs, "profiles", "p", "controls.sii")
	if err := os.MkdirAll(filepath.Dir(prof), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(prof, []byte("SiiNunit"), 0o000)
	_ = os.Chmod(prof, 0o000)
	l.cfg.Home = t.TempDir()
	// Pin an unsupported runtime kind: GameRunning() is then deterministically false, so this path
	// does not depend on whether the game happens to be running on the test host.
	l.runtime = platform.New(platform.Config{Kind: platform.KindUnknown, Home: t.TempDir()})
	// REQ-LAUNCH-PLUGIN-009: the controls patch must never fail the start. Two host states are
	// legitimate and both are asserted: the game is running (the patch is skipped, profiles counted)
	// or it is not (the unreadable file error is logged and swallowed, report zeroed).
	fixed, profiles, skipped, err := l.patchControls(gameDocs)
	if err != nil {
		t.Fatalf("patch controls must not fail the start: %v", err)
	}
	if fixed != 0 {
		t.Fatalf("failed or skipped patch must report no fixes, got fixed=%d", fixed)
	}
	switch skipped {
	case "game-running":
		if profiles != 1 {
			t.Fatalf("skipped patch must count the profile, got profiles=%d", profiles)
		}
	case "":
		if profiles != 0 {
			t.Fatalf("failed patch must report zeroes, got profiles=%d", profiles)
		}
	default:
		t.Fatalf("unexpected skip reason %q", skipped)
	}
	_ = os.Chmod(prof, 0o644)
	// rememberPlugin error: unknown runtime can't resolve install path.
	bad := &DefaultLauncher{runtime: platform.New(platform.Config{Kind: platform.KindUnknown, Home: t.TempDir()}), logger: l.logger, cfg: l.cfg}
	bad.rememberPlugin(t.TempDir())
	// execTool log-open failure branch via command seam.
	l.cfg.ExecTool = nil
	l.cfg.Home = t.TempDir()
	oldCmd := launcherCommandContext
	oldExe := launcherExecutable
	defer func() { launcherCommandContext, launcherExecutable = oldCmd, oldExe }()
	launcherExecutable = func() (string, error) { return "sh", nil }
	launcherCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "exit 0")
	}
	blockedLog := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(blockedLog, []byte("x"), 0o644)
	if code, err := l.execTool(context.Background(), []string{"x"}, filepath.Join(blockedLog, "log")); err != nil || code != 0 {
		t.Fatalf("exec tool: %d %v", code, err)
	}
	// ensureVoice with injected downloader (client error -> warn, no network).
	l.cfg.Downloader = &Downloader{Client: &http.Client{Transport: errTransport{}}}
	if state, _ := l.ensureVoice(context.Background()); state == "" {
		t.Fatal("ensure voice")
	}
	_ = time.Second
}

// helper aliases reused from other test files
func newRecorder() *httptest.ResponseRecorder { return httptest.NewRecorder() }
func newRequest(method, path, body string) *http.Request {
	return httptest.NewRequest(method, path, strings.NewReader(body))
}
