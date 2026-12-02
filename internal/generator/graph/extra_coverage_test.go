package graph

import (
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestInternalGraphExtraCoverage(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, X: 0, Y: 0, ForwardItemUID: 10},
			2: {UID: 2, X: 1, Y: 0},
			3: {UID: 3, X: 2, Y: 0},
		},
		Roads:   map[uint64]*mapdata.Road{10: {UID: 10, StartNodeUID: 2, EndNodeUID: 1}},
		Ferries: map[string]*mapdata.Ferry{"missing": {Token: "missing", NodeUID: 99, Connections: []mapdata.FerryConnection{{NodeUID: 1}}}, "ok": {Token: "ok", NodeUID: 1, Connections: []mapdata.FerryConnection{{NodeUID: 99}}}},
	}}
	res, err := Build(d)
	if err != nil {
		t.Fatal(err)
	}
	_ = res
	// Road end-branch: node1 forward item is a road whose EndNodeUID == 1.
	if len(res.Graph[1].Forward) != 1 || res.Graph[1].Forward[0].NodeUID != 2 {
		t.Fatalf("end-branch edge=%+v", res.Graph[1].Forward)
	}
	// Demo node missing from mapdata -> continue branch.
	res.Graph[99] = &Neighbors{}
	if got := Demo(d, res); got["demoGraph"] == nil {
		t.Fatalf("demo")
	}
}
