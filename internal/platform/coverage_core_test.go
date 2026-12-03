package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type covExec struct {
	fn    func(name string, args ...string) (string, int, error)
	calls []string
}

func (e *covExec) Run(name string, args ...string) (string, int, error) {
	e.calls = append(e.calls, name)
	if e.fn != nil {
		return e.fn(name, args...)
	}
	return "", 0, nil
}

func covRT(kind Kind, env map[string]string, ex Exec) *Runtime {
	return New(Config{Kind: kind, Home: "/home/u", Env: env, Exec: ex, TempDir: "/tmp/ct", ProgramDir: "/prog"})
}

func covWrite(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCovKindRuntime(t *testing.T) {
	if KindFromGOOS("darwin") != KindDarwin || KindFromGOOS("windows") != KindWindows || KindFromGOOS("linux") != KindLinux || KindFromGOOS("freebsd") != KindUnknown {
		t.Fatal("mapping")
	}
	if NativeKind() == KindUnknown {
		t.Fatal("native")
	}
	ex := &covExec{}
	r := covRT(KindDarwin, map[string]string{"A": "1"}, ex)
	if r.Kind() != KindDarwin || !r.IsMac() || r.IsWindows() || !r.Supported() || r.HomeDir() != "/home/u" || r.TempDir() != "/tmp/ct" || r.Exec() != ex || r.ProgramDir() != "/prog" {
		t.Fatal("runtime accessors")
	}
	if r.Getenv("A") != "1" {
		t.Fatal("getenv injected")
	}
	_ = os.Setenv("COV_PLATFORM_ENV", "x")
	defer os.Unsetenv("COV_PLATFORM_ENV")
	if r.Getenv("COV_PLATFORM_ENV") != "x" {
		t.Fatal("getenv process")
	}
	if New(Config{Kind: KindDarwin, Home: "/h"}).ProgramDir() == "" {
		t.Fatal("program fallback")
	}
	if !covRT(KindWindows, nil, ex).IsWindows() || covRT(KindWindows, nil, ex).IsMac() {
		t.Fatal("windows flags")
	}
	l := covRT(KindLinux, nil, ex)
	if !l.Supported() || l.Capabilities().ArtifactExtension != ".so" || l.Capabilities().PluginFinalize != "chmod-0755" {
		t.Fatal("linux caps")
	}
	if covRT(KindUnknown, nil, ex).WithUnsupportedPolicy(PolicyLegacyWindowsFallback).EnsureSupported("x") != nil {
		t.Fatal("fallback")
	}
	if !errors.Is(covRT(KindUnknown, nil, ex).EnsureSupported("x"), ErrUnsupported) {
		t.Fatal("unsupported")
	}
	if err := fmtUnsupported("y", KindLinux); err == nil || !strings.Contains(err.Error(), "y") {
		t.Fatalf("fmtUnsupported: %v", err)
	}
	if covRT(KindWindows, nil, ex).PluginListNewline() != "\r\n" || covRT(KindDarwin, nil, ex).PluginListNewline() != "\n" {
		t.Fatal("newlines")
	}
	if covRT(KindDarwin, nil, ex).Capabilities().ArtifactExtension != ".dylib" {
		t.Fatal("caps darwin")
	}
}

func TestCovPaths(t *testing.T) {
	if dir, err := covRT(KindDarwin, map[string]string{"CODRIVER_HOME": "/o"}, &covExec{}).UserDataDir(); err != nil || dir != "/o" {
		t.Fatalf("override: %q %v", dir, err)
	}
	if dir, err := covRT(KindLinux, nil, &covExec{}).UserDataDir(); err != nil || !strings.HasSuffix(dir, "ATS Co-Driver") {
		t.Fatal("linux data")
	}
	if dir, err := covRT(KindLinux, nil, &covExec{}).DocumentsDir(); err != nil || !strings.HasSuffix(dir, "Documents") {
		t.Fatal("linux docs")
	}
	if dir, err := covRT(KindLinux, nil, &covExec{}).DefaultGameDocs(); err != nil || !strings.HasSuffix(dir, "American Truck Simulator") {
		t.Fatal("linux gamedocs")
	}
	if dir, err := covRT(KindDarwin, nil, &covExec{}).DocumentsDir(); err != nil || dir != "/home/u/Documents" {
		t.Fatalf("darwin docs: %q %v", dir, err)
	}
	reg := &covExec{fn: func(string, ...string) (string, int, error) {
		return "x Personal REG_EXPAND_SZ %USERPROFILE%\\Documents", 0, nil
	}}
	if dir, err := covRT(KindWindows, map[string]string{"USERPROFILE": "C:\\U"}, reg).DocumentsDir(); err != nil || dir != "C:\\U\\Documents" {
		t.Fatalf("win reg: %q %v", dir, err)
	}
	fail := &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("reg") }}
	if dir, err := covRT(KindWindows, nil, fail).DocumentsDir(); err != nil || !strings.HasSuffix(dir, "Documents") {
		t.Fatalf("win fallback: %q %v", dir, err)
	}
	if dir, err := covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) {
		return "Personal REG_SZ C:\\Docs", 0, nil
	}}).DocumentsDir(); err != nil || dir != "C:\\Docs" {
		t.Fatalf("win REG_SZ: %q %v", dir, err)
	}
	if dir, err := covRT(KindWindows, map[string]string{"LOCALAPPDATA": "L"}, &covExec{}).UserDataDir(); err != nil || !strings.HasPrefix(dir, "L") {
		t.Fatalf("win localappdata: %q %v", dir, err)
	}
	if _, err := covRT(KindWindows, nil, &covExec{}).DefaultGameDocs(); err != nil {
		t.Fatal(err)
	}
}

