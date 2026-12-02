// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-STATE-001, REQ-LAUNCH-STATE-002, REQ-LAUNCH-STATE-003, REQ-LAUNCH-STATE-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-001, TBD-LAUNCH-STATE-002, TBD-LAUNCH-STATE-003, TBD-LAUNCH-STATE-004
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-STATE-001
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-001
func TestGoTestLAUNCH_STATE_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-STATE-001", "TBD-LAUNCH-STATE-001", "docs/05-interfaces/launcher.ts#LauncherStatusJson", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"})
}

// REQ: REQ-LAUNCH-STATE-002
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-002
func TestGoTestLAUNCH_STATE_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-STATE-002", "TBD-LAUNCH-STATE-002", "docs/05-interfaces/launcher.ts#LauncherStatusJson", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"})
}

// REQ: REQ-LAUNCH-STATE-003
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-003
func TestGoTestLAUNCH_STATE_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-STATE-003", "TBD-LAUNCH-STATE-003", "docs/05-interfaces/launcher.ts#LauncherStatusJson", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"})
}

// REQ: REQ-LAUNCH-STATE-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherStatusJson
// TBD: TBD-LAUNCH-STATE-004
func TestGoTestLAUNCH_STATE_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-STATE-004", "TBD-LAUNCH-STATE-004", "docs/05-interfaces/launcher.ts#LauncherStatusJson", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"initial_status_json", "step_transitions", "error_three_states", "report_url_three_states"})
}
