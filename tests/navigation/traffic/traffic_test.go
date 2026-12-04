package traffic

// Traffic-light awareness behaviour tests (REQ-NAV-022).

import (
	"encoding/json"
	"math"
	"testing"

	libsmap "ats-co-driver/internal/libs/map"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

func mustOneIcon(t *testing.T, f *fixture) nav.TrafficIcon {
	t.Helper()
	got := f.icons(t)
	if len(got) != 1 {
		t.Fatalf("want exactly 1 icon, got %d: %+v", len(got), got)
	}
	return got[0]
}

// --- P1 parity: showSemaphores prefab --------------------------------------

func TestParityTrafficLightFromSemaphore(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(-10, 5, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.Type != nav.TrafficIconLight {
		t.Fatalf("type = %q, want %q", icon.Type, nav.TrafficIconLight)
	}
	if icon.Kind != nav.TrafficKindParity {
		t.Fatalf("kind = %q, want parity", icon.Kind)
	}
	if icon.SemaphoreType == nil || *icon.SemaphoreType != 0 {
		t.Fatalf("semaphore type = %v, want 0", icon.SemaphoreType)
	}
	if !icon.ShowSemaphores {
		t.Fatalf("showSemaphores flag must be recorded")
	}
	if icon.PrefabToken != testToken {
		t.Fatalf("token = %q", icon.PrefabToken)
	}
	if icon.CurveIndex != 0 {
		t.Fatalf("curve index = %d, want 0", icon.CurveIndex)
	}
	if !icon.IsTrafficLight() {
		t.Fatalf("IsTrafficLight() = false")
	}
}

func TestParityLightIsProjectedOntoMap(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(-10, 5, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.LngLat == (nav.LngLat{}) {
		t.Fatalf("LngLat not projected: %+v", icon.LngLat)
	}
	if icon.StopLineLngLat == (nav.LngLat{}) {
		t.Fatalf("stop line not projected: %+v", icon.StopLineLngLat)
	}
}

func TestParityLightCentreOfAllSemaphores(t *testing.T) {
	sems := []mapdata.DescSemaphore{sem(-20, 0, 0), sem(20, 10, 0)}
	f := newFixture(chained(semCurve(0)), sems, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.X != 0 || icon.Z != 5 {
		t.Fatalf("icon position = (%v,%v), want (0,5)", icon.X, icon.Z)
	}
}

func TestParityNoSemaphoresMeansNoLight(t *testing.T) {
	f := newFixture(chained(plainCurve()), nil, nil)
	f.prefab.ShowSemaphores = true
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("want no icons, got %+v", got)
	}
}

func TestParityNoShowSemaphoresMeansNoLight(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("want no icons without showSemaphores, got %+v", got)
	}
}

// --- signal kind -----------------------------------------------------------

func TestSignalSemaphoreTypeIsSignalled(t *testing.T) {
	for _, typ := range []int{2, 9} {
		f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, typ)}, nil)
		f.prefab.ShowSemaphores = true
		icon := mustOneIcon(t, f)
		if icon.Kind != nav.TrafficKindSignal {
			t.Fatalf("type %d: kind = %q, want signal", typ, icon.Kind)
		}
		if icon.SemaphoreType == nil || *icon.SemaphoreType != typ {
			t.Fatalf("type %d: semaphore type = %v", typ, icon.SemaphoreType)
		}
	}
}

func TestSignalSemaphoreDetectedWithoutShowSemaphores(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 2)}, nil)
	icon := mustOneIcon(t, f)
	if icon.Kind != nav.TrafficKindSignal {
		t.Fatalf("kind = %q, want signal", icon.Kind)
	}
	if icon.ShowSemaphores {
		t.Fatalf("showSemaphores must stay false")
	}
}

