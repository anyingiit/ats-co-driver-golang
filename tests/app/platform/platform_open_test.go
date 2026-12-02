// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-OPEN-001, REQ-PLAT-OPEN-002, REQ-PLAT-OPEN-003
// IFACE: docs/05-interfaces/platform.ts#ShellOpener
// TBD: TBD-PLAT-OPEN-001, TBD-PLAT-OPEN-002, TBD-PLAT-OPEN-003
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-OPEN-001
// IFACE: TBD-PLAT-OPEN-001
// TBD: docs/05-interfaces/platform.ts#ShellOpener
func TestGoTestPLAT_OPEN_001(t *testing.T) {
	for _, tc := range []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-OPEN-001", tc) })
	}
}

// REQ: REQ-PLAT-OPEN-002
// IFACE: TBD-PLAT-OPEN-002
// TBD: docs/05-interfaces/platform.ts#ShellOpener
func TestGoTestPLAT_OPEN_002(t *testing.T) {
	for _, tc := range []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-OPEN-002", tc) })
	}
}

// REQ: REQ-PLAT-OPEN-003
// IFACE: TBD-PLAT-OPEN-003
// TBD: docs/05-interfaces/platform.ts#ShellOpener
func TestGoTestPLAT_OPEN_003(t *testing.T) {
	for _, tc := range []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-OPEN-003", tc) })
	}
}
