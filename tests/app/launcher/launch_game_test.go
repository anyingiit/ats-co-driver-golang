// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-GAME-001, REQ-LAUNCH-GAME-002, REQ-LAUNCH-GAME-003, REQ-LAUNCH-GAME-004, REQ-LAUNCH-GAME-005
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-001, TBD-LAUNCH-GAME-002, TBD-LAUNCH-GAME-003, TBD-LAUNCH-GAME-004, TBD-LAUNCH-GAME-005
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-GAME-001
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-001
func TestGoTestLAUNCH_GAME_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GAME-001", "TBD-LAUNCH-GAME-001", "docs/05-interfaces/launcher.ts#GameStep", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"})
}

// REQ: REQ-LAUNCH-GAME-002
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-002
func TestGoTestLAUNCH_GAME_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GAME-002", "TBD-LAUNCH-GAME-002", "docs/05-interfaces/launcher.ts#GameStep", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"})
}

// REQ: REQ-LAUNCH-GAME-003
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-003
func TestGoTestLAUNCH_GAME_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GAME-003", "TBD-LAUNCH-GAME-003", "docs/05-interfaces/launcher.ts#GameStep", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"})
}

// REQ: REQ-LAUNCH-GAME-004
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-004
func TestGoTestLAUNCH_GAME_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GAME-004", "TBD-LAUNCH-GAME-004", "docs/05-interfaces/launcher.ts#GameStep", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"})
}

// REQ: REQ-LAUNCH-GAME-005
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-005
func TestGoTestLAUNCH_GAME_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-GAME-005", "TBD-LAUNCH-GAME-005", "docs/05-interfaces/launcher.ts#GameStep", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"})
}
