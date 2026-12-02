package maplibs

import (
	"math"
	"strconv"
	"testing"

	"ats-co-driver/internal/libs/geom"
	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
)

type g04LineCase struct {
	Label    string       `json:"label"`
	NodeUIDs []string     `json:"nodeUids"`
	Points   [][2]float64 `json:"points"`
}

func uintFromHex(t *testing.T, s string) uint64 {
	t.Helper()
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		t.Fatalf("uid %q: %v", s, err)
	}
	return v
}

func goldenLineCase(t *testing.T, label string) g04LineCase {
	t.Helper()
	var doc struct {
		Cases []g04LineCase `json:"cases"`
	}
	loadGolden(t, "G-04/linestring-cases.json", &doc)
	for _, c := range doc.Cases {
		if c.Label == label {
			return c
		}
	}
	t.Fatalf("golden case %q not found", label)
	return g04LineCase{}
}

func assertPointsNear(t *testing.T, label string, got, want [][2]float64, tol float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: point count %d want %d", label, len(got), len(want))
	}
	for i := range want {
		dx := math.Abs(got[i][0] - want[i][0])
		dy := math.Abs(got[i][1] - want[i][1])
		if dx > tol || dy > tol {
			t.Fatalf("%s[%d]: got (%v,%v) want (%v,%v)", label, i, got[i][0], got[i][1], want[i][0], want[i][1])
		}
	}
}

func syntheticLineData() (*mapdata.MappedData, libsmap.CommonItemLookups) {
	n1 := &mapdata.Node{UID: 0x2101, X: 100, Y: 100, Rotation: 0.2}
	n2 := &mapdata.Node{UID: 0x2102, X: 200, Y: 160, Rotation: 1.1}
	road := &mapdata.Road{UID: 0x2000, StartNodeUID: n1.UID, EndNodeUID: n2.UID}
	n1.ForwardItemUID, n1.BackwardItemUID = road.UID, road.UID
	n2.ForwardItemUID, n2.BackwardItemUID = road.UID, road.UID

	cA := &mapdata.Node{UID: 0x2201, X: 10, Y: 20, ForwardItemUID: 0x3001, BackwardItemUID: 0x3001}
	cB := &mapdata.Node{UID: 0x2202, X: 30, Y: 40, ForwardItemUID: 0x3001, BackwardItemUID: 0x3001}
	company := &mapdata.Company{UID: 0x3001, X: 20, Y: 30, NodeUID: cA.UID}

	fA := &mapdata.Node{UID: 0x2301, X: 0, Y: 0, ForwardItemUID: 0x4001, BackwardItemUID: 0x4001}
	fB := &mapdata.Node{UID: 0x2302, X: 50, Y: 60, ForwardItemUID: 0x4002, BackwardItemUID: 0x4002}
	ferryA := &mapdata.Ferry{UID: 0x4001, Token: "A", X: 0, Y: 0}
	ferryB := &mapdata.Ferry{UID: 0x4002, Token: "B", X: 50, Y: 60}

	pA := &mapdata.Node{UID: 0x2401, X: 0, Y: 0, Rotation: 0, ForwardItemUID: 0x5001, BackwardItemUID: 0x5001}
	pB := &mapdata.Node{UID: 0x2402, X: 10, Y: 0, Rotation: 0, ForwardItemUID: 0x5001, BackwardItemUID: 0x5001}
	prefab := &mapdata.Prefab{UID: 0x5001, Token: "prefab_a", NodeUIDs: []uint64{pA.UID, pB.UID}}
	desc := &mapdata.PrefabDescription{Token: "prefab_a", Nodes: []mapdata.DescNode{{X: 0, Y: 0}, {X: 10, Y: 0}}}

	data := &mapdata.MappedData{
		Nodes:              map[uint64]*mapdata.Node{n1.UID: n1, n2.UID: n2, cA.UID: cA, cB.UID: cB, fA.UID: fA, fB.UID: fB, pA.UID: pA, pB.UID: pB},
		Roads:              map[uint64]*mapdata.Road{road.UID: road},
		Companies:          map[uint64]*mapdata.Company{company.UID: company},
		Ferries:            map[string]*mapdata.Ferry{"A": ferryA, "B": ferryB},
		Prefabs:            map[uint64]*mapdata.Prefab{prefab.UID: prefab},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{"prefab_a": desc},
	}
	lookups := libsmap.CommonItemLookups{
		FerriesByUID:      map[uint64]*mapdata.Ferry{ferryA.UID: ferryA, ferryB.UID: ferryB},
		CompaniesByPrefab: map[uint64]*mapdata.Company{},
	}
	return data, lookups
}

