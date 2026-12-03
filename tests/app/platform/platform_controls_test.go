// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-CTRL-001, REQ-PLAT-CTRL-002, REQ-PLAT-CTRL-003, REQ-PLAT-CTRL-004, REQ-PLAT-CTRL-005, REQ-PLAT-CTRL-006, REQ-PLAT-CTRL-007
// IFACE: docs/05-interfaces/platform.ts#ControlsPatcher
// TBD: TBD-PLAT-CTRL-001, TBD-PLAT-CTRL-002, TBD-PLAT-CTRL-003, TBD-PLAT-CTRL-004, TBD-PLAT-CTRL-005, TBD-PLAT-CTRL-006, TBD-PLAT-CTRL-007
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-CTRL-001
// IFACE: TBD-PLAT-CTRL-001
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_001(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-001", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-002
// IFACE: TBD-PLAT-CTRL-002
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_002(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-002", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-003
// IFACE: TBD-PLAT-CTRL-003
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_003(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-003", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-004
// IFACE: TBD-PLAT-CTRL-004
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_004(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-004", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-005
// IFACE: TBD-PLAT-CTRL-005
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_005(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-005", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-006
// IFACE: TBD-PLAT-CTRL-006
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_006(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-006", tc) })
	}
}

// REQ: REQ-PLAT-CTRL-007
// IFACE: TBD-PLAT-CTRL-007
// TBD: docs/05-interfaces/platform.ts#ControlsPatcher
func TestGoTestPLAT_CTRL_007(t *testing.T) {
	for _, tc := range []string{"discover_profiles", "discover_steam_profiles", "patch_all_mixes", "semantical_idempotent", "skip_non_siinunit", "backup_once", "game_running_skip"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-CTRL-007", tc) })
	}
}
