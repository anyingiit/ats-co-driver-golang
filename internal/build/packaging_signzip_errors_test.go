package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuildMacPackageSignZipAndInnoWriteErrors(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "b")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	lic := filepath.Join(t.TempDir(), "LICENSE")
	_ = os.WriteFile(lic, []byte("GPL"), 0o644)
	// sign error -> warning branch (no codesign)
	withExecSeams(t,
		func(string) (string, error) { return "", os.ErrNotExist },
		func(string, ...string) *exec.Cmd { return exec.Command("false") })
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o"), Binary: bin, LicensePath: lic, SkipSign: false, NoZip: true}); err != nil {
		t.Fatalf("sign warning path: %v", err)
	}
	// zip error branch (fake ditto failure)
	withExecSeams(t,
		func(string) (string, error) { return "/x", nil },
		func(string, ...string) *exec.Cmd { return exec.Command("false") })
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o2"), Binary: bin, LicensePath: lic, SkipSign: true, NoZip: false}); err == nil {
		t.Fatal("zip failure should surface")
	}
	// icon path is a directory -> copy warning branch
	iconDir := filepath.Join(t.TempDir(), "icondir")
	_ = os.MkdirAll(iconDir, 0o755)
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o3"), Binary: bin, LicensePath: lic, Icon: iconDir, SkipSign: true, NoZip: true}); err != nil {
		t.Fatalf("icon warning path: %v", err)
	}
	// WriteInnoISS .iss path is a directory -> WriteFile error
	o := t.TempDir()
	if err := os.MkdirAll(filepath.Join(o, "ATS-Co-Driver-Setup-1.0.4.iss"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := WriteInnoISS(InnoOptions{Version: "1.0.4", OutDir: o, DistDir: "d"}); err == nil {
		t.Fatal("iss write failure should surface")
	}
}
