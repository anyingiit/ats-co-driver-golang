// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-PROC-001
// IFACE: docs/05-interfaces/platform.ts#GameProcessProbe
// TBD: TBD-PLAT-PROC-001
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-PROC-001
// IFACE: docs/05-interfaces/platform.ts#GameProcessProbe
// TBD: TBD-PLAT-PROC-001
func TestGoTestPLAT_PROC_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-PROC-001", "TBD-PLAT-PROC-001", "docs/05-interfaces/platform.ts#GameProcessProbe", []string{"APP-01"}, []string{"pgrep_running", "pgrep_not_running", "tasklist_running", "tasklist_error_false"})
}
