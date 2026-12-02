// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-GO-008
// IFACE: docs/05-interfaces/launcher.ts#LauncherExit
// TBD: TBD-LAUNCH-GO-008a
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-GO-008
// IFACE: docs/05-interfaces/launcher.ts#LauncherExit
// TBD: TBD-LAUNCH-GO-008a
func TestGoTestLAUNCH_GO_008(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-008", "TBD-LAUNCH-GO-008a", "docs/05-interfaces/launcher.ts#LauncherExit", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"sigterm_exit0", "second_signal_130", "panic_recover_exit1", "exit_code_matrix"})
}
