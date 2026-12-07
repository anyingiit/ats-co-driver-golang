package geojson

// Regression tests for road chaining. The map data stores a highway as many
// two-node edges; emitting one LineString per edge produced tens of thousands of
// disconnected two-point stubs, so the dashboard map looked broken and fuzzy and
// zoomed-in tiles held only stray fragments.

import (
	"fmt"
	"testing"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/mapdata"
)

// chainData builds a loader.Data with the given edges (start,end node pairs) and
// a node per referenced id.
func chainData(edges [][2]uint64) *loader.Data {
	nodes := map[uint64]*mapdata.Node{}
	roads := map[uint64]*mapdata.Road{}
	for i, e := range edges {
		for _, uid := range e {
			if _, ok := nodes[uid]; !ok {
				nodes[uid] = &mapdata.Node{UID: uid, X: float64(uid) * 10, Y: float64(uid) * 5}
			}
		}
		roads[uint64(100+i)] = &mapdata.Road{
			UID: uint64(100 + i), StartNodeUID: e[0], EndNodeUID: e[1],
			RoadLookToken: "freeway",
		}
	}
	return &loader.Data{MappedData: &mapdata.MappedData{Nodes: nodes, Roads: roads}}
}

func roadFeatures(t *testing.T, d *loader.Data) []map[string]any {
	t.Helper()
	feats, err := MapFeatureCollection(d)
	if err != nil {
		t.Fatal(err)
	}
	out := []map[string]any{}
	for _, f := range feats {
		if p, _ := f["properties"].(map[string]any); p != nil && p["type"] == "road" {
			out = append(out, f)
		}
	}
	return out
}

// geometryCoords returns the LineString coordinates of a feature.
func geometryCoords(t *testing.T, f map[string]any) [][]float64 {
	t.Helper()
	g, _ := f["geometry"].(map[string]any)
	if g == nil || g["type"] != "LineString" {
		t.Fatalf("not a LineString: %v", f["geometry"])
	}
	raw, _ := g["coordinates"].([]any)
	out := make([][]float64, 0, len(raw))
	for _, c := range raw {
		pt, _ := c.([]float64)
		out = append(out, pt)
	}
	return out
}

func TestRoadChainMergesConnectedEdges(t *testing.T) {
	// A straight highway 1-2-3-4-5 as four edges.
	d := chainData([][2]uint64{{1, 2}, {2, 3}, {3, 4}, {4, 5}})
	roads := roadFeatures(t, d)
	if len(roads) != 1 {
		t.Fatalf("connected edges must merge into one polyline, got %d features", len(roads))
	}
	coords := geometryCoords(t, roads[0])
	if len(coords) != 5 {
		t.Fatalf("polyline has %d points, want 5: %v", len(coords), coords)
	}
	for i := 1; i < len(coords); i++ {
		if coords[i][0] <= coords[i-1][0] {
			t.Fatalf("polyline is not monotonic in longitude: %v", coords)
		}
	}
}

func TestRoadChainHandlesReversedEdgeDirection(t *testing.T) {
	// Edges given in mixed orientation must still chain: 1->2, 3->2, 3->4.
	d := chainData([][2]uint64{{1, 2}, {3, 2}, {3, 4}})
	roads := roadFeatures(t, d)
	if len(roads) != 1 {
		t.Fatalf("mixed-orientation edges must merge, got %d features", len(roads))
	}
	if got := len(geometryCoords(t, roads[0])); got != 4 {
		t.Fatalf("points = %d, want 4", got)
	}
}

func TestRoadChainKeepsDisconnectedRoadsSeparate(t *testing.T) {
	// Two unrelated highways must stay two features.
	d := chainData([][2]uint64{{1, 2}, {2, 3}, {10, 11}, {11, 12}})
	roads := roadFeatures(t, d)
	if len(roads) != 2 {
		t.Fatalf("disconnected roads = %d features, want 2", len(roads))
	}
}

func TestRoadChainIsDeterministic(t *testing.T) {
	// Same input twice must produce byte-identical geometry (the generator feeds
	// a reproducible build).
	d := chainData([][2]uint64{{1, 2}, {2, 3}, {3, 4}})
	first := fmt.Sprintf("%v", roadFeatures(t, d))
	second := fmt.Sprintf("%v", roadFeatures(t, d))
	if first != second {
		t.Fatal("road chaining is not deterministic")
	}
}

func TestRoadChainNoRoads(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{Nodes: map[uint64]*mapdata.Node{}, Roads: map[uint64]*mapdata.Road{}}}
	feats, err := MapFeatureCollection(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range feats {
		if p, _ := f["properties"].(map[string]any); p != nil && p["type"] == "road" {
			t.Fatalf("no roads expected, got %v", f)
		}
	}
}

