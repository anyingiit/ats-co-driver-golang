// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-010, REQ-SUG-011, REQ-SUG-012, REQ-SUG-013, REQ-SUG-014, REQ-SUG-015, REQ-SUG-016, REQ-SUG-017, REQ-SUG-018
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-010a; TBD-SUG-011a; TBD-SUG-012a; TBD-SUG-013a; TBD-SUG-014a; TBD-SUG-015a; TBD-SUG-016a; TBD-SUG-017a; TBD-SUG-018a (owner=app-server, phase=P3)
// GOLDEN: G-03, fixtures/mini-map
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-010 — bestStop 前置条件
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-010a; TBD-IF-SUG-010
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_010(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-010", "TBD-SUG-010a", "TBD-IF-SUG-010", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-011 — 候选池与设施过滤/DLC
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-011a; TBD-IF-SUG-011
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_011(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-011", "TBD-SUG-011a", "TBD-IF-SUG-011", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-012 — 路线候选 bbox/along/off/est 排序
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-012a; TBD-IF-SUG-012
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_012(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-012", "TBD-SUG-012a", "TBD-IF-SUG-012", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-013 — 燃料可达性过滤
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-013a; TBD-IF-SUG-013
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_013(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-013", "TBD-SUG-013a", "TBD-IF-SUG-013", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-014 — 休息可达性过滤
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-014a; TBD-IF-SUG-014
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_014(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-014", "TBD-SUG-014a", "TBD-IF-SUG-014", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-015 — Top5 真实路由与绕路评分
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-015a; TBD-IF-SUG-015
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_015(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-015", "TBD-SUG-015a", "TBD-IF-SUG-015", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-016 — 无路线最近 5 真实路由
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-016a; TBD-IF-SUG-016
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_016(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-016", "TBD-SUG-016a", "TBD-IF-SUG-016", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-017 — 站点命名与设施透传
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-017a; TBD-IF-SUG-017
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_017(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-017", "TBD-SUG-017a", "TBD-IF-SUG-017", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}

// REQ-SUG-018 — 候选路由失败容错
// IFACE: 05-interfaces/server.ts#BestStopService
// TBD: TBD-SUG-018a; TBD-IF-SUG-018
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_018(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-018", "TBD-SUG-018a", "TBD-IF-SUG-018", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"preconditions", "candidate_pool", "along_off_est", "reachability", "top5_detour", "req_specific"})
}
