// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-VOICE-001, REQ-PLAT-VOICE-002, REQ-PLAT-VOICE-003, REQ-PLAT-VOICE-004, REQ-PLAT-VOICE-005, REQ-PLAT-VOICE-006, REQ-PLAT-VOICE-007, REQ-PLAT-VOICE-008
// IFACE: docs/05-interfaces/platform.ts#PcVoice
// TBD: TBD-PLAT-VOICE-001, TBD-PLAT-VOICE-002, TBD-PLAT-VOICE-003, TBD-PLAT-VOICE-004, TBD-PLAT-VOICE-005, TBD-PLAT-VOICE-006, TBD-PLAT-VOICE-007, TBD-PLAT-VOICE-008
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-VOICE-001
// IFACE: TBD-PLAT-VOICE-001
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_001(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-001", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-002
// IFACE: TBD-PLAT-VOICE-002
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_002(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-002", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-003
// IFACE: TBD-PLAT-VOICE-003
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_003(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-003", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-004
// IFACE: TBD-PLAT-VOICE-004
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_004(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-004", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-005
// IFACE: TBD-PLAT-VOICE-005
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_005(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-005", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-006
// IFACE: TBD-PLAT-VOICE-006
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_006(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-006", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-007
// IFACE: TBD-PLAT-VOICE-007
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_007(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-007", tc) })
	}
}

// REQ: REQ-PLAT-VOICE-008
// IFACE: TBD-PLAT-VOICE-008
// TBD: docs/05-interfaces/platform.ts#PcVoice
func TestGoTestPLAT_VOICE_008(t *testing.T) {
	for _, tc := range []string{"list_models", "say_parse", "say_retry_truncation", "afplay_volume", "windows_voices", "voice_choice"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-VOICE-008", tc) })
	}
}
