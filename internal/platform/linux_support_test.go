package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func q() string   { return string([]byte{34}) }
func nlf() string { return string([]byte{10}) }

func TestLinuxRuntimeSupported(t *testing.T) {
	r := New(Config{Kind: KindLinux, Home: "/home/u"})
	if !r.Supported() || r.IsMac() || r.IsWindows() {
		t.Fatal("linux must be supported and neither mac nor windows")
	}
	c := r.Capabilities()
	if !c.OpenBrowser || !c.OpenFolder || !c.GameProcessProbe || !c.SteamLocator {
		t.Fatalf("caps: %+v", c)
	}
	if c.ArtifactExtension != ".so" || c.PluginFinalize != "chmod-0755" || c.SystemVoice != "linux-piper" || c.UnsupportedReason != "" {
		t.Fatalf("linux caps: %+v", c)
	}
	if r.EnsureSupported("x") != nil {
		t.Fatal("linux must be supported")
	}
	if New(Config{Kind: Kind("freebsd")}).EnsureSupported("x") == nil {
		t.Fatal("unknown must fail")
	}
}

func TestLinuxPaths(t *testing.T) {
	r := New(Config{Kind: KindLinux, Home: "/home/u"})
	if dir, err := r.UserDataDir(); err != nil || dir != "/home/u/.local/share/ATS Co-Driver" {
		t.Fatalf("data: %q %v", dir, err)
	}
	if dir, err := r.DefaultGameDocs(); err != nil || dir != "/home/u/.local/share/American Truck Simulator" {
		t.Fatalf("gamedocs: %q %v", dir, err)
	}
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config"), 0o755)
	line := "XDG_DOCUMENTS_DIR=" + q() + "$" + "HOME/Docs" + q() + nlf()
	os.WriteFile(filepath.Join(home, ".config", "user-dirs.dirs"), []byte(line), 0o644)
	r = New(Config{Kind: KindLinux, Home: home})
	if dir, err := r.DocumentsDir(); err != nil || dir != filepath.Join(home, "Docs") {
		t.Fatalf("xdg docs: %q %v", dir, err)
	}
	r = New(Config{Kind: KindLinux, Home: "/home/u", Env: map[string]string{"XDG_DATA_HOME": "/xdg", "XDG_DOCUMENTS_DIR": "/xdgdocs"}})
	if dir, _ := r.UserDataDir(); dir != "/xdg/ATS Co-Driver" {
		t.Fatalf("xdg data %q", dir)
	}
	if dir, _ := r.DefaultGameDocs(); dir != "/xdg/American Truck Simulator" {
		t.Fatalf("xdg gamedocs %q", dir)
	}
	if dir, _ := r.DocumentsDir(); dir != "/xdgdocs" {
		t.Fatalf("xdg docs %q", dir)
	}
}

func TestLinuxGameAndSteam(t *testing.T) {
	home := t.TempDir()
	r := New(Config{Kind: KindLinux, Home: home})
	game := filepath.Join(home, "game")
	os.MkdirAll(filepath.Join(game, "bin", "linux_x64"), 0o755)
	os.WriteFile(filepath.Join(game, "base_map.scs"), []byte("x"), 0o644)
	if !r.IsAtsDir(game) {
		t.Fatal("linux game dir")
	}
	if !strings.Contains(strings.Join(r.SteamGameDirGuesses(), ","), ".steam") {
		t.Fatalf("linux guesses: %v", r.SteamGameDirGuesses())
	}
	vdf := "libraryfolders" + nlf() + "{" + nlf() + q() + "0" + q() + nlf() + "{" + nlf() + q() + "path" + q() + " " + q() + "/steam0" + q() + nlf() + "}" + nlf() + q() + "1" + q() + nlf() + "{" + nlf() + q() + "path" + q() + " " + q() + "/steam1" + q() + nlf() + "}" + nlf() + "}" + nlf()
	libs := ParseSteamLibraryFolders(vdf)
	if len(libs) != 2 || libs[0] != "/steam0" || libs[1] != "/steam1" {
		t.Fatalf("vdf: %v", libs)
	}
	libDir := filepath.Join(home, ".steam", "steam", "steamapps")
	os.MkdirAll(libDir, 0o755)
	os.WriteFile(filepath.Join(libDir, "libraryfolders.vdf"), []byte(vdf), 0o644)
	tmpRoot := t.TempDir()
	steamLib := filepath.Join(tmpRoot, "steam0", "steamapps")
	os.MkdirAll(filepath.Join(steamLib, "common", "American Truck Simulator", "bin", "linux_x64"), 0o755)
	os.WriteFile(filepath.Join(steamLib, "common", "American Truck Simulator", "base_map.scs"), []byte("x"), 0o644)
	vdf2 := "libraryfolders" + nlf() + "{" + nlf() + q() + "0" + q() + nlf() + "{" + nlf() + q() + "path" + q() + " " + q() + filepath.Join(tmpRoot, "steam0") + q() + nlf() + "}" + nlf() + "}" + nlf()
	os.WriteFile(filepath.Join(libDir, "libraryfolders.vdf"), []byte(vdf2), 0o644)
	if dir, ok := r.FindGameDirLinux("", nil); !ok || !strings.Contains(dir, "American Truck Simulator") {
		t.Fatalf("find linux: %q %v", dir, ok)
	}
	okExec := &covExec{fn: func(string, ...string) (string, int, error) { return "123", 0, nil }}
	if !New(Config{Kind: KindLinux, Home: home, Exec: okExec}).GameRunning() {
		t.Fatal("pgrep linux")
	}
}

func TestLinuxOpenPluginAndFinalize(t *testing.T) {
	r := New(Config{Kind: KindLinux, Home: "/home/u", Exec: &covExec{}})
	if err := r.OpenBrowser("https://x"); err != nil {
		t.Fatal(err)
	}
	if err := r.OpenFolder("/tmp"); err != nil {
		t.Fatal(err)
	}
	if argv, err := r.OpenBrowserPlan("https://x"); err != nil || argv[0] != "xdg-open" {
		t.Fatalf("plan %v %v", argv, err)
	}
	if argv, err := r.OpenFolderPlan("/tmp"); err != nil || argv[0] != "xdg-open" {
		t.Fatalf("folder plan %v %v", argv, err)
	}
	if r.PluginArtifactName() != "ats_codriver.so" {
		t.Fatal("artifact")
	}
	dir, err := r.PluginInstallDir("/game")
	if err != nil || !strings.Contains(dir, "American Truck Simulator/plugins") {
		t.Fatalf("install dir: %q %v", dir, err)
	}
	p, err := r.PluginInstallPath("/game")
	if err != nil || !strings.HasSuffix(p, "ats_codriver.so") {
		t.Fatalf("install path: %q %v", p, err)
	}
	dst := filepath.Join(t.TempDir(), "ats_codriver.so")
	if err := os.WriteFile(dst, []byte("so"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.FinalizePluginInstall(dst, nil); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(dst); st.Mode().Perm() != 0o755 {
		t.Fatalf("perm %v", st.Mode().Perm())
	}
	if r.PluginListNewline() != nlf() {
		t.Fatal("newline")
	}
	if !strings.HasSuffix(r.PiperExePath("/prog"), "piper") {
		t.Fatal("piper path")
	}
}

type covExec struct {
	fn func(string, ...string) (string, int, error)
}

func (e *covExec) Run(name string, args ...string) (string, int, error) {
	if e.fn != nil {
		return e.fn(name, args...)
	}
	return "", 0, nil
}
