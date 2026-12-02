// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-001, REQ-SUG-002, REQ-SUG-003, REQ-SUG-004, REQ-SUG-005, REQ-SUG-006, REQ-SUG-007, REQ-SUG-008
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-001a; TBD-SUG-002a; TBD-SUG-003a; TBD-SUG-004a; TBD-SUG-005a; TBD-SUG-006a; TBD-SUG-007a; TBD-SUG-008a (owner=app-server, phase=P3)
// GOLDEN: fixtures/mini-map
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-001 — 建议模式 off/ask/auto
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-001a; TBD-IF-SUG-001
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_001(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-001", "TBD-SUG-001a", "TBD-IF-SUG-001", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-002 — 需求检查门控/顺序/节流
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-002a; TBD-IF-SUG-002
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_002(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-002", "TBD-SUG-002a", "TBD-IF-SUG-002", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-003 — 燃料需求阈值
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-003a; TBD-IF-SUG-003
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_003(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-003", "TBD-SUG-003a", "TBD-IF-SUG-003", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-004 — 损伤需求阈值
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-004a; TBD-IF-SUG-004
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_004(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-004", "TBD-SUG-004a", "TBD-IF-SUG-004", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-005 — 休息需求阈值与 rest 偏好
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-005a; TBD-IF-SUG-005
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_005(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-005", "TBD-SUG-005a", "TBD-IF-SUG-005", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-006 — 候选设施偏好（fuel.prefer/rest.prefer）
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-006a; TBD-IF-SUG-006
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_006(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-006", "TBD-SUG-006a", "TBD-IF-SUG-006", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-007 — Enter 动作提示开关
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-007a; TBD-IF-SUG-007
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_007(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-007", "TBD-SUG-007a", "TBD-IF-SUG-007", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}

// REQ-SUG-008 — 语音/事件开关
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-008a; TBD-IF-SUG-008
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_008(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-008", "TBD-SUG-008a", "TBD-IF-SUG-008", "L1", []string{"fixtures/mini-map"}, []string{"mode_off", "mode_ask", "mode_auto", "hello_settings", "quiet_suppressed", "req_specific"})
}
