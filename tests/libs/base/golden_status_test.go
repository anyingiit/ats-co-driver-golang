package base

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-001, REQ-LIB-002, REQ-LIB-009, REQ-LIB-018
// IFACE: docs/05-interfaces/libs.ts
// TBD: TBD-LIB-001, TBD-LIB-007, TBD-LIB-010
//
// Sealed golden v1 (task-97) under assets/golden. This test verifies the golden
// assets are present/parseable, then keeps the skeleton red until the P4
// implementation consumes them (uniform 113/113 red baseline).
func TestGoTestLibs_Base_GoldenSealed_Available(t *testing.T) {
	testutil.RequireLibsGoldenSealed(t, "base", []string{
		"G-01/jsnum-vectors.json",
		"G-02/projection-vectors.json",
		"G-04/prefab-transforms.json",
	})
	testutil.RequireLibsImpl(t, "TBD-LIB-001 (golden consumers pending)")
}
