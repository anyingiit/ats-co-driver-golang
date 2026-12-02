// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-023, REQ-UIAPI-024, REQ-UIAPI-025, REQ-UIAPI-026, REQ-UIAPI-140
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-023a; TBD-UIAPI-024a; TBD-UIAPI-025a; TBD-UIAPI-026a; TBD-UIAPI-140a (owner=app-server, phase=P3)
// GOLDEN: G-05, G-06
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-023 — GET /tiles/:z/:x/:y.pbf
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-023a; TBD-IF-UIAPI-023
// GOLDEN: G-05, G-06
func TestGoTestServer_UIAPI_023(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-023", "TBD-UIAPI-023a", "TBD-IF-UIAPI-023", "L1", []string{"G-05", "G-06"}, []string{"static_mime", "path_traversal", "tiles_etag", "tiles_204_304", "sprites_maplibre", "req_specific"})
}

// REQ-UIAPI-024 — GET /sprites*
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-024a; TBD-IF-UIAPI-024
// GOLDEN: G-05, G-06
func TestGoTestServer_UIAPI_024(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-024", "TBD-UIAPI-024a", "TBD-IF-UIAPI-024", "L1", []string{"G-05", "G-06"}, []string{"static_mime", "path_traversal", "tiles_etag", "tiles_204_304", "sprites_maplibre", "req_specific"})
}

// REQ-UIAPI-025 — GET /maplibre/*
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-025a; TBD-IF-UIAPI-025
// GOLDEN: G-05, G-06
func TestGoTestServer_UIAPI_025(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-025", "TBD-UIAPI-025a", "TBD-IF-UIAPI-025", "L1", []string{"G-05", "G-06"}, []string{"static_mime", "path_traversal", "tiles_etag", "tiles_204_304", "sprites_maplibre", "req_specific"})
}

// REQ-UIAPI-026 — 静态 web 资源与 MIME
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-026a; TBD-IF-UIAPI-026
// GOLDEN: G-05, G-06
func TestGoTestServer_UIAPI_026(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-026", "TBD-UIAPI-026a", "TBD-IF-UIAPI-026", "L1", []string{"G-05", "G-06"}, []string{"static_mime", "path_traversal", "tiles_etag", "tiles_204_304", "sprites_maplibre", "req_specific"})
}

// REQ-UIAPI-140 — 瓦片缓存/ETag 语义
// IFACE: 05-interfaces/server.ts#MapRuntime
// TBD: TBD-UIAPI-140a; TBD-IF-UIAPI-140
// GOLDEN: G-05, G-06
func TestGoTestServer_UIAPI_140(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-140", "TBD-UIAPI-140a", "TBD-IF-UIAPI-140", "L1", []string{"G-05", "G-06"}, []string{"static_mime", "path_traversal", "tiles_etag", "tiles_204_304", "sprites_maplibre", "req_specific"})
}
