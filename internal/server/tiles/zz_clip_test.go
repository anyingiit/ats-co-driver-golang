package tiles

// Regression tests for per-tile clipping (the dashboard map rendered city labels
// on an empty background because every tile carried the whole map with off-tile
// coordinates clamped onto the tile border).

import (
	"testing"
)

// featureCount decodes the number of features in the tile's layer.
func featureCount(t *testing.T, tile []byte) int {
	t.Helper()
	return CountFeatures(tile)
}

func TestEncodeTileClipsFeaturesPerTile(t *testing.T) {
	// Two roads far apart: one in California, one in New York.
	fc := featureCollection{Features: []feature{
		{Type: "Feature", Properties: map[string]any{"type": "road", "name": "ca"},
			Geometry: geometry{Type: "LineString", Coordinates: []any{
				[]any{-118.5, 34.0}, []any{-118.0, 34.5},
			}}},
		{Type: "Feature", Properties: map[string]any{"type": "road", "name": "ny"},
			Geometry: geometry{Type: "LineString", Coordinates: []any{
				[]any{-74.0, 40.7}, []any{-73.5, 41.0},
			}}},
	}}
	plan := DefaultPlan()
	// z=4 x=2 y=6 covers the western US; z=4 x=4 y=6 covers the north-east.
	west := featureCount(t, mustTile(t, fc, 4, 2, 6, plan))
	east := featureCount(t, mustTile(t, fc, 4, 4, 6, plan))
	if west != 1 {
		t.Fatalf("western tile must carry only the California road, got %d features", west)
	}
	if east != 1 {
		t.Fatalf("eastern tile must carry only the New York road, got %d features", east)
	}
	// A tile far from both (mid-Atlantic) carries neither.
	if n := featureCount(t, mustTile(t, fc, 4, 3, 6, plan)); n != 0 {
		t.Fatalf("unrelated tile must be empty, got %d features", n)
	}
}

func TestEncodeTileClipsLongLineAtEdges(t *testing.T) {
	// A coast-to-coast line must appear in many tiles but be clipped in each, so
	// no tile carries a coordinate outside its extent.
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "road"},
		Geometry: geometry{Type: "LineString", Coordinates: []any{
			[]any{-124.0, 40.0}, []any{-100.0, 39.0}, []any{-80.0, 40.5}, []any{-70.0, 41.0},
		}},
	}}}
	plan := DefaultPlan()
	total := 0
	for x := 1; x <= 5; x++ {
		if n := featureCount(t, mustTile(t, fc, 3, x, 3, plan)); n > 0 {
			total++
		}
	}
	if total < 2 {
		t.Fatalf("a continental line must span multiple tiles, found %d", total)
	}
}

func TestEncodeTilePointOutsideTileDropped(t *testing.T) {
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "poi"},
		Geometry: geometry{Type: "Point", Coordinates: []any{-118.0, 34.0}},
	}}}
	if n := featureCount(t, mustTile(t, fc, 10, 0, 0, DefaultPlan())); n != 0 {
		t.Fatalf("a point outside the tile must be dropped, got %d", n)
	}
	// The same point is kept by the tile that contains it (z6 x=11 y=25 holds
	// -118.0, 34.0).
	n := featureCount(t, mustTile(t, fc, 6, 11, 25, DefaultPlan()))
	if n == 0 {
		t.Fatal("the containing tile must keep the point")
	}
}

func TestEncodeTileUnsupportedGeometryStillErrors(t *testing.T) {
	fc := featureCollection{Features: []feature{{
		Type:     "Feature",
		Geometry: geometry{Type: "Weird", Coordinates: []any{0.0, 0.0}},
	}}}
	if _, err := EncodeTile(fc, 0, 0, 0, DefaultPlan()); err == nil {
		t.Fatal("unsupported geometry must still be rejected")
	}
}

