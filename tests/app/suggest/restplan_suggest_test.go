// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-040, REQ-SUG-041, REQ-SUG-042, REQ-SUG-043, REQ-SUG-044
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-040a; TBD-SUG-041a; TBD-SUG-042a; TBD-SUG-043a; TBD-SUG-044a (owner=app-server, phase=P3)
// GOLDEN: G-03, fixtures/mini-map
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-040 — restPlan 消费契约
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-040a; TBD-IF-SUG-040
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_040(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-040", "TBD-SUG-040a", "TBD-IF-SUG-040", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"restplan_required", "spare_wait", "route_aware", "reason_variants", "auto_accept", "req_specific"})
}

// REQ-SUG-041 — rest-plan 建议触发条件
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-041a; TBD-IF-SUG-041
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_041(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-041", "TBD-SUG-041a", "TBD-IF-SUG-041", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"restplan_required", "spare_wait", "route_aware", "reason_variants", "auto_accept", "req_specific"})
}

// REQ-SUG-042 — rest-plan 建议字段构造/三种 reason
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-042a; TBD-IF-SUG-042
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_042(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-042", "TBD-SUG-042a", "TBD-IF-SUG-042", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"restplan_required", "spare_wait", "route_aware", "reason_variants", "auto_accept", "req_specific"})
}

// REQ-SUG-043 — rest-plan auto 接受
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-043a; TBD-IF-SUG-043
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_043(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-043", "TBD-SUG-043a", "TBD-IF-SUG-043", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"restplan_required", "spare_wait", "route_aware", "reason_variants", "auto_accept", "req_specific"})
}

// REQ-SUG-044 — 无 plan 回退 bestStop rest
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-044a; TBD-IF-SUG-044
// GOLDEN: G-03, fixtures/mini-map
func TestGoTestSUG_SUG_044(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-044", "TBD-SUG-044a", "TBD-IF-SUG-044", "L1", []string{"G-03", "fixtures/mini-map"}, []string{"restplan_required", "spare_wait", "route_aware", "reason_variants", "auto_accept", "req_specific"})
}
