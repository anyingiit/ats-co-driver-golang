package roundabouts

import (
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestInternalRoundaboutsCoverage(t *testing.T) {
	ferryUID := uint64(1)
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes:   map[uint64]*mapdata.Node{1: {}, 2: {}, 3: {}},
		Roads:   map[uint64]*mapdata.Road{10: {UID: 10, StartNodeUID: 1, EndNodeUID: 2}, 11: {UID: 11, StartNodeUID: 2, EndNodeUID: 3}, 12: {UID: 12, StartNodeUID: 3, EndNodeUID: 1}},
		Prefabs: map[uint64]*mapdata.Prefab{20: {UID: 20, NodeUIDs: []uint64{1, 2}, Hidden: true, FerryLinkUID: &ferryUID}},
		Pois:    []*mapdata.Poi{{NodeUID: 1}},
	}}
	if ScorePrefab(d, 99) != 0 {
		t.Fatalf("nil prefab")
	}
	if ScorePrefab(d, 20) == 0 {
		t.Fatalf("score")
	}
	if len(FindCycles(d)) == 0 {
		t.Fatalf("cycle missing")
	}
	if LaneInfo(d)[20] == 0 {
		t.Fatalf("lane")
	}
	res := Analyze(d)
	if len(res.Scores) != 1 || len(res.Cycles) == 0 {
		t.Fatalf("analyze=%+v", res)
	}
	if cycleKey([]uint64{1, 2}) != cycleKey([]uint64{1, 2}) {
		t.Fatalf("cycleKey")
	}
	if contains([]uint64{1}, 2) {
		t.Fatalf("contains")
	}
	empty := Analyze(&loader.Data{MappedData: &mapdata.MappedData{}})
	if len(empty.Scores) != 0 || len(empty.Cycles) != 0 {
		t.Fatalf("empty")
	}
}
