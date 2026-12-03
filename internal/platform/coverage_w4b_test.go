package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func unknownRT(t *testing.T) *Runtime {
	t.Helper()
	return New(Config{Kind: KindUnknown, Home: t.TempDir(), TempDir: t.TempDir(), ProgramDir: t.TempDir(), Exec: &covExec{}})
}

func TestPlatformMatrixUnknownBranches(t *testing.T) {
	r := unknownRT(t)
	game := t.TempDir()
	if err := os.WriteFile(filepath.Join(game, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r.IsAtsDir(game) {
		t.Fatal("unknown IsAtsDir must be false")
	}
	if r.SteamGameDirGuesses() != nil {
		t.Fatal("unknown guesses")
	}
	if r.GameRunning() {
		t.Fatal("unknown running")
	}
	if err := r.OpenBrowser("x"); err == nil {
		t.Fatal("unknown browser")
	}
	if err := r.OpenFolder("/x"); err == nil {
		t.Fatal("unknown folder")
	}
	if _, err := r.OpenBrowserPlan("x"); err == nil {
		t.Fatal("unknown browser plan")
	}
	if _, err := r.OpenFolderPlan("/x"); err == nil {
		t.Fatal("unknown folder plan")
	}
	if _, err := r.DocumentsDir(); err == nil {
		t.Fatal("unknown documents")
	}
	if _, err := r.DefaultGameDocs(); err == nil {
		t.Fatal("unknown game docs")
	}
	if r.Capabilities().UnsupportedReason == "" {
		t.Fatal("unknown capabilities reason")
	}
	if _, err := r.PluginInstallDir("/g"); err == nil {
		t.Fatal("unknown plugin dir")
	}
	if _, err := r.PluginInstallPath("/g"); err == nil {
		t.Fatal("unknown plugin path")
	}
	if _, _, err := r.InstallPlugin("/g", "/src", nil); err == nil {
		t.Fatal("unknown install")
	}
}

func TestXDGUserDirBranches(t *testing.T) {
	home := t.TempDir()
	r := New(Config{Kind: KindLinux, Home: home, TempDir: t.TempDir(), Exec: &covExec{}})
	if got := r.xdgUserDir("XDG_DOCUMENTS_DIR"); got != "" {
		t.Fatalf("missing file: %q", got)
	}
	cfg := filepath.Join(home, ".config", "user-dirs.dirs")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# comment\nOTHER_DIR=\"/x\"\nXDG_DOCUMENTS_DIR=\"$HOME/Docs\"\n"
	if err := os.WriteFile(cfg, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := r.xdgUserDir("XDG_DOCUMENTS_DIR"); got != filepath.Join(home, "Docs") {
		t.Fatalf("xdg: %q", got)
	}
	if got := r.xdgUserDir("XDG_MUSIC_DIR"); got != "" {
		t.Fatalf("missing key: %q", got)
	}
}

func TestSteamVDfAndLibraryBranches(t *testing.T) {
	text := "\"path\" \"/tmp/a\"\n\"path\" \"/tmp/a\"\n\"path\" \"\"\n\"path\" \"/tmp/b\"\n"
	got := ParseLibraryFoldersVDF(text)
	if len(got) != 2 || got[0] != "/tmp/a" || got[1] != "/tmp/b" {
		t.Fatalf("vdf: %v", got)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Config{Kind: KindLinux, Home: t.TempDir(), TempDir: t.TempDir(), Exec: &covExec{}})
	if roots := r.SteamLibraryFolders(root); len(roots) != 3 {
		t.Fatalf("steam libraries: %v", roots)
	}
	// Found / not-found via a real ATS layout.
	lib := t.TempDir()
	gameDir := filepath.Join(lib, "steamapps", "common", "American Truck Simulator")
	if err := os.MkdirAll(filepath.Join(gameDir, "bin", "linux_x64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gameDir, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	vdf := "\"path\" \"" + lib + "\"\n"
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0o644); err != nil {
		t.Fatal(err)
	}
	if dir, ok := r.FindGameDirFromSteam(root); !ok || dir != gameDir {
		t.Fatalf("find steam: %q %v", dir, ok)
	}
	emptyRoot := t.TempDir()
	if _, ok := r.FindGameDirFromSteam(emptyRoot); ok {
		t.Fatal("find steam empty")
	}
}

func TestSteamLinuxBranches(t *testing.T) {
	home := t.TempDir()
	// Two Steam roots point at the same library to exercise the seen-dedup branch.
	lib := t.TempDir()
	gameDir := filepath.Join(lib, "steamapps", "common", "American Truck Simulator")
	if err := os.MkdirAll(filepath.Join(gameDir, "bin", "linux_x64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gameDir, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	vdf := "\"path\" \"" + lib + "\"\n"
	for _, root := range []string{filepath.Join(home, ".local", "share", "Steam"), filepath.Join(home, ".steam", "steam")} {
		if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := New(Config{Kind: KindLinux, Home: home, TempDir: t.TempDir(), Exec: &covExec{}})
	if libs := r.SteamLibraryFoldersLinux(); len(libs) != 1 {
		t.Fatalf("linux libraries dedup: %v", libs)
	}
	if dir, ok := r.FindGameDirLinux(gameDir, nil); !ok || dir != gameDir {
		t.Fatalf("linux saved: %q %v", dir, ok)
	}
	if dir, ok := r.FindGameDirLinux("", nil); !ok || dir != gameDir {
		t.Fatalf("linux steam: %q %v", dir, ok)
	}
	var logged bool
	rEmpty := New(Config{Kind: KindLinux, Home: t.TempDir(), TempDir: t.TempDir(), Exec: &covExec{}})
	if _, ok := rEmpty.FindGameDirLinux("", func(string, ...any) { logged = true }); ok || !logged {
		t.Fatal("linux not found log")
	}
}

func TestPlatformSmallBranches(t *testing.T) {
	mac := New(Config{Kind: KindDarwin, Home: "/home/u", TempDir: t.TempDir(), Exec: &covExec{}})
	if dir, err := mac.UserDataDir(); err != nil || !strings.Contains(dir, "Library/Application Support/ATS Co-Driver") {
		t.Fatalf("darwin data: %q %v", dir, err)
	}
	if dir, err := mac.DefaultGameDocs(); err != nil || !strings.Contains(dir, "American Truck Simulator") {
		t.Fatalf("darwin game docs: %q %v", dir, err)
	}
	if argv, err := mac.OpenBrowserPlan("u"); err != nil || len(argv) == 0 {
		t.Fatalf("mac browser plan: %v %v", argv, err)
	}
	if argv, err := mac.OpenFolderPlan("/d"); err != nil || len(argv) == 0 {
		t.Fatalf("mac folder plan: %v %v", argv, err)
	}
	win := New(Config{Kind: KindWindows, Home: "/home/u", Exec: &covExec{}})
	if c := win.Capabilities(); c.ArtifactExtension != ".dll" || c.SystemVoice != "windows-powershell" {
		t.Fatalf("win caps: %+v", c)
	}
	if PiperLengthScale(0) != 1 || len(PiperArgs("/m", "/o", 1)) == 0 {
		t.Fatal("piper helpers")
	}
	if len(AfplayArgs(50, "/a.wav")) == 0 || len(PowerShellArgs()) == 0 {
		t.Fatal("voice helpers")
	}
	if js := WinSpeakJSON("hi", false, 0, 50, "David"); !strings.Contains(js, "voice") {
		t.Fatalf("win speak voice: %s", js)
	}
}

func TestPlatformFinalBranches(t *testing.T) {
	win := New(Config{Kind: KindWindows, Home: "/h", Exec: &covExec{}})
	if argv, err := win.OpenFolderPlan("C:/x"); err != nil || len(argv) == 0 {
		t.Fatalf("win folder plan: %v %v", argv, err)
	}
	// Linux guess path: no vdf, but a default Steam root contains the game.
	home := t.TempDir()
	guess := filepath.Join(home, ".local", "share", "Steam", "steamapps", "common", "American Truck Simulator")
	if err := os.MkdirAll(filepath.Join(guess, "bin", "linux_x64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(guess, "base_map.scs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := New(Config{Kind: KindLinux, Home: home, TempDir: t.TempDir(), Exec: &covExec{}})
	if dir, ok := r.FindGameDirLinux("", nil); !ok || dir != guess {
		t.Fatalf("linux guess: %q %v", dir, ok)
	}
}

func TestPiperExeOverride(t *testing.T) {
	r := New(Config{Kind: KindDarwin, Env: map[string]string{"CODRIVER_PIPER_EXE": "/custom/piper"}})
	if got := r.PiperExePath("/p"); got != "/custom/piper" {
		t.Fatalf("piper override: %q", got)
	}
}
