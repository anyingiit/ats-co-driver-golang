package tiles

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
)

// GeoJSON feature (subset used by the mini map fixture).
type featureCollection struct {
	Type     string    `json:"type"`
	Features []feature `json:"features"`
}
type feature struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Geometry   geometry       `json:"geometry"`
}
type geometry struct {
	Type        string `json:"type"`
	Coordinates any    `json:"coordinates"`
}

// Plan describes the geojson-vt tile plan (06-go-design/server.md).
type Plan struct {
	MaxZoom      int
	IndexMaxZoom int
	Tolerance    float64
	Buffer       int
	Extent       int
}

// DefaultPlan mirrors the G-05 mini-map generation plan.
func DefaultPlan() Plan {
	return Plan{MaxZoom: 15, IndexMaxZoom: 4, Tolerance: 3, Buffer: 64, Extent: 4096}
}

// Generator turns a GeoJSON file into MVT tiles. P4-W6c implements a
// deterministic single-layer ("roads") encoder sufficient for the G-05
// semantic comparison; full geojson-vt clipping/simplification is W6d+.
type Generator struct {
	mu       sync.Mutex
	path     string
	plan     Plan
	epoch    int
	rebuilds int
	fc       *featureCollection
	boxes    [][4]float64
}

// NewGenerator returns a generator for a GeoJSON path.
func NewGenerator(path string, plan Plan) *Generator {
	if plan.Extent == 0 {
		plan = DefaultPlan()
	}
	return &Generator{path: path, plan: plan}
}

// Rebuild clears derived state (DLC/map rebuild) and bumps the epoch.
func (g *Generator) Rebuild() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.epoch++
	g.rebuilds++
	g.fc = nil
	g.boxes = nil
}

// Stats returns (epoch, rebuilds) for tests/DLC rebuild.
func (g *Generator) Stats() (int, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.epoch, g.rebuilds
}

// Generate returns the MVT bytes for tile z/x/y.
func (g *Generator) Generate(z, x, y int) ([]byte, error) {
	g.mu.Lock()
	if g.fc == nil {
		b, err := os.ReadFile(g.path)
		if err != nil {
			g.mu.Unlock()
			return nil, err
		}
		var fc featureCollection
		if err := json.Unmarshal(b, &fc); err != nil {
			g.mu.Unlock()
			return nil, err
		}
		g.fc = &fc
		g.boxes = featureBoxes(fc)
	}
	fc, boxes := *g.fc, g.boxes
	g.mu.Unlock()
	return encodeTile(fc, boxes, z, x, y, g.plan)
}

// EncodeTile encodes a FeatureCollection into a single-layer MVT tile.
func EncodeTile(fc featureCollection, z, x, y int, plan Plan) ([]byte, error) {
	return encodeTile(fc, featureBoxes(fc), z, x, y, plan)
}

