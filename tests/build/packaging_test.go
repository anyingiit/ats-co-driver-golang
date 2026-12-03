package build_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	b "ats-co-driver/internal/build"
	"ats-co-driver/internal/cli"
)

func writeTemp(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestMacPackagerBuildsUserVisiblePayload(t *testing.T) {
	root := filepath.Join("..", "..")
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "binary")
	writeTemp(t, bin, []byte("fake-go-binary"))
	out := filepath.Join(tmp, "dist")
	res, err := b.BuildMacPackage(b.MacOptions{
		Version: "1.0.4", Commit: "test", Out: out, Binary: bin,
		AssetsDir: filepath.Join(root, "assets"), LicensePath: filepath.Join(root, "LICENSE"),
		SkipSign: true, NoZip: true,
	})
	if err != nil {
		t.Fatalf("BuildMacPackage: %v", err)
	}
	for _, p := range []string{res.AppDir, res.ManifestPath, res.ReadmePath, res.UninstallPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
	plist, _ := os.ReadFile(filepath.Join(res.AppDir, "Contents", "Info.plist"))
	if strings.Count(string(plist), "<key>") != 15 {
		t.Fatalf("Info.plist keys=%d", strings.Count(string(plist), "<key>"))
	}
	if !strings.Contains(string(plist), "<string>1.0.4</string>") || strings.Contains(string(plist), "__VERSION__") {
		t.Fatal("plist version")
	}
	pkg, _ := os.ReadFile(filepath.Join(res.AppDir, "Contents", "PkgInfo"))
	if string(pkg) != "APPL????" {
		t.Fatalf("PkgInfo=%q", pkg)
	}
	notices, _ := os.ReadFile(res.NoticesPath)
	for _, want := range []string{"go-winio", "x/sys", "cityhash", "gdeflate", "MapLibre GL JS"} {
		if !strings.Contains(string(notices), want) {
			t.Fatalf("notices missing %s", want)
		}
	}
	for _, bad := range []string{"Node.js", "esbuild"} {
		if strings.Contains(string(notices), bad) {
			t.Fatalf("notices contains legacy %s", bad)
		}
	}
}

func TestProductCLIUnknownArgsAreIgnored(t *testing.T) {
	p, err := cli.Parse([]string{"--bogus", "--version"})
	if err != nil {
		t.Fatalf("unknown args must be ignored: %v", err)
	}
	if !p.Version {
		t.Fatal("--version not parsed after unknown arg")
	}
}
