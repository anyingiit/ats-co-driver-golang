package build_test

import "testing"

// P3-WP8 build/CI test skeleton (artifacts). All tests are RED by design:
// Windows/macOS/Linux artifact layout, embedded assets and runtime payload contracts (P3 testable subset).
// P4 removes the RequireImpl call when the behaviour lands.
// REQ: REQ-BUILD-ART-001, REQ-BUILD-ART-002, REQ-BUILD-ART-003, REQ-BUILD-ART-004, REQ-BUILD-ART-005, REQ-BUILD-ART-006, REQ-BUILD-ART-007, REQ-BUILD-ART-008, REQ-BUILD-ART-014, REQ-BUILD-ART-015, REQ-BUILD-ART-016, REQ-BUILD-AST-009, REQ-BUILD-AST-010, REQ-BUILD-AST-011
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// IFACE: docs/05-interfaces/build.ts#AssetReport

// REQ: REQ-BUILD-ART-001
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-001a
// W1 top-level Go layout and forbidden legacy entries
func TestGoTestBuild_001(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-001a")
}

// REQ: REQ-BUILD-ART-002
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-002a
// embed assets payload manifest (web/maplibre/resources)
func TestGoTestBuild_002(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-002a")
}

// REQ: REQ-BUILD-ART-003
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-003a
// no Node runtime/native addon in Go product
func TestGoTestBuild_003(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-003a")
}

// REQ: REQ-BUILD-ART-004
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-004a
// cmd/shortcut contract points at ats-co-driver.exe
func TestGoTestBuild_004(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-004a")
}

// REQ: REQ-BUILD-ART-005
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-005a
// macOS .app bundle top-level Go layout
func TestGoTestBuild_005(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-005a")
}

// REQ: REQ-BUILD-ART-006
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-006a
// macOS Resources plugin/piper/embed layout
func TestGoTestBuild_006(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-006a")
}

// REQ: REQ-BUILD-ART-007
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-007a
// Info.plist keys and version placeholders
func TestGoTestBuild_007(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-007a")
}

// REQ: REQ-BUILD-ART-008
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-008a
// PkgInfo and Go main binary entry
func TestGoTestBuild_008(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-008a")
}

// REQ: REQ-BUILD-ART-014
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-014a
// Linux P6 tar.gz layout
func TestGoTestBuild_009(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-014a")
}

// REQ: REQ-BUILD-ART-015
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-015a
// artifact naming and version-derived names
func TestGoTestBuild_010(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-015a")
}

// REQ: REQ-BUILD-ART-016
// IFACE: docs/05-interfaces/build.ts#WindowsPackager
// TBD: TBD-BUILD-ART-016a
// output root cleanup semantics
func TestGoTestBuild_011(t *testing.T) {
	requireImpl(t, "TBD-BUILD-ART-016a")
}

// REQ: REQ-BUILD-AST-009
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-009a
// LICENSE copy contract
func TestGoTestBuild_012(t *testing.T) {
	requireImpl(t, "TBD-BUILD-AST-009a")
}

// REQ: REQ-BUILD-AST-010
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-010a
// missing asset error E_ASSET_MISSING
func TestGoTestBuild_013(t *testing.T) {
	requireImpl(t, "TBD-BUILD-AST-010a")
}

// REQ: REQ-BUILD-AST-011
// IFACE: docs/05-interfaces/build.ts#AssetReport
// TBD: TBD-BUILD-AST-011a
// executable permission bits contract
func TestGoTestBuild_014(t *testing.T) {
	requireImpl(t, "TBD-BUILD-AST-011a")
}
