package build

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type fakeDirEntry struct {
	name string
	info os.FileInfo
	err  error
}

func (f fakeDirEntry) Name() string               { return f.name }
func (f fakeDirEntry) IsDir() bool                { return false }
func (f fakeDirEntry) Type() os.FileMode          { return 0 }
func (f fakeDirEntry) Info() (os.FileInfo, error) { return f.info, f.err }

func withFSSeam(t *testing.T, target *func(), value any) { _ = target; _ = value }

func TestBuildMacPackageDefaultsAndFSErrors(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "b")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	// default Out ("dist") + default license + icon candidate branch
	assetDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(assetDir, "icon.icns"), []byte("i"), 0o644)
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Binary: bin, AssetsDir: assetDir, SkipSign: true, NoZip: true}); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	_ = os.RemoveAll("dist")
	// missing binary path (copyFile error branch)
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o"), Binary: filepath.Join(t.TempDir(), "missing"), SkipSign: true, NoZip: true}); err == nil {
		t.Fatal("missing binary")
	}
	// sign success branch
	lic := filepath.Join(t.TempDir(), "LIC")
	_ = os.WriteFile(lic, []byte("g"), 0o644)
	withExecSeams(t, func(string) (string, error) { return "/x", nil }, func(string, ...string) *exec.Cmd { return exec.Command("true") })
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o2"), Binary: bin, LicensePath: lic, SkipSign: false, NoZip: true}); err != nil {
		t.Fatalf("sign success: %v", err)
	}
	// mkdir failure via seam
	oldMK := osMkdirAll
	osMkdirAll = func(string, os.FileMode) error { return errors.New("mk") }
	defer func() { osMkdirAll = oldMK }()
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o3"), Binary: bin, SkipSign: true, NoZip: true}); err == nil {
		t.Fatal("mkdir failure")
	}
	osMkdirAll = oldMK
	// RemoveAll failure
	oldRA := osRemoveAll
	osRemoveAll = func(string) error { return errors.New("rm") }
	defer func() { osRemoveAll = oldRA }()
	if _, err := BuildMacPackage(MacOptions{Version: "1.0.4", Out: filepath.Join(t.TempDir(), "o4"), Binary: bin, SkipSign: true, NoZip: true}); err == nil {
		t.Fatal("remove failure")
	}
	osRemoveAll = oldRA
}

func TestUnsignedAndZipFSErrors(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "b")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	oldCT := osCreateTemp
	osCreateTemp = func(string, string) (*os.File, error) { return nil, errors.New("ct") }
	if got := unsignedSHA(bin); got != "" {
		t.Fatalf("create temp failure=%q", got)
	}
	osCreateTemp = oldCT
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("f"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "x.zip"), []byte("z"), 0o644)
	oldMT := osMkdirTemp
	osMkdirTemp = func(string, string) (string, error) { return "", errors.New("mt") }
	if err := zipDir(dir, filepath.Join(t.TempDir(), "z.zip"), "1.0.4"); err == nil {
		t.Fatal("mkdirtemp failure")
	}
	osMkdirTemp = oldMT
	oldMK := osMkdirAll
	osMkdirAll = func(string, os.FileMode) error { return errors.New("mk") }
	if err := zipDir(dir, filepath.Join(t.TempDir(), "z2.zip"), "1.0.4"); err == nil {
		t.Fatal("stage mkdir failure")
	}
	osMkdirAll = oldMK
	// zip suffix skip + dangling symlink copy error
	_ = os.Symlink(filepath.Join(t.TempDir(), "missing"), filepath.Join(dir, "dangling"))
	if err := zipDir(dir, filepath.Join(t.TempDir(), "z3.zip"), "1.0.4"); err == nil {
		t.Fatal("dangling copy should fail")
	}
	// fake DirEntry Info error
	oldRD := osReadDir
	osReadDir = func(string) ([]os.DirEntry, error) {
		return []os.DirEntry{fakeDirEntry{name: "f", err: errors.New("info")}}, nil
	}
	if err := zipDir(dir, filepath.Join(t.TempDir(), "z4.zip"), "1.0.4"); err == nil {
		t.Fatal("info failure")
	}
	osReadDir = oldRD
}

func TestInnoOutDirDefault(t *testing.T) {
	dist := t.TempDir()
	if _, _, err := WriteInnoISS(InnoOptions{Version: "1.0.4", DistDir: dist}); err != nil {
		t.Fatalf("default outdir: %v", err)
	}
}

func TestZipDirSkipsZipEntries(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("f"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "x.zip"), []byte("z"), 0o644)
	withExecSeams(t, func(string) (string, error) { return "/x", nil }, func(string, ...string) *exec.Cmd { return exec.Command("true") })
	if err := zipDir(dir, filepath.Join(t.TempDir(), "out.zip"), "1.0.4"); err != nil {
		t.Fatalf("zipDir: %v", err)
	}
}

func withExecSeams(t *testing.T, lookPath func(string) (string, error), command func(string, ...string) *exec.Cmd) {
	t.Helper()
	oldLP, oldCmd := execLookPath, execCommand
	execLookPath, execCommand = lookPath, command
	t.Cleanup(func() { execLookPath, execCommand = oldLP, oldCmd })
}
