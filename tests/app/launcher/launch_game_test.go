// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-GAME-001, REQ-LAUNCH-GAME-002, REQ-LAUNCH-GAME-003, REQ-LAUNCH-GAME-004, REQ-LAUNCH-GAME-005
// IFACE: docs/05-interfaces/launcher.ts#GameStep
// TBD: TBD-LAUNCH-GAME-001, TBD-LAUNCH-GAME-002, TBD-LAUNCH-GAME-003, TBD-LAUNCH-GAME-004, TBD-LAUNCH-GAME-005
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-GAME-001
// IFACE: TBD-LAUNCH-GAME-001
// TBD: docs/05-interfaces/launcher.ts#GameStep
func TestGoTestLAUNCH_GAME_001(t *testing.T) {
	for _, tc := range []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GAME-001", tc) })
	}
}

// REQ: REQ-LAUNCH-GAME-002
// IFACE: TBD-LAUNCH-GAME-002
// TBD: docs/05-interfaces/launcher.ts#GameStep
func TestGoTestLAUNCH_GAME_002(t *testing.T) {
	for _, tc := range []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GAME-002", tc) })
	}
}

// REQ: REQ-LAUNCH-GAME-003
// IFACE: TBD-LAUNCH-GAME-003
// TBD: docs/05-interfaces/launcher.ts#GameStep
func TestGoTestLAUNCH_GAME_003(t *testing.T) {
	for _, tc := range []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GAME-003", tc) })
	}
}

// REQ: REQ-LAUNCH-GAME-004
// IFACE: TBD-LAUNCH-GAME-004
// TBD: docs/05-interfaces/launcher.ts#GameStep
func TestGoTestLAUNCH_GAME_004(t *testing.T) {
	for _, tc := range []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GAME-004", tc) })
	}
}

// REQ: REQ-LAUNCH-GAME-005
// IFACE: TBD-LAUNCH-GAME-005
// TBD: docs/05-interfaces/launcher.ts#GameStep
func TestGoTestLAUNCH_GAME_005(t *testing.T) {
	for _, tc := range []string{"read_launcher_json", "missing_corrupt_json", "find_game_dir_ok", "find_game_dir_fail", "game_docs_env"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-GAME-005", tc) })
	}
}
