package base

import (
	. "ats-co-driver/internal/libs/base"
	"encoding/json"
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-LIB-001, REQ-LIB-002, REQ-LIB-009, REQ-LIB-018
// IFACE: docs/05-interfaces/libs.ts
// TBD: TBD-LIB-001, TBD-LIB-007, TBD-LIB-010
//
// Sealed golden v1 (task-97) under assets/golden: verify the assets needed by
// the base tests are present/parseable (green integrity check; no red marker).
func TestGoTestLibs_Base_GoldenSealed_Available(t *testing.T) {
	testutil.RequireLibsGoldenSealed(t, "base", []string{
		"G-01/jsnum-vectors.json",
		"G-02/projection-vectors.json",
		"G-04/prefab-transforms.json",
	})
	if NewPos(1, 2) != (Position{1, 2}) {
		t.Fatal("base Position constructor mismatch")
	}
	raw := testutil.LoadGoldenBytes(t, "G-01/jsnum-vectors.json")
	var js map[string]any
	if err := json.Unmarshal(raw, &js); err != nil {
		t.Fatalf("G-01 jsnum JSON: %v", err)
	}
	if toFixed, _ := js["toFixed"].([]any); len(toFixed) != 100 {
		t.Fatalf("G-01 toFixed vectors: got %d want 100", len(toFixed))
	}
	raw = testutil.LoadGoldenBytes(t, "G-02/projection-vectors.json")
	var g2 map[string]any
	if err := json.Unmarshal(raw, &g2); err != nil {
		t.Fatalf("G-02 JSON: %v", err)
	}
	ats, _ := g2["ats"].([]any)
	ets2, _ := g2["ets2"].([]any)
	if len(ats) != 103 || len(ets2) != 35 {
		t.Fatalf("G-02 vectors: ats=%d ets2=%d", len(ats), len(ets2))
	}
}
