package maplibs

import (
	"math"
	"testing"

	"ats-co-driver/internal/libs/geom"
	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/libs/rtree"
	"ats-co-driver/internal/mapdata"
)

// covRecover runs fn and returns the recovered panic value (nil when fn
// returned normally).
func covRecover(t *testing.T, label string, fn func()) (recovered any) {
	t.Helper()
	returned := false
	func() {
		defer func() { recovered = recover() }()
		fn()
		returned = true
	}()
	if returned {
		t.Fatalf("%s: expected a panic", label)
	}
	return recovered
}

// TestGoTestLibs_Map_Coverage_ConstantsGuards covers the SCS source and country
// id DLC guard lookups (hit and miss).
func TestGoTestLibs_Map_Coverage_ConstantsGuards(t *testing.T) {
	if guard, ok := libsmap.ScsSourceToAtsDlcGuard("dlc_nevada.scs"); !ok || guard != 1 {
		t.Fatalf("ScsSourceToAtsDlcGuard(dlc_nevada.scs) = %d,%v want 1,true", guard, ok)
	}
	if guard, ok := libsmap.ScsSourceToAtsDlcGuard("nope.scs"); ok || guard != 0 {
		t.Fatalf("ScsSourceToAtsDlcGuard(nope.scs) = %d,%v want 0,false", guard, ok)
	}
	if guard, ok := libsmap.CountryIDToAtsDlcGuard(3); !ok || guard != 2 {
		t.Fatalf("CountryIDToAtsDlcGuard(3) = %d,%v want 2,true", guard, ok)
	}
	if guard, ok := libsmap.CountryIDToAtsDlcGuard(999); ok || guard != 0 {
		t.Fatalf("CountryIDToAtsDlcGuard(999) = %d,%v want 0,false", guard, ok)
	}
}

// TestGoTestLibs_Map_Coverage_Labels covers the malformed dealer path error.
func TestGoTestLibs_Map_Coverage_Labels(t *testing.T) {
	if _, err := libsmap.ToDealerLabel("foo/truck_dealer/"); err == nil {
		t.Fatal("malformed dealer path must error")
	}
	if _, err := libsmap.ToDealerLabel("/def/company/x"); err == nil {
		t.Fatal("non-dealer path must error")
	}
}

func covCommonData() *mapdata.MappedData {
	return &mapdata.MappedData{
		Nodes:              map[uint64]*mapdata.Node{},
		Roads:              map[uint64]*mapdata.Road{},
		Prefabs:            map[uint64]*mapdata.Prefab{},
		Companies:          map[uint64]*mapdata.Company{},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{},
	}
}

func covNode(uid, fwd, back uint64) *mapdata.Node {
	return &mapdata.Node{UID: uid, ForwardItemUID: fwd, BackwardItemUID: back}
}

