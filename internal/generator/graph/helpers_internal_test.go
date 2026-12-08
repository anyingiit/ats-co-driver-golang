package graph

import (
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestGraphHelpers(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, X: 0, Y: 0, ForwardItemUID: 10},
			2: {UID: 2, X: 3, Y: 4, BackwardItemUID: 10},
		},
		Roads:     map[uint64]*mapdata.Road{10: {UID: 10, Offset: 42}},
		Prefabs:   map[uint64]*mapdata.Prefab{20: {UID: 20, Token: "p"}},
		Companies: map[uint64]*mapdata.Company{30: {UID: 30}},
		Ferries:   map[string]*mapdata.Ferry{"f": {NodeUID: 1}},
	}}
	if ref, ok := lookup(d, 10); !ok || ref.kind != "road" {
		t.Fatalf("road lookup = %+v %v", ref, ok)
	}
	if ref, ok := lookup(d, 20); !ok || ref.kind != "prefab" {
		t.Fatalf("prefab lookup = %+v %v", ref, ok)
	}
	if ref, ok := lookup(d, 30); !ok || ref.kind != "company" {
		t.Fatalf("company lookup = %+v %v", ref, ok)
	}
	if _, ok := lookup(d, 99); ok {
		t.Fatal("missing lookup found")
	}
	if got := distance(d.Nodes[1], d.Nodes[2]); got != 5 {
		t.Fatalf("distance = %v", got)
	}
	if got := duration(5); got <= 0 {
		t.Fatalf("duration = %v", got)
	}
	e, ok := edge(d, 1, 2, "forward", itemRef{kind: "road", road: d.Roads[10]}, map[uint64]bool{2: true})
	if !ok || !e.IsFerry || e.Distance != 42 {
		t.Fatalf("edge = %+v %v", e, ok)
	}
	e, ok = edge(d, 1, 2, "forward", itemRef{kind: "prefab"}, nil)
	if !ok || e.IsFerry || e.Distance != 5 {
		t.Fatalf("prefab edge = %+v %v", e, ok)
	}
	if _, ok := edge(d, 1, 99, "forward", itemRef{}, nil); ok {
		t.Fatal("missing edge")
	}
	if _, ok := edge(d, 99, 1, "forward", itemRef{}, nil); ok {
		t.Fatal("missing from edge")
	}
	for icon, want := range map[string]string{
		"gas_ico": "fuel", "parking_ico": "parking", "service_ico": "service",
		"weigh_station_ico": "weigh station", "dealer_ico": "dealer",
		"garage_large_ico": "garage", "recruitment_ico": "recruitment", "other": "other",
	} {
		if got := facilityKind(icon); got != want {
			t.Errorf("facilityKind(%q) = %q", icon, got)
		}
	}
	if areaItemType([]string{"dealer_ico"}) != 3 || areaItemType([]string{"gas_ico"}) != 2 || areaItemType(nil) != 2 {
		t.Fatal("areaItemType")
	}
	if areaDescription(nil) != "service area" || areaDescription([]string{"fuel", "parking"}) != "service area: fuel, parking" {
		t.Fatal("areaDescription")
	}
}

func TestBuildSimpleGraph(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("nil data accepted")
	}
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, X: 0, Y: 0, ForwardItemUID: 10},
			2: {UID: 2, X: 1, Y: 0, BackwardItemUID: 10},
		},
		Roads:   map[uint64]*mapdata.Road{10: {UID: 10, StartNodeUID: 1, EndNodeUID: 2}},
		Ferries: map[string]*mapdata.Ferry{},
	}}
	res, err := Build(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Graph) != 2 || len(res.Graph[1].Forward) != 1 || len(res.Debug) != 2 {
		t.Fatalf("build = %+v", res)
	}
	if checked, unrouteable := Check(res); checked == 0 || unrouteable < 0 {
		t.Fatalf("Check = %d %d", checked, unrouteable)
	}
}
