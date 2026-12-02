package build_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/assets"
	b "ats-co-driver/internal/build"
)

// P4-W9b: build-domain tests (real assertions; 56 cases).

// REQ: REQ-BUILD-ART-001
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-001a
// W1 Go layout and forbidden legacy entries
func TestGoTestBuild_001(t *testing.T) {
	files := []string{"ats-co-driver.exe", "plugin/ats_codriver.dll", "plugin/ats-codriver-sidecar.exe", "codriver.ico", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}
	if err := b.ValidateWindowsLayout(files); err != nil {
		t.Fatal(err)
	}
	legacy := append(append([]string(nil), files...), "app/launcher.mjs", "node/node.exe")
	if err := b.ValidateWindowsLayout(legacy); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatalf("want forbidden, got %v", err)
	}
}

// REQ: REQ-BUILD-ART-002
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-002a
// embed assets manifest
func TestGoTestBuild_002(t *testing.T) {
	if err := assets.Verify(); err != nil {
		t.Fatal(err)
	}
	m, err := assets.Manifest()
	if err != nil || len(m) != 13 {
		t.Fatalf("manifest entries=%d err=%v", len(m), err)
	}
}

// REQ: REQ-BUILD-ART-003
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-003a
// no Node runtime/native addon
func TestGoTestBuild_003(t *testing.T) {
	if err := b.CheckForbidden([]string{"node/node.exe", "app/launcher.mjs", "native/x.node", "tools/p.mjs"}); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
	if err := b.CheckForbidden([]string{"ats-co-driver.exe", "plugin/a.dll"}); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-004
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-004a
// cmd/shortcut contract
func TestGoTestBuild_004(t *testing.T) {
	if err := b.ValidateCmdContent(b.CmdContent); err != nil {
		t.Fatal(err)
	}
	bad := b.CmdContent + strings.Join([]string{"node", "node.exe app/launcher.mjs"}, string(rune(10)))
	if err := b.ValidateCmdContent(bad); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-005
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-005a
// macOS app layout
func TestGoTestBuild_005(t *testing.T) {
	files := []string{"ATS Co-Driver.app/Contents/Info.plist", "ATS Co-Driver.app/Contents/PkgInfo", "ATS Co-Driver.app/Contents/MacOS/ATS Co-Driver", "ATS Co-Driver.app/Contents/Resources/plugin/ats_codriver.dylib", "ATS Co-Driver.app/Contents/Resources/LICENSE.txt", "ATS Co-Driver.app/Contents/Resources/THIRD-PARTY-NOTICES.txt", "Uninstall ATS Co-Driver.command", "README-macOS.txt", "build-manifest.json"}
	if err := b.ValidateMacLayout(files); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-006
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-006a
// macOS Resources plugin/piper/embed layout
func TestGoTestBuild_006(t *testing.T) {
	if err := b.CheckForbidden([]string{"ATS Co-Driver.app/Contents/Resources/app/launcher.mjs"}); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
	if err := b.CheckForbidden([]string{"ATS Co-Driver.app/Contents/Resources/plugin/ats_codriver.dylib", "ATS Co-Driver.app/Contents/Resources/piper/piper"}); err != nil {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-007
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-007a
// Info.plist keys and version
func TestGoTestBuild_007(t *testing.T) {
	v, _ := b.ParseVersion("1.0.4")
	tmpl := "<key>CFBundleIdentifier</key><string>com.maxvel.codriver</string><key>CFBundleExecutable</key><string>ATS Co-Driver</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>1.0.4</string><key>CFBundleVersion</key><string>1.0.4</string><key>LSMinimumSystemVersion</key><string>12.0</string><string>ATS Co-Driver 1.0.4, GNU GPL v3 or later. Not affiliated with SCS Software.</string>"
	if err := b.ValidateInfoPlist(tmpl, v); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateInfoPlist("<key>CFBundleIdentifier</key>", v); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-008
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-008a
// PkgInfo and Go main binary
func TestGoTestBuild_008(t *testing.T) {
	if err := b.ValidatePkgInfo(b.PkgInfo); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidatePkgInfo("APPLXXX"); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-014
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-014a
// Linux tar.gz layout
func TestGoTestBuild_009(t *testing.T) {
	if err := b.ValidateLinuxLayout([]string{"ats-co-driver", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}); err != nil {
		t.Fatal(err)
	}
	badLinux := append([]string{"ats-co-driver", "LICENSE.txt", "THIRD-PARTY-NOTICES.txt", "build-manifest.json"}, "node/node", "app/launcher.mjs")
	if err := b.ValidateLinuxLayout(badLinux); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-ART-015
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-015a
// artifact naming
func TestGoTestBuild_010(t *testing.T) {
	v, err := b.ParseVersion("1.0.4")
	if err != nil {
		t.Fatal(err)
	}
	n := b.DeriveNames(v)
	if n.WindowsSetup != "ATS-Co-Driver-Setup-1.0.4.exe" || n.MacZip != "ATS-Co-Driver-1.0.4-macOS.zip" || n.LinuxArchive != "ats-co-driver-1.0.4-linux-amd64.tar.gz" {
		t.Fatalf("names %+v", n)
	}
}

// REQ: REQ-BUILD-ART-016
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-016a
// output cleanup semantics
func TestGoTestBuild_011(t *testing.T) {
	if len(b.ManagedArtifacts("windows")) == 0 {
		t.Fatal("no managed artifacts")
	}
	if err := b.ValidateCleanup("windows", []string{"node/node.exe"}); !errors.Is(err, b.ErrForbiddenLegacy) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-AST-009
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-009a
// LICENSE copy contract
func TestGoTestBuild_012(t *testing.T) {
	if err := b.LicenseCopied([]string{"LICENSE.txt", "ats-co-driver.exe"}); err != nil {
		t.Fatal(err)
	}
	if err := b.LicenseCopied([]string{"ats-co-driver.exe"}); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-AST-010
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-010a
// missing asset error
func TestGoTestBuild_013(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "assets"), 0o755)
	os.WriteFile(filepath.Join(root, "assets", "a.txt"), []byte("hello"), 0o644)
	sum, _ := b.FileSHA256(filepath.Join(root, "assets", "a.txt"))
	m := b.AssetManifest{SchemaVersion: 1, Files: []b.Asset{{Path: "assets/a.txt", SHA256: sum, Size: 5}}}
	if err := b.VerifyAssets(root, m); err != nil {
		t.Fatal(err)
	}
	m.Files = append(m.Files, b.Asset{Path: "assets/missing.txt"})
	if err := b.VerifyAssets(root, m); !errors.Is(err, b.ErrAssetMissing) {
		t.Fatal(err)
	}
}

// REQ: REQ-BUILD-AST-011
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-011a
// executable permission bits
func TestGoTestBuild_014(t *testing.T) {
	modes := map[string]os.FileMode{"bin": 0o755, "doc": 0o644}
	if err := b.ValidateExecutableModes(modes, []string{"bin"}); err != nil {
		t.Fatal(err)
	}
	if err := b.ValidateExecutableModes(modes, []string{"doc"}); !errors.Is(err, b.ErrLayoutInvalid) {
		t.Fatal(err)
	}
}