func TestSemaphoreTypeOutOfRangeIsNil(t *testing.T) {
	f := newFixture(chained(semCurve(7)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.SemaphoreType != nil {
		t.Fatalf("semaphore type = %v, want nil", icon.SemaphoreType)
	}
	if icon.Kind != nav.TrafficKindParity {
		t.Fatalf("kind = %q, want parity fallback", icon.Kind)
	}
}

func TestSemaphoreTypeNegativeIndexIsNil(t *testing.T) {
	f := newFixture(chained(semCurve(-1)), []mapdata.DescSemaphore{sem(0, 0, 9)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.SemaphoreType != nil {
		t.Fatalf("negative id: type = %v, want nil", icon.SemaphoreType)
	}
}

// --- stop signs ------------------------------------------------------------

func TestStopSignFromCrossLineRule(t *testing.T) {
	f := newFixture(chained(ruleCurve("cross_line")), nil, []mapdata.DescSign{stopSign(100, 3)})
	icon := mustOneIcon(t, f)
	if icon.Type != nav.TrafficIconStop {
		t.Fatalf("type = %q, want stopSign", icon.Type)
	}
	if icon.Rule != "cross_line" {
		t.Fatalf("rule = %q", icon.Rule)
	}
	if icon.Kind != nav.TrafficKindParity {
		t.Fatalf("kind = %q", icon.Kind)
	}
	if icon.IsTrafficLight() {
		t.Fatalf("stop sign reported as traffic light")
	}
}

func TestStopSignFromStopRuleNearStart(t *testing.T) {
	f := newFixture(chained(ruleCurve("stop")), nil, []mapdata.DescSign{stopSign(0, 4)})
	icon := mustOneIcon(t, f)
	if icon.Type != nav.TrafficIconStop || icon.Rule != "stop" {
		t.Fatalf("icon = %+v", icon)
	}
}

func TestStopSignTooFarIsIgnored(t *testing.T) {
	f := newFixture(chained(ruleCurve("cross_line")), nil, []mapdata.DescSign{stopSign(50, 50)})
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("far sign must be ignored, got %+v", got)
	}
}

func TestStopSignWrongModelIsIgnored(t *testing.T) {
	sign := mapdata.DescSign{X: 100, Y: 0, Model: "999"}
	f := newFixture(chained(ruleCurve("cross_line")), nil, []mapdata.DescSign{sign})
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("non-107 model must be ignored, got %+v", got)
	}
}

func TestStopRuleWithoutSignIsIgnored(t *testing.T) {
	f := newFixture(chained(ruleCurve("stop")), nil, nil)
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("rule without sign must yield nothing, got %+v", got)
	}
}

func TestNonStopRuleIsIgnored(t *testing.T) {
	for _, rule := range []string{"limit_40", "lane_join", "private_road"} {
		f := newFixture(chained(ruleCurve(rule)), nil, []mapdata.DescSign{stopSign(100, 0)})
		if got := f.icons(t); len(got) != 0 {
			t.Fatalf("%q must not yield a stop sign, got %+v", rule, got)
		}
	}
}

func TestMultipleStopRulesYieldMultipleSigns(t *testing.T) {
	// Two input lanes, each ending at the exit node with its own rule curve and
	// its own stop sign: both signs must be reported.
	// One lane path of two curves, each carrying its own rule and stop sign. The
	// last curve is the ending curve, so both rules end up on the same branch.
	c1 := ruleCurve("stop")
	c2 := ruleCurve("cross_line")
	c2.StartX, c2.EndX = 100, 200
	f := newFixture(chained(c1, c2), nil, []mapdata.DescSign{stopSign(100, 0), stopSign(200, 0)})
	f.desc.Nodes[1].OutputLanes = []int{1}
	got := f.icons(t)
	if len(got) != 2 {
		t.Fatalf("want 2 stop signs, got %d: %+v", len(got), got)
	}
	seen := map[int]bool{}
	for _, ic := range got {
		seen[ic.CurveIndex] = true
	}
	if !seen[0] || !seen[1] {
		t.Fatalf("curve indices = %+v, want 0 and 1", got)
	}
}

// --- lane branch selection -------------------------------------------------

func TestBranchMustTargetExitNode(t *testing.T) {
	// Two input lanes: only the branch that reaches the exit node carries icons.
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.desc.Nodes[0].InputLanes = []int{0, 1}
	f.desc.Nodes[1].OutputLanes = []int{0}
	f.desc.NavCurves = append(f.desc.NavCurves, mapdata.NavCurve{StartX: 0, StartY: 0, EndX: 50, EndY: 50})
	if got := f.icons(t); len(got) == 0 {
		t.Fatalf("expected the exit-targeting branch to be used")
	}
}

func TestNoBranchToExitMeansNoIcons(t *testing.T) {
	// The lane's branch leads to another node than the route exit.
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.desc.Nodes = []mapdata.DescNode{
		{X: 0, Y: 0, InputLanes: []int{0}},
		{X: 100, Y: 0, OutputLanes: []int{1}},
		{X: 200, Y: 0, OutputLanes: []int{}},
	}
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("branch does not target exit: got %+v", got)
	}
}