func TestRoadChainDropsConsecutiveDuplicates(t *testing.T) {
	// Two edges sharing a node produce the shared coordinate twice at the join;
	// degenerate zero-length segments cause renderer artifacts ("毛边").
	d := chainData([][2]uint64{{1, 2}, {2, 3}})
	roads := roadFeatures(t, d)
	if len(roads) != 1 {
		t.Fatalf("roads = %d", len(roads))
	}
	coords := geometryCoords(t, roads[0])
	for i := 1; i < len(coords); i++ {
		if coords[i][0] == coords[i-1][0] && coords[i][1] == coords[i-1][1] {
			t.Fatalf("duplicate consecutive vertex at %d: %v", i, coords)
		}
	}
}

func TestDedupeConsecutive(t *testing.T) {
	if got := dedupeConsecutive(nil); len(got) != 0 {
		t.Fatalf("nil: %v", got)
	}
	in := [][]float64{{1, 1}, {1, 1}, {2, 2}, {2, 2}, {2, 2}, {3, 3}}
	got := dedupeConsecutive(in)
	if len(got) != 3 {
		t.Fatalf("dedupe = %v, want 3 points", got)
	}
	// Non-consecutive repeats are preserved (a road may legitimately loop).
	loop := [][]float64{{1, 1}, {2, 2}, {1, 1}}
	if got := dedupeConsecutive(loop); len(got) != 3 {
		t.Fatalf("loop = %v, want 3 points", got)
	}
}

func TestRoadWidthFromLaneConfiguration(t *testing.T) {
	// The dashboard draws true widths above zoom 10, so the value must reflect
	// the real carriageway: a 2-lane local road is ~7 m, a divided 6-lane highway
	// is 6*3.5 + median.
	newData := func() *loader.Data {
		return &loader.Data{MappedData: &mapdata.MappedData{
			Nodes: map[uint64]*mapdata.Node{},
			Roads: map[uint64]*mapdata.Road{},
			RoadLooks: map[string]*mapdata.RoadLook{
				"local2": {Token: "local2", LanesLeft: []string{"a"}, LanesRight: []string{"b"}},
				"hwy6":   {Token: "hwy6", LanesLeft: []string{"a", "b", "c"}, LanesRight: []string{"d", "e", "f"}},
				"oneway": {Token: "oneway", LanesLeft: []string{"a", "b"}},
				"nolanes": {Token: "nolanes"},
			},
		}}
	}
	d := newData()
	cases := []struct {
		look  string
		want  float64
		exact bool
	}{
		{"local2", 7.0 + 2.0, true},  // 2 lanes x3.5 + median
		{"hwy6", 21.0 + 2.0, true},   // 6 lanes x3.5 + median
		{"oneway", 7.0, true},        // 2 lanes, no median
		{"nolanes", 7.0, true},       // no lane info -> 2 lanes default
		{"missing", 7.0, true},       // unknown look -> sane fallback
	}
	for _, c := range cases {
		got, ok := roadWidthM(d, &mapdata.Road{RoadLookToken: c.look})
		if !ok || got != c.want {
			t.Fatalf("roadWidthM(%q) = %v (ok=%v), want %v", c.look, got, ok, c.want)
		}
	}
	// A divided road without a look falls back to the divided width.
	if got, ok := roadWidthM(d, &mapdata.Road{MaybeDivided: true}); !ok || got != 8.0 {
		t.Fatalf("divided fallback = %v (ok=%v), want 8", got, ok)
	}
	// Nil road / nil data must be safe.
	if _, ok := roadWidthM(d, nil); ok {
		t.Fatal("nil road must not report a width")
	}
	if _, ok := roadWidthM(&loader.Data{MappedData: &mapdata.MappedData{}}, &mapdata.Road{}); !ok {
		t.Fatal("nil look must still fall back")
	}
}

func TestRoadChainCarriesWidth(t *testing.T) {
	d := &loader.Data{MappedData: &mapdata.MappedData{
		Nodes: map[uint64]*mapdata.Node{
			1: {UID: 1, X: 10, Y: 20}, 2: {UID: 2, X: 20, Y: 30}, 3: {UID: 3, X: 30, Y: 40},
		},
		Roads: map[uint64]*mapdata.Road{
			10: {UID: 10, StartNodeUID: 1, EndNodeUID: 2, RoadLookToken: "hwy"},
			11: {UID: 11, StartNodeUID: 2, EndNodeUID: 3, RoadLookToken: ""},
		},
		RoadLooks: map[string]*mapdata.RoadLook{
			"hwy": {Token: "hwy", LanesLeft: []string{"a", "b"}, LanesRight: []string{"c", "d"}},
		},
	}}
	roads := roadFeatures(t, d)
	if len(roads) != 1 {
		t.Fatalf("roads = %d", len(roads))
	}
	w, ok := roads[0]["properties"].(map[string]any)["w"].(float64)
	if !ok || w <= 0 {
		t.Fatalf("chained road must carry a width, got %v", roads[0]["properties"])
	}
}
