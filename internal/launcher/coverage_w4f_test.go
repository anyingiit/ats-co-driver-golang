package launcher

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"ats-co-driver/internal/platform"
	"ats-co-driver/internal/sys"
)

type w4fExec struct {
	fn func(name string, args ...string) (string, int, error)
}

func (e w4fExec) Run(name string, args ...string) (string, int, error) { return e.fn(name, args...) }

type w4fProc struct{}

func (*w4fProc) PID() int                           { return 1 }
func (*w4fProc) StdoutPipe() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("")), nil }
func (*w4fProc) StderrPipe() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("")), nil }
func (*w4fProc) Start() error                       { return nil }
func (*w4fProc) Wait() error                        { return nil }
func (*w4fProc) Signal(os.Signal) error             { return nil }
func (*w4fProc) Kill() error                        { return nil }

type w4fSup struct {
	mu   sync.Mutex
	spec sys.Spec
}

func (s *w4fSup) Start(_ context.Context, spec sys.Spec) (sys.Process, error) {
	s.mu.Lock()
	s.spec = spec
	s.mu.Unlock()
	return &w4fProc{}, nil
}
func (*w4fSup) Stop(sys.Process, time.Duration) error { return nil }

func w4fLogger(t *testing.T) *Logger {
	t.Helper()
	lg, err := NewLogger(t.TempDir(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	return lg
}

func w4fRuntime(t *testing.T, kind platform.Kind, prog string) *platform.Runtime {
	return platform.New(platform.Config{Kind: kind, Home: t.TempDir(), TempDir: t.TempDir(), ProgramDir: prog})
}

func TestLauncherCoverageAlreadyRunningNetwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"urls":["http://x"],"plugin":true}`))
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	l := &DefaultLauncher{cfg: DefaultConfig{Port: port}}
	if !l.alreadyRunning(context.Background()) {
		t.Fatal("already running")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("{bad")) }))
	defer bad.Close()
	l2 := &DefaultLauncher{cfg: DefaultConfig{Port: bad.Listener.Addr().(*net.TCPAddr).Port}}
	if l2.alreadyRunning(context.Background()) {
		t.Fatal("bad shape")
	}
}

func TestLauncherCoverageListenOnError(t *testing.T) {
	setup := NewSetupServer(SetupDeps{Status: NewStatus("t")})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := setup.ListenOn(ln); err != nil {
		t.Fatal(err)
	}
	defer setup.Close()
	l := &DefaultLauncher{cfg: DefaultConfig{}, setup: setup, logger: w4fLogger(t), status: NewStatus("t"), clock: time.Now}
	ln2, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln2.Close()
	l.cfg.Listen = func(string, string) (net.Listener, error) { return ln2, nil }
	if err := l.startSetup(); err == nil {
		t.Fatal("listenOn duplicate expected error")
	}
}

func TestLauncherCoverageRememberAndExecLog(t *testing.T) {
	prog := t.TempDir()
	rt := w4fRuntime(t, platform.KindLinux, prog)
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "plugin-paths.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	gameDir := t.TempDir()
	l := &DefaultLauncher{runtime: rt, logger: w4fLogger(t), cfg: DefaultConfig{Home: home}}
	l.rememberPlugin(gameDir) // write failure branch
	// execTool log open failure (logPath is a directory).
	oldExe, oldCmd := launcherExecutable, launcherCommandContext
	defer func() { launcherExecutable, launcherCommandContext = oldExe, oldCmd }()
	launcherExecutable = func() (string, error) { return "sh", nil }
	launcherCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "exit 0")
	}
	l.logger = w4fLogger(t)
	if code, err := l.execTool(context.Background(), []string{"x"}, t.TempDir()); err != nil || code != 0 {
		t.Fatalf("execTool: %d %v", code, err)
	}
}

func TestLauncherCoverageLoggerOpenFail(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "logs", "launcher.log"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLogger(home, io.Discard); err == nil {
		t.Fatal("logger open error")
	}
}

func TestLauncherCoverageDefaultSpawnSpec(t *testing.T) {
	sup := &w4fSup{}
	home := t.TempDir()
	l := &DefaultLauncher{cfg: DefaultConfig{Home: home, Supervisor: NewServerSupervisor(sys.NewForTest(sys.KindDarwin, nil, nil))}, stdout: io.Discard, logger: w4fLogger(t), runtime: platform.New(platform.Config{Kind: platform.KindDarwin, Home: home})}
	_ = sup
	oldExe := launcherOSExecutable
	defer func() { launcherOSExecutable = oldExe }()
	launcherOSExecutable = func() (string, error) { return "/bin/echo", nil }
	z := &DefaultLauncher{cfg: DefaultConfig{Home: home, Supervisor: sup}, stdout: io.Discard, runtime: platform.New(platform.Config{Kind: platform.KindDarwin, Home: home})}
	if _, _, err := z.spawnServerViaSupervisor(context.Background()); err != nil {
		t.Fatalf("spawn spec: %v", err)
	}
	if sup.spec.Name == "" || sup.spec.Args[0] != "server" || !strings.Contains(strings.Join(sup.spec.Env, ","), "CODRIVER_HOME") {
		t.Fatalf("spec: %+v", sup.spec)
	}
	_ = l
}

func TestLauncherCoveragePluginStates(t *testing.T) {
	// Non-mac installed detail.
	prog := t.TempDir()
	_ = os.MkdirAll(filepath.Join(prog, "plugin"), 0o755)
	_ = os.WriteFile(filepath.Join(prog, "plugin", "ats_codriver.so"), []byte("p"), 0o755)
	rt := w4fRuntime(t, platform.KindLinux, prog)
	l := &DefaultLauncher{runtime: rt, logger: w4fLogger(t), cfg: DefaultConfig{Home: t.TempDir(), ProgramDir: prog, Version: "t"}}
	if _, detail := l.installPlugin(t.TempDir()); !strings.Contains(detail, "advanced SDK features") {
		t.Fatalf("non-mac detail: %q", detail)
	}
	// macOS permission failure detail.
	gameDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(gameDir, "base_map.scs"), []byte("x"), 0o644)
	macProg := t.TempDir()
	_ = os.MkdirAll(filepath.Join(macProg, "plugin"), 0o755)
	_ = os.WriteFile(filepath.Join(macProg, "plugin", "ats_codriver.dylib"), []byte("p"), 0o755)
	mac := w4fRuntime(t, platform.KindDarwin, macProg)
	dst, _ := mac.PluginInstallPath(gameDir)
	_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	_ = os.Chmod(filepath.Dir(dst), 0o555)
	lm := &DefaultLauncher{runtime: mac, logger: w4fLogger(t), cfg: DefaultConfig{Home: t.TempDir(), ProgramDir: macProg}}
	if _, detail := lm.installPlugin(gameDir); !strings.Contains(detail, "macOS blocked") {
		t.Fatalf("mac permission detail: %q", detail)
	}
	_ = os.Chmod(filepath.Dir(dst), 0o755)
	// Linux permission failure detail.
	lin := w4fRuntime(t, platform.KindLinux, prog)
	dstL, _ := lin.PluginInstallPath(gameDir)
	if dstL != "" {
		_ = os.MkdirAll(filepath.Dir(dstL), 0o755)
		_ = os.Chmod(filepath.Dir(dstL), 0o555)
		ll := &DefaultLauncher{runtime: lin, logger: w4fLogger(t), cfg: DefaultConfig{Home: t.TempDir(), ProgramDir: prog}}
		if _, detail := ll.installPlugin(gameDir); !strings.Contains(detail, "Copy") {
			t.Fatalf("linux permission detail: %q", detail)
		}
		_ = os.Chmod(filepath.Dir(dstL), 0o755)
	}
	// Windows elevated detail via fake exec performing the elevated copy.
	winProg := t.TempDir()
	_ = os.MkdirAll(filepath.Join(winProg, "plugin"), 0o755)
	_ = os.WriteFile(filepath.Join(winProg, "plugin", "ats_codriver.dll"), []byte("p"), 0o755)
	wgame := t.TempDir()
	winRT := platform.New(platform.Config{Kind: platform.KindWindows, Home: t.TempDir(), TempDir: t.TempDir(), ProgramDir: winProg})
	winDst, _ := winRT.PluginInstallPath(wgame)
	_ = os.MkdirAll(filepath.Dir(winDst), 0o755)
	_ = os.Chmod(filepath.Dir(winDst), 0o555)
	winRT = platform.New(platform.Config{Kind: platform.KindWindows, Home: t.TempDir(), TempDir: t.TempDir(), ProgramDir: winProg,
		Exec: w4fExec{fn: func(string, ...string) (string, int, error) {
			_ = os.Chmod(filepath.Dir(winDst), 0o755)
			_ = os.WriteFile(winDst, []byte("p"), 0o755)
			return "", 0, nil
		}}})
	lw := &DefaultLauncher{runtime: winRT, logger: w4fLogger(t), cfg: DefaultConfig{Home: t.TempDir(), ProgramDir: winProg}}
	if _, detail := lw.installPlugin(wgame); !strings.Contains(detail, "administrator") {
		t.Fatalf("windows elevated detail: %q", detail)
	}
}

func TestLauncherPluginBlockedBranch(t *testing.T) {
	// A missing src path containing "busy" makes platform classify the copy
	// error as PluginBlocked (game-running/busy), covering the blocked detail.
	prog := filepath.Join(t.TempDir(), "busy")
	rt := platform.New(platform.Config{Kind: platform.KindLinux, Home: t.TempDir(), TempDir: t.TempDir(), ProgramDir: prog})
	l := &DefaultLauncher{runtime: rt, logger: w4fLogger(t), cfg: DefaultConfig{Home: t.TempDir(), ProgramDir: prog}}
	state, detail := l.installPlugin(t.TempDir())
	if state != platform.PluginBlocked || !strings.Contains(detail, "game is running") {
		t.Fatalf("blocked state=%q detail=%q", state, detail)
	}
}

type blockingProc struct {
	wait   chan struct{}
	killed bool
	mu     sync.Mutex
}

func (p *blockingProc) PID() int { return 2 }
func (p *blockingProc) StdoutPipe() (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (p *blockingProc) StderrPipe() (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (p *blockingProc) Start() error           { return nil }
func (p *blockingProc) Wait() error            { <-p.wait; return nil }
func (p *blockingProc) Signal(os.Signal) error { return nil }
func (p *blockingProc) Kill() error {
	p.mu.Lock()
	p.killed = true
	p.mu.Unlock()
	close(p.wait)
	return nil
}

type blockingSup struct{ p *blockingProc }

func (s *blockingSup) Start(context.Context, sys.Spec) (sys.Process, error) { return s.p, nil }
func (s *blockingSup) Stop(sys.Process, time.Duration) error                { return nil }

func TestLauncherCoverageStopInterfaceAndKillTimeout(t *testing.T) {
	// ServerSupervisor.Stop interface method.
	sup := NewServerSupervisor(sys.NewForTest(sys.KindDarwin, nil, nil))
	_ = sup.Stop(nil, time.Second)
	// spawn stopFn force-kill branch when the child does not exit on signal.
	oldTimeout := handoffTermTimeout
	handoffTermTimeout = 30 * time.Millisecond
	defer func() { handoffTermTimeout = oldTimeout }()
	p := &blockingProc{wait: make(chan struct{})}
	bs := &blockingSup{p: p}
	home := t.TempDir()
	z := &DefaultLauncher{cfg: DefaultConfig{Home: home, Supervisor: bs, ServerSpec: func() (sys.Spec, error) {
		return sys.Spec{Name: "/bin/echo"}, nil
	}}, stdout: io.Discard, runtime: platform.New(platform.Config{Kind: platform.KindDarwin, Home: home})}
	if _, _, err := z.spawnServerViaSupervisor(context.Background()); err != nil {
		t.Fatal(err)
	}
	if z.stopFn == nil {
		t.Fatal("no stopFn")
	}
	z.stopFn()
	p.mu.Lock()
	killed := p.killed
	p.mu.Unlock()
	if !killed {
		t.Fatal("child not force-killed after timeout")
	}
}
