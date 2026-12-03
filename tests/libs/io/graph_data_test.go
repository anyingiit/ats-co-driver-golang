package io

import (
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-LIB-046
// IFACE: docs/05-interfaces/libs.ts#readGraphData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_ReadGraphData(t *testing.T) {
	data, err := mapdata.ReadGraphData(ioutil.FromDir(genDir(t)), "usa")
	if err != nil {
		t.Fatalf("readGraphData: %v", err)
	}
	if len(data.Nodes) != 5 {
		t.Fatalf("graph nodes = %d, want 5", len(data.Nodes))
	}
	if len(data.ServiceAreas) != 2 {
		t.Fatalf("serviceAreas = %d, want 2", len(data.ServiceAreas))
	}
	lookup := data.Lookup()
	node, ok := lookup[1]
	if !ok {
		t.Fatalf("lookup should contain node uid 1")
	}
	if len(node.Neighbors.Forward) == 0 {
		t.Fatalf("node 1 should have forward neighbors")
	}
	if node.Neighbors.Forward[0].Distance <= 0 || node.Neighbors.Forward[0].Direction == "" {
		t.Fatalf("neighbor must decode distance/direction: %+v", node.Neighbors.Forward[0])
	}
}

// REQ: REQ-LIB-047
// IFACE: docs/05-interfaces/libs.ts#GraphDataView
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_GraphReviver(t *testing.T) {
	text := string(loadGoldenBytes(t, "G-05/graph-small.json"))
	data, err := mapdata.ReadGraphDataJSON(text)
	if err != nil {
		t.Fatalf("readGraphDataJSON: %v", err)
	}
	if len(data.Nodes) == 0 {
		t.Fatalf("reviver produced no nodes")
	}
	for _, n := range data.Nodes {
		if n.UID == 0 {
			t.Fatalf("hex uids must be converted to uint64")
		}
		for _, nb := range n.Neighbors.Forward {
			if nb.NodeUID == 0 {
				t.Fatalf("neighbor nodeUid must be converted to uint64")
			}
		}
	}
	if len(data.ServiceAreas) == 0 {
		t.Fatalf("serviceAreas should be revived")
	}
	foundFacility := false
	for _, sa := range data.ServiceAreas {
		if sa.UID == 0 || sa.Area.ItemUID == 0 {
			t.Fatalf("serviceArea uids must be uint64: %+v", sa)
		}
		if len(sa.Area.Facilities) > 0 {
			foundFacility = true
		}
	}
	if !foundFacility {
		t.Fatalf("facilities arrays should decode")
	}
}

// REQ: REQ-LIB-048
// IFACE: docs/05-interfaces/libs.ts#readGraphData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Graph_ReadErrors(t *testing.T) {
	if _, err := mapdata.ReadGraphDataJSON("{"); err == nil {
		t.Fatalf("invalid JSON must error")
	}
	if _, err := mapdata.ReadGraphData(ioutil.FromDir(t.TempDir()), "usa"); err == nil {
		t.Fatalf("missing graph file must error")
	}
}