func TestCovGame(t *testing.T) {
	mac := covRT(KindDarwin, nil, &covExec{})
	win := covRT(KindWindows, nil, &covExec{})
	linux := covRT(KindLinux, nil, &covExec{})
	if mac.IsAtsDir("") || mac.IsAtsDir(t.TempDir()) {
		t.Fatal("missing game")
	}
	d0 := t.TempDir()
	_ = os.MkdirAll(filepath.Join(d0, "base_map.scs"), 0o755)
	if mac.IsAtsDir(d0) {
		t.Fatal("dir scs")
	}
	d1 := t.TempDir()
	covWrite(t, filepath.Join(d1, "base_map.scs"), "x")
	if mac.IsAtsDir(d1) || win.IsAtsDir(d1) || linux.IsAtsDir(d1) {
		t.Fatal("bin missing")
	}
	if len(mac.SteamGameDirGuesses()) == 0 || len(win.SteamGameDirGuesses()) == 0 || len(linux.SteamGameDirGuesses()) == 0 {
		t.Fatal("guesses")
	}
	good := t.TempDir()
	covWrite(t, filepath.Join(good, "base_map.scs"), "x")
	covWrite(t, filepath.Join(good, "American Truck Simulator.app", "Contents", "MacOS", "amtrucks"), "x")
	winGood := t.TempDir()
	covWrite(t, filepath.Join(winGood, "base_map.scs"), "x")
	_ = os.MkdirAll(filepath.Join(winGood, "bin", "win_x64"), 0o755)
	if !win.IsAtsDir(winGood) {
		t.Fatal("win game")
	}
	if dir, ok := mac.FindGameDir(good, nil, nil); !ok || dir != good {
		t.Fatalf("find saved: %q %v", dir, ok)
	}
	if _, ok := mac.FindGameDir("", nil, nil); ok {
		t.Fatal("find none")
	}
	if dir, ok := mac.FindGameDir("", func() (string, bool) { return good, true }, nil); !ok || dir != good {
		t.Fatal("find steam")
	}
	running := covRT(KindDarwin, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "1", 0, nil }})
	if !running.GameRunning() {
		t.Fatal("pgrep")
	}
	if covRT(KindDarwin, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("x") }}).GameRunning() {
		t.Fatal("pgrep err")
	}
	if !covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "AMTRUCKS.EXE", 0, nil }}).GameRunning() {
		t.Fatal("tasklist")
	}
	if covRT(KindWindows, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("x") }}).GameRunning() {
		t.Fatal("tasklist err")
	}
	if !covRT(KindLinux, nil, &covExec{fn: func(string, ...string) (string, int, error) { return "1", 0, nil }}).GameRunning() {
		t.Fatal("linux running")
	}
}

func TestCovOpen(t *testing.T) {
	mac := covRT(KindDarwin, nil, &covExec{})
	win := covRT(KindWindows, nil, &covExec{})
	linux := covRT(KindLinux, nil, &covExec{})
	no := covRT(KindDarwin, map[string]string{"CODRIVER_NO_BROWSER": "1"}, &covExec{})
	if mac.OpenBrowser("u") != nil || win.OpenBrowser("u") != nil || no.OpenBrowser("u") != nil {
		t.Fatal("open browser")
	}
	if linux.OpenBrowser("u") != nil || linux.OpenFolder("d") != nil {
		t.Fatal("linux unsupported")
	}
	if mac.OpenFolder("d") != nil || win.OpenFolder("d") != nil {
		t.Fatal("open folder")
	}
	if argv, err := linux.OpenBrowserPlan("u"); err != nil || argv[0] != "xdg-open" {
		t.Fatal("linux browser plan")
	}
	if argv, err := no.OpenBrowserPlan("u"); err != nil || argv != nil {
		t.Fatal("no browser plan")
	}
	if argv, err := win.OpenBrowserPlan("u"); err != nil || argv[0] != "cmd.exe" {
		t.Fatalf("win browser plan: %v %v", argv, err)
	}
	if argv, err := win.OpenFolderPlan("d"); err != nil || argv[0] != "explorer.exe" {
		t.Fatalf("win folder plan: %v %v", argv, err)
	}
	if argv, err := mac.OpenFolderPlan("d"); err != nil || argv[0] != "open" {
		t.Fatalf("mac folder: %v %v", argv, err)
	}
	errExec := &covExec{fn: func(string, ...string) (string, int, error) { return "", 1, errors.New("x") }}
	if covRT(KindDarwin, nil, errExec).OpenBrowser("u") == nil {
		t.Fatal("browser exec error")
	}
	if covRT(KindDarwin, nil, errExec).OpenFolder("d") == nil {
		t.Fatal("folder exec error")
	}
	if covRT(KindWindows, nil, errExec).OpenBrowser("u") == nil {
		t.Fatal("win browser exec error")
	}
	if covRT(KindWindows, nil, errExec).OpenFolder("d") == nil {
		t.Fatal("win folder exec error")
	}
}
