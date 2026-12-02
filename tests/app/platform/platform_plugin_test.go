// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-PLUG-001, REQ-PLAT-PLUG-002, REQ-PLAT-PLUG-003, REQ-PLAT-PLUG-004, REQ-PLAT-PLUG-005, REQ-PLAT-PLUG-006
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-001, TBD-PLAT-PLUG-002, TBD-PLAT-PLUG-003, TBD-PLAT-PLUG-004, TBD-PLAT-PLUG-005, TBD-PLAT-PLUG-006
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-PLUG-001
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-001
func TestGoTestPLAT_PLUG_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-001", "TBD-PLAT-PLUG-001", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}

// REQ: REQ-PLAT-PLUG-002
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-002
func TestGoTestPLAT_PLUG_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-002", "TBD-PLAT-PLUG-002", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}

// REQ: REQ-PLAT-PLUG-003
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-003
func TestGoTestPLAT_PLUG_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-003", "TBD-PLAT-PLUG-003", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}

// REQ: REQ-PLAT-PLUG-004
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-004
func TestGoTestPLAT_PLUG_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-004", "TBD-PLAT-PLUG-004", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}

// REQ: REQ-PLAT-PLUG-005
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-005
func TestGoTestPLAT_PLUG_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-005", "TBD-PLAT-PLUG-005", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}

// REQ: REQ-PLAT-PLUG-006
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-006
func TestGoTestPLAT_PLUG_006(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PLUG-006", "TBD-PLAT-PLUG-006", "docs/05-interfaces/platform.ts#PluginInstaller", []string{"APP-02", "APP-03"}, []string{"artifact_name_darwin", "artifact_name_windows", "install_dir_layout", "sha256_idempotent", "copy_and_finalize", "error_busy", "error_perm_macos", "error_perm_windows_uac", "plugin_paths_newline_dedupe"})
}
