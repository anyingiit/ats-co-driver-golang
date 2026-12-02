// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-027, REQ-UIAPI-132, REQ-UIAPI-133
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-027a; TBD-UIAPI-132a; TBD-UIAPI-133a (owner=app-server, phase=P3)
// GOLDEN: G-01
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-027 — 通用 HTTP 约定（错误/JSON/缓存/500）
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-027a; TBD-IF-UIAPI-027
// GOLDEN: G-01
func TestGoTestServer_UIAPI_027(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-027", "TBD-UIAPI-027a", "TBD-IF-UIAPI-027", "L1", []string{"G-01"}, []string{"bad_json_400", "not_found_404", "method_405", "write_fail_500", "json_envelope", "req_specific"})
}

// REQ-UIAPI-132 — 序列化/大整数/JSON 兼容
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-132a; TBD-IF-UIAPI-132
// GOLDEN: G-01
func TestGoTestServer_UIAPI_132(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-132", "TBD-UIAPI-132a", "TBD-IF-UIAPI-132", "L1", []string{"G-01"}, []string{"bad_json_400", "not_found_404", "method_405", "write_fail_500", "json_envelope", "req_specific"})
}

// REQ-UIAPI-133 — 单位/坐标/时间约定
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-133a; TBD-IF-UIAPI-133
// GOLDEN: G-01
func TestGoTestServer_UIAPI_133(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-133", "TBD-UIAPI-133a", "TBD-IF-UIAPI-133", "L1", []string{"G-01"}, []string{"bad_json_400", "not_found_404", "method_405", "write_fail_500", "json_envelope", "req_specific"})
}
