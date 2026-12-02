// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-PLUG-001, REQ-PLAT-PLUG-002, REQ-PLAT-PLUG-003, REQ-PLAT-PLUG-004, REQ-PLAT-PLUG-005, REQ-PLAT-PLUG-006
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-001, TBD-PLAT-PLUG-002, TBD-PLAT-PLUG-003, TBD-PLAT-PLUG-004, TBD-PLAT-PLUG-005, TBD-PLAT-PLUG-006
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-PLUG-001
// IFACE: TBD-PLAT-PLUG-001
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_001(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-001", tc) })
	}
}

// REQ: REQ-PLAT-PLUG-002
// IFACE: TBD-PLAT-PLUG-002
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_002(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-002", tc) })
	}
}

// REQ: REQ-PLAT-PLUG-003
// IFACE: TBD-PLAT-PLUG-003
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_003(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-003", tc) })
	}
}

// REQ: REQ-PLAT-PLUG-004
// IFACE: TBD-PLAT-PLUG-004
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_004(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-004", tc) })
	}
}

// REQ: REQ-PLAT-PLUG-005
// IFACE: TBD-PLAT-PLUG-005
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_005(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-005", tc) })
	}
}

// REQ: REQ-PLAT-PLUG-006
// IFACE: TBD-PLAT-PLUG-006
// TBD: docs/05-interfaces/platform.ts#PluginInstaller
func TestGoTestPLAT_PLUG_006(t *testing.T) {
	for _, tc := range []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PLUG-006", tc) })
	}
}
