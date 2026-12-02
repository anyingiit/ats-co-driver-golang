// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-FLOW-001, REQ-LAUNCH-FLOW-002, REQ-LAUNCH-FLOW-003, REQ-LAUNCH-FLOW-004, REQ-LAUNCH-FLOW-005, REQ-LAUNCH-FLOW-006, REQ-LAUNCH-FLOW-007
// IFACE: docs/05-interfaces/launcher.ts#LauncherFlow
// TBD: TBD-LAUNCH-FLOW-001, TBD-LAUNCH-FLOW-002, TBD-LAUNCH-FLOW-003, TBD-LAUNCH-FLOW-004, TBD-LAUNCH-FLOW-005, TBD-LAUNCH-FLOW-006, TBD-LAUNCH-FLOW-007
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-FLOW-001
// IFACE: TBD-LAUNCH-FLOW-001
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_001(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-001", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-002
// IFACE: TBD-LAUNCH-FLOW-002
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_002(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-002", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-003
// IFACE: TBD-LAUNCH-FLOW-003
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_003(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-003", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-004
// IFACE: TBD-LAUNCH-FLOW-004
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_004(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-004", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-005
// IFACE: TBD-LAUNCH-FLOW-005
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_005(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-005", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-006
// IFACE: TBD-LAUNCH-FLOW-006
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_006(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-006", tc) })
	}
}

// REQ: REQ-LAUNCH-FLOW-007
// IFACE: TBD-LAUNCH-FLOW-007
// TBD: docs/05-interfaces/launcher.ts#LauncherFlow
func TestGoTestLAUNCH_FLOW_007(t *testing.T) {
	for _, tc := range []string{"banner_and_order", "port_env_default", "already_running_2xx", "already_running_timeout", "main_exception_continue", "server_exit_propagation"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-FLOW-007", tc) })
	}
}
