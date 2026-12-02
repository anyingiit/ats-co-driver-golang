// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-HOME-001, REQ-LAUNCH-HOME-002, REQ-LAUNCH-HOME-003
// IFACE: docs/05-interfaces/launcher.ts#UserDataLayout
// TBD: TBD-LAUNCH-HOME-001, TBD-LAUNCH-HOME-002, TBD-LAUNCH-HOME-003
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-HOME-001
// IFACE: docs/05-interfaces/launcher.ts#UserDataLayout
// TBD: TBD-LAUNCH-HOME-001
func TestGoTestLAUNCH_HOME_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-HOME-001", "TBD-LAUNCH-HOME-001", "docs/05-interfaces/launcher.ts#UserDataLayout", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"create_layout", "launcher_log_format", "log_files_paths"})
}

// REQ: REQ-LAUNCH-HOME-002
// IFACE: docs/05-interfaces/launcher.ts#UserDataLayout
// TBD: TBD-LAUNCH-HOME-002
func TestGoTestLAUNCH_HOME_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-HOME-002", "TBD-LAUNCH-HOME-002", "docs/05-interfaces/launcher.ts#UserDataLayout", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"create_layout", "launcher_log_format", "log_files_paths"})
}

// REQ: REQ-LAUNCH-HOME-003
// IFACE: docs/05-interfaces/launcher.ts#UserDataLayout
// TBD: TBD-LAUNCH-HOME-003
func TestGoTestLAUNCH_HOME_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-HOME-003", "TBD-LAUNCH-HOME-003", "docs/05-interfaces/launcher.ts#UserDataLayout", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"create_layout", "launcher_log_format", "log_files_paths"})
}
