package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type recordExec struct {
	calls [][]string
	out   string
	code  int
	err   error
}

func (e *recordExec) Run(name string, args ...string) (string, int, error) {
	e.calls = append(e.calls, append([]string{name}, args...))
	return e.out, e.code, e.err
}

func TestKindAndUnsupportedPolicy(t *testing.T) {
	for goos, want := range map[string]Kind{"darwin": KindDarwin, "windows": KindWindows, "linux": KindLinux, "freebsd": KindUnknown} {
		if got := KindFromGOOS(goos); got != want {
			t.Errorf("KindFromGOOS(%q) = %q", goos, got)
		}
	}
	r := New(Config{Kind: KindUnknown, Home: "/home/x"})
	if r.Supported() || r.IsMac() || r.IsWindows() {
		t.Fatal("unknown platform supported")
	}
	if err := r.EnsureSupported("cap"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("EnsureSupported = %v", err)
	}
	if err := r.WithUnsupportedPolicy(PolicyLegacyWindowsFallback).EnsureSupported("cap"); err != nil {
		t.Fatal(err)
	}
	u := New(Config{Kind: KindUnknown, Home: "/home/x"})
	if _, err := u.UserDataDir(); err == nil {
		t.Fatal("unknown user data dir accepted")
	}
	if _, err := u.DocumentsDir(); err == nil {
		t.Fatal("unknown documents dir accepted")
	}
	if _, err := u.DefaultGameDocs(); err == nil {
		t.Fatal("unknown game docs accepted")
	}
	if err := u.OpenBrowser("http://x"); err == nil {
		t.Fatal("unknown browser accepted")
	}
	if err := u.OpenFolder("/x"); err == nil {
		t.Fatal("unknown folder accepted")
	}
	if _, err := u.OpenBrowserPlan("http://x"); err == nil {
		t.Fatal("unknown browser plan accepted")
	}
	if _, err := u.OpenFolderPlan("/x"); err == nil {
		t.Fatal("unknown folder plan accepted")
	}
	if got := fmtUnsupported("cap", KindUnknown).Error(); got != "platform: cap unsupported on unknown" {
		t.Fatalf("fmtUnsupported = %q", got)
	}
	if got := (&unsupportedError{capability: "x", kind: KindLinux}).Error(); !strings.Contains(got, "linux") {
		t.Fatalf("unsupportedError = %q", got)
	}
}

func TestRuntimePathsAndProgramDir(t *testing.T) {
	r := New(Config{Kind: KindLinux, Home: "/home/u", TempDir: "/tmp/x", ProgramDir: "/opt/app", Env: map[string]string{"CODRIVER_HOME": "/custom"}})
	if r.TempDir() != "/tmp/x" || r.ProgramDir() != "/opt/app" || r.HomeDir() != "/home/u" {
		t.Fatalf("runtime paths = %q %q %q", r.TempDir(), r.ProgramDir(), r.HomeDir())
	}
	if dir, err := r.UserDataDir(); err != nil || dir != "/custom" {
		t.Fatalf("UserDataDir = %q %v", dir, err)
	}
	old := osExecutable
	t.Cleanup(func() { osExecutable = old })
	osExecutable = func() (string, error) { return "/bin/ats", nil }
	if got := New(Config{Kind: KindLinux}).ProgramDir(); got != "/bin" {
		t.Fatalf("ProgramDir fallback = %q", got)
	}
	osExecutable = func() (string, error) { return "", errors.New("boom") }
	if got := New(Config{Kind: KindLinux}).ProgramDir(); got != "." {
		t.Fatalf("ProgramDir error fallback = %q", got)
	}
}

func TestSteamDiscovery(t *testing.T) {
	root := t.TempDir()
	other := filepath.Join(root, "lib2")
	game := filepath.Join(other, "steamapps", "common", "American Truck Simulator")
	if err := os.MkdirAll(filepath.Join(game, "bin", "linux_x64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(game, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	vdf := "\"libraryfolders\"\n{\n  \"1\"\n  {\n    \"path\"    \"" + strings.ReplaceAll(other, "\\", "\\\\") + "\"\n  }\n}\n"
	if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Config{Kind: KindLinux})
	roots := r.SteamLibraryFolders(root)
	if len(roots) != 2 || roots[0] != root {
		t.Fatalf("roots = %v", roots)
	}
	if got, ok := r.FindGameDirFromSteam(root); !ok || got != game {
		t.Fatalf("FindGameDirFromSteam = %q %v", got, ok)
	}
	if _, ok := r.FindGameDirFromSteam(t.TempDir()); ok {
		t.Fatal("empty steam found game")
	}
	if got := r.SteamLibraryFolders(filepath.Join(root, "missing")); len(got) != 1 {
		t.Fatalf("missing steam roots = %v", got)
	}
}

func TestOpenPlansAndExec(t *testing.T) {
	cases := []struct {
		kind Kind
		url  []string
		dir  []string
	}{
		{KindDarwin, []string{"open", "http://x"}, []string{"open", "/d"}},
		{KindWindows, []string{"cmd.exe", "/c", "start", "", "http://x"}, []string{"explorer.exe", "/d"}},
		{KindLinux, []string{"xdg-open", "http://x"}, []string{"xdg-open", "/d"}},
	}
	for _, tc := range cases {
		r := New(Config{Kind: tc.kind})
		if got, err := r.OpenBrowserPlan("http://x"); err != nil || strings.Join(got, " ") != strings.Join(tc.url, " ") {
			t.Errorf("%s browser plan = %v %v", tc.kind, got, err)
		}
		if got, err := r.OpenFolderPlan("/d"); err != nil || strings.Join(got, " ") != strings.Join(tc.dir, " ") {
			t.Errorf("%s folder plan = %v %v", tc.kind, got, err)
		}
	}
	ex := &recordExec{}
	r := New(Config{Kind: KindLinux, Exec: ex})
	if err := r.OpenBrowser("http://x"); err != nil || len(ex.calls) != 1 || ex.calls[0][0] != "xdg-open" {
		t.Fatalf("OpenBrowser = %v %v", ex.calls, err)
	}
	if err := r.OpenFolder("/d"); err != nil || ex.calls[len(ex.calls)-1][0] != "explorer.exe" {
		t.Fatalf("OpenFolder = %v %v", ex.calls, err)
	}
	if got, err := New(Config{Kind: KindLinux, Env: map[string]string{"CODRIVER_NO_BROWSER": "1"}}).OpenBrowserPlan("http://x"); err != nil || got != nil {
		t.Fatalf("suppressed browser = %v %v", got, err)
	}
	if err := New(Config{Kind: KindLinux, Env: map[string]string{"CODRIVER_NO_BROWSER": "1"}}).OpenBrowser("http://x"); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := New(Config{Kind: KindLinux, Exec: &recordExec{err: boom}}).OpenBrowser("http://x"); !errors.Is(err, boom) {
		t.Fatalf("browser exec error = %v", err)
	}
	if err := New(Config{Kind: KindLinux, Exec: &recordExec{err: boom}}).OpenFolder("/d"); !errors.Is(err, boom) {
		t.Fatalf("folder exec error = %v", err)
	}
	if got := New(Config{Kind: KindWindows}).PiperExePath("/p"); got != filepath.Join("/p", "piper", "piper.exe") {
		t.Fatalf("piper path = %q", got)
	}
	if got := New(Config{Kind: KindWindows, Env: map[string]string{"CODRIVER_PIPER_EXE": "/x"}}).PiperExePath("/p"); got != "/x" {
		t.Fatalf("piper override = %q", got)
	}
}
