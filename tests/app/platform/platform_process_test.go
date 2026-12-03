// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-PROC-001
// IFACE: docs/05-interfaces/platform.ts#GameProcessProbe
// TBD: TBD-PLAT-PROC-001
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-PROC-001
// IFACE: TBD-PLAT-PROC-001
// TBD: docs/05-interfaces/platform.ts#GameProcessProbe
func TestGoTestPLAT_PROC_001(t *testing.T) {
	for _, tc := range []string{"pgrep_running", "pgrep_not_running", "tasklist_running", "tasklist_error_false"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-PROC-001", tc) })
	}
}
