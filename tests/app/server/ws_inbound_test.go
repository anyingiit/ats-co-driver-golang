// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-113, REQ-UIAPI-114, REQ-UIAPI-115, REQ-UIAPI-120
// IFACE: 05-interfaces/web.ts#ClientProtocol
// TBD: TBD-UIAPI-113a; TBD-UIAPI-114a; TBD-UIAPI-115a; TBD-UIAPI-120a (owner=app-server, phase=P3)
// GOLDEN: G-09
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-113 — 客户端 press 消息
// IFACE: 05-interfaces/web.ts#ClientProtocol
// TBD: TBD-UIAPI-113a; TBD-IF-UIAPI-113
// GOLDEN: G-09
func TestGoTestServer_UIAPI_113(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-113", "TBD-UIAPI-113a", "TBD-IF-UIAPI-113", "L1", []string{"G-09"}, []string{"press", "action_engine", "action_refuel", "state_posbearing_extension", "invalid_ignore", "req_specific"})
}

// REQ-UIAPI-114 — 客户端 action:engine
// IFACE: 05-interfaces/web.ts#ClientProtocol
// TBD: TBD-UIAPI-114a; TBD-IF-UIAPI-114
// GOLDEN: G-09
func TestGoTestServer_UIAPI_114(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-114", "TBD-UIAPI-114a", "TBD-IF-UIAPI-114", "L1", []string{"G-09"}, []string{"press", "action_engine", "action_refuel", "state_posbearing_extension", "invalid_ignore", "req_specific"})
}

// REQ-UIAPI-115 — 客户端 action:refuel
// IFACE: 05-interfaces/web.ts#ClientProtocol
// TBD: TBD-UIAPI-115a; TBD-IF-UIAPI-115
// GOLDEN: G-09
func TestGoTestServer_UIAPI_115(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-115", "TBD-UIAPI-115a", "TBD-IF-UIAPI-115", "L1", []string{"G-09"}, []string{"press", "action_engine", "action_refuel", "state_posbearing_extension", "invalid_ignore", "req_specific"})
}

// REQ-UIAPI-120 — state.posBearing（REQ-BUG-2）
// IFACE: 05-interfaces/web.ts#ClientProtocol
// TBD: TBD-UIAPI-120a; TBD-IF-UIAPI-120
// GOLDEN: G-09
func TestGoTestServer_UIAPI_120(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-120", "TBD-UIAPI-120a", "TBD-IF-UIAPI-120", "L1", []string{"G-09"}, []string{"press", "action_engine", "action_refuel", "state_posbearing_extension", "invalid_ignore", "req_specific"})
}
