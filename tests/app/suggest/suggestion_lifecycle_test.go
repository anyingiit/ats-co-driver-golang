// Package suggest_test — P3 SUG skeleton (clean-room, RED-first).
// Domain: REQ-SUG (70) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-SUG-030, REQ-SUG-031, REQ-SUG-032, REQ-SUG-033, REQ-SUG-034, REQ-SUG-035, REQ-SUG-036
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-030a; TBD-SUG-031a; TBD-SUG-032a; TBD-SUG-033a; TBD-SUG-034a; TBD-SUG-035a; TBD-SUG-036a (owner=app-server, phase=P3)
// GOLDEN: fixtures/mini-map
package suggest_test

import (
	"testing"
)

// REQ-SUG-030 — 单实例与替换规则
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-030a; TBD-IF-SUG-030
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_030(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-030", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-031 — ask 模式
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-031a; TBD-IF-SUG-031
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_031(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-031", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-032 — auto 模式
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-032a; TBD-IF-SUG-032
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_032(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-032", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-033 — off 模式
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-033a; TBD-IF-SUG-033
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_033(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-033", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-034 — accept 副作用
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-034a; TBD-IF-SUG-034
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_034(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-034", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-035 — dismiss 副作用
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-035a; TBD-IF-SUG-035
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_035(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-035", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}

// REQ-SUG-036 — quietAfterStop 与到达影响
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-036a; TBD-IF-SUG-036
// GOLDEN: fixtures/mini-map
func TestGoTestSUG_SUG_036(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "REQ-SUG-036", []string{"fixtures/mini-map"}, []string{"single_instance", "ask_accept", "auto_accept", "dismiss", "quiet_after_stop", "req_specific"})
}