func encodeTile(fc featureCollection, boxes [][4]float64, z, x, y int, plan Plan) ([]byte, error) {
	if plan.Extent == 0 {
		plan = DefaultPlan()
	}
	ext := float64(plan.Extent)
	type valueTable struct {
		vals []any
		idx  map[string]int
	}
	keys := []string{}
	keyIdx := map[string]int{}
	values := []any{}
	valueIdx := map[string]int{}
	getKey := func(k string) int {
		if i, ok := keyIdx[k]; ok {
			return i
		}
		keyIdx[k] = len(keys)
		keys = append(keys, k)
		return keyIdx[k]
	}
	getVal := func(v any) int {
		key := fmt.Sprintf("%T:%v", v, v)
		if i, ok := valueIdx[key]; ok {
			return i
		}
		valueIdx[key] = len(values)
		values = append(values, v)
		return valueIdx[key]
	}
	type encFeature struct {
		tags     []int
		geomType int
		geom     []int
		layer    string
	}
	// A tile carries only the geometry that intersects it, clipped at the tile
	// boundary. Without this every tile received the whole map with off-tile
	// coordinates clamped onto the edge, which collapsed the road network onto the
	// border and made the dashboard render city labels on an empty background.
	bounds := tileBounds(z, x, y, ext, float64(plan.Buffer))
	feats := []encFeature{}
	for fi, f := range fc.Features {
		if fi < len(boxes) {
			b := boxes[fi]
			if b[2] < bounds[0] || b[0] > bounds[2] || b[3] < bounds[1] || b[1] > bounds[3] {
				continue
			}
		}
		kind := geomTypeCode(f.Geometry.Type)
		if kind == 0 {
			return nil, fmt.Errorf("unsupported geometry %q", f.Geometry.Type)
		}
		layerName := tileLayerFor(f.Properties)
		if layerName == "" {
			continue
		}
		propKeys := make([]string, 0, len(f.Properties))
		for k := range f.Properties {
			propKeys = append(propKeys, k)
		}
		sort.Strings(propKeys)
		tags := []int{}
		for _, k := range propKeys {
			tags = append(tags, getKey(k), getVal(f.Properties[k]))
		}
		// clipGeometry only ever returns Point/LineString/Polygon parts (other
		// kinds were rejected above), so the encoders below always succeed.
		for _, part := range clipGeometry(f.Geometry, bounds) {
			feats = append(feats, encFeature{
				tags:     tags,
				geomType: geomTypeCode(part.Type),
				geom:     encodeClippedGeometry(part, z, x, y, ext),
				layer:    layerName,
			})
		}
	}
	// One MVT layer per style source-layer. The dashboard style asks for
	// "roads" (lines), "areas" (mapArea/prefab fills) and "pois" (symbol icons);
	// writing everything into a single "roads" layer made the fills and the
	// service/fuel/rest icons disappear entirely.
	tile := []byte{}
	for _, layerName := range []string{"areas", "roads", "pois"} {
		// Always emit the "roads" layer even when it has no features: an empty
		// but valid MVT keeps the handler contract (a tile with data vs. "no
		// data"), while areas/pois may legitimately be absent (a tile that only
		// covers countryside has no fills or POIs).
		if layerName != "roads" {
			present := false
			for _, f := range feats {
				if f.layer == layerName {
					present = true
					break
				}
			}
			if !present {
				continue
			}
		}
		layer := []byte{}
		layer = appendString(layer, 1, layerName)
		layered := false
		for _, f := range feats {
			if f.layer != layerName {
				continue
			}
			layered = true
			body := []byte{}
			if len(f.tags) > 0 {
				body = appendPacked(body, 2, f.tags)
			}
			body = appendVarintField(body, 3, uint64(f.geomType))
			body = appendPacked(body, 4, f.geom)
			layer = appendMessage(layer, 2, body)
		}
		_ = layered
		for _, k := range keys {
			layer = appendString(layer, 3, k)
		}
		for _, v := range values {
			layer = appendValue(layer, 4, v)
		}
		layer = appendVarintField(layer, 5, uint64(plan.Extent))
		layer = appendVarintField(layer, 15, 2)
		tile = appendMessage(tile, 3, layer)
	}
	return tile, nil
}

// tileLayerFor maps a feature's properties to its MVT source-layer name, or ""
// when the feature is not part of the vector tiles (cities are rendered as HTML
// markers from /api/cities, not as tile geometry).
func tileLayerFor(props map[string]any) string {
	if props == nil {
		return ""
	}
	kind, _ := props["type"].(string)
	switch kind {
	case "road", "ferry":
		return "roads"
	case "mapArea", "prefab":
		return "areas"
	case "poi", "traffic", "exit", "country":
		return "pois"
	}
	return ""
}

// tileBounds returns the tile's [minLng, minLat, maxLng, maxLat] extended by buf
// tile units (the MVT buffer keeps lines that straddle the edge continuous).
func tileBounds(z, x, y int, extent, buf float64) [4]float64 {
	n := math.Pow(2, float64(z))
	pad := buf / extent
	minLng := float64(x)/n*360 - 180 - pad*360/n
	maxLng := float64(x+1)/n*360 - 180 + pad*360/n
	lat := func(ty float64) float64 {
		// inverse Web-Mercator for a tile-fraction y
		f := 1 - 2*(ty/n)
		return math.Atan(math.Sinh(math.Pi*f)) * 180 / math.Pi
	}
	return [4]float64{minLng, lat(float64(y+1) + pad), maxLng, lat(float64(y) - pad)}
}

// featureBoxes precomputes each feature's [minX,minY,maxX,maxY] once so a
// tile scan can reject off-tile features before clipping them.
func featureBoxes(fc featureCollection) [][4]float64 {
	out := make([][4]float64, len(fc.Features))
	for i, f := range fc.Features {
		out[i] = geometryBox(f.Geometry)
	}
	return out
}

