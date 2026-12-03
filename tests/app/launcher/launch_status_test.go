// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-STATE-001, REQ-LAUNCH-STATE-002, REQ-LAUNCH-STATE-003, REQ-LAUNCH-STATE-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-001, TBD-LAUNCH-STATE-002, TBD-LAUNCH-STATE-003, TBD-LAUNCH-STATE-004
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-STATE-001
// IFACE: TBD-LAUNCH-STATE-001
// TBD: docs/05-interfaces/launcher.ts#LauncherStatusJson
func TestGoTestLAUNCH_STATE_001(t *testing.T) {
	for _, tc := range []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-STATE-001", tc) })
	}
}

// REQ: REQ-LAUNCH-STATE-002
// IFACE: TBD-LAUNCH-STATE-002
// TBD: docs/05-interfaces/launcher.ts#LauncherStatusJson
func TestGoTestLAUNCH_STATE_002(t *testing.T) {
	for _, tc := range []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-STATE-002", tc) })
	}
}

// REQ: REQ-LAUNCH-STATE-003
// IFACE: TBD-LAUNCH-STATE-003
// TBD: docs/05-interfaces/launcher.ts#LauncherStatusJson
func TestGoTestLAUNCH_STATE_003(t *testing.T) {
	for _, tc := range []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-STATE-003", tc) })
	}
}

// REQ: REQ-LAUNCH-STATE-004
// IFACE: TBD-LAUNCH-STATE-004
// TBD: docs/05-interfaces/launcher.ts#LauncherStatusJson
func TestGoTestLAUNCH_STATE_004(t *testing.T) {
	for _, tc := range []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-STATE-004", tc) })
	}
}
