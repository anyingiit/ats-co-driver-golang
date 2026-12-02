// Package server_test — P3 TEL skeleton (clean-room, RED-first).
// Domain: REQ-TEL (69) + REQ-UIAPI (66) — task-115 / docs/refactor/phase-3-app-tests.md.
// REQ: REQ-TEL-045, REQ-TEL-046, REQ-TEL-047, REQ-TEL-048, REQ-TEL-049
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-045a; TBD-TEL-046a; TBD-TEL-047a; TBD-TEL-048a; TBD-TEL-049a (owner=app-server, phase=P3)
// GOLDEN: fixtures/telemetry
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ-TEL-045 — state 10 Hz 广播
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-045a; TBD-IF-TEL-045
// GOLDEN: fixtures/telemetry
func TestGoTestServer_TEL_045(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-045", "TBD-TEL-045a", "TBD-IF-TEL-045", "L1", []string{"fixtures/telemetry"}, []string{"state_10hz", "pos_dedup", "needs_5s", "arrive_confirm", "offroute_confirm", "req_specific"})
}

// REQ-TEL-046 — pos 每帧去重广播
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-046a; TBD-IF-TEL-046
// GOLDEN: fixtures/telemetry
func TestGoTestServer_TEL_046(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-046", "TBD-TEL-046a", "TBD-IF-TEL-046", "L1", []string{"fixtures/telemetry"}, []string{"state_10hz", "pos_dedup", "needs_5s", "arrive_confirm", "offroute_confirm", "req_specific"})
}

// REQ-TEL-047 — 5 s checkNeeds/calibrateEta 节流
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-047a; TBD-IF-TEL-047
// GOLDEN: fixtures/telemetry
func TestGoTestServer_TEL_047(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-047", "TBD-TEL-047a", "TBD-IF-TEL-047", "L1", []string{"fixtures/telemetry"}, []string{"state_10hz", "pos_dedup", "needs_5s", "arrive_confirm", "offroute_confirm", "req_specific"})
}

// REQ-TEL-048 — 到达/偏航确认计时（NAV 输入）
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-048a; TBD-IF-TEL-048
// GOLDEN: fixtures/telemetry
func TestGoTestServer_TEL_048(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-048", "TBD-TEL-048a", "TBD-IF-TEL-048", "L1", []string{"fixtures/telemetry"}, []string{"state_10hz", "pos_dedup", "needs_5s", "arrive_confirm", "offroute_confirm", "req_specific"})
}

// REQ-TEL-049 — 语音播报时机输入（NAV 输入）
// IFACE: 05-interfaces/server.ts#ServerRuntime
// TBD: TBD-TEL-049a; TBD-IF-TEL-049
// GOLDEN: fixtures/telemetry
func TestGoTestServer_TEL_049(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "REQ-TEL-049", "TBD-TEL-049a", "TBD-IF-TEL-049", "L1", []string{"fixtures/telemetry"}, []string{"state_10hz", "pos_dedup", "needs_5s", "arrive_confirm", "offroute_confirm", "req_specific"})
}
