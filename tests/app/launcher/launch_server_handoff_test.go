// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-SERVER-001, REQ-LAUNCH-SERVER-002, REQ-LAUNCH-SERVER-003, REQ-LAUNCH-SERVER-004, REQ-LAUNCH-SERVER-005
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-001, TBD-LAUNCH-SERVER-002, TBD-LAUNCH-SERVER-003, TBD-LAUNCH-SERVER-004, TBD-LAUNCH-SERVER-005
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-SERVER-001
// IFACE: TBD-LAUNCH-SERVER-001
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_SERVER_001(t *testing.T) {
	for _, tc := range []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SERVER-001", tc) })
	}
}

// REQ: REQ-LAUNCH-SERVER-002
// IFACE: TBD-LAUNCH-SERVER-002
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_SERVER_002(t *testing.T) {
	for _, tc := range []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SERVER-002", tc) })
	}
}

// REQ: REQ-LAUNCH-SERVER-003
// IFACE: TBD-LAUNCH-SERVER-003
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_SERVER_003(t *testing.T) {
	for _, tc := range []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SERVER-003", tc) })
	}
}

// REQ: REQ-LAUNCH-SERVER-004
// IFACE: TBD-LAUNCH-SERVER-004
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_SERVER_004(t *testing.T) {
	for _, tc := range []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SERVER-004", tc) })
	}
}

// REQ: REQ-LAUNCH-SERVER-005
// IFACE: TBD-LAUNCH-SERVER-005
// TBD: docs/05-interfaces/launcher.ts#ServerHandoff
func TestGoTestLAUNCH_SERVER_005(t *testing.T) {
	for _, tc := range []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SERVER-005", tc) })
	}
}
