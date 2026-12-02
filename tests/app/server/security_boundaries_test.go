// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-029, REQ-UIAPI-030, REQ-UIAPI-131, REQ-UIAPI-141
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-029a; TBD-UIAPI-030a; TBD-UIAPI-131a; TBD-UIAPI-141a (owner=app-server, phase=P3)
// GOLDEN: G-09
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-029 — LAN 地址生成规则
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-029a; TBD-IF-UIAPI-029
// GOLDEN: G-09
func TestGoTestServer_UIAPI_029(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-029", "TBD-UIAPI-029a", "TBD-IF-UIAPI-029", "L1", []string{"G-09"}, []string{"loopback_bind", "no_auth", "path_traversal", "input_limits", "data_dir_isolation", "req_specific"})
}

// REQ-UIAPI-030 — 端口/绑定/环境变量/启动就绪
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-030a; TBD-IF-UIAPI-030
// GOLDEN: G-09
func TestGoTestServer_UIAPI_030(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-030", "TBD-UIAPI-030a", "TBD-IF-UIAPI-030", "L1", []string{"G-09"}, []string{"loopback_bind", "no_auth", "path_traversal", "input_limits", "data_dir_isolation", "req_specific"})
}

// REQ-UIAPI-131 — 安全边界（LAN/无鉴权/路径/QR）
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-131a; TBD-IF-UIAPI-131
// GOLDEN: G-09
func TestGoTestServer_UIAPI_131(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-131", "TBD-UIAPI-131a", "TBD-IF-UIAPI-131", "L1", []string{"G-09"}, []string{"loopback_bind", "no_auth", "path_traversal", "input_limits", "data_dir_isolation", "req_specific"})
}

// REQ-UIAPI-141 — 名称/输入截断与长度限制
// IFACE: 05-interfaces/server.ts#DashboardHttpApi
// TBD: TBD-UIAPI-141a; TBD-IF-UIAPI-141
// GOLDEN: G-09
func TestGoTestServer_UIAPI_141(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-141", "TBD-UIAPI-141a", "TBD-IF-UIAPI-141", "L1", []string{"G-09"}, []string{"loopback_bind", "no_auth", "path_traversal", "input_limits", "data_dir_isolation", "req_specific"})
}
