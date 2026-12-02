// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-020, REQ-SUG-021, REQ-SUG-022, REQ-SUG-023, REQ-SUG-024, REQ-SUG-025
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-020a; TBD-SUG-021a; TBD-SUG-022a; TBD-SUG-023a; TBD-SUG-024a; TBD-SUG-025a (owner=app-server, phase=P3)
// GOLDEN: fixtures/mini-map
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-020 — Suggestion schema 与 nodeUid 剥离
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-020a; TBD-IF-SUG-020
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_020(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-020", "TBD-SUG-020a", "TBD-IF-SUG-020", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}

// REQ-SUG-021 — 建议 id/reason/stop 字段生成
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-021a; TBD-IF-SUG-021
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_021(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-021", "TBD-SUG-021a", "TBD-IF-SUG-021", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}

// REQ-SUG-022 — reason 文案目录
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-022a; TBD-IF-SUG-022
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_022(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-022", "TBD-SUG-022a", "TBD-IF-SUG-022", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}

// REQ-SUG-023 — 建议语音文本生成规则
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-023a; TBD-IF-SUG-023
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_023(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-023", "TBD-SUG-023a", "TBD-IF-SUG-023", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}

// REQ-SUG-024 — stop 单位（distance/duration/detour/detail）
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-024a; TBD-IF-SUG-024
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_024(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-024", "TBD-SUG-024a", "TBD-IF-SUG-024", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}

// REQ-SUG-025 — hello 重发与 suggestion 广播
// IFACE: 05-interfaces/server.ts#Suggestion
// TBD: TBD-SUG-025a; TBD-IF-SUG-025
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_025(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-025", "TBD-SUG-025a", "TBD-IF-SUG-025", "L1", []string{"fixtures/mini-map"}, []string{"schema_nodeuid_strip", "id_reason_stop", "reason_catalog", "voice_text", "units", "req_specific"})
}
