// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-VOICE-001, REQ-LAUNCH-VOICE-002, REQ-LAUNCH-VOICE-003, REQ-LAUNCH-VOICE-004
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-001, TBD-LAUNCH-VOICE-002, TBD-LAUNCH-VOICE-003, TBD-LAUNCH-VOICE-004
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-VOICE-001
// IFACE: TBD-LAUNCH-VOICE-001
// TBD: docs/05-interfaces/launcher.ts#VoiceDownloader
func TestGoTestLAUNCH_VOICE_001(t *testing.T) {
	for _, tc := range []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-VOICE-001", tc) })
	}
}

// REQ: REQ-LAUNCH-VOICE-002
// IFACE: TBD-LAUNCH-VOICE-002
// TBD: docs/05-interfaces/launcher.ts#VoiceDownloader
func TestGoTestLAUNCH_VOICE_002(t *testing.T) {
	for _, tc := range []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-VOICE-002", tc) })
	}
}

// REQ: REQ-LAUNCH-VOICE-003
// IFACE: TBD-LAUNCH-VOICE-003
// TBD: docs/05-interfaces/launcher.ts#VoiceDownloader
func TestGoTestLAUNCH_VOICE_003(t *testing.T) {
	for _, tc := range []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-VOICE-003", tc) })
	}
}

// REQ: REQ-LAUNCH-VOICE-004
// IFACE: TBD-LAUNCH-VOICE-004
// TBD: docs/05-interfaces/launcher.ts#VoiceDownloader
func TestGoTestLAUNCH_VOICE_004(t *testing.T) {
	for _, tc := range []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-VOICE-004", tc) })
	}
}
