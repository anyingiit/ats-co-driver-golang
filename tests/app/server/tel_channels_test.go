// Package server_test — P3 TEL skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-TEL-010, REQ-TEL-011, REQ-TEL-012, REQ-TEL-013, REQ-TEL-014, REQ-TEL-015, REQ-TEL-016, REQ-TEL-017, REQ-TEL-018, REQ-TEL-019, REQ-TEL-020, REQ-TEL-021, REQ-TEL-022
// IFACE: 05-interfaces/server.ts#TelemetryIngest, 05-interfaces/protocol.ts#TelemetryChannels
// TBD: TBD-TEL-010a; TBD-TEL-011a; TBD-TEL-012a; TBD-TEL-013a; TBD-TEL-014a; TBD-TEL-015a; TBD-TEL-016a; TBD-TEL-017a; TBD-TEL-018a; TBD-TEL-019a; TBD-TEL-020a; TBD-TEL-021a; TBD-TEL-022a (owner=app-server, phase=P3)
// GOLDEN: G-09, fixtures/telemetry
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-TEL-010 — 43 channel 消费矩阵与透传
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-010a; TBD-IF-TEL-010
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_010(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-010", "TBD-TEL-010a", "TBD-IF-TEL-010", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-011 — truck.world.placement ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-011a; TBD-IF-TEL-011
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_011(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-011", "TBD-TEL-011a", "TBD-IF-TEL-011", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-012 — truck.speed ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-012a; TBD-IF-TEL-012
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_012(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-012", "TBD-TEL-012a", "TBD-IF-TEL-012", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-013 — truck.electric/engine enabled ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-013a; TBD-IF-TEL-013
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_013(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-013", "TBD-TEL-013a", "TBD-IF-TEL-013", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-014 — fuel amount/range/capacity ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-014a; TBD-IF-TEL-014
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_014(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-014", "TBD-TEL-014a", "TBD-IF-TEL-014", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-015 — wear channels ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-015a; TBD-IF-TEL-015
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_015(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-015", "TBD-TEL-015a", "TBD-IF-TEL-015", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-016 — job.cargo.damage ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-016a; TBD-IF-TEL-016
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_016(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-016", "TBD-TEL-016a", "TBD-IF-TEL-016", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-017 — game.time / rest.stop ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-017a; TBD-IF-TEL-017
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_017(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-017", "TBD-TEL-017a", "TBD-IF-TEL-017", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-018 — navigation.time / distance ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-018a; TBD-IF-TEL-018
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_018(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-018", "TBD-TEL-018a", "TBD-IF-TEL-018", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-019 — local.scale ingest
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-019a; TBD-IF-TEL-019
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_019(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-019", "TBD-TEL-019a", "TBD-IF-TEL-019", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-020 — configuration 优先级与 jobInfo 字段映射
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-020a; TBD-IF-TEL-020
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_020(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-020", "TBD-TEL-020a", "TBD-IF-TEL-020", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-021 — job 身份键与 onJobChange
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-021a; TBD-IF-TEL-021
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_021(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-021", "TBD-TEL-021a", "TBD-IF-TEL-021", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}

// REQ-TEL-022 — gameplay events 透传（最近 5 条）
// IFACE: 05-interfaces/server.ts#TelemetryIngest
// TBD: TBD-TEL-022a; TBD-IF-TEL-022
// GOLDEN: G-09, fixtures/telemetry
func TestGoTestServer_TEL_022(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-022", "TBD-TEL-022a", "TBD-IF-TEL-022", "L0", []string{"G-09", "fixtures/telemetry"}, []string{"channel_matrix_43", "placement_speed", "fuel_wear", "job_channels", "cfg_priority", "req_specific"})
}