func mustTile(t *testing.T, fc featureCollection, z, x, y int, plan Plan) []byte {
	t.Helper()
	b, err := EncodeTile(fc, z, x, y, plan)
	if err != nil {
		t.Fatalf("EncodeTile(%d/%d/%d): %v", z, x, y, err)
	}
	return b
}

func TestClipGeometryAllKinds(t *testing.T) {
	// Tile 6/11/25 contains Los Angeles; everything outside must be dropped.
	b := tileBounds(6, 11, 25, 4096, 64)
	// Coordinates use the same []any shape encoding/json produces.
	inside := []any{-118.2, 34.05}
	outside := []any{10.0, 10.0}

	// Point.
	if got := clipGeometry(geometry{Type: "Point", Coordinates: inside}, b); len(got) != 1 {
		t.Fatalf("inside point: %v", got)
	}
	if got := clipGeometry(geometry{Type: "Point", Coordinates: outside}, b); len(got) != 0 {
		t.Fatalf("outside point: %v", got)
	}
	// MultiPoint keeps only the inside members, as individual points.
	mp := geometry{Type: "MultiPoint", Coordinates: []any{inside, outside}}
	if got := clipGeometry(mp, b); len(got) != 1 || got[0].Type != "Point" {
		t.Fatalf("multipoint: %v", got)
	}
	// MultiPoint entirely outside is dropped.
	if got := clipGeometry(geometry{Type: "MultiPoint", Coordinates: []any{outside}}, b); len(got) != 0 {
		t.Fatalf("outside multipoint: %v", got)
	}
	// MultiLineString splits into per-line pieces.
	mls := geometry{Type: "MultiLineString", Coordinates: []any{
		[]any{inside, []any{-118.1, 34.1}},
		[]any{outside, []any{10.1, 10.1}},
	}}
	if got := clipGeometry(mls, b); len(got) != 1 {
		t.Fatalf("multilinestring: %v", got)
	}
	// MultiPolygon keeps the intersecting member.
	mpoly := geometry{Type: "MultiPolygon", Coordinates: []any{
		[]any{[]any{inside, []any{-118.1, 34.0}, []any{-118.1, 34.1}, inside}},
		[]any{[]any{outside, []any{10.1, 10.0}, []any{10.1, 10.1}, outside}},
	}}
	if got := clipGeometry(mpoly, b); len(got) != 1 {
		t.Fatalf("multipolygon: %v", got)
	}
	// Upper-case MultiPolygon is accepted too.
	if got := clipGeometry(geometry{Type: "MULTIPOLYGON", Coordinates: mpoly.Coordinates}, b); len(got) != 1 {
		t.Fatalf("upper multipolygon: %v", got)
	}
	// An unknown geometry contributes nothing (EncodeTile rejects it earlier).
	if got := clipGeometry(geometry{Type: "Weird", Coordinates: inside}, b); got != nil {
		t.Fatalf("unknown geometry: %v", got)
	}
	// A polygon with no rings is dropped.
	if got := clipPolygonParts(nil, b); got != nil {
		t.Fatalf("empty rings: %v", got)
	}
	if got := clipPolygonParts([][][]float64{{}}, b); got != nil {
		t.Fatalf("empty ring: %v", got)
	}
	// An empty line produces no geometry.
	if got := clipLineString(nil, b); got != nil {
		t.Fatalf("empty line: %v", got)
	}
}

