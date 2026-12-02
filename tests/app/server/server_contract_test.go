// Package server_test — P3 UIAPI interface contract skeleton (RED-first).
// REQ: (contract tests; no single REQ — covers all domain interfaces)
// IFACE: 05-interfaces/server.ts#ServerFactory
// TBD: TBD-SERVER-CONTRACT-01 (owner=app-server, phase=P3)
// GOLDEN: G-09
package server_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

func TestGoTestServer_Contract_Interfaces(t *testing.T) {
	t.Helper()
	apptest.RunServerSkeleton(t, "SERVER-CONTRACT", "TBD-SERVER-CONTRACT-01", "TBD-IF-SERVER-CONTRACT-01", "L1", []string{"G-09"}, []string{"runtime_ports", "http_ws_contract", "protocol_wire", "cross_domain"})
}
