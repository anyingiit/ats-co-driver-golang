package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	b "ats-co-driver/internal/build"
)

// P4-W9b: build-domain tests (real assertions; 56 cases).

// REQ: REQ-BUILD-VER-001
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-001a
// VERSION single source
func TestGoTestBuild_025(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "VERSION")
	os.WriteFile(path, []byte("1.0.4\n"), 0o644)
	v, err := b.ReadVersionFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ld := b.Ldflags(v, "abc1234", "2026-12-03T00:00:00Z")
	if !strings.Contains(ld, "main.version=1.0.4") || !strings.Contains(ld, "main.commit=abc1234") {
		t.Fatalf("ldflags %q", ld)
	}
}

// REQ: REQ-BUILD-VER-002
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-002a
// SemVer validation
func TestGoTestBuild_026(t *testing.T) {
	if _, err := b.ParseVersion("1.0.4"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ParseVersion("1.0"); !errors.Is(err, b.ErrVersionInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-VER-003
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-003a
// Windows derived values
func TestGoTestBuild_027(t *testing.T) {
	v, _ := b.ParseVersion("1.0.4")
	n := b.DeriveNames(v)
	if n.InstallerBase != "ATS-Co-Driver-Setup-1.0.4" || n.WindowsSetup != "ATS-Co-Driver-Setup-1.0.4.exe" {
		t.Fatalf("%+v", n)
	}
}

// REQ: REQ-BUILD-VER-004
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-004a
// macOS plist/README derived
func TestGoTestBuild_028(t *testing.T) {
	v, _ := b.ParseVersion("1.0.4")
	rendered, err := b.RenderVersionTemplate("ATS-Co-Driver-__VERSION__-macOS.zip", v)
	if err != nil || rendered != "ATS-Co-Driver-1.0.4-macOS.zip" {
		t.Fatalf("%q %v", rendered, err)
	}
	if len(b.PlistVersionFields(v)) != 3 {
		t.Fatal("plist fields")
	}
}

// REQ: REQ-BUILD-VER-005
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-005a
// complete derived names
func TestGoTestBuild_029(t *testing.T) {
	v, _ := b.ParseVersion("1.0.4")
	n := b.DeriveNames(v)
	for name, got := range map[string]string{"WindowsSetup": n.WindowsSetup, "MacZip": n.MacZip, "MacStagingDir": n.MacStagingDir, "ReadmeZip": n.ReadmeZip, "LinuxArchive": n.LinuxArchive, "InstallerBase": n.InstallerBase} {
		if got == "" {
			t.Fatalf("empty %s", name)
		}
	}
}

// REQ: REQ-BUILD-VER-006
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-006a
// launcher ldflags injection
func TestGoTestBuild_030(t *testing.T) {
	v, _ := b.ParseVersion("2.3.4")
	ld := b.Ldflags(v, "deadbee", "2026-12-03T00:00:00Z")
	if !strings.Contains(ld, "main.version=2.3.4") || strings.Contains(ld, "1.0.4") {
		t.Fatalf("ldflags %q", ld)
	}
}

// REQ: REQ-BUILD-VER-007
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-007a
// missing/invalid VERSION fails
func TestGoTestBuild_031(t *testing.T) {
	root := t.TempDir()
	if _, err := b.ReadVersionFile(filepath.Join(root, "VERSION")); !errors.Is(err, b.ErrVersionMissing) {
		t.Fatal(err)
	}
	path := filepath.Join(root, "VERSION")
	os.WriteFile(path, []byte("bad"), 0o644)
	if _, err := b.ReadVersionFile(path); !errors.Is(err, b.ErrVersionInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-VER-008
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-008a
// manifest version field
func TestGoTestBuild_032(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ats-co-driver"), []byte("bin"), 0o755)
	m, err := b.BuildManifestFor(dir, "1.0.4", "abc", "2026-12-03T00:00:00Z", "host")
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != "1.0.4" {
		t.Fatalf("version %q", m.Version)
	}
	if err := b.WriteManifest(filepath.Join(dir, "build-manifest.json"), m); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-VER-009
// IFACE: docs/05-interfaces/build.ts#VersionSource
// TBD: TBD-BUILD-VER-009a
// P3/P4 version test update
func TestGoTestBuild_033(t *testing.T) {
	v, err := b.ParseVersion("1.0.4")
	if err != nil {
		t.Fatal(err)
	}
	if v.Raw != "1.0.4" || b.DeriveNames(v).Version != "1.0.4" {
		t.Fatal("version test data must come from VERSION source")
	}
}
