// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-GAME-001, REQ-PLAT-GAME-002, REQ-PLAT-GAME-003, REQ-PLAT-GAME-004, REQ-PLAT-GAME-005, REQ-PLAT-GAME-006, REQ-PLAT-GAME-007
// IFACE: docs/05-interfaces/platform.ts#GameLocator
// TBD: TBD-PLAT-GAME-001, TBD-PLAT-GAME-002, TBD-PLAT-GAME-003, TBD-PLAT-GAME-004, TBD-PLAT-GAME-005, TBD-PLAT-GAME-006, TBD-PLAT-GAME-007a
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-GAME-001
// IFACE: TBD-PLAT-GAME-001
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_001(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-001", tc) })
	}
}

// REQ: REQ-PLAT-GAME-002
// IFACE: TBD-PLAT-GAME-002
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_002(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-002", tc) })
	}
}

// REQ: REQ-PLAT-GAME-003
// IFACE: TBD-PLAT-GAME-003
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_003(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-003", tc) })
	}
}

// REQ: REQ-PLAT-GAME-004
// IFACE: TBD-PLAT-GAME-004
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_004(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-004", tc) })
	}
}

// REQ: REQ-PLAT-GAME-005
// IFACE: TBD-PLAT-GAME-005
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_005(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-005", tc) })
	}
}

// REQ: REQ-PLAT-GAME-006
// IFACE: TBD-PLAT-GAME-006
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_006(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-006", tc) })
	}
}

// REQ: REQ-PLAT-GAME-007
// IFACE: TBD-PLAT-GAME-007a
// TBD: docs/05-interfaces/platform.ts#GameLocator
func TestGoTestPLAT_GAME_007(t *testing.T) {
	for _, tc := range []string{"saved_dir_valid", "steam_install_dir", "library_folders_vdf", "appmanifest_fields", "guess_paths", "steam_error_logged", "not_found"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-GAME-007", tc) })
	}
}
