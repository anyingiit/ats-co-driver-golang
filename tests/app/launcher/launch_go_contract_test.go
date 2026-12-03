// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-GO-001, REQ-LAUNCH-GO-002, REQ-LAUNCH-GO-003, REQ-LAUNCH-GO-004, REQ-LAUNCH-GO-005, REQ-LAUNCH-GO-006, REQ-LAUNCH-GO-009, REQ-LAUNCH-GO-010, REQ-LAUNCH-GO-011, REQ-LAUNCH-GO-012
// IFACE: docs/05-interfaces/launcher.ts#LauncherConfig, docs/05-interfaces/launcher.ts#LauncherCLI, docs/05-interfaces/launcher.ts#EnvironmentContract, docs/05-interfaces/launcher.ts#ServerHandoff, docs/05-interfaces/launcher.ts#ServerHandle, docs/05-interfaces/launcher.ts#AppVersion, docs/05-interfaces/launcher.ts#LauncherFactory
// TBD: TBD-LAUNCH-GO-001a, TBD-LAUNCH-GO-002a, TBD-LAUNCH-GO-003a, TBD-LAUNCH-GO-004a, TBD-LAUNCH-GO-005a, TBD-LAUNCH-GO-006a, TBD-LAUNCH-GO-009a, TBD-LAUNCH-GO-010a, TBD-LAUNCH-GO-011a, TBD-LAUNCH-GO-012a
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-GO-001
// IFACE: TBD-LAUNCH-GO-001a
// TBD: docs/05-interfaces/launcher.ts#LauncherConfig
func TestGoTestLAUNCH_GO_001(t *testing.T) {
	for _, tc := range []string{"single_binary_no_node", "embed_assets_override"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-001", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-002
// IFACE: TBD-LAUNCH-GO-002a
// TBD: docs/05-interfaces/launcher.ts#LauncherCLI
func TestGoTestLAUNCH_GO_002(t *testing.T) {
	for _, tc := range []string{"subcommand_matrix", "unknown_subcommand_exit1"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-002", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-003
// IFACE: TBD-LAUNCH-GO-003a
// TBD: docs/05-interfaces/launcher.ts#EnvironmentContract
func TestGoTestLAUNCH_GO_003(t *testing.T) {
	for _, tc := range []string{"flags_explicit_only", "port_zero_test_mode", "headless_no_browser"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-003", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-004
// IFACE: TBD-LAUNCH-GO-004a
// TBD: docs/05-interfaces/launcher.ts#EnvironmentContract
func TestGoTestLAUNCH_GO_004(t *testing.T) {
	for _, tc := range []string{"env_precedence", "seven_server_env_injected", "test_vars_gated"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-004", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-005
// IFACE: TBD-LAUNCH-GO-005a
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_GO_005(t *testing.T) {
	for _, tc := range []string{"same_binary_server_child", "tools_subcommand_argv", "tee_logs", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-005", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-006
// IFACE: TBD-LAUNCH-GO-006a
// TBD: docs/05-interfaces/launcher.ts#ServerHandle
func TestGoTestLAUNCH_GO_006(t *testing.T) {
	for _, tc := range []string{"ready_line_and_api_meta", "no_health_endpoint"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-006", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-009
// IFACE: TBD-LAUNCH-GO-009a
// TBD: docs/05-interfaces/launcher.ts#LauncherConfig
func TestGoTestLAUNCH_GO_009(t *testing.T) {
	for _, tc := range []string{"macos_windows_fidelity", "linux_unsupported_p6"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-009", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-010
// IFACE: TBD-LAUNCH-GO-010a
// TBD: docs/05-interfaces/launcher.ts#EnvironmentContract
func TestGoTestLAUNCH_GO_010(t *testing.T) {
	for _, tc := range []string{"log_level_filter", "error_to_stderr"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-010", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-011
// IFACE: TBD-LAUNCH-GO-011a
// TBD: docs/05-interfaces/launcher.ts#AppVersion
func TestGoTestLAUNCH_GO_011(t *testing.T) {
	for _, tc := range []string{"version_single_source"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-011", tc) })
	}
}

// REQ: REQ-LAUNCH-GO-012
// IFACE: TBD-LAUNCH-GO-012a
// TBD: docs/05-interfaces/launcher.ts#LauncherFactory
func TestGoTestLAUNCH_GO_012(t *testing.T) {
	for _, tc := range []string{"startup_entry_no_args"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-012", tc) })
	}
}
