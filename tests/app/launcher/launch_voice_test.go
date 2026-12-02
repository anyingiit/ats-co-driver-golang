// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-VOICE-001, REQ-LAUNCH-VOICE-002, REQ-LAUNCH-VOICE-003, REQ-LAUNCH-VOICE-004
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-001, TBD-LAUNCH-VOICE-002, TBD-LAUNCH-VOICE-003, TBD-LAUNCH-VOICE-004
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-VOICE-001
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-001
func TestGoTestLAUNCH_VOICE_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-VOICE-001", "TBD-LAUNCH-VOICE-001", "docs/05-interfaces/launcher.ts#VoiceDownloader", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"})
}

// REQ: REQ-LAUNCH-VOICE-002
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-002
func TestGoTestLAUNCH_VOICE_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-VOICE-002", "TBD-LAUNCH-VOICE-002", "docs/05-interfaces/launcher.ts#VoiceDownloader", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"})
}

// REQ: REQ-LAUNCH-VOICE-003
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-003
func TestGoTestLAUNCH_VOICE_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-VOICE-003", "TBD-LAUNCH-VOICE-003", "docs/05-interfaces/launcher.ts#VoiceDownloader", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"})
}

// REQ: REQ-LAUNCH-VOICE-004
// IFACE: docs/05-interfaces/launcher.ts#VoiceDownloader
// TBD: TBD-LAUNCH-VOICE-004
func TestGoTestLAUNCH_VOICE_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-VOICE-004", "TBD-LAUNCH-VOICE-004", "docs/05-interfaces/launcher.ts#VoiceDownloader", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"ready_skip", "download_progress", "no_content_length", "part_cleanup", "download_failure_warn"})
}
