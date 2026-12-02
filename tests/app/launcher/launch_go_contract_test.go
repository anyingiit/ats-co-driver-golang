// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-GO-001, REQ-LAUNCH-GO-002, REQ-LAUNCH-GO-003, REQ-LAUNCH-GO-004, REQ-LAUNCH-GO-005, REQ-LAUNCH-GO-006, REQ-LAUNCH-GO-009, REQ-LAUNCH-GO-010, REQ-LAUNCH-GO-011, REQ-LAUNCH-GO-012
// IFACE: docs/05-interfaces/launcher.ts#LauncherConfig, docs/05-interfaces/launcher.ts#LauncherCLI, docs/05-interfaces/launcher.ts#EnvironmentContract, docs/05-interfaces/launcher.ts#ServerHandoff, docs/05-interfaces/launcher.ts#ServerHandle, docs/05-interfaces/launcher.ts#AppVersion, docs/05-interfaces/launcher.ts#LauncherFactory
// TBD: TBD-LAUNCH-GO-001a, TBD-LAUNCH-GO-002a, TBD-LAUNCH-GO-003a, TBD-LAUNCH-GO-004a, TBD-LAUNCH-GO-005a, TBD-LAUNCH-GO-006a, TBD-LAUNCH-GO-009a, TBD-LAUNCH-GO-010a, TBD-LAUNCH-GO-011a, TBD-LAUNCH-GO-012a
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-GO-001
// IFACE: docs/05-interfaces/launcher.ts#LauncherConfig
// TBD: TBD-LAUNCH-GO-001a
func TestGoTestLAUNCH_GO_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-001", "TBD-LAUNCH-GO-001a", "docs/05-interfaces/launcher.ts#LauncherConfig", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"single_binary_no_node", "embed_assets_override"})
}

// REQ: REQ-LAUNCH-GO-002
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-GO-002a
func TestGoTestLAUNCH_GO_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-002", "TBD-LAUNCH-GO-002a", "docs/05-interfaces/launcher.ts#LauncherCLI", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"subcommand_matrix", "unknown_subcommand_exit1"})
}

// REQ: REQ-LAUNCH-GO-003
// IFACE: docs/05-interfaces/launcher.ts#EnvironmentContract
// TBD: TBD-LAUNCH-GO-003a
func TestGoTestLAUNCH_GO_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-003", "TBD-LAUNCH-GO-003a", "docs/05-interfaces/launcher.ts#EnvironmentContract", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"flags_explicit_only", "port_zero_test_mode", "headless_no_browser"})
}

// REQ: REQ-LAUNCH-GO-004
// IFACE: docs/05-interfaces/launcher.ts#EnvironmentContract
// TBD: TBD-LAUNCH-GO-004a
func TestGoTestLAUNCH_GO_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-004", "TBD-LAUNCH-GO-004a", "docs/05-interfaces/launcher.ts#EnvironmentContract", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"env_precedence", "seven_server_env_injected", "test_vars_gated"})
}

// REQ: REQ-LAUNCH-GO-005
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-GO-005a
func TestGoTestLAUNCH_GO_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-005", "TBD-LAUNCH-GO-005a", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"same_binary_server_child", "tools_subcommand_argv", "tee_logs", "server_exit_propagation"})
}

// REQ: REQ-LAUNCH-GO-006
// IFACE: docs/05-interfaces/launcher.ts#ServerHandle
// TBD: TBD-LAUNCH-GO-006a
func TestGoTestLAUNCH_GO_006(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-006", "TBD-LAUNCH-GO-006a", "docs/05-interfaces/launcher.ts#ServerHandle", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"ready_line_and_api_meta", "no_health_endpoint"})
}

// REQ: REQ-LAUNCH-GO-009
// IFACE: docs/05-interfaces/launcher.ts#LauncherConfig
// TBD: TBD-LAUNCH-GO-009a
func TestGoTestLAUNCH_GO_009(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-009", "TBD-LAUNCH-GO-009a", "docs/05-interfaces/launcher.ts#LauncherConfig", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"macos_windows_fidelity", "linux_unsupported_p6"})
}

// REQ: REQ-LAUNCH-GO-010
// IFACE: docs/05-interfaces/launcher.ts#EnvironmentContract
// TBD: TBD-LAUNCH-GO-010a
func TestGoTestLAUNCH_GO_010(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-010", "TBD-LAUNCH-GO-010a", "docs/05-interfaces/launcher.ts#EnvironmentContract", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"log_level_filter", "error_to_stderr"})
}

// REQ: REQ-LAUNCH-GO-011
// IFACE: docs/05-interfaces/launcher.ts#AppVersion
// TBD: TBD-LAUNCH-GO-011a
func TestGoTestLAUNCH_GO_011(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-011", "TBD-LAUNCH-GO-011a", "docs/05-interfaces/launcher.ts#AppVersion", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"version_single_source"})
}

// REQ: REQ-LAUNCH-GO-012
// IFACE: docs/05-interfaces/launcher.ts#LauncherFactory
// TBD: TBD-LAUNCH-GO-012a
func TestGoTestLAUNCH_GO_012(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-012", "TBD-LAUNCH-GO-012a", "docs/05-interfaces/launcher.ts#LauncherFactory", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"startup_entry_no_args"})
}