// TestGoTestLibs_Map_Coverage_CommonItemErrors covers every failure branch of
// GetCommonItem (unknown nodes, U-turn prefab requirements, ferry sentinels and
// company fallbacks).
func TestGoTestLibs_Map_Coverage_CommonItemErrors(t *testing.T) {
	data := covCommonData()
	if _, err := libsmap.GetCommonItem(1, 2, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("unknown nodes must error")
	}

	data.Nodes[1] = covNode(1, 0, 0)
	if _, err := libsmap.GetCommonItem(1, 1, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("U-turn without shared item must error")
	}

	n2 := covNode(2, 0x50, 0x50)
	data.Nodes[2] = n2
	if _, err := libsmap.GetCommonItem(2, 2, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("U-turn unknown prefab must error")
	}
	data.Prefabs[0x50] = &mapdata.Prefab{UID: 0x50, Token: "tok"}
	if _, err := libsmap.GetCommonItem(2, 2, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("U-turn prefab without description must error")
	}
	data.PrefabDescriptions["tok"] = &mapdata.PrefabDescription{Token: "tok"}
	if got, err := libsmap.GetCommonItem(2, 2, data, libsmap.CommonItemLookups{}); err != nil || got != data.Prefabs[0x50] {
		t.Fatalf("U-turn prefab = %v,%v", got, err)
	}

	// Shared item that is not a road/prefab/company.
	data.Nodes[3] = covNode(3, 0x60, 0x60)
	data.Nodes[4] = covNode(4, 0x60, 0x60)
	if _, err := libsmap.GetCommonItem(3, 4, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("unknown common item must error")
	}

	// Dispatch on the shared item type.
	data.Roads[0x61] = &mapdata.Road{UID: 0x61}
	data.Nodes[5] = covNode(5, 0x61, 0)
	data.Nodes[6] = covNode(6, 0x61, 0)
	if got, err := libsmap.GetCommonItem(5, 6, data, libsmap.CommonItemLookups{}); err != nil || got != data.Roads[0x61] {
		t.Fatalf("shared road = %v,%v", got, err)
	}
	data.Prefabs[0x62] = &mapdata.Prefab{UID: 0x62}
	data.Nodes[7] = covNode(7, 0x62, 0)
	data.Nodes[8] = covNode(8, 0x62, 0)
	if got, err := libsmap.GetCommonItem(7, 8, data, libsmap.CommonItemLookups{}); err != nil || got != data.Prefabs[0x62] {
		t.Fatalf("shared prefab = %v,%v", got, err)
	}
	data.Companies[0x63] = &mapdata.Company{UID: 0x63}
	data.Nodes[9] = covNode(9, 0x63, 0)
	data.Nodes[10] = covNode(10, 0x63, 0)
	if got, err := libsmap.GetCommonItem(9, 10, data, libsmap.CommonItemLookups{}); err != nil || got != data.Companies[0x63] {
		t.Fatalf("shared company = %v,%v", got, err)
	}

	// Ferry sentinels: a missing ferry on either side must produce the
	// corresponding error, a present one is returned.
	data.Nodes[11] = covNode(11, 0x80, 0)
	data.Nodes[12] = covNode(12, 0x81, 0)
	if _, err := libsmap.GetCommonItem(11, 12, data, libsmap.CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{0x81: nil}}); err == nil {
		t.Fatal("nil ferry on b side must error")
	}
	if _, err := libsmap.GetCommonItem(11, 12, data, libsmap.CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{0x80: nil}}); err == nil {
		t.Fatal("nil ferry on a side must error")
	}
	ferry := &mapdata.Ferry{UID: 0x80, Token: "F"}
	if got, err := libsmap.GetCommonItem(11, 12, data, libsmap.CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{0x80: ferry}}); err != nil || got != ferry {
		t.Fatalf("a-side ferry = %v,%v", got, err)
	}

	// Company fallbacks: first via data.Companies (a side) then via the
	// CompaniesByPrefab lookup (b side).
	cA := &mapdata.Company{UID: 0x91}
	cB := &mapdata.Company{UID: 0x92}
	data.Companies[0x90] = cA
	data.Nodes[13] = covNode(13, 0x90, 0)
	data.Nodes[14] = covNode(14, 0x91, 0)
	if got, err := libsmap.GetCommonItem(13, 14, data, libsmap.CommonItemLookups{CompaniesByPrefab: map[uint64]*mapdata.Company{0x91: cB}}); err != nil || got != cA {
		t.Fatalf("company fallback = %v,%v", got, err)
	}
	data.Nodes[15] = covNode(15, 0x93, 0)
	data.Nodes[16] = covNode(16, 0x94, 0)
	if _, err := libsmap.GetCommonItem(15, 16, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("no common item must error")
	}
}

// TestGoTestLibs_Map_Coverage_LineOffset covers the zero-offset fast path and
// the road-offset branch of GetLineString.
func TestGoTestLibs_Map_Coverage_LineOffset(t *testing.T) {
	in := []geom.Position{{0, 0}, {10, 0}}
	got := libsmap.LineOffset(in, 0)
	if len(got) != 2 || got[0] != in[0] || got[1] != in[1] {
		t.Fatalf("zero offset line = %v", got)
	}
	got[0] = geom.Position{99, 99}
	if in[0] != (geom.Position{0, 0}) {
		t.Fatal("LineOffset must copy the input slice")
	}

	n1 := &mapdata.Node{UID: 0x2101, X: 100, Y: 100, Rotation: 0.2, ForwardItemUID: 0x2000}
	n2 := &mapdata.Node{UID: 0x2102, X: 200, Y: 160, Rotation: 1.1, ForwardItemUID: 0x2000}
	road := &mapdata.Road{UID: 0x2000, StartNodeUID: n1.UID, EndNodeUID: n2.UID, Offset: 2.5}
	data := &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{n1.UID: n1, n2.UID: n2},
		Roads: map[uint64]*mapdata.Road{road.UID: road},
	}
	line, err := libsmap.GetLineString([]uint64{n1.UID, n2.UID}, data, libsmap.CommonItemLookups{})
	if err != nil {
		t.Fatalf("offset road line: %v", err)
	}
	if len(line) != 9 {
		t.Fatalf("offset road line points = %d want 9", len(line))
	}
}

