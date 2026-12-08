package libsmap

import (
	"math"
	"testing"

	"ats-co-driver/internal/mapdata"
)

func TestToRoadStringsParallelification(t *testing.T) {
	desc := &mapdata.PrefabDescription{
		Nodes: []mapdata.DescNode{{X: 0, Y: 0}, {X: 10, Y: 0}},
		MapPoints: []mapdata.MapPoint{
			{X: 0, Y: 0, Type: "road", Neighbors: []int{1}, LanesLeft: 2, LanesRight: 2, Offset: 4},
			{X: 10, Y: 0, Type: "road", Neighbors: []int{0}, LanesLeft: 2, LanesRight: 2, Offset: 4},
		},
	}
	rs, _, isV := ToRoadStringsAndPolygons(desc)
	if isV || len(rs) != 2 {
		t.Fatalf("strings=%d isV=%v", len(rs), isV)
	}
	for _, r := range rs {
		if !r.Parallel || r.Offset != 0 || (r.LanesLeft != 0 && r.LanesRight != 0) {
			t.Fatalf("parallel string = %+v", r)
		}
		if len(r.Points) != len(r.Coordinates) {
			t.Fatalf("points/coords mismatch: %+v", r)
		}
	}
	if math.Abs(rs[0].Points[0][1]-rs[1].Points[0][1]) < 1 {
		t.Fatalf("parallel strings not offset: %v", rs)
	}
}

func TestToRoadStringsSplitAtAttributeChange(t *testing.T) {
	desc := &mapdata.PrefabDescription{
		Nodes: []mapdata.DescNode{{X: 0, Y: 0}, {X: 10, Y: 0}},
		MapPoints: []mapdata.MapPoint{
			{X: 0, Y: 0, Type: "road", Neighbors: []int{1}, LanesLeft: 2, LanesRight: 2, Offset: 4},
			{X: 5, Y: 0, Type: "road", Neighbors: []int{0, 2, 3}, LanesLeft: 1, LanesRight: 1, Offset: 0},
			{X: 10, Y: 0, Type: "road", Neighbors: []int{1}, LanesLeft: 2, LanesRight: 2, Offset: 4},
			{X: 5, Y: 1, Type: "poly", Neighbors: []int{1}, Color: 2},
		},
	}
	rs, _, _ := ToRoadStringsAndPolygons(desc)
	if len(rs) != 3 {
		t.Fatalf("strings=%d, want 3 (parallel + split): %+v", len(rs), rs)
	}
}

func TestToRoadStringsPolygonComponent(t *testing.T) {
	desc := &mapdata.PrefabDescription{
		Nodes: []mapdata.DescNode{{X: 0, Y: 0}},
		MapPoints: []mapdata.MapPoint{
			{X: 0, Y: 0, Type: "poly", Neighbors: []int{1, 3}, Color: 1, RoadOver: 1},
			{X: 1, Y: 0, Type: "poly", Neighbors: []int{0, 2}, Color: 1},
			{X: 1, Y: 1, Type: "poly", Neighbors: []int{1, 3}, Color: 1},
			{X: 0, Y: 1, Type: "poly", Neighbors: []int{2, 0}, Color: 1},
			{X: 9, Y: 9, Type: "poly", Neighbors: []int{}, Color: 0},
		},
	}
	_, polys, _ := ToRoadStringsAndPolygons(desc)
	if len(polys) != 1 || len(polys[0].Points) != 4 {
		t.Fatalf("polygons = %+v", polys)
	}
	if polys[0].ZIndex != colorZIndexes[1]+10 || polys[0].Color != 1 {
		t.Fatalf("polygon props = %+v", polys[0])
	}
}

func TestToNumberOrAuto(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{{"auto", -1}, {"3", 3}, {"bad", 0}, {float64(2), 2}, {nil, -1}}
	for _, c := range cases {
		if got := toNumberOrAuto(c.in); got != c.want {
			t.Errorf("toNumberOrAuto(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestLoadPrefabJSON(t *testing.T) {
	p, err := LoadPrefabItemJSON([]byte(`{"uid":"ff","token":"t","nodeUids":["1","2"],"originNodeIndex":1,"x":3,"y":4,"hidden":true,"ferryLinkUid":"5"}`))
	if err != nil || p.UID != 255 || p.Token != "t" || len(p.NodeUIDs) != 2 || p.FerryLinkUID == nil || *p.FerryLinkUID != 5 {
		t.Fatalf("prefab = %+v err=%v", p, err)
	}
	d, err := LoadPrefabDescriptionJSON("t", []byte(`{"path":"/p","nodes":[{"x":1,"y":2,"inputLanes":[1],"outputLanes":[2]}],"mapPoints":[{"x":1,"y":2,"neighbors":[0],"type":"road","lanesLeft":"auto","color":2}],"navCurves":[{"start":{"x":1,"y":1},"end":{"x":2,"y":2},"prevLines":[1],"nextLines":[2],"semaphoreId":3,"trafficRule":"r"}]}`))
	if err != nil || len(d.Nodes) != 1 || len(d.MapPoints) != 1 || len(d.NavCurves) != 1 || d.NavCurves[0].SemaphoreID == nil {
		t.Fatalf("desc = %+v err=%v", d, err)
	}
	if _, err := LoadPrefabDescriptionJSON("t", []byte(`{`)); err == nil {
		t.Fatal("bad JSON error = nil")
	}
}
