package graph

import (
	"math"
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestInternalBuildCoverage(t *testing.T) {
	mk := func(uid uint64, x, y float64, f, b uint64) *mapdata.Node {
		return &mapdata.Node{UID: uid, X: x, Y: y, ForwardItemUID: f, BackwardItemUID: b}
	}
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes:     map[uint64]*mapdata.Node{1: mk(1, 0, 0, 10, 20), 2: mk(2, 10, 0, 30, 0), 3: mk(3, 20, 0, 21, 0)},
		Roads:     map[uint64]*mapdata.Road{10: {UID: 10, StartNodeUID: 1, EndNodeUID: 2, Offset: 5}, 11: {UID: 11, StartNodeUID: 2, EndNodeUID: 1}},
		Prefabs:   map[uint64]*mapdata.Prefab{20: {UID: 20, NodeUIDs: []uint64{1, 2}, Hidden: true}, 21: {UID: 21, NodeUIDs: []uint64{3, 99}}},
		Companies: map[uint64]*mapdata.Company{30: {UID: 30, PrefabUID: 20, NodeUID: 2}, 31: {UID: 31, NodeUID: 99}},
		Ferries:   map[string]*mapdata.Ferry{"f": {Token: "f", NodeUID: 1, Connections: []mapdata.FerryConnection{{NodeUID: 2}, {NodeUID: 99}}}},
		Pois:      []*mapdata.Poi{{NodeUID: 1, Icon: "gas_ico"}, {NodeUID: 2, Icon: "dealer_ico"}, {ItemNodeUIDs: []uint64{3}, Icon: "parking_ico"}, {NodeUID: 3, Icon: "garage_large_ico"}, {NodeUID: 3, Icon: "service_ico"}, {NodeUID: 3, Icon: "weigh_station_ico"}, {NodeUID: 3, Icon: "recruitment_ico"}},
	}, MapAreas: []loader.MapArea{{UID: 40, NodeUIDs: []uint64{1, 2}}, {UID: 41, NodeUIDs: []uint64{}}, {UID: 42, NodeUIDs: []uint64{3}}}}
	res, err := Build(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Graph) != 3 {
		t.Fatalf("nodes=%d", len(res.Graph))
	}
	if len(res.ServiceAreas) == 0 {
		t.Fatalf("no service areas")
	}
	sa := res.ServiceAreas[1]
	if sa == nil || sa.ItemType != 3 || len(sa.Facilities) != 2 {
		t.Fatalf("sa=%+v", sa)
	}
	if res.ServiceAreas[3] == nil {
		t.Fatalf("item-node facility missing: %v", res.ServiceAreas)
	}
	if res.Warnings.UnknownNodeUids == 0 {
		t.Fatalf("unknown nodes not counted: %+v", res.Warnings)
	}
	if _, err := Build(nil); err == nil {
		t.Fatalf("nil data must error")
	}
	if _, err := Build(&loader.Data{}); err == nil {
		t.Fatalf("nil mapped data must error")
	}
	// direct helper coverage
	if e, ok := edge(d, 1, 2, "forward", itemRef{kind: "road", road: d.Roads[10]}, nil); !ok || math.Abs(e.Distance-5) > 1e-9 {
		t.Fatalf("edge=%+v", e)
	}
	if e, ok := edge(d, 1, 3, "backward", itemRef{kind: "prefab", prefab: d.Prefabs[20]}, map[uint64]bool{1: true}); !ok || !e.IsFerry {
		t.Fatalf("edge=%+v", e)
	}
	if _, ok := edge(d, 1, 99, "forward", itemRef{}, nil); ok {
		t.Fatalf("edge to missing node")
	}
	if _, ok := lookup(d, 99); ok {
		t.Fatalf("lookup missing")
	}
	if facilityKind("custom") != "custom" {
		t.Fatalf("facilityKind fallback")
	}
	if areaItemType([]string{"gas_ico"}) != 2 {
		t.Fatalf("itemType")
	}
	if areaDescription(nil) != "service area" {
		t.Fatalf("desc fallback")
	}
	if got := Demo(d, res); got["demoGraph"] == nil {
		t.Fatalf("demo")
	}
	if checked, unrouteable := Check(res); checked != 3 || unrouteable < 1 {
		t.Fatalf("check=%d/%d", checked, unrouteable)
	}
	// graph with no areas / no nodes
	empty, _ := Build(&loader.Data{MappedData: &mapdata.MappedData{Nodes: map[uint64]*mapdata.Node{}}})
	if len(empty.Graph) != 0 || len(empty.Debug) != 0 {
		t.Fatalf("empty graph")
	}
}
