package roundabouts

import (
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

func TestInternalRoundaboutsExtraCoverage(t *testing.T) {
	nodes := map[uint64]*mapdata.Node{}
	roads := map[uint64]*mapdata.Road{}
	for i := uint64(1); i <= 9; i++ {
		nodes[i] = &mapdata.Node{UID: i}
		if i > 1 {
			roads[i] = &mapdata.Road{UID: i, StartNodeUID: i - 1, EndNodeUID: i}
		}
	}
	d := &loader.Data{MappedData: &mapdata.MappedData{Nodes: nodes, Roads: roads}}
	_ = FindCycles(d) // exercises the depth cutoff branch on long paths
}
