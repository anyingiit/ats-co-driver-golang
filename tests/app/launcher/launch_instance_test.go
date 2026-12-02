// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-GO-007
// IFACE: docs/05-interfaces/launcher.ts#ConnectProbe
// TBD: TBD-LAUNCH-GO-007a
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-GO-007
// IFACE: TBD-LAUNCH-GO-007a
// TBD: docs/05-interfaces/launcher.ts#ConnectProbe
func TestGoTestLAUNCH_GO_007(t *testing.T) {
	for _, tc := range []string{"lock_file_live", "lock_file_stale", "connect_shape_mismatch", "double_start_exit0"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-007", tc) })
	}
}