// --- ferry / missing data --------------------------------------------------

func TestFerryPrefabHasNoTrafficIcons(t *testing.T) {
	ferry := uint64(0x9000)
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.prefab.FerryLinkUID = &ferry
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("ferry prefab must not carry icons, got %+v", got)
	}
}

func TestNilMapDataHasNoIcons(t *testing.T) {
	if got := nav.TrafficIconsOnRoute([]nav.NodeUid{1, 2}, nav.NodeLUT{}, nil); len(got) != 0 {
		t.Fatalf("nil mapdata: got %+v", got)
	}
}

func TestShortRouteHasNoIcons(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	if got := nav.TrafficIconsOnRoute([]nav.NodeUid{nav.NodeUid(f.entryUID)}, f.lut(), f.md); len(got) != 0 {
		t.Fatalf("single-node route: got %+v", got)
	}
}

func TestRoadEdgeHasNoTrafficIcons(t *testing.T) {
	md := &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, ForwardItemUID: 0x1111},
			2: {UID: 2, BackwardItemUID: 0x2222},
		},
		Prefabs:            map[uint64]*mapdata.Prefab{},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{},
	}
	if got := nav.TrafficIconsOnRoute([]nav.NodeUid{1, 2}, nav.NodeLUT{1: {X: 0, Y: 0}, 2: {X: 100, Y: 0}}, md); len(got) != 0 {
		t.Fatalf("road edge: got %+v", got)
	}
}

func TestSharedItemWithoutPrefabHasNoIcons(t *testing.T) {
	// The two nodes share an item uid that is not a prefab (a road).
	md := &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, ForwardItemUID: 0x1111},
			2: {UID: 2, BackwardItemUID: 0x1111},
		},
		Prefabs:            map[uint64]*mapdata.Prefab{},
		PrefabDescriptions: map[string]*mapdata.PrefabDescription{},
	}
	if got := nav.TrafficIconsOnRoute([]nav.NodeUid{1, 2}, nav.NodeLUT{1: {X: 0, Y: 0}, 2: {X: 100, Y: 0}}, md); len(got) != 0 {
		t.Fatalf("non-prefab shared item: got %+v", got)
	}
}

func TestMissingDescriptionHasNoIcons(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	delete(f.md.PrefabDescriptions, testToken)
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("missing description: got %+v", got)
	}
}

func TestMissingNodesHaveNoIcons(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.md.Nodes = map[uint64]*mapdata.Node{}
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("missing nodes: got %+v", got)
	}
}

func TestDescriptionWithoutNodesHasNoIcons(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.desc.Nodes = nil
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("no desc nodes: got %+v", got)
	}
}

func TestRouteNodesNotInPrefabHaveNoIcons(t *testing.T) {
	// The prefab's node uids are not the route nodes: the entry/exit indices
	// cannot be resolved, so the prefab contributes nothing.
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.prefab.NodeUIDs = []uint64{0xAAAA, 0xBBBB}
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("unknown route nodes: got %+v", got)
	}
}

func TestOriginNodeIndexOutOfRangeHasNoIcons(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.prefab.OriginNodeIndex = 5
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("out-of-range origin: got %+v", got)
	}
	f.prefab.OriginNodeIndex = -1
	if got := f.icons(t); len(got) != 0 {
		t.Fatalf("negative origin: got %+v", got)
	}
}

