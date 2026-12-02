// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-OPEN-001, REQ-PLAT-OPEN-002, REQ-PLAT-OPEN-003
// IFACE: docs/05-interfaces/platform.ts#ShellOpener
// TBD: TBD-PLAT-OPEN-001, TBD-PLAT-OPEN-002, TBD-PLAT-OPEN-003
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-OPEN-001
// IFACE: docs/05-interfaces/platform.ts#ShellOpener
// TBD: TBD-PLAT-OPEN-001
func TestGoTestPLAT_OPEN_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-OPEN-001", "TBD-PLAT-OPEN-001", "docs/05-interfaces/platform.ts#ShellOpener", []string{"APP-01"}, []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"})
}

// REQ: REQ-PLAT-OPEN-002
// IFACE: docs/05-interfaces/platform.ts#ShellOpener
// TBD: TBD-PLAT-OPEN-002
func TestGoTestPLAT_OPEN_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-OPEN-002", "TBD-PLAT-OPEN-002", "docs/05-interfaces/platform.ts#ShellOpener", []string{"APP-01"}, []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"})
}

// REQ: REQ-PLAT-OPEN-003
// IFACE: docs/05-interfaces/platform.ts#ShellOpener
// TBD: TBD-PLAT-OPEN-003
func TestGoTestPLAT_OPEN_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-OPEN-003", "TBD-PLAT-OPEN-003", "docs/05-interfaces/platform.ts#ShellOpener", []string{"APP-01"}, []string{"browser_darwin", "browser_windows", "browser_disabled", "folder_darwin", "folder_windows", "spawn_error_swallowed"})
}