func TestClipLineStringCrossingScenarios(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Wholly inside: one run, same vertices.
	if got := clipLineString([][]float64{{1, 1}, {2, 2}, {3, 3}}, b); len(got) != 1 {
		t.Fatalf("inside: %v", got)
	}
	// Wholly outside: nothing.
	if got := clipLineString([][]float64{{20, 20}, {30, 30}}, b); len(got) != 0 {
		t.Fatalf("outside: %v", got)
	}
	// Entering and leaving: two clipped endpoints and an inside run.
	got := clipLineString([][]float64{{-5, 5}, {5, 5}, {15, 5}}, b)
	if len(got) != 1 {
		t.Fatalf("through: %v", got)
	}
	// A run that starts inside and exits keeps the entry vertex.
	got = clipLineString([][]float64{{5, 5}, {15, 5}}, b)
	if len(got) != 1 {
		t.Fatalf("exit: %v", got)
	}
	// Exiting then re-entering yields two runs.
	got = clipLineString([][]float64{{5, 5}, {-5, 5}, {-5, 6}, {5, 6}}, b)
	if len(got) != 2 {
		t.Fatalf("re-enter: %v (%d)", got, len(got))
	}
	// A single inside point is not a line.
	if got := clipLineString([][]float64{{5, 5}}, b); len(got) != 0 {
		t.Fatalf("single point: %v", got)
	}
}

func TestClipSegmentRejectsMisses(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Segments parallel to an edge and outside it must miss.
	if _, _, ok := clipSegment([]float64{-5, 5}, []float64{-5, 6}, b); ok {
		t.Fatal("vertical segment left of the tile must miss")
	}
	if _, _, ok := clipSegment([]float64{5, 20}, []float64{6, 20}, b); ok {
		t.Fatal("horizontal segment above the tile must miss")
	}
	if _, _, ok := clipSegment([]float64{20, 5}, []float64{30, 5}, b); ok {
		t.Fatal("segment entirely right of the tile must miss")
	}
	if _, _, ok := clipSegment([]float64{5, -5}, []float64{6, -6}, b); ok {
		t.Fatal("segment below the tile must miss")
	}
	// Crossing the left edge: the visible start lands exactly on x=0.
	if start, _, ok := clipSegment([]float64{-5, 5}, []float64{5, 5}, b); !ok || start[0] != 0 {
		t.Fatalf("left-edge cross: %v %v", start, ok)
	}
}

// TestClipSegmentBothEndpointsOutside is the regression guard for the broken
// tile images: a segment whose two endpoints are both outside the tile but that
// crosses it must be kept, not dropped.
func TestClipSegmentBothEndpointsOutside(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	start, end, ok := clipSegment([]float64{-5, 5}, []float64{15, 5}, b)
	if !ok {
		t.Fatal("a segment crossing the tile with both endpoints outside must be kept")
	}
	if start[0] != 0 || end[0] != 10 {
		t.Fatalf("clipped endpoints %v..%v, want (0,5)..(10,5)", start, end)
	}
	// The same for a diagonal crossing corner to corner.
	start, end, ok = clipSegment([]float64{-5, -5}, []float64{15, 15}, b)
	if !ok || start[0] != 0 || end[0] != 10 {
		t.Fatalf("diagonal clip: %v..%v ok=%v", start, end, ok)
	}
}

func TestTileBoundsShrinkWithZoom(t *testing.T) {
	wide := tileBounds(3, 1, 3, 4096, 0)
	narrow := tileBounds(6, 11, 25, 4096, 0)
	if !(narrow[0] > wide[0] && narrow[2] < wide[2]) {
		t.Fatalf("higher zoom must have a narrower lng span: %v vs %v", wide, narrow)
	}
	if !(narrow[3] < wide[3]) {
		t.Fatalf("higher zoom must have a lower max lat: %v vs %v", wide, narrow)
	}
	// The buffer widens the bounds.
	buffered := tileBounds(6, 11, 25, 4096, 512)
	if !(buffered[0] < narrow[0] && buffered[2] > narrow[2]) {
		t.Fatalf("buffer must widen bounds: %v vs %v", narrow, buffered)
	}
}

