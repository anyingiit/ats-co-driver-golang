// Package server_test — P3 TEL skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-TEL-055, REQ-TEL-056, REQ-TEL-057, REQ-TEL-058, REQ-TEL-059
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-055a; TBD-TEL-056a; TBD-TEL-057a; TBD-TEL-058a; TBD-TEL-059a (owner=app-server, phase=P3)
// GOLDEN: fixtures/telemetry, G-02
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-TEL-055 — state 快照组装与字段来源
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-055a; TBD-IF-TEL-055
// GOLDEN: fixtures/telemetry, G-02
func TestGoTestServer_TEL_055(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-055", "TBD-TEL-055a", "TBD-IF-TEL-055", "L1", []string{"fixtures/telemetry", "G-02"}, []string{"state_fields", "presence_null", "units", "truck_state", "events_recent5", "req_specific"})
}

// REQ-TEL-056 — ch/truck/game/events 透传规则（无裁剪）
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-056a; TBD-IF-TEL-056
// GOLDEN: fixtures/telemetry, G-02
func TestGoTestServer_TEL_056(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-056", "TBD-TEL-056a", "TBD-IF-TEL-056", "L1", []string{"fixtures/telemetry", "G-02"}, []string{"state_fields", "presence_null", "units", "truck_state", "events_recent5", "req_specific"})
}

// REQ-TEL-057 — null/省略语义与字段一致性
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-057a; TBD-IF-TEL-057
// GOLDEN: fixtures/telemetry, G-02
func TestGoTestServer_TEL_057(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-057", "TBD-TEL-057a", "TBD-IF-TEL-057", "L1", []string{"fixtures/telemetry", "G-02"}, []string{"state_fields", "presence_null", "units", "truck_state", "events_recent5", "req_specific"})
}

// REQ-TEL-058 — hello/事件消息与 state 的关系
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-058a; TBD-IF-TEL-058
// GOLDEN: fixtures/telemetry, G-02
func TestGoTestServer_TEL_058(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-058", "TBD-TEL-058a", "TBD-IF-TEL-058", "L1", []string{"fixtures/telemetry", "G-02"}, []string{"state_fields", "presence_null", "units", "truck_state", "events_recent5", "req_specific"})
}

// REQ-TEL-059 — 无 HTTP /state；/api/connect 状态外露
// IFACE: 05-interfaces/server.ts#DashboardState
// TBD: TBD-TEL-059a; TBD-IF-TEL-059
// GOLDEN: fixtures/telemetry, G-02
func TestGoTestServer_TEL_059(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-059", "TBD-TEL-059a", "TBD-IF-TEL-059", "L1", []string{"fixtures/telemetry", "G-02"}, []string{"state_fields", "presence_null", "units", "truck_state", "events_recent5", "req_specific"})
}
