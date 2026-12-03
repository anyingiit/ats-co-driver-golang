package io

import (
	"testing"
)

// REQ: REQ-LIB-003, REQ-LIB-046, REQ-LIB-052, REQ-LIB-066
// IFACE: docs/05-interfaces/libs.ts
// TBD: TBD-LIB-002, TBD-LIB-016, TBD-LIB-017, TBD-LIB-023
//
// Sealed golden v1 (task-97): uid/number vectors, graph JSON bytes and the
// mini-map parser fixture are reused instead of pending goldens.
func TestGoTestLibs_IO_GoldenSealed_Available(t *testing.T) {
	requireGoldenSealed(t, "io", []string{
		"G-01/uid-vectors.json",
		"G-01/jsnum-vectors.json",
		"G-05/graph-small.json",
		"G-05/geojson-small.geojson",
		"fixtures/mini-map/parser/usa-nodes.json",
		"fixtures/mini-map/gen/usa-graph.json",
	})
	var uidDoc map[string]any
	loadGolden(t, "G-01/uid-vectors.json", &uidDoc)
	if uidDoc["$schema"] == nil {
		t.Fatalf("uid golden lost its schema marker")
	}
}