// TestGoTestLibs_Map_Coverage_LineStringErrors covers the GetLineString guard
// branches.
func TestGoTestLibs_Map_Coverage_LineStringErrors(t *testing.T) {
	data := covCommonData()
	data.Nodes[1] = covNode(1, 0, 0)
	if _, err := libsmap.GetLineString([]uint64{1}, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("single node line must error")
	}
	if _, err := libsmap.GetLineString([]uint64{1, 2}, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("unknown node line must error")
	}
	data.Nodes[2] = covNode(2, 0, 0)
	if _, err := libsmap.GetLineString([]uint64{1, 2}, data, libsmap.CommonItemLookups{}); err == nil {
		t.Fatal("no common item line must error")
	}
}

func covFerryData(aPos, bPos geom.Position, token string, conns []mapdata.FerryConnection) (*mapdata.MappedData, libsmap.CommonItemLookups) {
	a := &mapdata.Node{UID: 0x11, X: aPos[0], Y: aPos[1], ForwardItemUID: 0x20}
	b := &mapdata.Node{UID: 0x12, X: bPos[0], Y: bPos[1], ForwardItemUID: 0x21}
	ferry := &mapdata.Ferry{UID: 0x20, Token: token, Connections: conns}
	data := &mapdata.MappedData{Nodes: map[uint64]*mapdata.Node{a.UID: a, b.UID: b}}
	lookups := libsmap.CommonItemLookups{FerriesByUID: map[uint64]*mapdata.Ferry{0x21: ferry}}
	return data, lookups
}

// TestGoTestLibs_Map_Coverage_FerryLineString covers intermediate-point
// skipping, reversal, the Plymouth troublesome point and the Travemunde
// rotation override.
func TestGoTestLibs_Map_Coverage_FerryLineString(t *testing.T) {
	// First connection has no intermediate points (skipped), second one does;
	// the start is far from the first intermediate point, forcing a reversal.
	conns := []mapdata.FerryConnection{
		{NodeUID: 0x11},
		{NodeUID: 0x12, IntermediatePoints: []geom.Position{{10, 10}, {20, 20}}},
	}
	data, lookups := covFerryData(geom.Position{100, 100}, geom.Position{30, 30}, "plain", conns)
	line, err := libsmap.GetLineString([]uint64{0x11, 0x12}, data, lookups)
	if err != nil {
		t.Fatalf("ferry line: %v", err)
	}
	if line[0] != (geom.Position{100, 100}) {
		t.Fatalf("ferry line must start at the start node, got %v", line[0])
	}

	// Start point equals the Plymouth/UK troublesome point: the spline segment
	// is replaced by the straight segment.
	troublesome := libsmap.FerryTroublesomePoint
	data, lookups = covFerryData(troublesome, geom.Position{0, 0}, libsmap.FerryTravemundeToken,
		[]mapdata.FerryConnection{{NodeUID: 0x12, IntermediatePoints: []geom.Position{{10, 10}, {20, 20}}}})
	line, err = libsmap.GetLineString([]uint64{0x11, 0x12}, data, lookups)
	if err != nil {
		t.Fatalf("troublesome ferry line: %v", err)
	}
	if len(line) == 0 {
		t.Fatal("troublesome ferry line empty")
	}
}

