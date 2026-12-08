package maplibs

import (
	"encoding/json"
	"math"
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/tests/testutil"
)

// REQ: REQ-MAP-005, REQ-MAP-006
// IFACE: docs/05-interfaces/map.ts#PrefabFeature
// TBD: TBD-MAP-005a, TBD-MAP-006a
type g04Point struct {
	Local [2]float64 `json:"local"`
	World [2]float64 `json:"world"`
}

type g04RoadString struct {
	Points     [][2]float64 `json:"points"`
	Offset     float64      `json:"offset"`
	LanesLeft  int          `json:"lanesLeft"`
	LanesRight int          `json:"lanesRight"`
	SNC        int          `json:"snc"`
	ENC        int          `json:"enc"`
	Parallel   bool         `json:"parallel"`
}

type g04Fixture struct {
	Token                  string          `json:"token"`
	Fixture                string          `json:"fixture"`
	Prefab                 json.RawMessage `json:"prefab"`
	MapPosition            []g04Point      `json:"mapPosition"`
	RoadStringsAndPolygons struct {
		RoadStrings []g04RoadString `json:"roadStrings"`
		Polygons    []any           `json:"polygons"`
	} `json:"roadStringsAndPolygons"`
}

type g04Fixtures struct {
	Fixtures []g04Fixture `json:"fixtures"`
}

func loadG04(t *testing.T) []g04Fixture {
	t.Helper()
	var f g04Fixtures
	if err := json.Unmarshal(testutil.LoadGoldenBytes(t, "G-04/prefab-transforms.json"), &f); err != nil {
		t.Fatalf("G-04 fixtures: %v", err)
	}
	if len(f.Fixtures) != 4 {
		t.Fatalf("G-04 fixtures: got %d want 4", len(f.Fixtures))
	}
	return f.Fixtures
}

