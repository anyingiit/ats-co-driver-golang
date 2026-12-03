// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-WIN-001, REQ-PLAT-WIN-002, REQ-PLAT-WIN-003, REQ-PLAT-WIN-004, REQ-PLAT-WIN-005, REQ-PLAT-WIN-006, REQ-PLAT-WIN-007, REQ-PLAT-WIN-008
// IFACE: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
// TBD: TBD-PLAT-WIN-001, TBD-PLAT-WIN-002, TBD-PLAT-WIN-003, TBD-PLAT-WIN-004, TBD-PLAT-WIN-005, TBD-PLAT-WIN-006, TBD-PLAT-WIN-007, TBD-PLAT-WIN-008
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-WIN-001
// IFACE: TBD-PLAT-WIN-001
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_001(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-001", tc) })
	}
}

// REQ: REQ-PLAT-WIN-002
// IFACE: TBD-PLAT-WIN-002
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_002(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-002", tc) })
	}
}

// REQ: REQ-PLAT-WIN-003
// IFACE: TBD-PLAT-WIN-003
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_003(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-003", tc) })
	}
}

// REQ: REQ-PLAT-WIN-004
// IFACE: TBD-PLAT-WIN-004
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_004(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-004", tc) })
	}
}

// REQ: REQ-PLAT-WIN-005
// IFACE: TBD-PLAT-WIN-005
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_005(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-005", tc) })
	}
}

// REQ: REQ-PLAT-WIN-006
// IFACE: TBD-PLAT-WIN-006
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_006(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-006", tc) })
	}
}

// REQ: REQ-PLAT-WIN-007
// IFACE: TBD-PLAT-WIN-007
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_007(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-007", tc) })
	}
}

// REQ: REQ-PLAT-WIN-008
// IFACE: TBD-PLAT-WIN-008
// TBD: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
func TestGoTestPLAT_WIN_008(t *testing.T) {
	for _, tc := range []string{"powershell_spawn_args", "voices_command", "speak_json_lines", "play_and_stop", "restart_on_error", "missing_stdio"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-WIN-008", tc) })
	}
}
