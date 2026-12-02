// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-134
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-134a (owner=app-server, phase=P3)
// GOLDEN: fixtures/mini-map, G-05
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-134 — DLC 探测与 mapdata 重建
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-134a; TBD-IF-UIAPI-134
// GOLDEN: fixtures/mini-map, G-05
func TestGoTestServer_UIAPI_134(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-134", "TBD-UIAPI-134a", "TBD-IF-UIAPI-134", "L1", []string{"fixtures/mini-map", "G-05"}, []string{"map_load", "graph_read", "dlc_rebuild", "mapdata_broadcast", "tile_cache_etag", "req_specific"})
}