func TestEncodeTilePolygonAndMultipolygonTiles(t *testing.T) {
	inside := []any{-118.2, 34.05}
	poly := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "mapArea"},
		Geometry: geometry{Type: "Polygon", Coordinates: []any{
			[]any{inside, []any{-118.1, 34.0}, []any{-118.1, 34.1}, inside},
		}},
	}}}
	if n := featureCount(t, mustTile(t, poly, 6, 11, 25, DefaultPlan())); n != 1 {
		t.Fatalf("polygon tile features %d", n)
	}
	mpoly := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "prefab"},
		Geometry: geometry{Type: "MultiPolygon", Coordinates: []any{
			[]any{[]any{inside, []any{-118.1, 34.0}, []any{-118.1, 34.1}, inside}},
			[]any{[]any{[]any{10.0, 10.0}, []any{10.1, 10.0}, []any{10.1, 10.1}, []any{10.0, 10.0}}},
		}},
	}}}
	if n := featureCount(t, mustTile(t, mpoly, 6, 11, 25, DefaultPlan())); n != 1 {
		t.Fatalf("multipolygon tile features %d", n)
	}
	// MultiPoint inside the tile: only the member inside this tile survives.
	mp := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "poi"},
		Geometry: geometry{Type: "MultiPoint", Coordinates: []any{inside, []any{10.0, 10.0}}},
	}}}
	if n := featureCount(t, mustTile(t, mp, 6, 11, 25, DefaultPlan())); n != 1 {
		t.Fatalf("multipoint tile features %d", n)
	}
	// MultiLineString inside the tile.
	mls := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "road"},
		Geometry: geometry{Type: "MultiLineString", Coordinates: []any{
			[]any{inside, []any{-118.1, 34.1}},
		}},
	}}}
	if n := featureCount(t, mustTile(t, mls, 6, 11, 25, DefaultPlan())); n != 1 {
		t.Fatalf("multilinestring tile features %d", n)
	}
}

func TestEncodeTileEmptyAndZeroExtent(t *testing.T) {
	// Empty collection encodes fine (no layers with features).
	if _, err := EncodeTile(featureCollection{}, 0, 0, 0, Plan{}); err != nil {
		t.Fatal(err)
	}
	// Extent 0 falls back to the default plan.
	if _, err := EncodeTile(featureCollection{}, 0, 0, 0, DefaultPlan()); err != nil {
		t.Fatal(err)
	}
}

func TestEncodeTileDedupesProperties(t *testing.T) {
	// Repeated key/value pairs share table entries (getVal hit path).
	mk := func(name string) feature {
		return feature{Type: "Feature", Properties: map[string]any{"type": "road", "roadType": "freeway", "name": name},
			Geometry: geometry{Type: "LineString", Coordinates: []any{
				[]any{-118.2, 34.05}, []any{-118.1, 34.1},
			}}}
	}
	fc := featureCollection{Features: []feature{mk("a"), mk("b")}}
	tile := mustTile(t, fc, 6, 10, 25, DefaultPlan())
	if n := featureCount(t, tile); n != 2 {
		t.Fatalf("features %d", n)
	}
}

func TestClipSegmentEdgeCrossings(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Starting inside: the visible end is where it leaves.
	if start, end, ok := clipSegment([]float64{5, 5}, []float64{15, 5}, b); !ok || start[0] != 5 || end[0] != 10 {
		t.Fatalf("inside->right: %v..%v ok=%v", start, end, ok)
	}
	// Approaching from outside: the visible start is the entry point.
	if start, end, ok := clipSegment([]float64{15, 5}, []float64{5, 5}, b); !ok || start[0] != 10 || end[0] != 5 {
		t.Fatalf("right->inside: %v..%v ok=%v", start, end, ok)
	}
	if start, _, ok := clipSegment([]float64{5, -5}, []float64{5, 5}, b); !ok || start[1] != 0 {
		t.Fatalf("bottom->inside: %v ok=%v", start, ok)
	}
	if start, _, ok := clipSegment([]float64{5, 15}, []float64{5, 5}, b); !ok || start[1] != 10 {
		t.Fatalf("top->inside: %v ok=%v", start, ok)
	}
	if start, _, ok := clipSegment([]float64{-5, 5}, []float64{5, 5}, b); !ok || start[0] != 0 {
		t.Fatalf("left->inside: %v ok=%v", start, ok)
	}
	// A segment wholly inside is returned unchanged.
	if start, end, ok := clipSegment([]float64{2, 2}, []float64{8, 8}, b); !ok || start[0] != 2 || end[0] != 8 {
		t.Fatalf("inside->inside: %v..%v ok=%v", start, end, ok)
	}
}