func TestOriginNodeIndexRotatesNodeList(t *testing.T) {
	prefab := &mapdata.Prefab{
		UID:             testPrefabUID,
		Token:           testToken,
		NodeUIDs:        []uint64{testEntryUID, testExitUID},
		OriginNodeIndex: 1,
		ShowSemaphores:  true,
	}
	f := newFixtureWithPrefab(prefab, chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	// After the rotation the entry node is at index 1, so lane data must live
	// there; the lane's curve ends at node 0.
	f.desc.Nodes[0].InputLanes = nil
	f.desc.Nodes[0].OutputLanes = []int{0}
	f.desc.Nodes[1].InputLanes = []int{0}
	f.desc.Nodes[1].OutputLanes = nil
	if got := f.icons(t); len(got) != 1 {
		t.Fatalf("rotated prefab: got %+v", got)
	}
}

// --- distances -------------------------------------------------------------

func TestIconAlongIsWithinEdge(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.Along < 0 || icon.Along > 100 {
		t.Fatalf("along = %v, want 0..100", icon.Along)
	}
	if icon.StopLineAlong < 0 || icon.StopLineAlong > 100 {
		t.Fatalf("stopLineAlong = %v, want 0..100", icon.StopLineAlong)
	}
	if icon.RouteIndex != 0 {
		t.Fatalf("route index = %d", icon.RouteIndex)
	}
}

func TestDistanceUsesNodePositions(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	lut := nav.NodeLUT{
		nav.NodeUid(f.entryUID): {X: 0, Y: 0},
		nav.NodeUid(f.exitUID):  {X: 300, Y: 0},
	}
	icons := nav.TrafficIconsOnRoute(f.route(), lut, f.md)
	if len(icons) != 1 {
		t.Fatalf("got %d icons", len(icons))
	}
	if icons[0].Along < 0 || icons[0].Along > 300 {
		t.Fatalf("along = %v, want 0..300", icons[0].Along)
	}
}

func TestMissingLUTPositionsTreatEdgeAsZeroLength(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icons := nav.TrafficIconsOnRoute(f.route(), nav.NodeLUT{}, f.md)
	if len(icons) != 1 {
		t.Fatalf("got %d icons", len(icons))
	}
	if icons[0].Along != 0 || icons[0].StopLineAlong != 0 {
		t.Fatalf("zero-length edge must give along = 0, got %+v", icons[0])
	}
}

func TestPrefabAlongDegenerateSpan(t *testing.T) {
	f := newFixture(chained(semCurve(0)), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	f.desc.Nodes[0].X, f.desc.Nodes[0].Y = 5, 5
	f.desc.Nodes[1].X, f.desc.Nodes[1].Y = 5, 5
	icon := mustOneIcon(t, f)
	if icon.Along != 0 {
		t.Fatalf("degenerate span: along = %v, want 0", icon.Along)
	}
}

func TestPrefabAlongClampsToEdge(t *testing.T) {
	// A curve that ends beyond the entry/exit span clamps to 1.
	c := semCurve(0)
	c.EndX = 500
	f := newFixture(chained(c), []mapdata.DescSemaphore{sem(0, 0, 0)}, nil)
	f.prefab.ShowSemaphores = true
	icon := mustOneIcon(t, f)
	if icon.Along != 100 {
		t.Fatalf("along = %v, want 100 (clamped)", icon.Along)
	}
}

// --- TrafficAheadOf --------------------------------------------------------

func iconAt(along float64, light bool) nav.TrafficIcon {
	ic := nav.TrafficIcon{Along: along, Type: nav.TrafficIconLight}
	if !light {
		ic.Type = nav.TrafficIconStop
	}
	return ic
}

func TestTrafficAheadOfNoLights(t *testing.T) {
	got := nav.TrafficAheadOf(nil, 0, 300)
	if got.HasTrafficLight || got.WithinHorizon || got.Passed != 0 || got.Distance != 0 {
		t.Fatalf("empty icons: %+v", got)
	}
}

func TestTrafficAheadOfStopSignsDoNotCount(t *testing.T) {
	got := nav.TrafficAheadOf([]nav.TrafficIcon{iconAt(50, false)}, 0, 300)
	if got.HasTrafficLight {
		t.Fatalf("stop sign counted as light: %+v", got)
	}
}

func TestTrafficAheadOfNearestWithinHorizon(t *testing.T) {
	icons := []nav.TrafficIcon{iconAt(200, true), iconAt(120, true), iconAt(400, true)}
	got := nav.TrafficAheadOf(icons, 100, 300)
	if !got.HasTrafficLight || !got.WithinHorizon {
		t.Fatalf("ahead = %+v", got)
	}
	if got.Distance != 20 {
		t.Fatalf("distance = %v, want 20", got.Distance)
	}
	if got.Nearest == nil || got.Nearest.Along != 120 {
		t.Fatalf("nearest = %+v", got.Nearest)
	}
}

func TestTrafficAheadOfBeyondHorizon(t *testing.T) {
	got := nav.TrafficAheadOf([]nav.TrafficIcon{iconAt(900, true)}, 0, 300)
	if !got.HasTrafficLight || got.WithinHorizon {
		t.Fatalf("ahead = %+v", got)
	}
	if got.Distance != 900 {
		t.Fatalf("distance = %v", got.Distance)
	}
}

func TestTrafficAheadOfNegativeHorizonDisablesLimit(t *testing.T) {
	got := nav.TrafficAheadOf([]nav.TrafficIcon{iconAt(9000, true)}, 0, -1)
	if !got.WithinHorizon {
		t.Fatalf("negative horizon must not limit: %+v", got)
	}
}

func TestTrafficAheadOfCountsPassed(t *testing.T) {
	icons := []nav.TrafficIcon{iconAt(10, true), iconAt(50, true), iconAt(500, true)}
	got := nav.TrafficAheadOf(icons, 100, 300)
	if got.Passed != 2 {
		t.Fatalf("passed = %d, want 2", got.Passed)
	}
	if got.Distance != 400 {
		t.Fatalf("distance = %v, want 400", got.Distance)
	}
}

func TestTrafficAheadOfLightAtPositionIsAhead(t *testing.T) {
	got := nav.TrafficAheadOf([]nav.TrafficIcon{iconAt(100, true)}, 100, 300)
	if !got.HasTrafficLight || got.Distance != 0 {
		t.Fatalf("light at position: %+v", got)
	}
}

// --- wire shape ------------------------------------------------------------

func TestTrafficIconJSONShape(t *testing.T) {
	typ := 0
	icon := nav.TrafficIcon{
		Type:           nav.TrafficIconLight,
		Kind:           nav.TrafficKindParity,
		LngLat:         nav.LngLat{Lng: 1, Lat: 2},
		PrefabToken:    "2k011",
		SemaphoreType:  &typ,
		ShowSemaphores: true,
		Along:          10,
		StopLineAlong:  12,
		StopLineLngLat: nav.LngLat{Lng: 1, Lat: 2},
	}
	b, err := json.Marshal(icon)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"type", "kind", "lngLat", "prefabToken", "semaphoreType", "showSemaphores", "along", "stopLineAlong", "stopLineLngLat"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("missing json key %q in %s", key, b)
		}
	}
	if _, ok := m["X"]; ok {
		t.Fatalf("game X must not be serialised: %s", b)
	}
}

func TestTrafficAheadJSONShape(t *testing.T) {
	ahead := nav.TrafficAheadOf([]nav.TrafficIcon{iconAt(10, true)}, 0, 300)
	b, err := json.Marshal(ahead)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"hasTrafficLight", "withinHorizon", "distance", "passed", "nearest"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("missing json key %q in %s", key, b)
		}
	}
}

func TestTrafficAheadWithoutNearestOmitsField(t *testing.T) {
	b, err := json.Marshal(nav.TrafficAheadOf(nil, 0, 300))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["nearest"]; ok {
		t.Fatalf("nearest must be omitted when no light: %s", b)
	}
}

var _ = math.Pi
var _ = libsmap.Lane{}
