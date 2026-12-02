// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-SERVER-001, REQ-LAUNCH-SERVER-002, REQ-LAUNCH-SERVER-003, REQ-LAUNCH-SERVER-004, REQ-LAUNCH-SERVER-005
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-001, TBD-LAUNCH-SERVER-002, TBD-LAUNCH-SERVER-003, TBD-LAUNCH-SERVER-004, TBD-LAUNCH-SERVER-005
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-SERVER-001
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-001
func TestGoTestLAUNCH_SERVER_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SERVER-001", "TBD-LAUNCH-SERVER-001", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"})
}

// REQ: REQ-LAUNCH-SERVER-002
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-002
func TestGoTestLAUNCH_SERVER_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SERVER-002", "TBD-LAUNCH-SERVER-002", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"})
}

// REQ: REQ-LAUNCH-SERVER-003
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-003
func TestGoTestLAUNCH_SERVER_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SERVER-003", "TBD-LAUNCH-SERVER-003", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"})
}

// REQ: REQ-LAUNCH-SERVER-004
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-004
func TestGoTestLAUNCH_SERVER_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SERVER-004", "TBD-LAUNCH-SERVER-004", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"})
}

// REQ: REQ-LAUNCH-SERVER-005
// IFACE: docs/05-interfaces/launcher.ts#ServerHandoff
// TBD: TBD-LAUNCH-SERVER-005
func TestGoTestLAUNCH_SERVER_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SERVER-005", "TBD-LAUNCH-SERVER-005", "docs/05-interfaces/launcher.ts#ServerHandoff", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"handoff_timing_1800", "spawn_argv_env", "ready_regex", "output_tee", "exit_code_propagation", "no_ready_timeout"})
}
