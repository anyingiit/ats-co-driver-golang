// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-GO-008
// IFACE: docs/05-interfaces/launcher.ts#LauncherExit
// TBD: TBD-LAUNCH-GO-008a
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-GO-008
// IFACE: TBD-LAUNCH-GO-008a
// TBD: docs/05-interfaces/launcher.ts#LauncherExit
func TestGoTestLAUNCH_GO_008(t *testing.T) {
	for _, tc := range []string{"sigterm_exit0", "second_signal_130", "panic_recover_exit1", "exit_code_matrix"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GO-008", tc) })
	}
}
