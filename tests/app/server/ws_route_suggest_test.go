// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-105, REQ-UIAPI-106, REQ-UIAPI-107, REQ-UIAPI-108, REQ-UIAPI-109, REQ-UIAPI-110, REQ-UIAPI-111, REQ-UIAPI-112, REQ-UIAPI-119, REQ-UIAPI-135, REQ-UIAPI-136, REQ-UIAPI-137, REQ-UIAPI-138
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-105a; TBD-UIAPI-106a; TBD-UIAPI-107a; TBD-UIAPI-108a; TBD-UIAPI-109a; TBD-UIAPI-110a; TBD-UIAPI-111a; TBD-UIAPI-112a; TBD-UIAPI-119a; TBD-UIAPI-135a; TBD-UIAPI-136a; TBD-UIAPI-137a; TBD-UIAPI-138a (owner=app-server, phase=P3)
// GOLDEN: G-03, G-04
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-105 — route 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-105a; TBD-IF-UIAPI-105
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_105(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-105", "TBD-UIAPI-105a", "TBD-IF-UIAPI-105", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-106 — suggestion 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-106a; TBD-IF-UIAPI-106
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_106(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-106", "TBD-UIAPI-106a", "TBD-IF-UIAPI-106", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-107 — settings 广播消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-107a; TBD-IF-UIAPI-107
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_107(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-107", "TBD-UIAPI-107a", "TBD-IF-UIAPI-107", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-108 — arrived 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-108a; TBD-IF-UIAPI-108
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_108(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-108", "TBD-UIAPI-108a", "TBD-IF-UIAPI-108", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-109 — notice 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-109a; TBD-IF-UIAPI-109
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_109(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-109", "TBD-UIAPI-109a", "TBD-IF-UIAPI-109", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-110 — mapdata 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-110a; TBD-IF-UIAPI-110
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_110(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-110", "TBD-UIAPI-110a", "TBD-IF-UIAPI-110", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-111 — say 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-111a; TBD-IF-UIAPI-111
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_111(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-111", "TBD-UIAPI-111a", "TBD-IF-UIAPI-111", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-112 — refuel 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-112a; TBD-IF-UIAPI-112
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_112(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-112", "TBD-UIAPI-112a", "TBD-IF-UIAPI-112", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-119 — 语音输出选择与 say 边界
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-119a; TBD-IF-UIAPI-119
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_119(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-119", "TBD-UIAPI-119a", "TBD-IF-UIAPI-119", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-135 — 状态定时器与频率
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-135a; TBD-IF-UIAPI-135
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_135(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-135", "TBD-UIAPI-135a", "TBD-IF-UIAPI-135", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-136 — 建议生命周期（dismiss/quiet/auto）
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-136a; TBD-IF-UIAPI-136
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_136(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-136", "TBD-UIAPI-136a", "TBD-IF-UIAPI-136", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-137 — 到达/过站事件触发边界
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-137a; TBD-IF-UIAPI-137
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_137(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-137", "TBD-UIAPI-137a", "TBD-IF-UIAPI-137", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}

// REQ-UIAPI-138 — 语音文本来源边界（与 REQ-NAV）
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-138a; TBD-IF-UIAPI-138
// GOLDEN: G-03, G-04
func TestGoTestServer_UIAPI_138(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-138", "TBD-UIAPI-138a", "TBD-IF-UIAPI-138", "L1", []string{"G-03", "G-04"}, []string{"route_message", "suggestion_message", "notice_arrived", "say_refuel", "mapdata_settings", "req_specific"})
}
