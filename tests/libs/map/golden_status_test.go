package maplibs

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-050, REQ-MAP-005, REQ-MAP-006, REQ-MAP-016, REQ-MAP-017
// IFACE: docs/05-interfaces/navigation.ts#ProjectionService, docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-050a, TBD-MAP-005a, TBD-MAP-006a, TBD-MAP-016a, TBD-MAP-017a
//
// Sealed golden v1 (task-97): projection/prefab/linestring/routing vectors plus
// the mini-map fixtures replace the previously pending golden set.
func TestGoTestLibs_Map_GoldenSealed_Available(t *testing.T) {
	testutil.RequireLibsGoldenSealed(t, "map", []string{
		"G-02/projection-vectors.json",
		"G-03/routing-vectors.json",
		"G-04/prefab-transforms.json",
		"G-04/linestring-cases.json",
		"G-04/prefabs/03003.desc.json",
		"G-04/prefabs/2o0ba.desc.json",
		"G-04/prefabs/4j001.desc.json",
		"G-04/prefabs/mt_1g002.desc.json",
		"G-05/graph-small.json",
		"fixtures/mini-map/parser/usa-nodes.json",
		"fixtures/mini-map/parser/usa-roads.json",
		"fixtures/mini-map/parser/usa-companies.json",
	})
	testutil.RequireLibsImpl(t, "TBD-MAP-050a (golden consumers pending)")
}