// TestGoTestLibs_Map_Coverage_PointRBushAndRTree covers FindClosest with a
// positive radius, NewPointIndex and the rtree defaults.
func TestGoTestLibs_Map_Coverage_PointRBushAndRTree(t *testing.T) {
	pts := []testPoint{{"a", 0, 0}, {"b", 10, 0}}
	idx := libsmap.NewPointRBush(pts, func(p testPoint) (float64, float64) { return p.X, p.Y })
	if got, ok := idx.FindClosest(9, 1, 5, nil); !ok || got.ID != "b" {
		t.Fatalf("radius bounded findClosest = %+v,%v want b", got, ok)
	}
	if _, ok := idx.FindClosest(9, 1, 1, nil); ok {
		t.Fatal("radius bounded findClosest must miss")
	}

	pointIdx := libsmap.NewPointIndex([]libsmap.Point{{X: 1, Y: 1}, {X: 5, Y: 5}})
	if got, ok := pointIdx.FindClosest(1.1, 1.1, 0, nil); !ok || got.X != 1 {
		t.Fatalf("NewPointIndex findClosest = %+v,%v", got, ok)
	}

	items := []rtree.XY{{X: 0, Y: 0}, {X: 3, Y: 0}}
	rIdx := rtree.New(items, func(p rtree.XY) (float64, float64) { return p.X, p.Y })
	got := rIdx.FindAll(0, 0, rtree.Options[rtree.XY]{Radius: 5})
	if len(got) != 2 {
		t.Fatalf("rtree default maxResults = %d want 2", len(got))
	}
	if _, ok := rIdx.FindClosest(100, 100, func(rtree.XY) bool { return false }); ok {
		t.Fatal("rtree findClosest with rejecting predicate must miss")
	}
	if got, ok := rIdx.FindClosest(0.1, 0, nil); !ok || got.X != 0 {
		t.Fatalf("rtree findClosest = %v,%v", got, ok)
	}
}

// TestGoTestLibs_Map_Coverage_ProjectionsRound covers the Round10 wrapper used
// by the writer.
func TestGoTestLibs_Map_Coverage_ProjectionsRound(t *testing.T) {
	if got := libsmap.ToMillis2Decimals(1.234567890123); math.Abs(got-1.2345678901) > 1e-12 {
		t.Fatalf("ToMillis2Decimals = %v", got)
	}
	if got := libsmap.ToMillis2Decimals(math.NaN()); !math.IsNaN(got) {
		t.Fatalf("ToMillis2Decimals(NaN) = %v", got)
	}
}

// TestGoTestLibs_Map_Coverage_RouteKeyErrors covers codec validation failures.
func TestGoTestLibs_Map_Coverage_RouteKeyErrors(t *testing.T) {
	codec := libsmap.DefaultRouteKeyCodec
	if _, err := codec.Create(1, 2, libsmap.Direction("sideways"), libsmap.ModeFastest, libsmap.MapUSA); err == nil {
		t.Fatal("bad direction must error")
	}
	if _, err := codec.Create(1, 2, libsmap.DirectionForward, libsmap.Mode("eco"), libsmap.MapUSA); err == nil {
		t.Fatal("bad mode must error")
	}
	if _, err := codec.Create(1, 2, libsmap.DirectionForward, libsmap.ModeFastest, libsmap.RouteMapKind("mars")); err == nil {
		t.Fatal("bad map must error")
	}
	bad := []string{
		"-1-forward-fastest-usa",
		"1--fastest-usa",
		"1-2-forward-fastest-usa-extra",
		"fffffffffffffffff-2-forward-fastest-usa",
		"1-2-forward-fastest-europe-extra",
	}
	_ = bad
	for _, key := range []string{
		"-1-forward-fastest-usa",
		"1--forward-fastest-usa",
		"fffffffffffffffff-2-forward-fastest-usa",
	} {
		if _, err := codec.Parse(key); err == nil {
			t.Fatalf("Parse(%q) must fail", key)
		}
		if _, err := codec.AssertValid(key); err == nil {
			t.Fatalf("AssertValid(%q) must fail", key)
		}
	}
	if _, err := codec.Parse("AAAA-2-forward-fastest-usa"); err == nil {
		t.Fatal("uppercase hex uid must fail")
	}
	if _, err := codec.Parse("1-2-sideways-fastest-usa"); err == nil {
		t.Fatal("bad direction segment must fail")
	}
}
