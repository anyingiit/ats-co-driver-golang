package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeCovFile(t *testing.T, p, data string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func withExecSeams(t *testing.T, lookPath func(string) (string, error), command func(string, ...string) *exec.Cmd) {
	t.Helper()
	oldLP, oldCmd := execLookPath, execCommand
	execLookPath, execCommand = lookPath, command
	t.Cleanup(func() { execLookPath, execCommand = oldLP, oldCmd })
}

func TestPackagingCopySignZipSeams(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")
	writeCovFile(t, filepath.Join(src, "a", "x.txt"), "x", 0o644)
	writeCovFile(t, filepath.Join(src, "b.txt"), "b", 0o755)
	if err := copyTree(src, dst); err != nil {
		t.Fatalf("copyTree: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dst, "b.txt")); err != nil || string(b) != "b" {
		t.Fatalf("copy: %q %v", b, err)
	}
	if err := copyTree(filepath.Join(root, "missing"), filepath.Join(root, "x")); err == nil {
		t.Fatal("copyTree missing should fail")
	}

	withExecSeams(t,
		func(string) (string, error) { return "/usr/bin/codesign", nil },
		func(string, ...string) *exec.Cmd { return exec.Command("true") })
	app := filepath.Join(root, "ATS Co-Driver.app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := signMacApp(app); err != nil {
		t.Fatalf("sign success path: %v", err)
	}
	bin := filepath.Join(root, "bin")
	writeCovFile(t, bin, "binary", 0o755)
	if got := unsignedSHA(bin); got == "" {
		t.Fatal("unsignedSHA empty")
	}
	dir := filepath.Join(root, "dir")
	writeCovFile(t, filepath.Join(dir, "f"), "f", 0o644)
	if err := zipDir(dir, filepath.Join(root, "out.zip"), "1.0.4"); err != nil {
		t.Fatalf("zipDir: %v", err)
	}

	withExecSeams(t,
		func(string) (string, error) { return "", os.ErrNotExist },
		func(string, ...string) *exec.Cmd { return exec.Command("false") })
	if err := signMacApp(app); err == nil {
		t.Fatal("sign without codesign should fail")
	}
	withExecSeams(t,
		func(string) (string, error) { return "/x", nil },
		func(string, ...string) *exec.Cmd { return exec.Command("false") })
	if err := signMacApp(app); err == nil {
		t.Fatal("sign command failure not surfaced")
	}
	if err := zipDir(dir, filepath.Join(root, "bad.zip"), "1.0.4"); err == nil {
		t.Fatal("zip command failure not surfaced")
	}
}

func TestMacTreeDigestUnsignedCovers(t *testing.T) {
	app := filepath.Join(t.TempDir(), "ATS Co-Driver.app")
	writeCovFile(t, filepath.Join(app, "Contents", "MacOS", "ATS Co-Driver"), "bin", 0o755)
	writeCovFile(t, filepath.Join(app, "Contents", "_CodeSignature", "CodeResources"), "sig", 0o644)
	d, err := MacTreeDigestUnsigned(app)
	if err != nil || d == "" {
		t.Fatalf("digest=%q err=%v", d, err)
	}
}

func TestInnoGeneratorRenderAndWrite(t *testing.T) {
	if _, err := RenderInnoISS(InnoOptions{Version: "bad"}); err == nil {
		t.Fatal("invalid version should fail")
	}
	src := t.TempDir()
	writeCovFile(t, filepath.Join(src, "ats-co-driver.exe"), "exe", 0o755)
	writeCovFile(t, filepath.Join(src, "plugin", "ats_codriver.dll"), "dll", 0o644)
	iss, err := RenderInnoISS(InnoOptions{Version: "1.0.4", SourceDir: src, DistDir: "dist"})
	if err != nil {
		t.Fatalf("RenderInnoISS: %v", err)
	}
	text := string(iss)
	for _, want := range []string{"#define AppVersion", "AppId={{", "[Icons]", "netsh", "taskkill", "[InstallDelete]", "[UninstallRun]", "Source:"} {
		if !strings.Contains(text, want) {
			t.Fatalf("iss missing %q", want)
		}
	}
	if cmd := AuthenticodeSignCommand("Setup.exe", "ABC123"); !strings.Contains(cmd, "signtool sign /fd SHA256") || !strings.Contains(cmd, "ABC123") {
		t.Fatalf("sign cmd=%q", cmd)
	}
	out := t.TempDir()
	issPath, signPath, err := WriteInnoISS(InnoOptions{Version: "1.0.4", OutDir: out, DistDir: "dist"})
	if err != nil {
		t.Fatalf("WriteInnoISS: %v", err)
	}
	if _, err := os.Stat(issPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(signPath); err != nil {
		t.Fatal(err)
	}
}
