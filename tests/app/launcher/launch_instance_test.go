// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-GO-007
// IFACE: docs/05-interfaces/launcher.ts#ConnectProbe
// TBD: TBD-LAUNCH-GO-007a
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-GO-007
// IFACE: docs/05-interfaces/launcher.ts#ConnectProbe
// TBD: TBD-LAUNCH-GO-007a
func TestGoTestLAUNCH_GO_007(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GO-007", "TBD-LAUNCH-GO-007a", "docs/05-interfaces/launcher.ts#ConnectProbe", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"lock_file_live", "lock_file_stale", "connect_shape_mismatch", "double_start_exit0"})
}
