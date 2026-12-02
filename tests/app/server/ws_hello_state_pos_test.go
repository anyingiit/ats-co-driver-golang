// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-101, REQ-UIAPI-102, REQ-UIAPI-103, REQ-UIAPI-104, REQ-UIAPI-116, REQ-UIAPI-117, REQ-UIAPI-118
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-101a; TBD-UIAPI-102a; TBD-UIAPI-103a; TBD-UIAPI-104a; TBD-UIAPI-116a; TBD-UIAPI-117a; TBD-UIAPI-118a (owner=app-server, phase=P3)
// GOLDEN: G-09, fixtures/telemetry
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-101 — WS 升级与连接生命周期
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-101a; TBD-IF-UIAPI-101
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_101(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-101", "TBD-UIAPI-101a", "TBD-IF-UIAPI-101", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-102 — hello 消息
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-102a; TBD-IF-UIAPI-102
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_102(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-102", "TBD-UIAPI-102a", "TBD-IF-UIAPI-102", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-103 — state 快照消息（10 Hz）
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-103a; TBD-IF-UIAPI-103
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_103(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-103", "TBD-UIAPI-103a", "TBD-IF-UIAPI-103", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-104 — pos 消息（含 REQ-BUG-2 的 b）
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-104a; TBD-IF-UIAPI-104
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_104(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-104", "TBD-UIAPI-104a", "TBD-IF-UIAPI-104", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-116 — 消息顺序/频率/投递保证
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-116a; TBD-IF-UIAPI-116
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_116(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-116", "TBD-UIAPI-116a", "TBD-IF-UIAPI-116", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-117 — 非法/未知消息容忍
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-117a; TBD-IF-UIAPI-117
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_117(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-117", "TBD-UIAPI-117a", "TBD-IF-UIAPI-117", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}

// REQ-UIAPI-118 — 插件断线降级
// IFACE: 05-interfaces/web.ts#WsServerMessage
// TBD: TBD-UIAPI-118a; TBD-IF-UIAPI-118
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_UIAPI_118(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-118", "TBD-UIAPI-118a", "TBD-IF-UIAPI-118", "L1", []string{"G-09", "fixtures/telemetry"}, []string{"hello", "state_10hz", "pos_b_heading", "unknown_type_ignore", "client_lifecycle", "req_specific"})
}