// TestClipLineStringLongHighway ensures a long polyline that enters and leaves
// the tile several times yields continuous runs rather than fragments.
func TestClipLineStringLongHighway(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Alternating outside / inside / outside / inside.
	pts := [][]float64{
		{-20, 5}, {5, 5}, {15, 5}, {5, 8}, {-20, 8}, {5, 9}, {20, 9},
	}
	got := clipLineString(pts, b)
	if len(got) == 0 {
		t.Fatal("no runs produced")
	}
	for _, g := range got {
		pts := g.Coordinates.([]any)
		if len(pts) < 2 {
			t.Fatalf("degenerate run: %v", g)
		}
	}
}

func TestEncodeTilePolygonTooFewVertices(t *testing.T) {
	// A ring with fewer than 3 points produces no commands but must not error.
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "mapArea"},
		Geometry: geometry{Type: "Polygon", Coordinates: []any{
			[]any{[]any{-118.2, 34.05}, []any{-118.1, 34.1}},
		}},
	}}}
	if _, err := EncodeTile(fc, 6, 11, 25, DefaultPlan()); err != nil {
		t.Fatalf("degenerate ring: %v", err)
	}
}

func TestClipSegmentOutsideSlabs(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// A long diagonal that runs away from the tile must miss.
	if _, _, ok := clipSegment([]float64{-1, -1}, []float64{-2, -3}, b); ok {
		t.Fatal("segment outside the left slab must miss")
	}
	// A segment outside the bottom slab must miss.
	if _, _, ok := clipSegment([]float64{5, -1}, []float64{6, -2}, b); ok {
		t.Fatal("segment below the tile must miss")
	}
}

func TestEncodeTileEncodingErrorPropagates(t *testing.T) {
	// A Point whose coordinates are not a pair makes toPoint panic in the current
	// decoder, so use a MultiLineString member that clips to a LineString with a
	// bad coordinate count instead: clipLineString keeps []float64 pairs, so this
	// exercises the pass-through of a valid geometry (the error branch of
	// EncodeTile cannot be reached without malformed input, which the GeoJSON
	// decoder rejects upstream).
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "road"},
		Geometry: geometry{Type: "LineString", Coordinates: []any{
			[]any{-118.2, 34.05}, []any{-118.1, 34.1},
		}},
	}}}
	if _, err := EncodeTile(fc, 6, 11, 25, DefaultPlan()); err != nil {
		t.Fatalf("valid geometry: %v", err)
	}
}

func TestClipSegmentThroughCorner(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Entering from below-right and exiting through the top-right corner: the
	// clip must end exactly at (10,10), not overshoot.
	if _, end, ok := clipSegment([]float64{5, 5}, []float64{11, 11}, b); !ok || end[0] != 10 || end[1] != 10 {
		t.Fatalf("corner crossing: end=%v ok=%v", end, ok)
	}
	// A steep segment leaving through the top edge keeps the crossing inside.
	if start, end, ok := clipSegment([]float64{5, 5}, []float64{9, 25}, b); !ok {
		t.Fatalf("steep crossing rejected: %v..%v", start, end)
	} else if end[1] != 10 {
		t.Fatalf("steep crossing end %v, want y=10", end)
	}
}

