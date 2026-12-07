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
}

// Stats returns (epoch, rebuilds) for tests/DLC rebuild.
func (g *Generator) Stats() (int, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.epoch, g.rebuilds
}

// Generate returns the MVT bytes for tile z/x/y.
func (g *Generator) Generate(z, x, y int) ([]byte, error) {
	b, err := os.ReadFile(g.path)
	if err != nil {
		return nil, err
	}
	var fc featureCollection
	if err := json.Unmarshal(b, &fc); err != nil {
		return nil, err
	}
	return EncodeTile(fc, z, x, y, g.plan)
}

// EncodeTile encodes a FeatureCollection into a single-layer MVT tile.
func EncodeTile(fc featureCollection, z, x, y int, plan Plan) ([]byte, error) {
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
	}
	// A tile carries only the geometry that intersects it, clipped at the tile
	// boundary. Without this every tile received the whole map with off-tile
	// coordinates clamped onto the edge, which collapsed the road network onto the
	// border and made the dashboard render city labels on an empty background.
	bounds := tileBounds(z, x, y, ext, float64(plan.Buffer))
	feats := []encFeature{}
	for _, f := range fc.Features {
		kind := geomTypeCode(f.Geometry.Type)
		if kind == 0 {
			return nil, fmt.Errorf("unsupported geometry %q", f.Geometry.Type)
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
			})
		}
	}
	layer := []byte{}
	layer = appendString(layer, 1, "roads")
	for _, f := range feats {
		body := []byte{}
		if len(f.tags) > 0 {
			body = appendPacked(body, 2, f.tags)
		}
		body = appendVarintField(body, 3, uint64(f.geomType))
		body = appendPacked(body, 4, f.geom)
		layer = appendMessage(layer, 2, body)
	}
	for _, k := range keys {
		layer = appendString(layer, 3, k)
	}
	for _, v := range values {
		layer = appendValue(layer, 4, v)
	}
	layer = appendVarintField(layer, 5, uint64(plan.Extent))
	layer = appendVarintField(layer, 15, 2)
	tile := appendMessage(nil, 3, layer)
	return tile, nil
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

// clipLineString keeps the runs of the line that fall inside bounds, inserting
// the exact edge intersection where a segment crosses. Runs shorter than two
// points produce nothing.
func clipLineString(points [][]float64, bounds [4]float64) []geometry {
	if len(points) == 0 {
		return nil
	}
	out := []geometry{}
	cur := [][]float64{}
	flush := func() {
		if len(cur) >= 2 {
			out = append(out, geometry{Type: "LineString", Coordinates: lineCoords(cur)})
		}
		cur = [][]float64{}
	}
	for i, p := range points {
		if pointInBounds(p, bounds) {
			if len(cur) == 0 && i > 0 {
				if cross, ok := segmentClip(points[i-1], p, bounds); ok {
					cur = append(cur, cross)
				}
			}
			cur = append(cur, p)
			continue
		}
		if len(cur) > 0 && i > 0 {
			if cross, ok := segmentClip(points[i-1], p, bounds); ok {
				cur = append(cur, cross)
			}
			flush()
		}
	}
	flush()
	return out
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

// segmentClip returns the point where segment a->b crosses the tile boundary
// (the exit point when a is inside, the entry point when b is inside).
//
// clipLineString calls it only with exactly one endpoint inside, so the nearest
// parametric intersection with the four edge lines is the answer; the candidate
// is then range-checked against the tile rectangle.
func segmentClip(a, b []float64, bounds [4]float64) ([]float64, bool) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	best := math.Inf(1)
	consider := func(t float64) {
		if t >= 0 && t <= 1 && t < best {
			best = t
		}
	}
	if dx != 0 {
		consider((bounds[0] - a[0]) / dx)
		consider((bounds[2] - a[0]) / dx)
	}
	if dy != 0 {
		consider((bounds[1] - a[1]) / dy)
		consider((bounds[3] - a[1]) / dy)
	}
	if math.IsInf(best, 1) {
		return nil, false
	}
	p := []float64{a[0] + best*dx, a[1] + best*dy}
	if !pointInBounds(p, bounds) {
		return nil, false
	}
	return p, true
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
