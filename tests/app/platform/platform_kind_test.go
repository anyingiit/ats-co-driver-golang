// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-FLAG-001, REQ-PLAT-FLAG-002, REQ-PLAT-RANGE-001, REQ-PLAT-RANGE-002
// IFACE: docs/05-interfaces/platform.ts#PlatformKind, docs/05-interfaces/platform.ts#PlatformCapabilities
// TBD: TBD-PLAT-FLAG-001, TBD-PLAT-FLAG-002, TBD-PLAT-RANGE-001a, TBD-PLAT-RANGE-002a
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-FLAG-001
// IFACE: docs/05-interfaces/platform.ts#PlatformKind
// TBD: TBD-PLAT-FLAG-001
func TestGoTestPLAT_FLAG_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-FLAG-001", "TBD-PLAT-FLAG-001", "docs/05-interfaces/platform.ts#PlatformKind", []string{"APP-01"}, []string{"darwin_flags", "windows_flags", "linux_unsupported", "unknown_kind"})
}

// REQ: REQ-PLAT-FLAG-002
// IFACE: docs/05-interfaces/platform.ts#PlatformKind
// TBD: TBD-PLAT-FLAG-002
func TestGoTestPLAT_FLAG_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-FLAG-002", "TBD-PLAT-FLAG-002", "docs/05-interfaces/platform.ts#PlatformKind", []string{"APP-01"}, []string{"darwin_flags", "windows_flags", "linux_unsupported", "unknown_kind"})
}

// REQ: REQ-PLAT-RANGE-001
// IFACE: docs/05-interfaces/platform.ts#PlatformCapabilities
// TBD: TBD-PLAT-RANGE-001a
func TestGoTestPLAT_RANGE_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-RANGE-001", "TBD-PLAT-RANGE-001a", "docs/05-interfaces/platform.ts#PlatformCapabilities", []string{"APP-01"}, []string{"support_matrix_darwin", "support_matrix_windows", "linux_unsupported_explicit", "no_windows_fallback", "policy_reject_vs_legacy"})
}

// REQ: REQ-PLAT-RANGE-002
// IFACE: docs/05-interfaces/platform.ts#PlatformCapabilities
// TBD: TBD-PLAT-RANGE-002a
func TestGoTestPLAT_RANGE_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-RANGE-002", "TBD-PLAT-RANGE-002a", "docs/05-interfaces/platform.ts#PlatformCapabilities", []string{"APP-01"}, []string{"support_matrix_darwin", "support_matrix_windows", "linux_unsupported_explicit", "no_windows_fallback", "policy_reject_vs_legacy"})
}
