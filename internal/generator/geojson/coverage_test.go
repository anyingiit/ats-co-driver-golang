package geojson

import (
	"encoding/csv"
	"strings"
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestInternalGeojsonCoverage(t *testing.T) {
	if _, err := MapFeatureCollection(nil); err == nil {
		t.Fatalf("nil")
	}
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes:   map[uint64]*mapdata.Node{1: {UID: 1, X: 10, Y: 20}},
		Roads:   map[uint64]*mapdata.Road{10: {UID: 10, StartNodeUID: 1, EndNodeUID: 99, X: 5, Y: 6, Hidden: true}, 11: {UID: 11, StartNodeUID: 99, EndNodeUID: 98, X: 7, Y: 8, RoadLookToken: "freeway"}},
		Prefabs: map[uint64]*mapdata.Prefab{20: {UID: 20, NodeUIDs: []uint64{99}, X: 1, Y: 2}},
		Pois:    []*mapdata.Poi{{Icon: "", Type: "landmark", X: 1, Y: 2}, {Icon: "gas_ico", Label: "Gas", X: 3, Y: 4}},
		Ferries: map[string]*mapdata.Ferry{"f": {Token: "f", NodeUID: 99, X: 1, Y: 2, Connections: []mapdata.FerryConnection{{NodeUID: 98, X: 3, Y: 4}}}, "g": {Token: "g", NodeUID: 99, X: 5, Y: 6}},
		Cities:  map[string]*mapdata.City{"a": {Token: "a", Name: "A", X: 1, Y: 1}, "b": {Token: "b", Name: "B", X: 2, Y: 2}},
	}, MapAreas: []loader.MapArea{{UID: 30, NodeUIDs: []uint64{99}, Color: 1}}, Models: []loader.Model{{UID: 50, NodeUID: 99, X: 9, Y: 9}}, MileageTargets: []loader.MileageTarget{{Token: "m"}}, Achievements: []loader.Achievement{{Token: "ach"}}}
	f, err := MapFeatureCollection(d)
	if err != nil || len(f) == 0 {
		t.Fatalf("features=%d err=%v", len(f), err)
	}
	if len(Achievements(d, d.Achievements)) != 1 {
		t.Fatalf("achievements")
	}
	if len(PopulatedPlaces(d)) != 2 {
		t.Fatalf("populated")
	}
	if len(ExtraLabels(d)) != 1 {
		t.Fatalf("labels")
	}
	if len(Search(d)) != 4 {
		t.Fatalf("search")
	}
	if len(Footprints(d)) != 1 {
		t.Fatalf("footprints")
	}
	if len(PrefabCurves(d)) != 0 {
		t.Fatalf("curves")
	}
	if len(Contours(d)) != 0 {
		t.Fatalf("contours<3")
	}
	eq := &loader.Data{MappedData: &mapdata.MappedData{Elevation: [][3]float64{{0, 0, 1}, {1, 0, 1}, {0, 1, 1}}}}
	if len(Contours(eq)) != 0 {
		t.Fatalf("equal z")
	}
	if _, err := Ets2Villages(csv.NewReader(strings.NewReader("h;h\nonly;one\n"))); err != nil {
		t.Fatalf("short row must skip (no error)")
	}
	if _, err := Ets2Villages(csv.NewReader(strings.NewReader("h;h;h;h;h\na;b;bad;0;0\n"))); err == nil {
		t.Fatalf("bad x")
	}
	if _, err := Ets2Villages(csv.NewReader(strings.NewReader("h;h;h;h;h\na;b;1;0;bad\n"))); err == nil {
		t.Fatalf("bad z")
	}
	if _, err := Ets2Villages(csv.NewReader(strings.NewReader("\"unterminated"))); err == nil {
		t.Fatalf("csv read error")
	}
}

func TestInternalContoursSaddle(t *testing.T) {
	pts := [][3]float64{{0, 0, 0}, {10, 0, 10}, {0, 10, 10}, {10, 10, 0}, {5, 5, 0}}
	d := &loader.Data{MappedData: &mapdata.MappedData{Elevation: pts}}
	if f := Contours(d); len(f) == 0 {
		t.Fatalf("saddle contours empty")
	}
	pts2 := [][3]float64{{0, 0, 5}, {10, -5, 1}, {20, 15, 9}, {-10, 20, 3}, {15, 10, 7}}
	d2 := &loader.Data{MappedData: &mapdata.MappedData{Elevation: pts2}}
	if f := Contours(d2); len(f) == 0 {
		t.Fatalf("minmax contours empty")
	}
}
