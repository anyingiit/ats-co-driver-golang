package traffic

// Fixtures for the traffic-light awareness tests (REQ-NAV-022 parity + signal
// semantics). Each fixture builds a prefab description in the exact shape the
// parser emits (navCurves with semaphoreId/trafficRule, semaphores with type,
// signs with model) so the tests exercise the same code the runtime does.

import (
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

const (
	testPrefabUID = 0x1000
	testEntryUID  = 0x2001
	testExitUID   = 0x2002
	testToken     = "test_prefab"
)

// fixture is one prefab edge (entry a -> exit b) plus its mapdata world.
type fixture struct {
	md       *mapdata.MappedData
	prefab   *mapdata.Prefab
	desc     *mapdata.PrefabDescription
	entryUID uint64
	exitUID  uint64
}

// newFixture builds a 2-node prefab whose single input lane runs from node 0 to
// node 1.
func newFixture(curves []mapdata.NavCurve, sems []mapdata.DescSemaphore, signs []mapdata.DescSign) *fixture {
	return newFixtureWithPrefab(&mapdata.Prefab{
		UID:             testPrefabUID,
		Token:           testToken,
		NodeUIDs:        []uint64{testEntryUID, testExitUID},
		OriginNodeIndex: 0,
	}, curves, sems, signs)
}

// newFixtureWithPrefab is newFixture with a caller-controlled prefab item.
func newFixtureWithPrefab(prefab *mapdata.Prefab, curves []mapdata.NavCurve, sems []mapdata.DescSemaphore, signs []mapdata.DescSign) *fixture {
	desc := &mapdata.PrefabDescription{
		Token: prefab.Token,
		Nodes: []mapdata.DescNode{
			{X: 0, Y: 0, InputLanes: []int{0}},
			{X: 100, Y: 0, OutputLanes: []int{0}},
		},
		NavCurves:  curves,
		Semaphores: sems,
		Signs:      signs,
	}
	a, b := prefab.NodeUIDs[0], prefab.NodeUIDs[len(prefab.NodeUIDs)-1]
	md := &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			a: {UID: a, ForwardItemUID: prefab.UID, X: 0, Y: 0},
			b: {UID: b, BackwardItemUID: prefab.UID, X: 100, Y: 0},
		},
		Prefabs:            map[uint64]*mapdata.Prefab{prefab.UID: prefab},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{prefab.Token: desc},
	}
	return &fixture{md: md, prefab: prefab, desc: desc, entryUID: a, exitUID: b}
}

// route returns the node uids of the prefab edge.
func (f *fixture) route() []nav.NodeUid {
	return []nav.NodeUid{nav.NodeUid(f.entryUID), nav.NodeUid(f.exitUID)}
}

// lut returns the game positions of the fixture nodes (100 units apart).
func (f *fixture) lut() nav.NodeLUT {
	return nav.NodeLUT{
		nav.NodeUid(f.entryUID): {X: 0, Y: 0},
		nav.NodeUid(f.exitUID):  {X: 100, Y: 0},
	}
}

// icons resolves the traffic icons of the prefab edge.
func (f *fixture) icons(t *testing.T) []nav.TrafficIcon {
	t.Helper()
	return nav.TrafficIconsOnRoute(f.route(), f.lut(), f.md)
}

// semCurve is one nav curve with a semaphore id.
func semCurve(semaphoreID int) mapdata.NavCurve {
	return mapdata.NavCurve{StartX: 0, StartY: 0, EndX: 100, EndY: 0, SemaphoreID: intPtr(semaphoreID)}
}

// ruleCurve is one nav curve with a traffic rule.
func ruleCurve(rule string) mapdata.NavCurve {
	return mapdata.NavCurve{StartX: 0, StartY: 0, EndX: 100, EndY: 0, TrafficRule: strPtr(rule)}
}

// plainCurve is a nav curve with neither a semaphore nor a rule.
func plainCurve() mapdata.NavCurve {
	return mapdata.NavCurve{StartX: 0, StartY: 0, EndX: 100, EndY: 0}
}

// chained links each curve to the next one, forming one lane path.
func chained(curves ...mapdata.NavCurve) []mapdata.NavCurve {
	out := make([]mapdata.NavCurve, len(curves))
	copy(out, curves)
	for i := 0; i < len(out)-1; i++ {
		out[i].NextLines = []int{i + 1}
	}
	return out
}

// sem is one prefab semaphore of the given type.
func sem(x, y float64, typ int) mapdata.DescSemaphore {
	return mapdata.DescSemaphore{X: x, Y: y, Type: typ, Intervals: [4]float64{15, 2, 23, 2}, Profile: "test"}
}

// stopSign is a stop sign of model 107 at (x, y).
func stopSign(x, y float64) mapdata.DescSign {
	return mapdata.DescSign{X: x, Y: y, Model: nav.TrafficLightStopSignModel}
}

// laneOf builds one input lane from branch angles (radians).
func laneOf(angles ...float64) libsmap.Lane {
	l := libsmap.Lane{}
	for _, a := range angles {
		l.Branches = append(l.Branches, libsmap.LaneBranch{Angle: a})
	}
	return l
}

func intPtr(v int) *int {
	return &v
}

func strPtr(v string) *string {
	return &v
}

func uint64Ptr(v uint64) *uint64 {
	return &v
}
