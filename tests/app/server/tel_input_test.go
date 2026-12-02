// Package server_test — P3 TEL skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-TEL-060, REQ-TEL-061, REQ-TEL-062, REQ-TEL-063, REQ-TEL-064
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-060a; TBD-TEL-061a; TBD-TEL-062a; TBD-TEL-063a; TBD-TEL-064a (owner=app-server, phase=P3)
// GOLDEN: G-09
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-TEL-060 — dashboard press 转发
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-060a; TBD-IF-TEL-060
// GOLDEN: G-09
func TestGoTestServer_TEL_060(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-060", "TBD-TEL-060a", "TBD-IF-TEL-060", "L0", []string{"G-09"}, []string{"press_forward", "hold_clamp", "plugin_open_only", "refuel_press", "engine_sequence", "req_specific"})
}

// REQ-TEL-061 — action:engine 状态机
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-061a; TBD-IF-TEL-061
// GOLDEN: G-09
func TestGoTestServer_TEL_061(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-061", "TBD-TEL-061a", "TBD-IF-TEL-061", "L0", []string{"G-09"}, []string{"press_forward", "hold_clamp", "plugin_open_only", "refuel_press", "engine_sequence", "req_specific"})
}

// REQ-TEL-062 — action:refuel 状态机
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-062a; TBD-IF-TEL-062
// GOLDEN: G-09
func TestGoTestServer_TEL_062(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-062", "TBD-TEL-062a", "TBD-IF-TEL-062", "L0", []string{"G-09"}, []string{"press_forward", "hold_clamp", "plugin_open_only", "refuel_press", "engine_sequence", "req_specific"})
}

// REQ-TEL-063 — 输入命令降级（无插件/无 ack/超时）
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-063a; TBD-IF-TEL-063
// GOLDEN: G-09
func TestGoTestServer_TEL_063(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-063", "TBD-TEL-063a", "TBD-IF-TEL-063", "L0", []string{"G-09"}, []string{"press_forward", "hold_clamp", "plugin_open_only", "refuel_press", "engine_sequence", "req_specific"})
}

// REQ-TEL-064 — 输入信任与净化
// IFACE: 05-interfaces/server.ts#ControlsService
// TBD: TBD-TEL-064a; TBD-IF-TEL-064
// GOLDEN: G-09
func TestGoTestServer_TEL_064(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-064", "TBD-TEL-064a", "TBD-IF-TEL-064", "L0", []string{"G-09"}, []string{"press_forward", "hold_clamp", "plugin_open_only", "refuel_press", "engine_sequence", "req_specific"})
}
