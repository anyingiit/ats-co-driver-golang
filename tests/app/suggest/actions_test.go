// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-060, REQ-SUG-061, REQ-SUG-062, REQ-SUG-063, REQ-SUG-064
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-060a; TBD-SUG-061a; TBD-SUG-062a; TBD-SUG-063a; TBD-SUG-064a (owner=app-server, phase=P3)
// GOLDEN: G-09
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-060 — action:engine 状态机
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-060a; TBD-IF-SUG-060
// GOLDEN: G-09
func TestGoTestSUG_SUG_060(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-060", "TBD-SUG-060a", "TBD-IF-SUG-060", "L1", []string{"G-09"}, []string{"engine_sequence", "refuel_loop", "cancel_timeout", "press_hold", "failure_fallback", "req_specific"})
}

// REQ-SUG-061 — action:refuel 开始/停止/进度
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-061a; TBD-IF-SUG-061
// GOLDEN: G-09
func TestGoTestSUG_SUG_061(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-061", "TBD-SUG-061a", "TBD-IF-SUG-061", "L1", []string{"G-09"}, []string{"engine_sequence", "refuel_loop", "cancel_timeout", "press_hold", "failure_fallback", "req_specific"})
}

// REQ-SUG-062 — refuel 循环判据
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-062a; TBD-IF-SUG-062
// GOLDEN: G-09
func TestGoTestSUG_SUG_062(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-062", "TBD-SUG-062a", "TBD-IF-SUG-062", "L1", []string{"G-09"}, []string{"engine_sequence", "refuel_loop", "cancel_timeout", "press_hold", "failure_fallback", "req_specific"})
}

// REQ-SUG-063 — refuel 与引擎/暂停/断线交互
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-063a; TBD-IF-SUG-063
// GOLDEN: G-09
func TestGoTestSUG_SUG_063(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-063", "TBD-SUG-063a", "TBD-IF-SUG-063", "L1", []string{"G-09"}, []string{"engine_sequence", "refuel_loop", "cancel_timeout", "press_hold", "failure_fallback", "req_specific"})
}

// REQ-SUG-064 — 动作命令解析/无 ack/降级
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-SUG-064a; TBD-IF-SUG-064
// GOLDEN: G-09
func TestGoTestSUG_SUG_064(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-064", "TBD-SUG-064a", "TBD-IF-SUG-064", "L1", []string{"G-09"}, []string{"engine_sequence", "refuel_loop", "cancel_timeout", "press_hold", "failure_fallback", "req_specific"})
}
