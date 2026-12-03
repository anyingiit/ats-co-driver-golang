// Package suggest_test — P3 SUG interface contract skeleton (RED-first).
// REQ: (contract tests; no single REQ — covers all domain interfaces)
// IFACE: 05-interfaces/server.ts#SuggestionOrchestrator
// TBD: TBD-SUG-CONTRACT-01 (owner=app-server, phase=P3)
// GOLDEN: fixtures/mini-map
package suggest_test

import (
	"testing"
)

func TestGoTestSUG_Contract_Interfaces(t *testing.T) {
	t.Helper()
	runSUGREQ(t, "SUG-CONTRACT", []string{}, []string{"fixtures/mini-map"})
}
