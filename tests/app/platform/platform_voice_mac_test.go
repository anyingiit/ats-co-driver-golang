// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-MAC-001, REQ-PLAT-MAC-002, REQ-PLAT-MAC-003, REQ-PLAT-MAC-004, REQ-PLAT-MAC-005, REQ-PLAT-MAC-006, REQ-PLAT-MAC-007, REQ-PLAT-MAC-008
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-001, TBD-PLAT-MAC-002, TBD-PLAT-MAC-003, TBD-PLAT-MAC-004, TBD-PLAT-MAC-005, TBD-PLAT-MAC-006, TBD-PLAT-MAC-007, TBD-PLAT-MAC-008
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-MAC-001
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-001
func TestGoTestPLAT_MAC_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-001", "TBD-PLAT-MAC-001", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-002
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-002
func TestGoTestPLAT_MAC_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-002", "TBD-PLAT-MAC-002", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-003
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-003
func TestGoTestPLAT_MAC_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-003", "TBD-PLAT-MAC-003", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-004
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-004
func TestGoTestPLAT_MAC_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-004", "TBD-PLAT-MAC-004", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-005
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-005
func TestGoTestPLAT_MAC_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-005", "TBD-PLAT-MAC-005", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-006
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-006
func TestGoTestPLAT_MAC_006(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-006", "TBD-PLAT-MAC-006", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-007
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-007
func TestGoTestPLAT_MAC_007(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-007", "TBD-PLAT-MAC-007", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}

// REQ: REQ-PLAT-MAC-008
// IFACE: docs/05-interfaces/platform.ts#MacSystemVoice
// TBD: TBD-PLAT-MAC-008
func TestGoTestPLAT_MAC_008(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-MAC-008", "TBD-PLAT-MAC-008", "docs/05-interfaces/platform.ts#MacSystemVoice", []string{"APP-05"}, []string{"say_list_parse", "say_synthesis_args", "say_retry_missing_voice", "afplay_playback", "afplay_kill_previous", "urgent_kill_say"})
}