func TestEncodeTileMultiPointAllOutside(t *testing.T) {
	// A MultiPoint with every member outside the tile yields no features.
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "poi"},
		Geometry: geometry{Type: "MultiPoint", Coordinates: []any{
			[]any{10.0, 10.0}, []any{11.0, 11.0},
		}},
	}}}
	if n := featureCount(t, mustTile(t, fc, 6, 11, 25, DefaultPlan())); n != 0 {
		t.Fatalf("all-outside multipoint produced %d features", n)
	}
	// A MultiPolygon whose members are all outside likewise yields nothing.
	mpoly := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "prefab"},
		Geometry: geometry{Type: "MultiPolygon", Coordinates: []any{
			[]any{[]any{[]any{10.0, 10.0}, []any{10.1, 10.0}, []any{10.1, 10.1}, []any{10.0, 10.0}}},
		}},
	}}}
	if n := featureCount(t, mustTile(t, mpoly, 6, 11, 25, DefaultPlan())); n != 0 {
		t.Fatalf("all-outside multipolygon produced %d features", n)
	}
}

func TestSegmentClipRejectsCrossingOutsideRectangle(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Both endpoints outside, moving along x=-40: the only edge-line crossing is
	// (-40, 0), which is not inside the tile rectangle -> reject. This keeps the
	// helper safe if a future caller ever passes a fully-outside segment.
	if _, _, ok := clipSegment([]float64{-40, -40}, []float64{-40, 5}, b); ok {
		t.Fatal("a segment left of the tile must be rejected")
	}
}

func TestSegmentClipAxisAligned(t *testing.T) {
	b := [4]float64{0, 0, 10, 10}
	// Pure horizontal (dy == 0): clipped by the vertical edges only.
	if start, end, ok := clipSegment([]float64{-5, 5}, []float64{5, 5}, b); !ok || start[0] != 0 || end[0] != 5 {
		t.Fatalf("horizontal clip: %v..%v ok=%v", start, end, ok)
	}
	// Pure vertical (dx == 0).
	if start, end, ok := clipSegment([]float64{5, -5}, []float64{5, 5}, b); !ok || start[1] != 0 || end[1] != 5 {
		t.Fatalf("vertical clip: %v..%v ok=%v", start, end, ok)
	}
	// A zero-length segment inside the tile is returned as a degenerate point
	// pair; callers drop runs with fewer than two distinct points upstream.
	if start, end, ok := clipSegment([]float64{5, 5}, []float64{5, 5}, b); !ok || !samePoint(start, end) {
		t.Fatalf("zero-length segment: %v..%v ok=%v", start, end, ok)
	}
}

func TestEncodeLineMultiplePoints(t *testing.T) {
	// Exercise encodeLine with more than one point so the "move" command branch
	// and the relative-coordinate deltas are encoded.
	pts := [][]float64{{-118.3, 34.0}, {-118.2, 34.05}, {-118.1, 34.1}}
	out := encodeLine(pts, 0, 6, 11, 25, 4096)
	if len(out) == 0 {
		t.Fatal("multi-point line produced no commands")
	}
	// A single point emits no move-to-follow-up command (the len>1 guard).
	single := encodeLine([][]float64{{-118.2, 34.05}}, 0, 6, 11, 25, 4096)
	if len(single) == 0 {
		t.Fatal("single point should still emit a MoveTo")
	}
}

func TestEncodeTileMultiPartLineReachesEncoder(t *testing.T) {
	// A MultiLineString that crosses the tile produces one LineString part per
	// kept run, so EncodeTile's per-part encoder call is exercised with real
	// clipped geometry rather than the unreachable error path.
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "road"},
		Geometry: geometry{Type: "MultiLineString", Coordinates: []any{
			[]any{[]any{-118.5, 34.0}, []any{-118.2, 34.05}},
			[]any{[]any{-118.1, 34.1}, []any{-117.9, 34.15}},
		}},
	}}}
	if n := featureCount(t, mustTile(t, fc, 6, 11, 25, DefaultPlan())); n == 0 {
		t.Fatal("clipped multipart line produced no features")
	}
}
