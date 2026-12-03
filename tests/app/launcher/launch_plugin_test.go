// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-PLUGIN-001, REQ-LAUNCH-PLUGIN-002, REQ-LAUNCH-PLUGIN-003, REQ-LAUNCH-PLUGIN-004, REQ-LAUNCH-PLUGIN-005, REQ-LAUNCH-PLUGIN-006, REQ-LAUNCH-PLUGIN-007, REQ-LAUNCH-PLUGIN-008, REQ-LAUNCH-PLUGIN-009
// IFACE: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
// TBD: TBD-LAUNCH-PLUGIN-001, TBD-LAUNCH-PLUGIN-002, TBD-LAUNCH-PLUGIN-003, TBD-LAUNCH-PLUGIN-004, TBD-LAUNCH-PLUGIN-005, TBD-LAUNCH-PLUGIN-006, TBD-LAUNCH-PLUGIN-007, TBD-LAUNCH-PLUGIN-008, TBD-LAUNCH-PLUGIN-009
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-PLUGIN-001
// IFACE: TBD-LAUNCH-PLUGIN-001
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_001(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-001", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-002
// IFACE: TBD-LAUNCH-PLUGIN-002
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_002(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-002", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-003
// IFACE: TBD-LAUNCH-PLUGIN-003
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_003(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-003", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-004
// IFACE: TBD-LAUNCH-PLUGIN-004
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_004(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-004", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-005
// IFACE: TBD-LAUNCH-PLUGIN-005
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_005(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-005", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-006
// IFACE: TBD-LAUNCH-PLUGIN-006
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_006(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-006", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-007
// IFACE: TBD-LAUNCH-PLUGIN-007
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_007(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-007", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-008
// IFACE: TBD-LAUNCH-PLUGIN-008
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_008(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-008", tc) })
	}
}

// REQ: REQ-LAUNCH-PLUGIN-009
// IFACE: TBD-LAUNCH-PLUGIN-009
// TBD: docs/05-interfaces/launcher.ts#PluginStepOrchestrator
func TestGoTestLAUNCH_PLUGIN_009(t *testing.T) {
	for _, tc := range []string{"install_fresh", "already_installed", "ebusy_game_running", "perm_mac_message", "perm_windows_uac", "generic_error", "plugin_paths_write", "controls_detail_suffixes", "controls_error_continue"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-PLUGIN-009", tc) })
	}
}
