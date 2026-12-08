package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestClassifyPluginError(t *testing.T) {
	log := func(string, ...any) {}
	r := New(Config{Kind: KindLinux})
	status, msg, err := r.classifyPluginError(fs.ErrPermission, "/g", "/d", "/s", log)
	if status != PluginFailed || msg != "permission denied" || err == nil {
		t.Fatalf("linux permission = %q %q %v", status, msg, err)
	}
	win := New(Config{Kind: KindWindows, Exec: &recordExec{}})
	status, msg, err = win.classifyPluginError(fs.ErrPermission, "/g", "/d", "/s", log)
	if status != PluginFailed || msg != "permission denied" || err == nil {
		t.Fatalf("windows permission = %q %q %v", status, msg, err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.WriteFile(src, []byte("plugin"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("plugin"), 0o644); err != nil {
		t.Fatal(err)
	}
	okWin := New(Config{Kind: KindWindows, Exec: &recordExec{}})
	if status, _, err := okWin.classifyPluginError(fs.ErrPermission, "/g", dst, src, log); status != PluginInstalledElevated || err != nil {
		t.Fatalf("elevated = %q %v", status, err)
	}
	if !okWin.tryElevatedCopy(dst, src, log) {
		t.Fatal("elevated copy")
	}
	if status, msg, err := okWin.classifyPluginError(os.ErrExist, "/g", dst, src, log); status != PluginBlocked || msg != "game running" || err == nil {
		t.Fatalf("exists = %q %q %v", status, msg, err)
	}
	if status, msg, err := okWin.classifyPluginError(errors.New("device busy"), "/g", dst, src, log); status != PluginBlocked || msg != "game running" || err == nil {
		t.Fatalf("busy = %q %q %v", status, msg, err)
	}
	if status, msg, err := okWin.classifyPluginError(errors.New("boom"), "/g", dst, src, log); status != PluginFailed || msg != "boom" || err == nil {
		t.Fatalf("default = %q %q %v", status, msg, err)
	}
	if !PluginUpToDate(dst, src) || PluginUpToDate(filepath.Join(dir, "missing"), src) || PluginUpToDate(src, filepath.Join(dir, "missing")) {
		t.Fatal("PluginUpToDate")
	}
	if sum, err := FileSHA256(src); err != nil || len(sum) != 64 {
		t.Fatalf("FileSHA256 = %q %v", sum, err)
	}
}

func TestGameDiscoveryBranches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Config{Kind: KindLinux})
	if r.IsAtsDir("") || r.IsAtsDir(dir) {
		t.Fatal("linux dir without bin")
	}
	if err := os.MkdirAll(filepath.Join(dir, "bin", "linux_x64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !r.IsAtsDir(dir) {
		t.Fatal("linux ats dir not detected")
	}
	var logged bool
	if got, ok := r.FindGameDir(dir, nil, func(string, ...any) { logged = true }); !ok || got != dir || logged {
		t.Fatalf("saved dir = %q %v logged=%v", got, ok, logged)
	}
	if got, ok := r.FindGameDir("", func() (string, bool) { return dir, true }, nil); !ok || got != dir {
		t.Fatalf("steam lookup = %q %v", got, ok)
	}
	if _, ok := r.FindGameDir("", func() (string, bool) { return "/missing", true }, func(string, ...any) { logged = true }); ok || !logged {
		t.Fatal("missing game should log")
	}
	if got := r.SteamGameDirGuesses(); got == nil {
		t.Fatal("linux guesses nil for runtime with no steam roots")
	}
	if got := New(Config{Kind: KindUnknown}).SteamGameDirGuesses(); got != nil {
		t.Fatal("unknown guesses")
	}
	if got := New(Config{Kind: KindWindows}).SteamGameDirGuesses(); len(got) != 2 {
		t.Fatalf("windows guesses = %v", got)
	}
	if New(Config{Kind: KindUnknown}).GameRunning() {
		t.Fatal("unknown game running")
	}
	if !New(Config{Kind: KindLinux, Exec: &recordExec{out: "123\n"}}).GameRunning() {
		t.Fatal("linux game running")
	}
	if New(Config{Kind: KindLinux, Exec: &recordExec{out: ""}}).GameRunning() {
		t.Fatal("linux game not running")
	}
	if !New(Config{Kind: KindWindows, Exec: &recordExec{out: "amtrucks.exe"}}).GameRunning() {
		t.Fatal("windows game running")
	}
	if New(Config{Kind: KindWindows, Exec: &recordExec{out: "other.exe"}}).GameRunning() {
		t.Fatal("windows game not running")
	}
}