func loadFixture(t *testing.T, fx g04Fixture) (*mapdata.Prefab, *mapdata.PrefabDescription, map[uint64]*mapdata.Node) {
	t.Helper()
	desc, err := libsmap.LoadPrefabDescriptionJSON(fx.Token, testutil.LoadGoldenBytes(t, fx.Fixture))
	if err != nil {
		t.Fatalf("%s desc: %v", fx.Token, err)
	}
	item, err := libsmap.LoadPrefabItemJSON(fx.Prefab)
	if err != nil {
		t.Fatalf("%s item: %v", fx.Token, err)
	}
	if len(item.NodeUIDs) == 0 {
		t.Fatalf("%s item has no node uids", fx.Token)
	}
	origin := desc.Nodes[item.OriginNodeIndex]
	nodes := map[uint64]*mapdata.Node{
		item.NodeUIDs[0]: {UID: item.NodeUIDs[0], X: item.X, Y: item.Y, Rotation: origin.Rotation},
	}
	return item, desc, nodes
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map.ts#RoadCoalescingService
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_ToMapPosition(t *testing.T) {
	for _, fx := range loadG04(t) {
		fx := fx
		t.Run(fx.Token, func(t *testing.T) {
			item, desc, nodes := loadFixture(t, fx)
			for _, mp := range fx.MapPosition {
				got := libsmap.ToMapPosition(mp.Local, item, desc, nodes)
				if got != mp.World {
					t.Fatalf("%s local=%v: got %v want %v", fx.Token, mp.Local, got, mp.World)
				}
			}
		})
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map.ts#RoadCoalescingService
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Prefabs_RoadStringsAndPolygons(t *testing.T) {
	for _, fx := range loadG04(t) {
		fx := fx
		t.Run(fx.Token, func(t *testing.T) {
			_, desc, _ := loadFixture(t, fx)
			gotRS, gotPolys, _ := libsmap.ToRoadStringsAndPolygons(desc)
			wantRS := fx.RoadStringsAndPolygons.RoadStrings
			if len(gotRS) != len(wantRS) {
				t.Fatalf("%s roadStrings count: got %d want %d", fx.Token, len(gotRS), len(wantRS))
			}
			for i := range wantRS {
				w := wantRS[i]
				g := gotRS[i]
				if len(g.Points) != len(w.Points) {
					t.Fatalf("%s rs[%d] points count: got %d want %d", fx.Token, i, len(g.Points), len(w.Points))
				}
				for k := range w.Points {
					if g.Points[k] != w.Points[k] {
						t.Fatalf("%s rs[%d] point[%d]: got %v want %v", fx.Token, i, k, g.Points[k], w.Points[k])
					}
				}
				if g.Offset != w.Offset || g.LanesLeft != w.LanesLeft || g.LanesRight != w.LanesRight || g.SNC != w.SNC || g.ENC != w.ENC || g.Parallel != w.Parallel {
					t.Fatalf("%s rs[%d] attrs: got %+v want %+v", fx.Token, i, g, w)
				}
			}
			if len(gotPolys) != len(fx.RoadStringsAndPolygons.Polygons) {
				t.Fatalf("%s polygons count: got %d want %d", fx.Token, len(gotPolys), len(fx.RoadStringsAndPolygons.Polygons))
			}
		})
	}
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_LaneInfo(t *testing.T) {
	for _, fx := range loadG04(t) {
		_, desc, _ := loadFixture(t, fx)
		info := libsmap.CalculateLaneInfo(desc)
		if len(info) != len(desc.Nodes) {
			t.Fatalf("%s lane info nodes: got %d want %d", fx.Token, len(info), len(desc.Nodes))
		}
		for idx, lanes := range info {
			if len(lanes) != 0 { // G-04 fixtures have no input lanes / nav curves
				t.Fatalf("%s node %d: expected empty lane list, got %d", fx.Token, idx, len(lanes))
			}
		}
	}
	// Synthetic curve traversal: one input lane at node 0 ending at node 1.
	desc := &mapdata.PrefabDescription{
		Token:     "synthetic",
		Nodes:     []mapdata.DescNode{{InputLanes: []int{0}}, {OutputLanes: []int{0}}},
		NavCurves: []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 10, EndY: 0}},
	}
	info := libsmap.CalculateLaneInfo(desc)
	if len(info[0]) != 1 || len(info[0][0].Branches) != 1 {
		t.Fatalf("synthetic lane info: %+v", info)
	}
	branch := info[0][0].Branches[0]
	if branch.TargetNodeIndex != 1 {
		t.Fatalf("synthetic branch target: got %d want 1", branch.TargetNodeIndex)
	}
	if len(branch.CurvePoints) < 2 {
		t.Fatalf("synthetic branch curve points: %v", branch.CurvePoints)
	}
	if math.Abs(branch.Angle) > 1e-9 {
		t.Fatalf("synthetic branch angle: got %v want 0", branch.Angle)
	}
}

// REQ: REQ-MAP-005
// IFACE: docs/05-interfaces/map-data.ts#PrefabDescription
// TBD: TBD-MAP-005a
func TestGoTestLibs_Map_Prefabs_NodeConnections(t *testing.T) {
	for _, fx := range loadG04(t) {
		_, desc, _ := loadFixture(t, fx)
		conns := libsmap.CalculateNodeConnections(desc)
		if len(conns) != 0 {
			t.Fatalf("%s node connections: expected empty, got %v", fx.Token, conns)
		}
	}
	desc := &mapdata.PrefabDescription{
		Token:     "synthetic",
		Nodes:     []mapdata.DescNode{{InputLanes: []int{0}}, {OutputLanes: []int{0}}},
		NavCurves: []mapdata.NavCurve{{StartX: 0, StartY: 0, EndX: 10, EndY: 0}},
	}
	conns := libsmap.CalculateNodeConnections(desc)
	if len(conns[0]) != 1 || conns[0][0] != 1 {
		t.Fatalf("synthetic node connections: %v", conns)
	}
}

// REQ: REQ-MAP-006
// IFACE: docs/05-interfaces/map.ts#PrefabFeature
// TBD: TBD-MAP-006a
func TestGoTestLibs_Map_Prefabs_VJunctionAndParallel(t *testing.T) {
	for _, fx := range loadG04(t) {
		_, desc, _ := loadFixture(t, fx)
		rs, _, isV := libsmap.ToRoadStringsAndPolygons(desc)
		if isV {
			t.Fatalf("%s: fixture must not be classified as V-junction", fx.Token)
		}
		for _, s := range rs {
			if s.Parallel {
				t.Fatalf("%s: fixture must not produce parallel road strings", fx.Token)
			}
		}
	}
	// Synthetic V-junction candidate: 3 nodes / 3 road points / exactly one
	// non-zero offset, with the two outer points flagged as nav starts close
	// together so the fork is not chained into one road string.
	vdesc := &mapdata.PrefabDescription{
		Token: "v-synthetic",
		Nodes: []mapdata.DescNode{{}, {}, {}},
		MapPoints: []mapdata.MapPoint{
			{X: 0, Y: 0, Type: "road", Neighbors: []int{1}, LanesLeft: "auto", LanesRight: "auto", IsStart: true},
			{X: 10, Y: 0, Type: "road", Neighbors: []int{0, 2}, LanesLeft: "auto", LanesRight: "auto", Offset: 5},
			{X: 1, Y: 0, Type: "road", Neighbors: []int{1}, LanesLeft: "auto", LanesRight: "auto", IsStart: true},
		},
	}
	rs, _, isV := libsmap.ToRoadStringsAndPolygons(vdesc)
	if !isV {
		t.Fatalf("synthetic V candidate not detected: roadStrings=%d", len(rs))
	}
	if len(rs) != 2 {
		t.Fatalf("synthetic V candidate roadStrings: got %d want 2", len(rs))
	}
}
