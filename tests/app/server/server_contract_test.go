// Package server_test — P3 UIAPI interface contract skeleton (RED-first).
// REQ: (contract tests; no single REQ — covers all domain interfaces)
// IFACE: 05-interfaces/server.ts#ServerFactory
// TBD: TBD-SERVER-CONTRACT-01 (owner=app-server, phase=P3)
// GOLDEN: G-09
package server_test

import (
	"testing"
)

func TestGoTestServer_Contract_Interfaces(t *testing.T) {
	t.Helper()
	runServerREQ(t, "SERVER-CONTRACT", []string{}, []string{"G-09"})
}
