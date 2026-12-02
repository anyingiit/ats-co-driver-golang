// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-HOME-001, REQ-LAUNCH-HOME-002, REQ-LAUNCH-HOME-003
// IFACE: docs/05-interfaces/launcher.ts#UserDataLayout
// TBD: TBD-LAUNCH-HOME-001, TBD-LAUNCH-HOME-002, TBD-LAUNCH-HOME-003
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-HOME-001
// IFACE: TBD-LAUNCH-HOME-001
// TBD: docs/05-interfaces/launcher.ts#UserDataLayout
func TestGoTestLAUNCH_HOME_001(t *testing.T) {
	for _, tc := range []string{"create_layout", "launcher_log_format", "log_files_paths"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-HOME-001", tc) })
	}
}

// REQ: REQ-LAUNCH-HOME-002
// IFACE: TBD-LAUNCH-HOME-002
// TBD: docs/05-interfaces/launcher.ts#UserDataLayout
func TestGoTestLAUNCH_HOME_002(t *testing.T) {
	for _, tc := range []string{"create_layout", "launcher_log_format", "log_files_paths"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-HOME-002", tc) })
	}
}

// REQ: REQ-LAUNCH-HOME-003
// IFACE: TBD-LAUNCH-HOME-003
// TBD: docs/05-interfaces/launcher.ts#UserDataLayout
func TestGoTestLAUNCH_HOME_003(t *testing.T) {
	for _, tc := range []string{"create_layout", "launcher_log_format", "log_files_paths"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-HOME-003", tc) })
	}
}