func geometryBox(g geometry) [4]float64 {
	b := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	add := func(x, y float64) {
		b[0], b[1] = math.Min(b[0], x), math.Min(b[1], y)
		b[2], b[3] = math.Max(b[2], x), math.Max(b[3], y)
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			if len(x) == 2 {
				if px, ok := x[0].(float64); ok {
					if py, ok := x[1].(float64); ok {
						add(px, py)
						return
					}
				}
			}
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(g.Coordinates)
	return b
}

// clipGeometry returns the parts of g that intersect bounds, as single-kind
// GeoJSON geometries (the MVT encoder only handles the non-Multi kinds).
func clipGeometry(g geometry, bounds [4]float64) []geometry {
	switch g.Type {
	case "Point":
		if pointInBounds(toPoint(g.Coordinates), bounds) {
			return []geometry{g}
		}
		return nil
	case "MultiPoint":
		out := []geometry{}
		for _, v := range g.Coordinates.([]any) {
			if pt := toPoint(v); pointInBounds(pt, bounds) {
				out = append(out, geometry{Type: "Point", Coordinates: []any{pt[0], pt[1]}})
			}
		}
		return out
	case "LineString":
		return clipLineString(toLine(g.Coordinates), bounds)
	case "MultiLineString":
		out := []geometry{}
		for _, v := range g.Coordinates.([]any) {
			out = append(out, clipLineString(toLine(v), bounds)...)
		}
		return out
	case "Polygon":
		return clipPolygonParts(toRings(g.Coordinates), bounds)
	case "MultiPolygon", "MULTIPOLYGON":
		out := []geometry{}
		for _, poly := range g.Coordinates.([]any) {
			out = append(out, clipPolygonParts(toRings(poly), bounds)...)
		}
		return out
	}
	return nil
}

// clipPolygonParts keeps polygons whose outer ring bbox intersects the tile.
// Full ring clipping (Sutherland-Hodgman) is unnecessary here: map areas are
// small relative to a tile and a polygon that only grazes the edge is still
// useful for the fill layer.
func clipPolygonParts(rings [][][]float64, bounds [4]float64) []geometry {
	if len(rings) == 0 || len(rings[0]) == 0 {
		return nil
	}
	if !ringIntersects(rings[0], bounds) {
		return nil
	}
	coords := make([]any, 0, len(rings))
	for _, ring := range rings {
		pts := make([]any, 0, len(ring))
		for _, p := range ring {
			pts = append(pts, []any{p[0], p[1]})
		}
		coords = append(coords, pts)
	}
	return []geometry{{Type: "Polygon", Coordinates: coords}}
}

// ringIntersects reports whether the ring's bounding box meets the tile bounds.
func ringIntersects(ring [][]float64, bounds [4]float64) bool {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range ring {
		minX, maxX = math.Min(minX, p[0]), math.Max(maxX, p[0])
		minY, maxY = math.Min(minY, p[1]), math.Max(maxY, p[1])
	}
	return !(maxX < bounds[0] || minX > bounds[2] || maxY < bounds[1] || minY > bounds[3])
}

// clipLineString keeps the runs of the line that fall inside bounds.
//
// Every SEGMENT is clipped independently with Liang-Barsky, so a road that
// crosses the tile with both endpoints outside is still drawn (the earlier
// vertex-based version dropped those, which is why long inter-city highways
// vanished and the map looked like a few disconnected hooks).
func clipLineString(points [][]float64, bounds [4]float64) []geometry {
	if len(points) < 2 {
		return nil
	}
	out := []geometry{}
	cur := [][]float64{}
	flush := func() {
		if len(cur) >= 2 {
			out = append(out, geometry{Type: "LineString", Coordinates: lineCoords(cur)})
		}
		cur = nil
	}
	for i := 0; i+1 < len(points); i++ {
		a, b := points[i], points[i+1]
		start, end, ok := clipSegment(a, b, bounds)
		if !ok {
			flush()
			continue
		}
		// Continue the current run when the clipped segment starts where the
		// previous one ended; otherwise begin a new polyline.
		if len(cur) == 0 || !samePoint(cur[len(cur)-1], start) {
			flush()
			cur = append(cur, start)
		}
		cur = append(cur, end)
		// The segment left the tile before its original end: the run stops here.
		if !samePoint(end, b) {
			flush()
		}
	}
	flush()
	return out
}

// clipSegment clips the segment a->b to bounds using the Liang-Barsky
// algorithm and returns the visible start and end points. ok is false when the
// segment does not touch the tile at all.
func clipSegment(a, b []float64, bounds [4]float64) ([]float64, []float64, bool) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t0, t1 := 0.0, 1.0
	for _, e := range [4][2]float64{
		{-dx, a[0] - bounds[0]}, // left edge
		{dx, bounds[2] - a[0]},  // right edge
		{-dy, a[1] - bounds[1]}, // bottom edge
		{dy, bounds[3] - a[1]},  // top edge
	} {
		p, q := e[0], e[1]
		if p == 0 {
			// Parallel to this edge: outside means no intersection at all.
			if q < 0 {
				return nil, nil, false
			}
			continue
		}
		r := q / p
		if p < 0 {
			if r > t1 {
				return nil, nil, false
			}
			if r > t0 {
				t0 = r
			}
			continue
		}
		if r < t0 {
			return nil, nil, false
		}
		if r < t1 {
			t1 = r
		}
	}
	if t0 > t1 {
		return nil, nil, false
	}
	return []float64{a[0] + t0*dx, a[1] + t0*dy}, []float64{a[0] + t1*dx, a[1] + t1*dy}, true
}

