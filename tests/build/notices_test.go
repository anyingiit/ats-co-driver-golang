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

// REQ: REQ-BUILD-LIC-001
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-001a
// notices skeleton/separators
func TestGoTestBuild_015(t *testing.T) {
	entries := []b.NoticeEntry{{Name: "Go", Version: "go1.27.4", License: "BSD-3-Clause", Text: "lic"}}
	out, err := b.RenderNotices(entries)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, b.NoticesTitle) || strings.Count(s, b.NoticesSeparator) != 1 || !strings.HasSuffix(s, string(rune(10))) {
		t.Fatalf("bad notices: %q", s)
	}
}

// REQ: REQ-BUILD-LIC-002
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-002a
// Go runtime entry
func TestGoTestBuild_016(t *testing.T) {
	e := b.GoRuntimeEntry("go1.27.4", "Go licence")
	if e.Name != "Go" || e.Version != "go1.27.4" || e.License != "BSD-3-Clause" || e.Text == "" {
		t.Fatalf("%+v", e)
	}
}

// REQ: REQ-BUILD-LIC-003
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-003a
// Piper entries
func TestGoTestBuild_017(t *testing.T) {
	if got := len(b.PiperEntries(true)); got != 5 {
		t.Fatalf("piper entries=%d", got)
	}
	if got := len(b.PiperEntries(false)); got != 0 {
		t.Fatalf("unpackaged piper entries=%d", got)
	}
}

// REQ: REQ-BUILD-LIC-004
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-004a
// MapLibre entry
func TestGoTestBuild_018(t *testing.T) {
	e := b.MapLibreEntry("5.18.0", "MapLibre licence")
	if e.Name != "MapLibre GL JS" || e.Version != "5.18.0" || e.License != "BSD-3-Clause" {
		t.Fatalf("%+v", e)
	}
}

// REQ: REQ-BUILD-LIC-005
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-005a
// Go modules entries
func TestGoTestBuild_019(t *testing.T) {
	mods := []b.Module{{Path: "b.example/m", Version: "v1.0.0", License: "MIT"}, {Path: "a.example/m", Version: "v1.0.0", License: "MIT"}, {Path: "a.example/m", Version: "v1.0.0", License: "MIT"}}
	got := b.GoModulesEntries(mods)
	if len(got) != 2 || got[0].Name != "a.example/m" || got[1].Name != "b.example/m" {
		t.Fatalf("%+v", got)
	}
}

// REQ: REQ-BUILD-LIC-006
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-006a
// license lookup order
func TestGoTestBuild_020(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "COPYING"), []byte("copying"), 0o644)
	os.WriteFile(filepath.Join(dir, "LICENSE.md"), []byte("licence-md"), 0o644)
	got, err := b.LookupLicense(dir, nil)
	if err != nil || got != "licence-md" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("licence"), 0o644)
	got, err = b.LookupLicense(dir, nil)
	if err != nil || got != "licence" {
		t.Fatalf("got=%q err=%v", got, err)
	}
}

// REQ: REQ-BUILD-LIC-007
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-007a
// missing license fallback
func TestGoTestBuild_021(t *testing.T) {
	e := b.FallbackEntry("example/m", "v1.0.0")
	if e.License != b.FallbackSeeModule || e.Text != b.FallbackNoText {
		t.Fatalf("%+v", e)
	}
}

// REQ: REQ-BUILD-LIC-008
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-008a
// fixed order/removed entries
func TestGoTestBuild_022(t *testing.T) {
	if err := b.ValidateEntryOrder([]b.NoticeEntry{{Name: "Go"}, {Name: "MapLibre GL JS"}}); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateEntryOrder([]b.NoticeEntry{{Name: "MapLibre GL JS"}, {Name: "Go"}}); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
	if err := b.ValidateRemoved("Node.js esbuild ajv"); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-LIC-009
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-009a
// encoding and idempotency
func TestGoTestBuild_023(t *testing.T) {
	entries := []b.NoticeEntry{b.GoRuntimeEntry("go1.27.4", "lic"), b.MapLibreEntry("5.18.0", "lic2")}
	a, err := b.RenderNotices(entries)
	if err != nil {
		t.Fatal(err)
	}
	c, err := b.RenderNotices(entries)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(c) {
		t.Fatal("not idempotent")
	}
	if err := b.ValidateNoticesEncoding(a); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-LIC-010
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-010a
// version provenance
func TestGoTestBuild_024(t *testing.T) {
	entries := []b.NoticeEntry{b.GoRuntimeEntry("go1.27.4", "lic"), b.MapLibreEntry("5.18.0", "lic")}
	v := b.NoticeVersions(entries)
	if v["Go"] != "go1.27.4" || v["MapLibre GL JS"] != "5.18.0" {
		t.Fatalf("%v", v)
	}
	if b.PiperEntries(true)[0].Version != "1.2.0, built from source" {
		t.Fatal("piper version provenance")
	}
}