// REQ: REQ-MAP-006
func TestGoTestLibs_Map_LineString_Road(t *testing.T) {
	g := goldenLineCase(t, "road between two nodes")
	data, lookups := syntheticLineData()
	got, err := libsmap.GetLineString([]uint64{0x2101, 0x2102}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	want := g.Points
	gotArr := make([][2]float64, len(got))
	for i, p := range got {
		gotArr[i] = [2]float64{p[0], p[1]}
	}
	assertPointsNear(t, "road", gotArr, want, 1e-9)

	// Reversed node order must produce the exact reversed line.
	rev, err := libsmap.GetLineString([]uint64{0x2102, 0x2101}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	gRev := goldenLineCase(t, "road reversed")
	revArr := make([][2]float64, len(rev))
	for i, p := range rev {
		revArr[i] = [2]float64{p[0], p[1]}
	}
	assertPointsNear(t, "road reversed", revArr, gRev.Points, 1e-9)

	offset := libsmap.LineOffset([]geom.Position{{0, 0}, {10, 0}}, 2)
	if len(offset) != 2 || math.Abs(math.Hypot(offset[0][0]-0, offset[0][1]-(-2))) > 1e-9 {
		t.Fatalf("LineOffset=%v, want perpendicular 2-unit shift", offset)
	}
}

// REQ: REQ-MAP-006
func TestGoTestLibs_Map_LineString_Prefab(t *testing.T) {
	data, lookups := syntheticLineData()
	got, err := libsmap.GetLineString([]uint64{0x2401, 0x2402}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 9 {
		t.Fatalf("prefab line points=%d want 9 (8-step spline)", len(got))
	}
	if got[0] != (geom.Position{0, 0}) || got[len(got)-1] != (geom.Position{10, 0}) {
		t.Fatalf("prefab endpoints=%v..%v", got[0], got[len(got)-1])
	}
	delete(data.PrefabDescriptions, "prefab_a")
	if _, err := libsmap.GetLineString([]uint64{0x2401, 0x2402}, data, lookups); err == nil {
		t.Fatal("missing prefab description must error")
	}
}

// REQ: REQ-MAP-006, REQ-CLEANUP-MAP-006
func TestGoTestLibs_Map_LineString_FerrySpecialCases(t *testing.T) {
	g := goldenLineCase(t, "ferry straight line")
	data, lookups := syntheticLineData()
	got, err := libsmap.GetLineString([]uint64{0x2301, 0x2302}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	gotArr := make([][2]float64, len(got))
	for i, p := range got {
		gotArr[i] = [2]float64{p[0], p[1]}
	}
	assertPointsNear(t, "ferry", gotArr, g.Points, 1e-9)

	if libsmap.UKCoordinateScale != 0.75 || libsmap.CalaisSectorX != -31100 || libsmap.CalaisSectorY != -5500 {
		t.Fatalf("UK/Calais constants: scale=%v sector=(%v,%v)", libsmap.UKCoordinateScale, libsmap.CalaisSectorX, libsmap.CalaisSectorY)
	}
	if libsmap.FerryTroublesomePoint != (geom.Position{-60546.875, -5859.375}) {
		t.Fatalf("troublesome point=%v", libsmap.FerryTroublesomePoint)
	}
	if math.Abs(libsmap.FerryTravemundeRot-(-math.Pi/4)) > 1e-12 {
		t.Fatalf("travemunde rotation=%v", libsmap.FerryTravemundeRot)
	}

	// A ferry with intermediate points must produce a spline (more than the
	// straight start/end pair) and preserve endpoints.
	ferryB := data.Ferries["B"]
	ferryB.Token = libsmap.FerryTravemundeToken
	ferryB.Connections = []mapdata.FerryConnection{{
		Token: "A", X: 0, Y: 0,
		IntermediatePoints: []geom.Position{{10, 0}, {20, 10}},
	}}
	splined, err := libsmap.GetLineString([]uint64{0x2301, 0x2302}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	if len(splined) <= 2 {
		t.Fatalf("travemunde spline points=%d want >2", len(splined))
	}
	if splined[0] != (geom.Position{0, 0}) || splined[len(splined)-1] != (geom.Position{50, 60}) {
		t.Fatalf("spline endpoints=%v..%v", splined[0], splined[len(splined)-1])
	}
}

// REQ: REQ-MAP-006
func TestGoTestLibs_Map_LineString_CompanyBranch(t *testing.T) {
	g := goldenLineCase(t, "company straight line")
	data, lookups := syntheticLineData()
	got, err := libsmap.GetLineString([]uint64{0x2201, 0x2202}, data, lookups)
	if err != nil {
		t.Fatal(err)
	}
	gotArr := make([][2]float64, len(got))
	for i, p := range got {
		gotArr[i] = [2]float64{p[0], p[1]}
	}
	assertPointsNear(t, "company", gotArr, g.Points, 1e-9)
}
