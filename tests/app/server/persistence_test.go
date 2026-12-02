// Package server_test — P3 UIAPI skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-UIAPI-121, REQ-UIAPI-122, REQ-UIAPI-123, REQ-UIAPI-124, REQ-UIAPI-125
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-121a; TBD-UIAPI-122a; TBD-UIAPI-123a; TBD-UIAPI-124a; TBD-UIAPI-125a (owner=app-server, phase=P3)
// GOLDEN: G-01
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-UIAPI-121 — settings.json 持久化
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-121a; TBD-IF-UIAPI-121
// GOLDEN: G-01
func TestGoTestServer_UIAPI_121(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-121", "TBD-UIAPI-121a", "TBD-IF-UIAPI-121", "L1", []string{"G-01"}, []string{"settings_default", "merge_deep", "favourites_crud", "job_windows", "atomic_write_corrupt", "req_specific"})
}

// REQ-UIAPI-122 — favourites.json 持久化
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-122a; TBD-IF-UIAPI-122
// GOLDEN: G-01
func TestGoTestServer_UIAPI_122(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-122", "TBD-UIAPI-122a", "TBD-IF-UIAPI-122", "L1", []string{"G-01"}, []string{"settings_default", "merge_deep", "favourites_crud", "job_windows", "atomic_write_corrupt", "req_specific"})
}

// REQ-UIAPI-123 — job-windows.json 持久化
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-123a; TBD-IF-UIAPI-123
// GOLDEN: G-01
func TestGoTestServer_UIAPI_123(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-123", "TBD-UIAPI-123a", "TBD-IF-UIAPI-123", "L1", []string{"G-01"}, []string{"settings_default", "merge_deep", "favourites_crud", "job_windows", "atomic_write_corrupt", "req_specific"})
}

// REQ-UIAPI-124 — 读写时机/合并/损坏回退/原子性
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-124a; TBD-IF-UIAPI-124
// GOLDEN: G-01
func TestGoTestServer_UIAPI_124(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-124", "TBD-UIAPI-124a", "TBD-IF-UIAPI-124", "L1", []string{"G-01"}, []string{"settings_default", "merge_deep", "favourites_crud", "job_windows", "atomic_write_corrupt", "req_specific"})
}

// REQ-UIAPI-125 — DATA_DIR/文件布局与多实例
// IFACE: 05-interfaces/server.ts#PersistenceService
// TBD: TBD-UIAPI-125a; TBD-IF-UIAPI-125
// GOLDEN: G-01
func TestGoTestServer_UIAPI_125(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-UIAPI-125", "TBD-UIAPI-125a", "TBD-IF-UIAPI-125", "L1", []string{"G-01"}, []string{"settings_default", "merge_deep", "favourites_crud", "job_windows", "atomic_write_corrupt", "req_specific"})
}
