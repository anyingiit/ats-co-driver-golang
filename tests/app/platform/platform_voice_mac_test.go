// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-MAC-001, REQ-PLAT-MAC-002, REQ-PLAT-MAC-003, REQ-PLAT-MAC-004, REQ-PLAT-MAC-005, REQ-PLAT-MAC-006, REQ-PLAT-MAC-007, REQ-PLAT-MAC-008
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-001, TBD-PLAT-MAC-002, TBD-PLAT-MAC-003, TBD-PLAT-MAC-004, TBD-PLAT-MAC-005, TBD-PLAT-MAC-006, TBD-PLAT-MAC-007, TBD-PLAT-MAC-008
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-MAC-001
// IFACE: TBD-PLAT-MAC-001
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_001(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-001", tc) })
	}
}

// REQ: REQ-PLAT-MAC-002
// IFACE: TBD-PLAT-MAC-002
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_002(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-002", tc) })
	}
}

// REQ: REQ-PLAT-MAC-003
// IFACE: TBD-PLAT-MAC-003
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_003(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-003", tc) })
	}
}

// REQ: REQ-PLAT-MAC-004
// IFACE: TBD-PLAT-MAC-004
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_004(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-004", tc) })
	}
}

// REQ: REQ-PLAT-MAC-005
// IFACE: TBD-PLAT-MAC-005
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_005(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-005", tc) })
	}
}

// REQ: REQ-PLAT-MAC-006
// IFACE: TBD-PLAT-MAC-006
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_006(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-006", tc) })
	}
}

// REQ: REQ-PLAT-MAC-007
// IFACE: TBD-PLAT-MAC-007
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_007(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-007", tc) })
	}
}

// REQ: REQ-PLAT-MAC-008
// IFACE: TBD-PLAT-MAC-008
// TBD: docs/05-interfaces/platform.ts#MacSystemVoice
func TestGoTestPLAT_MAC_008(t *testing.T) {
	for _, tc := range []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-MAC-008", tc) })
	}
}
