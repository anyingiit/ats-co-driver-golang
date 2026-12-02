// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-050, REQ-SUG-051, REQ-SUG-052, REQ-SUG-053, REQ-SUG-054
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-050a; TBD-SUG-051a; TBD-SUG-052a; TBD-SUG-053a; TBD-SUG-054a (owner=app-server, phase=P3)
// GOLDEN: G-04, fixtures/mini-map
package suggest_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-SUG-050 — action prompt 触发条件
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-050a; TBD-IF-SUG-050
// GOLDEN: G-04, fixtures/mini-map
func TestGoTestSUG_SUG_050(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-050", "TBD-SUG-050a", "TBD-IF-SUG-050", "L1", []string{"G-04", "fixtures/mini-map"}, []string{"place_here", "company_spots", "engine_off", "job_place", "prompt_state_machine", "req_specific"})
}

// REQ-SUG-051 — spot 表生成与识别
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-051a; TBD-IF-SUG-051
// GOLDEN: G-04, fixtures/mini-map
func TestGoTestSUG_SUG_051(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-051", "TBD-SUG-051a", "TBD-IF-SUG-051", "L1", []string{"G-04", "fixtures/mini-map"}, []string{"place_here", "company_spots", "engine_off", "job_place", "prompt_state_machine", "req_specific"})
}

// REQ-SUG-052 — state.here schema 与 action 映射
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-052a; TBD-IF-SUG-052
// GOLDEN: G-04, fixtures/mini-map
func TestGoTestSUG_SUG_052(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-052", "TBD-SUG-052a", "TBD-IF-SUG-052", "L1", []string{"G-04", "fixtures/mini-map"}, []string{"place_here", "company_spots", "engine_off", "job_place", "prompt_state_machine", "req_specific"})
}

// REQ-SUG-053 — company spot 语义（Deliver/Load/Company/jobPlace）
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-053a; TBD-IF-SUG-053
// GOLDEN: G-04, fixtures/mini-map
func TestGoTestSUG_SUG_053(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-053", "TBD-SUG-053a", "TBD-IF-SUG-053", "L1", []string{"G-04", "fixtures/mini-map"}, []string{"place_here", "company_spots", "engine_off", "job_place", "prompt_state_machine", "req_specific"})
}

// REQ-SUG-054 — 非 company spot 命名/needEngineOff
// IFACE: 05-interfaces/server.ts#ActionPrompt
// TBD: TBD-SUG-054a; TBD-IF-SUG-054
// GOLDEN: G-04, fixtures/mini-map
func TestGoTestSUG_SUG_054(t *testing.T) {
	t.Helper()
	apptest.RunSUGSkeleton(t, "REQ-SUG-054", "TBD-SUG-054a", "TBD-IF-SUG-054", "L1", []string{"G-04", "fixtures/mini-map"}, []string{"place_here", "company_spots", "engine_off", "job_place", "prompt_state_machine", "req_specific"})
}
