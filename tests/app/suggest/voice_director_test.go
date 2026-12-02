// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-070, REQ-SUG-071, REQ-SUG-072, REQ-SUG-073
// IFACE: 05-interfaces/server.ts#VoiceDirector
// TBD: TBD-SUG-070a; TBD-SUG-071a; TBD-SUG-072a; TBD-SUG-073a (owner=app-server, phase=P3)
// GOLDEN: G-01
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-070 — 建议语音触发/通道
// IFACE: 05-interfaces/server.ts#VoiceDirector
// TBD: TBD-SUG-070a; TBD-IF-SUG-070
// GOLDEN: G-01
func TestGoTestSUG_SUG_070(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-070", "TBD-SUG-070a", "TBD-IF-SUG-070", "L1", []string{"G-01"}, []string{"phrase_select", "turn_lane", "roundabout", "early_call_5s", "sink_device_pc_off", "req_specific"})
}

// REQ-SUG-071 — 到达/过站语音
// IFACE: 05-interfaces/server.ts#VoiceDirector
// TBD: TBD-SUG-071a; TBD-IF-SUG-071
// GOLDEN: G-01
func TestGoTestSUG_SUG_071(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-071", "TBD-SUG-071a", "TBD-IF-SUG-071", "L1", []string{"G-01"}, []string{"phrase_select", "turn_lane", "roundabout", "early_call_5s", "sink_device_pc_off", "req_specific"})
}

// REQ-SUG-072 — arrived/suggestion/refuel 消息触发
// IFACE: 05-interfaces/server.ts#VoiceDirector
// TBD: TBD-SUG-072a; TBD-IF-SUG-072
// GOLDEN: G-01
func TestGoTestSUG_SUG_072(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-072", "TBD-SUG-072a", "TBD-IF-SUG-072", "L1", []string{"G-01"}, []string{"phrase_select", "turn_lane", "roundabout", "early_call_5s", "sink_device_pc_off", "req_specific"})
}

// REQ-SUG-073 — TTS/设备语音边界
// IFACE: 05-interfaces/server.ts#VoiceDirector
// TBD: TBD-SUG-073a; TBD-IF-SUG-073
// GOLDEN: G-01
func TestGoTestSUG_SUG_073(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-073", "TBD-SUG-073a", "TBD-IF-SUG-073", "L1", []string{"G-01"}, []string{"phrase_select", "turn_lane", "roundabout", "early_call_5s", "sink_device_pc_off", "req_specific"})
}
