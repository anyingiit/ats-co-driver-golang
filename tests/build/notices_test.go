package build_test

import "testing"

// P3-WP8 build/CI test skeleton (notices). All tests are RED by design:
// THIRD-PARTY-NOTICES Go baseline: skeleton, entry sources, ordering, fallbacks (P3 testable subset).
// P4 removes the RequireImpl call when the behaviour lands.
// REQ: REQ-BUILD-LIC-001, REQ-BUILD-LIC-002, REQ-BUILD-LIC-003, REQ-BUILD-LIC-004, REQ-BUILD-LIC-005, REQ-BUILD-LIC-006, REQ-BUILD-LIC-007, REQ-BUILD-LIC-008, REQ-BUILD-LIC-009, REQ-BUILD-LIC-010
// IFACE: docs/05-interfaces/build.ts#LicenseCollector

// REQ: REQ-BUILD-LIC-001
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-001a
// notices skeleton/title/separators
func TestGoTestBuild_015(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-001a")
}

// REQ: REQ-BUILD-LIC-002
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-002a
// Go runtime entry version/source
func TestGoTestBuild_016(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-002a")
}

// REQ: REQ-BUILD-LIC-003
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-003a
// Piper entries (packaged vs not packaged)
func TestGoTestBuild_017(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-003a")
}

// REQ: REQ-BUILD-LIC-004
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-004a
// MapLibre entry from sealed assets manifest
func TestGoTestBuild_018(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-004a")
}

// REQ: REQ-BUILD-LIC-005
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-005a
// Go modules entries (go.mod/go.sum sorted)
func TestGoTestBuild_019(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-005a")
}

// REQ: REQ-BUILD-LIC-006
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-006a
// license text lookup order
func TestGoTestBuild_020(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-006a")
}

// REQ: REQ-BUILD-LIC-007
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-007a
// missing license fallback text/warning
func TestGoTestBuild_021(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-007a")
}

// REQ: REQ-BUILD-LIC-008
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-008a
// fixed entry order and removed Node/esbuild/npm entries
func TestGoTestBuild_022(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-008a")
}

// REQ: REQ-BUILD-LIC-009
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-009a
// encoding and idempotency
func TestGoTestBuild_023(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-009a")
}

// REQ: REQ-BUILD-LIC-010
// IFACE: docs/05-interfaces/build.ts#LicenseCollector
// TBD: TBD-BUILD-LIC-010a
// version provenance / manifest recording
func TestGoTestBuild_024(t *testing.T) {
	requireImpl(t, "TBD-BUILD-LIC-010a")
}
