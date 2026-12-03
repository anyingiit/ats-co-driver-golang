package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildMacPackageMoreBranches(t *testing.T) {
	root := filepath.Join("..", "..")
	bin := filepath.Join(t.TempDir(), "b")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	out := filepath.Join(t.TempDir(), "out")
	// missing LICENSE and icon: warning branches
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: out, Binary: bin, AssetsDir: filepath.Join(root, "assets"), LicensePath: filepath.Join(t.TempDir(), "missing-license"), Icon: filepath.Join(t.TempDir(), "missing-icon"), SkipSign: true, NoZip: true}); err != nil {
		t.Fatalf("warnings run: %v", err)
	}
	// destination parent is a regular file: mkdir failure
	blocker := filepath.Join(t.TempDir(), "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o644)
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(blocker, "out"), Binary: bin, SkipSign: true, NoZip: true}); err == nil {
		t.Fatal("mkdir under file should fail")
	}
	// copyFile write error: dest parent is file
	if err := copyFile(bin, filepath.Join(blocker, "x", "f"), 0o644); err == nil {
		t.Fatal("copyFile write should fail")
	}
	// zipDir copy error: entry directory is unreadable/has a file whose source cannot be read
	dir := filepath.Join(t.TempDir(), "zdir")
	_ = os.MkdirAll(filepath.Join(dir, "d"), 0o755)
	bad := filepath.Join(dir, "d", "bad")
	_ = os.WriteFile(bad, []byte("x"), 0o000)
	_ = zipDir(dir, filepath.Join(t.TempDir(), "z.zip"), "1.0.4")
	// WriteInnoISS sign-file write error: SIGN-WINDOWS.txt is a directory
	o := t.TempDir()
	_ = os.MkdirAll(filepath.Join(o, "SIGN-WINDOWS.txt"), 0o755)
	if _, _, err := WriteInnoISS(InnoOptions{Version: "1.0.4", OutDir: o, DistDir: "d"}); err == nil {
		t.Fatal("sign write should fail")
	}
	_ = os.Chmod(bad, 0o644)
}