// samePoint compares two vertices with a tolerance that absorbs the floating
// point round-off of the clipping arithmetic.
func samePoint(a, b []float64) bool {
	const eps = 1e-9
	return math.Abs(a[0]-b[0]) <= eps && math.Abs(a[1]-b[1]) <= eps
}

// lineCoords converts points to the []any shape the GeoJSON structs use.
func lineCoords(points [][]float64) []any {
	out := make([]any, 0, len(points))
	for _, p := range points {
		out = append(out, []any{p[0], p[1]})
	}
	return out
}

// pointInBounds reports whether pt lies inside (or on) bounds.
func pointInBounds(pt []float64, bounds [4]float64) bool {
	return pt[0] >= bounds[0] && pt[0] <= bounds[2] && pt[1] >= bounds[1] && pt[1] <= bounds[3]
}

func geomTypeCode(t string) int {
	switch t {
	case "Point", "MultiPoint":
		return 1
	case "LineString", "MultiLineString":
		return 2
	case "Polygon", "MultiPolygon", "MULTIPOLYGON":
		return 3
	}
	return 0
}

// encodeClippedGeometry encodes one geometry that clipGeometry produced. It
// covers exactly the three output kinds (Point/LineString/Polygon), so it cannot
// fail; EncodeTile rejects every other input kind before calling it.
func encodeClippedGeometry(g geometry, z, x, y int, extent float64) []int {
	switch g.Type {
	case "Point":
		pt := toPoint(g.Coordinates)
		px, py := project(pt[0], pt[1], z, x, y, extent)
		return []int{cmd(1, 1), zigzag(int(px)), zigzag(int(py))}
	case "LineString":
		return encodeLine(toLine(g.Coordinates), cmd(2, 0), z, x, y, extent)
	default: // Polygon
		out := []int{}
		for _, ring := range toRings(g.Coordinates) {
			if len(ring) < 3 {
				continue
			}
			out = append(out, encodeLine(ring, 0, z, x, y, extent)...)
			out = append(out, cmd(7, 1))
		}
		return out
	}
}

func encodeLine(points [][]float64, lineToCmd int, z, x, y int, extent float64) []int {
	out := []int{}
	prevX, prevY := 0.0, 0.0
	for i, pt := range points {
		px, py := project(pt[0], pt[1], z, x, y, extent)
		if i == 0 {
			prevX, prevY = px, py
			out = append(out, cmd(1, 1), zigzag(int(px)), zigzag(int(py)))
			if len(points) > 1 {
				out = append(out, cmd(2, len(points)-1))
			}
			continue
		}
		out = append(out, zigzag(int(px-prevX)), zigzag(int(py-prevY)))
		prevX, prevY = px, py
	}
	return out
}

func project(lng, lat float64, z, x, y int, extent float64) (float64, float64) {
	fx := (lng + 180) / 360 * math.Pow(2, float64(z))
	rad := lat * math.Pi / 180
	fy := (1 - math.Log(math.Tan(rad)+1/math.Cos(rad))/math.Pi) / 2 * math.Pow(2, float64(z))
	return clamp((fx-float64(x))*extent, 0, extent), clamp((fy-float64(y))*extent, 0, extent)
}

