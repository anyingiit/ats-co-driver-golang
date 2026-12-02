// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-CLEANUP-01, REQ-SUG-CLEANUP-02, REQ-SUG-CLEANUP-03, REQ-SUG-CLEANUP-04, REQ-SUG-CLEANUP-05, REQ-SUG-CLEANUP-06, REQ-SUG-CLEANUP-07, REQ-SUG-CLEANUP-08
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-01a; TBD-SUG-CLEANUP-02a; TBD-SUG-CLEANUP-03a; TBD-SUG-CLEANUP-04a; TBD-SUG-CLEANUP-05a; TBD-SUG-CLEANUP-06a; TBD-SUG-CLEANUP-07a; TBD-SUG-CLEANUP-08a (owner=app-server, phase=P3)
// GOLDEN: G-09
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-CLEANUP-01 — checkNeeds 无重入保护
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-01a; TBD-IF-SUG-CLEANUP-01
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_01(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-01", "TBD-SUG-CLEANUP-01a", "TBD-IF-SUG-CLEANUP-01", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-02 — 手动 /api/suggest 绕过模式/quiet/单实例
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-02a; TBD-IF-SUG-CLEANUP-02
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_02(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-02", "TBD-SUG-CLEANUP-02a", "TBD-IF-SUG-CLEANUP-02", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-03 — 陈旧建议（路线变化后不刷新）
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-03a; TBD-IF-SUG-CLEANUP-03
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_03(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-03", "TBD-SUG-CLEANUP-03a", "TBD-IF-SUG-CLEANUP-03", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-04 — accept 后 replan 失败无回滚
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-04a; TBD-IF-SUG-CLEANUP-04
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_04(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-04", "TBD-SUG-CLEANUP-04a", "TBD-IF-SUG-CLEANUP-04", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-05 — 建议/dismiss/quiet 不持久化
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-05a; TBD-IF-SUG-CLEANUP-05
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_05(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-05", "TBD-SUG-CLEANUP-05a", "TBD-IF-SUG-CLEANUP-05", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-06 — auto 模式无对象广播（客户端不可见）
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-06a; TBD-IF-SUG-CLEANUP-06
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_06(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-06", "TBD-SUG-CLEANUP-06a", "TBD-IF-SUG-CLEANUP-06", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-07 — 候选路由串行 top5（延迟/无超时）
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-07a; TBD-IF-SUG-CLEANUP-07
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_07(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-07", "TBD-SUG-CLEANUP-07a", "TBD-IF-SUG-CLEANUP-07", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}

// REQ-SUG-CLEANUP-08 — detour 90 阈值/单位易误解 + Q1 崩溃风险
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CLEANUP-08a; TBD-IF-SUG-CLEANUP-08
// GOLDEN: G-09
func TestGoTestSUG_SUG_CLEANUP_08(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-CLEANUP-08", "TBD-SUG-CLEANUP-08a", "TBD-IF-SUG-CLEANUP-08", "L1", []string{"G-09"}, []string{"legacy_text", "tbd_sug_cleanup", "documented_gap", "p5_real_map", "p5_timing", "req_specific"})
}
