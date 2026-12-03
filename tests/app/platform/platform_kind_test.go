// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-FLAG-001, REQ-PLAT-FLAG-002, REQ-PLAT-RANGE-001, REQ-PLAT-RANGE-002
// IFACE: docs/05-interfaces/platform.ts#PlatformKind, docs/05-interfaces/platform.ts#PlatformCapabilities
// TBD: TBD-PLAT-FLAG-001, TBD-PLAT-FLAG-002, TBD-PLAT-RANGE-001a, TBD-PLAT-RANGE-002a
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-FLAG-001
// IFACE: TBD-PLAT-FLAG-001
// TBD: docs/05-interfaces/platform.ts#PlatformKind
func TestGoTestPLAT_FLAG_001(t *testing.T) {
	for _, tc := range []string{"darwin_flags", "windows_flags", "linux_unsupported", "unknown_kind"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-FLAG-001", tc) })
	}
}

// REQ: REQ-PLAT-FLAG-002
// IFACE: TBD-PLAT-FLAG-002
// TBD: docs/05-interfaces/platform.ts#PlatformKind
func TestGoTestPLAT_FLAG_002(t *testing.T) {
	for _, tc := range []string{"darwin_flags", "windows_flags", "linux_unsupported", "unknown_kind"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-FLAG-002", tc) })
	}
}

// REQ: REQ-PLAT-RANGE-001
// IFACE: TBD-PLAT-RANGE-001a
// TBD: docs/05-interfaces/platform.ts#PlatformCapabilities
func TestGoTestPLAT_RANGE_001(t *testing.T) {
	for _, tc := range []string{"support_matrix_darwin", "support_matrix_windows", "linux_unsupported_explicit", "no_windows_fallback", "policy_reject_vs_legacy"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-RANGE-001", tc) })
	}
}

// REQ: REQ-PLAT-RANGE-002
// IFACE: TBD-PLAT-RANGE-002a
// TBD: docs/05-interfaces/platform.ts#PlatformCapabilities
func TestGoTestPLAT_RANGE_002(t *testing.T) {
	for _, tc := range []string{"support_matrix_darwin", "support_matrix_windows", "linux_unsupported_explicit", "no_windows_fallback", "policy_reject_vs_legacy"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-RANGE-002", tc) })
	}
}