func clamp(v, lo, hi float64) float64 { return math.Min(math.Max(v, lo), hi) }

func toPoint(v any) []float64 {
	arr := v.([]any)
	return []float64{arr[0].(float64), arr[1].(float64)}
}
func toLine(v any) [][]float64 {
	arr := v.([]any)
	out := make([][]float64, len(arr))
	for i, p := range arr {
		pp := p.([]any)
		out[i] = []float64{pp[0].(float64), pp[1].(float64)}
	}
	return out
}
func toRings(v any) [][][]float64 {
	arr := v.([]any)
	out := make([][][]float64, len(arr))
	for i, ring := range arr {
		out[i] = toLine(ring)
	}
	return out
}

// mergeRoadPieces merges road segments that share endpoints into continuous
// chains (REQ-MAP mergeRoadPieces equivalent minimum implementation).
func MergeRoadPieces(roads [][2]uint64) [][]uint64 {
	remaining := append([][2]uint64{}, roads...)
	chains := [][]uint64{}
	for len(remaining) > 0 {
		chain := []uint64{remaining[0][0], remaining[0][1]}
		remaining = remaining[1:]
		changed := true
		for changed {
			changed = false
			for i := 0; i < len(remaining); i++ {
				a, b := remaining[i][0], remaining[i][1]
				if a == chain[len(chain)-1] {
					chain = append(chain, b)
					remaining = append(remaining[:i], remaining[i+1:]...)
					changed = true
					break
				}
				if b == chain[len(chain)-1] {
					chain = append(chain, a)
					remaining = append(remaining[:i], remaining[i+1:]...)
					changed = true
					break
				}
				if b == chain[0] {
					chain = append([]uint64{a}, chain...)
					remaining = append(remaining[:i], remaining[i+1:]...)
					changed = true
					break
				}
			}
		}
		chains = append(chains, chain)
	}
	return chains
}

func cmd(id, count int) int { return id&0x7 | count<<3 }
func zigzag(v int) int      { return (v << 1) ^ (v >> 31) }

func appendVarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}
func appendVarintField(b []byte, field int, v uint64) []byte {
	b = appendVarint(b, uint64(field<<3))
	return appendVarint(b, v)
}
func appendString(b []byte, field int, s string) []byte {
	b = appendVarint(b, uint64(field<<3|2))
	b = appendVarint(b, uint64(len(s)))
	return append(b, s...)
}
func appendMessage(b []byte, field int, msg []byte) []byte {
	b = appendVarint(b, uint64(field<<3|2))
	b = appendVarint(b, uint64(len(msg)))
	return append(b, msg...)
}

// appendPacked appends a packed repeated field. Callers pass the final uint32
// values: MVT geometry command integers are already zigzag-encoded by the
// encoder, and feature tags are plain indices (not zigzag). Zigzagging here
// would double-encode both, which made every tile undecodable.
func appendPacked(b []byte, field int, vals []int) []byte {
	body := []byte{}
	for _, v := range vals {
		body = appendVarint(body, uint64(uint32(v)))
	}
	return appendMessage(b, field, body)
}
func appendValue(b []byte, field int, v any) []byte {
	switch x := v.(type) {
	case string:
		// field 1: string_value (NOT the outer field number). The caller passes
		// the "values" table field (4) as `field`; using it here encoded every
		// string as int_value and corrupted the value table.
		body := appendString(nil, 1, x)
		return appendMessage(b, field, body)
	case bool:
		// MVT Value.bool_value is field 7. Writing the bare 0/1 here produced a
		// Value message whose first byte decoded as field 0 / wire type 1, i.e.
		// an unparsable value table. Every road carries "secret": false, so this
		// corrupted EVERY tile and MapLibre dropped the whole layer.
		body := appendVarintField(nil, 7, boolToUint64(x))
		return appendMessage(b, field, body)
	case float64:
		body := make([]byte, 9)
		body[0] = 0x19 // fixed64 field 3
		binary.LittleEndian.PutUint64(body[1:], math.Float64bits(x))
		return appendMessage(b, field, body)
	default:
		body := []byte{}
		body = appendVarintField(body, 4, 0)
		return appendMessage(b, field, body)
	}
}

// boolToUint64 renders a bool as the varint MVT expects for bool_value.
func boolToUint64(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}
