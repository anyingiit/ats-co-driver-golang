package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBuildMacPackageCoverage(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS packaging tooling (codesign/hdiutil) is macOS-only")
	}
	root := filepath.Join("..", "..")
	bin := filepath.Join(t.TempDir(), "binary")
	if err := os.WriteFile(bin, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	lic := filepath.Join(t.TempDir(), "LICENSE")
	_ = os.WriteFile(lic, []byte("GPL"), 0o644)
	out := filepath.Join(t.TempDir(), "dist")
	res, err := BuildMacPackage(MacOptions{Version: "1.0.4", Commit: "c", Out: out, Binary: bin, AssetsDir: filepath.Join(root, "assets"), LicensePath: lic, SkipSign: true, NoZip: true})
	if err != nil {
		t.Fatalf("BuildMacPackage: %v", err)
	}
	for _, p := range []string{res.AppDir, res.ManifestPath, res.ReadmePath, res.UninstallPath, res.NoticesPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
	plist, _ := os.ReadFile(filepath.Join(res.AppDir, "Contents", "Info.plist"))
	if len(plist) == 0 {
		t.Fatal("empty plist")
	}
	// second run with icon/plugin/piper + zip to cover copy/zip/sign-skip branches.
	icon := filepath.Join(t.TempDir(), "icon.icns")
	_ = os.WriteFile(icon, []byte("icns"), 0o644)
	shim := filepath.Join(t.TempDir(), "shim.dylib")
	_ = os.WriteFile(shim, []byte("shim"), 0o755)
	side := filepath.Join(t.TempDir(), "sidecar")
	_ = os.WriteFile(side, []byte("side"), 0o755)
	piper := filepath.Join(t.TempDir(), "piper")
	_ = os.MkdirAll(piper, 0o755)
	_ = os.WriteFile(filepath.Join(piper, "piper"), []byte("bin"), 0o755)
	out2 := filepath.Join(t.TempDir(), "dist2")
	res2, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: out2, Binary: bin, Icon: icon, PluginShim: shim, PluginSidecar: side, PiperDir: piper, AssetsDir: filepath.Join(root, "assets"), LicensePath: lic, SkipSign: true})
	if err != nil {
		t.Fatalf("BuildMacPackage full: %v", err)
	}
	if _, err := os.Stat(res2.ZipPath); err != nil {
		t.Fatalf("zip: %v", err)
	}
	// error paths
	if _, err := BuildMacPackage(MacOptions{Version: "bad", Out: out, Binary: bin}); err == nil {
		t.Fatal("bad version")
	}
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: out}); err == nil {
		t.Fatal("missing binary")
	}
}

func TestWriteInnoErrors(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := WriteInnoISS(InnoOptions{Version: "1.0.4", OutDir: filepath.Join(blocker, "o")}); err == nil {
		t.Fatal("unwritable outdir should fail")
	}
}

func TestSignZipRemainingBranches(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	_ = os.MkdirAll(app, 0o755)
	withExecSeams(t,
		func(string) (string, error) { return "/x", nil },
		func(name string, args ...string) *exec.Cmd { return exec.Command("true") })
	if err := signMacApp(app); err != nil {
		t.Fatal(err)
	}
	// zipDir with a file entry and an unreadable dir entry path
	dir := filepath.Join(root, "zdir")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("f"), 0o644)
	if err := zipDir(dir, filepath.Join(root, "z.zip"), "1.0.4"); err != nil {
		t.Fatal(err)
	}
	if got := unsignedSHA(filepath.Join(root, "missing")); got != "" {
		t.Fatal("unsigned missing")
	}
	if _, err := MacTreeDigestUnsigned(filepath.Join(root, "missing")); err == nil {
		t.Fatal("digest missing")
	}
}
