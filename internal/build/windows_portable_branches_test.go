package build

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeZipSink struct{ createErr, writeErr, closeErr error }

func (f fakeZipSink) CreateHeader(*zip.FileHeader) (io.Writer, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return fakeZipWriter{err: f.writeErr}, nil
}
func (f fakeZipSink) Close() error { return f.closeErr }

type fakeZipWriter struct{ err error }

func (w fakeZipWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return len(p), nil
}

func TestWindowsPortableBranches(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "b.exe")
	_ = os.WriteFile(bin, []byte("b"), 0o755)
	side := filepath.Join(tmp, "s.exe")
	_ = os.WriteFile(side, []byte("s"), 0o755)
	lic := filepath.Join(tmp, "LIC")
	_ = os.WriteFile(lic, []byte("g"), 0o644)
	assets := filepath.Join(tmp, "assets", "maplibre")
	_ = os.MkdirAll(assets, 0o755)
	_ = os.WriteFile(filepath.Join(assets, "LICENSE.txt"), []byte("ml"), 0o644)
	// default Out + missing license fallback + mapLibre licence success
	t.Chdir(tmp)
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Binary: bin, Sidecar: side, AssetsDir: filepath.Join(tmp, "assets")}); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	// mkdir failure via out under file blocker
	blocker := filepath.Join(tmp, "blocker")
	_ = os.WriteFile(blocker, []byte("x"), 0o644)
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(blocker, "out"), Binary: bin, Sidecar: side}); err == nil {
		t.Fatal("mkdir failure")
	}
	// missing sidecar is rejected (the ZIP contract requires plugin-sidecar.exe)
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(tmp, "o-noside"), Binary: bin}); !errors.Is(err, ErrUsage) {
		t.Fatalf("missing sidecar: %v", err)
	}
	// bad version and missing binary are rejected up front
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "bad", Binary: bin, Sidecar: side}); !errors.Is(err, ErrVersionInvalid) {
		t.Fatalf("bad version: %v", err)
	}
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4"}); !errors.Is(err, ErrUsage) {
		t.Fatalf("missing binary: %v", err)
	}
	// unreadable shim option is skipped instead of failing the archive
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(tmp, "o-noshim"), Binary: bin, Sidecar: side, Shim: filepath.Join(tmp, "missing.dll")}); err != nil {
		t.Fatalf("missing shim must be optional: %v", err)
	}
	// cmd-content validation failure is a hard error
	oldValidate := validateCmdContent
	validateCmdContent = func(string) error { return errors.New("cmd boom") }
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(tmp, "o-cmd"), Binary: bin, Sidecar: side}); err == nil {
		t.Fatal("cmd validation failure")
	}
	validateCmdContent = oldValidate
	// zip create failure
	oldCreate := osCreate
	osCreate = func(string) (*os.File, error) { return nil, errors.New("create") }
	defer func() { osCreate = oldCreate }()
	if _, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Out: filepath.Join(tmp, "o2"), Binary: bin, Sidecar: side, LicensePath: lic}); err == nil {
		t.Fatal("zip create failure")
	}
	osCreate = oldCreate
	// fake sink branches
	oldSink := newZipSink
	hf := []winPortableFile{{name: "h", data: []byte("h"), mode: 0o644}}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{createErr: errors.New("header")} }
	if err := writePortableZip(filepath.Join(tmp, "a.zip"), hf); err == nil {
		t.Fatal("header failure")
	}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{writeErr: errors.New("write")} }
	files := []winPortableFile{{name: "x", data: []byte("x"), mode: 0o644}}
	if err := writePortableZip(filepath.Join(tmp, "b.zip"), files); err == nil {
		t.Fatal("write failure")
	}
	newZipSink = func(io.Writer) zipSink { return fakeZipSink{closeErr: errors.New("close")} }
	if err := writePortableZip(filepath.Join(tmp, "c.zip"), nil); err == nil {
		t.Fatal("close failure")
	}
	newZipSink = oldSink
}

// TestWindowsPortableZipMembers pins the portable ZIP member set: console exe,
// cmd wrapper, sidecar plus the Inno-layout compatibility copy, the plugin shim
// and the licence/notices/readme/manifest.
func TestWindowsPortableZipMembers(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "ats-co-driver.exe")
	side := filepath.Join(tmp, "plugin-sidecar.exe")
	shim := filepath.Join(tmp, "ats_codriver.dll")
	for p, data := range map[string]string{bin: "exe", side: "side", shim: "dll"} {
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := BuildWindowsPortable(WinPortableOptions{Version: "1.0.4", Commit: "abc1234",
		Out: filepath.Join(tmp, "out"), Binary: bin, Sidecar: side, Shim: shim})
	if err != nil {
		t.Fatalf("BuildWindowsPortable: %v", err)
	}
	z, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	defer z.Close()
	members := map[string]*zip.File{}
	for _, f := range z.File {
		members[f.Name] = f
	}
	for _, want := range []string{
		"ats-co-driver.exe", "ats-co-driver.cmd", "plugin-sidecar.exe",
		"plugin/ats-codriver-sidecar.exe", "plugin/ats_codriver.dll",
		"LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "README-PORTABLE.txt", "build-manifest.json",
	} {
		if members[want] == nil {
			t.Fatalf("zip missing %s (have %v)", want, memberNames(members))
		}
	}
	if len(members) != 9 {
		t.Fatalf("zip member count = %d (%v)", len(members), memberNames(members))
	}
	// The cmd wrapper must be the validated repository constant.
	rc, err := members["ats-co-driver.cmd"].Open()
	if err != nil {
		t.Fatal(err)
	}
	cmd, _ := io.ReadAll(rc)
	rc.Close()
	if string(cmd) != CmdContent {
		t.Fatalf("cmd content = %q", cmd)
	}
	// The readme states the single-switch contract verbatim.
	rc, err = members["README-PORTABLE.txt"].Open()
	if err != nil {
		t.Fatal(err)
	}
	readme, _ := io.ReadAll(rc)
	rc.Close()
	for _, want := range []string{
		"double-click ats-co-driver.exe",
		"ats-co-driver.cmd",
		"Keep the window open",
		"Closing the console window stops everything",
		"Start American Truck Simulator before or after Co-Driver — the order does not matter",
		"No installer and no administrator rights are needed",
		"browser opens the control page",
	} {
		if !strings.Contains(string(readme), want) {
			t.Fatalf("README missing %q:\n%s", want, readme)
		}
	}
}

func memberNames(m map[string]*zip.File) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	return names
}
