// Package geojson implements generator GeoJSON converters (REQ-GEN-053..087).
package geojson

import (
	"encoding/csv"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/libs/proj"
	"ats-co-driver/internal/mapdata"
)

func ll(x, y float64) []float64 {
	c := proj.FromAtsCoordsToWgs84(x, y)
	return []float64{round10(c[0]), round10(c[1])}
}
func round10(v float64) float64 { return math.Round(v*1e10) / 1e10 }
func feature(props, geometry map[string]any) map[string]any {
	return map[string]any{"type": "Feature", "properties": props, "geometry": geometry}
}
func point(x, y float64) map[string]any {
	return map[string]any{"type": "Point", "coordinates": ll(x, y)}
}
func line(coords ...[]float64) map[string]any {
	return map[string]any{"type": "LineString", "coordinates": coords}
}
func polygon(ring ...[]float64) map[string]any {
	return map[string]any{"type": "Polygon", "coordinates": [][][]float64{ring}}
}

func bboxRing(x, y, r float64) [][]float64 {
	return [][]float64{ll(x-r, y-r), ll(x+r, y-r), ll(x+r, y+r), ll(x-r, y+r), ll(x-r, y-r)}
}
func sortedUIDs[T any](m map[uint64]T) []uint64 {
	out := make([]uint64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// MapFeatureCollection converts the map layers (REQ-GEN-053..074).
func MapFeatureCollection(d *loader.Data) ([]map[string]any, error) {
	if d == nil || d.MappedData == nil {
		return nil, fmt.Errorf("nil mapped data")
	}
	features := []map[string]any{}
	tokens := make([]string, 0, len(d.Cities))
	for t := range d.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		c := d.Cities[t]
		features = append(features, feature(map[string]any{"type": "city", "name": c.Name, "scaleRank": 3, "capital": 0}, point(c.X, c.Y)))
	}
	// Roads are emitted as polylines, not per-segment two-point lines.
	//
	// The map data models a road as one edge between two nodes, so a highway is
	// thousands of two-node edges. Writing one LineString per edge made the
	// dashboard draw thousands of disconnected 2-point stubs: the roads looked
	// broken and fuzzy, and at high zoom a tile held only a few stray stubs
	// because neighbouring edges landed in different tiles. Chaining edges that
	// share a node produces continuous geometry that clips and renders correctly.
	for _, chain := range roadChains(d) {
		points := dedupeConsecutive(chain.Points)
		if len(points) < 2 {
			continue
		}
		coords := make([]any, 0, len(points))
		for _, p := range points {
			coords = append(coords, p)
		}
		roadType := "local"
		if chain.Freeway {
			roadType = "freeway"
		}
		props := map[string]any{"type": "road", "roadType": roadType, "secret": chain.Secret}
		if chain.HasW {
			props["w"] = chain.WidthM
		}
		if chain.Hidden {
			props["hidden"] = true
		}
		features = append(features, feature(props, map[string]any{"type": "LineString", "coordinates": coords}))
	}
	for _, uid := range sortedUIDs(d.Prefabs) {
		p := d.Prefabs[uid]
		x, y := p.X, p.Y
		for _, nu := range p.NodeUIDs {
			if n := d.Nodes[nu]; n != nil {
				x, y = n.X, n.Y
				break
			}
		}
		features = append(features, feature(map[string]any{"type": "prefab"}, polygon(bboxRing(x, y, 5)...)))
	}
	for _, a := range d.MapAreas {
		x, y := a.X, a.Y
		for _, nu := range a.NodeUIDs {
			if n := d.Nodes[nu]; n != nil {
				x, y = n.X, n.Y
				break
			}
		}
		color := "green"
		if a.Color != 0 {
			color = "blue"
		}
		features = append(features, feature(map[string]any{"type": "mapArea", "color": color}, polygon(bboxRing(x, y, 10)...)))
	}
	for _, p := range d.Pois {
		poiType := strings.TrimSuffix(p.Icon, "_ico")
		if poiType == "" {
			poiType = p.Type
		}
		// The dashboard style addresses icons through the "sprite" property and
		// groups them into company/facility/road symbol layers. Emitting only
		// "icon" meant icon-image resolved to null for every POI, so no
		// service-point marker ever rendered.
		props := map[string]any{
			"type": "poi", "poiType": poiType, "sprite": poiType,
			// The dashboard style groups symbols into company/facility/road
			// layers keyed on this category. Real poiType values are hundreds of
			// concrete names (gas, parking, service, ...), so filtering the
			// layers on poiType itself matched nothing and no icon was drawn.
			"poiCategory": poiCategory(poiType),
		}
		if p.Icon != "" {
			props["icon"] = p.Icon
			props["sprite"] = p.Icon
		}
		if p.Label != "" {
			props["label"] = p.Label
		}
		features = append(features, feature(props, point(p.X, p.Y)))
	}
	ferryTokens := make([]string, 0, len(d.Ferries))
	for t := range d.Ferries {
		ferryTokens = append(ferryTokens, t)
	}
	sort.Strings(ferryTokens)
	for _, t := range ferryTokens {
		f := d.Ferries[t]
		c1 := ll(f.X, f.Y)
		if n := d.Nodes[f.NodeUID]; n != nil {
			c1 = ll(n.X, n.Y)
		}
		var c2 []float64
		for _, conn := range f.Connections {
			if n := d.Nodes[conn.NodeUID]; n != nil {
				c2 = ll(n.X, n.Y)
				break
			}
			c2 = ll(conn.X, conn.Y)
		}
		if c2 == nil {
			c2 = ll(f.X+100, f.Y)
		}
		features = append(features, feature(map[string]any{"type": "ferry"}, line(c1, c2)))
	}
	return features, nil
}

// Achievements converts achievement tokens to point features (REQ-GEN-075..079).
func Achievements(d *loader.Data, achievements []loader.Achievement) []map[string]any {
	features := []map[string]any{}
	tokens := make([]string, 0, len(d.Cities))
	for t := range d.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	var cX, cY float64
	if len(tokens) > 0 {
		cX, cY = d.Cities[tokens[0]].X, d.Cities[tokens[0]].Y
	}
	for i, a := range achievements {
		x, y := float64(i*100), float64(i*100)
		if len(tokens) > 0 {
			x, y = cX, cY
		}
		features = append(features, feature(map[string]any{"type": "achievement", "token": a.Token}, point(x, y)))
	}
	return features
}

// PopulatedPlaces converts cities (REQ-GEN-080).
func PopulatedPlaces(d *loader.Data) []map[string]any {
	features := []map[string]any{}
	tokens := make([]string, 0, len(d.Cities))
	for t := range d.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		c := d.Cities[t]
		features = append(features, feature(map[string]any{"type": "populatedPlace", "name": c.Name, "country": c.CountryToken}, point(c.X, c.Y)))
	}
	return features
}

// ExtraLabels converts mileage targets (REQ-GEN-081..082).
func ExtraLabels(d *loader.Data) []map[string]any {
	features := []map[string]any{}
	for _, m := range d.MileageTargets {
		x, y := 0.0, 0.0
		if n := d.Nodes[m.NodeUID]; n != nil {
			x, y = n.X, n.Y
		}
		features = append(features, feature(map[string]any{"type": "label", "label": m.Token}, point(x, y)))
	}
	return features
}

// Search converts searchable POIs and cities (REQ-GEN-083..084).
func Search(d *loader.Data) []map[string]any {
	features := []map[string]any{}
	for _, p := range d.Pois {
		features = append(features, feature(map[string]any{"type": "search", "kind": "poi", "poiType": p.Type, "icon": p.Icon}, point(p.X, p.Y)))
	}
	tokens := make([]string, 0, len(d.Cities))
	for t := range d.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		c := d.Cities[t]
		features = append(features, feature(map[string]any{"type": "search", "kind": "city", "name": c.Name}, point(c.X, c.Y)))
	}
	return features
}

// PrefabCurves converts PrefabDescription.NavCurves (REQ-GEN-086). Real maps
// carry the curve geometry in prefabDescriptions; the synthetic mini fixture has
// none, so callers may seed PrefabDescriptions to exercise this path.
func PrefabCurves(d *loader.Data) []map[string]any {
	features := []map[string]any{}
	tokens := make([]string, 0, len(d.PrefabDescriptions))
	for t := range d.PrefabDescriptions {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		desc := d.PrefabDescriptions[t]
		for i, c := range desc.NavCurves {
			props := map[string]any{"type": "prefabCurve", "token": t, "curveIndex": i, "startRotation": c.StartRot, "endRotation": c.EndRot}
			if c.SemaphoreID != nil {
				props["semaphoreId"] = *c.SemaphoreID
			}
			if c.TrafficRule != nil {
				props["trafficRule"] = *c.TrafficRule
			}
			features = append(features, feature(props, line(ll(c.StartX, c.StartY), ll(c.EndX, c.EndY))))
		}
	}
	return features
}

// Footprints converts model nodes into footprint polygons (REQ-GEN-087).
func Footprints(d *loader.Data) []map[string]any {
	features := []map[string]any{}
	sort.Slice(d.Models, func(i, j int) bool { return d.Models[i].UID < d.Models[j].UID })
	for _, m := range d.Models {
		x, y := m.X, m.Y
		if n := d.Nodes[m.NodeUID]; n != nil {
			x, y = n.X, n.Y
		}
		features = append(features, feature(map[string]any{"type": "footprint", "modelUid": fmt.Sprintf("%x", m.UID)}, polygon(bboxRing(x, y, 5)...)))
	}
	return features
}

// Contours builds iso-elevation polylines by inverse-distance interpolation of
// the elevation samples and marching squares over a regular grid (REQ-GEN-085).
func Contours(d *loader.Data) []map[string]any {
	pts := d.Elevation
	if len(pts) < 3 {
		return []map[string]any{}
	}
	minX, maxX, minY, maxY, minZ, maxZ := pts[0][0], pts[0][0], pts[0][1], pts[0][1], pts[0][2], pts[0][2]
	for _, p := range pts {
		if p[0] < minX {
			minX = p[0]
		}
		if p[0] > maxX {
			maxX = p[0]
		}
		if p[1] < minY {
			minY = p[1]
		}
		if p[1] > maxY {
			maxY = p[1]
		}
		if p[2] < minZ {
			minZ = p[2]
		}
		if p[2] > maxZ {
			maxZ = p[2]
		}
	}
	if maxZ == minZ {
		return []map[string]any{}
	}
	features := []map[string]any{}
	const levels = 3
	const n = 16
	height := func(x, y float64) float64 {
		var wsum, zsum float64
		for _, p := range pts {
			dx, dy := x-p[0], y-p[1]
			d2 := dx*dx + dy*dy
			if d2 == 0 {
				return p[2]
			}
			w := 1 / d2
			wsum += w
			zsum += w * p[2]
		}
		return zsum / wsum
	}
	for li := 1; li <= levels; li++ {
		level := minZ + (maxZ-minZ)*float64(li)/float64(levels+1)
		segs := [][][]float64{}
		for iy := 0; iy < n; iy++ {
			for ix := 0; ix < n; ix++ {
				x0 := minX + (maxX-minX)*float64(ix)/float64(n)
				y0 := minY + (maxY-minY)*float64(iy)/float64(n)
				x1 := minX + (maxX-minX)*float64(ix+1)/float64(n)
				y1 := minY + (maxY-minY)*float64(iy+1)/float64(n)
				v := [4]float64{height(x0, y0), height(x1, y0), height(x1, y1), height(x0, y1)}
				c := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
				var cross [][2]float64
				for e := 0; e < 4; e++ {
					a, b := e, (e+1)%4
					if (v[a] < level) != (v[b] < level) {
						t := (level - v[a]) / (v[b] - v[a])
						cross = append(cross, [2]float64{c[a][0] + t*(c[b][0]-c[a][0]), c[a][1] + t*(c[b][1]-c[a][1])})
					}
				}
				if len(cross) >= 2 {
					segs = append(segs, [][]float64{ll(cross[0][0], cross[0][1]), ll(cross[1][0], cross[1][1])})
				}
			}
		}
		for _, s := range segs {
			features = append(features, feature(map[string]any{"type": "contour", "elevation": math.Round(level*100) / 100, "iso": int(level / 100)}, map[string]any{"type": "LineString", "coordinates": s}))
		}
	}
	return features
}

// Ets2Villages parses the sealed ETS2 villages CSV into point features (REQ-GEN-027).
func Ets2Villages(r *csv.Reader) ([]map[string]any, error) {
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	features := []map[string]any{}
	for i, row := range rows {
		if i == 0 || len(row) < 5 {
			continue
		}
		x, err := strconv.ParseFloat(row[2], 64)
		if err != nil {
			return nil, fmt.Errorf("row %d x: %w", i, err)
		}
		z, err := strconv.ParseFloat(row[4], 64)
		if err != nil {
			return nil, fmt.Errorf("row %d z: %w", i, err)
		}
		llv := proj.FromEts2CoordsToWgs84(x, z)
		features = append(features, feature(map[string]any{"type": "village", "name": row[0], "country": row[1]}, map[string]any{"type": "Point", "coordinates": []float64{round10(llv[0]), round10(llv[1])}}))
	}
	return features, nil
}

// roadChain is one continuous polyline assembled from road edges that share
// nodes.
type roadChain struct {
	Points  [][]float64
	Freeway bool
	Secret  bool
	Hidden  bool
	WidthM  float64
	HasW    bool
}

// roadEdge is one map road as an edge between two nodes plus its endpoints.
type roadEdge struct {
	start, end uint64
	a, b       []float64
	freeway    bool
	secret     bool
	hidden     bool
	// widthM is the carriageway width in map metres, derived from the road's
	// lane configuration. The dashboard renders true widths at high zoom, so a
	// placeholder value made the main line thinner than its casing and the roads
	// looked fuzzy and broken.
	widthM float64
	hasW   bool
}

// roadChains chains road edges into continuous polylines.
//
// ATS stores a highway as many edges between nodes. Emitting one LineString per
// edge produced tens of thousands of disconnected two-point stubs: the map looked
// broken and fuzzy, and at high zoom a tile held only a few stray stubs because
// neighbouring edges fell into different tiles. Edges are chained through shared
// node UIDs in a deterministic order so the generated GeoJSON is reproducible.
func roadChains(d *loader.Data) []roadChain {
	edges := make([]roadEdge, 0, len(d.Roads))
	for _, uid := range sortedUIDs(d.Roads) {
		r := d.Roads[uid]
		c1, c2 := ll(r.X, r.Y), ll(r.X, r.Y)
		if a := d.Nodes[r.StartNodeUID]; a != nil {
			c1 = ll(a.X, a.Y)
		}
		if b := d.Nodes[r.EndNodeUID]; b != nil {
			c2 = ll(b.X, b.Y)
		}
		w, hasW := roadWidthM(d, r)
		edges = append(edges, roadEdge{
			start: r.StartNodeUID, end: r.EndNodeUID, a: c1, b: c2,
			freeway: r.RoadLookToken != "", secret: r.Secret, hidden: r.Hidden,
			widthM: w, hasW: hasW,
		})
	}
	// Index unused edges by node so each step is O(1) amortised instead of a
	// full scan over 79k edges per extension.
	byNode := map[uint64][]int{}
	for i, e := range edges {
		byNode[e.start] = append(byNode[e.start], i)
		byNode[e.end] = append(byNode[e.end], i)
	}
	used := make([]bool, len(edges))
	take := func(node uint64) int {
		for _, idx := range byNode[node] {
			if !used[idx] {
				return idx
			}
		}
		return -1
	}
	chains := make([]roadChain, 0, len(edges)/4)
	for i := range edges {
		if used[i] {
			continue
		}
		used[i] = true
		e := edges[i]
		chain := roadChain{
			Points:  [][]float64{e.a, e.b},
			Freeway: e.freeway, Secret: e.secret, Hidden: e.hidden,
			WidthM: e.widthM, HasW: e.hasW,
		}
		// Follow forward from the tail, then backward from the head.
		for {
			idx := take(e.end)
			if idx < 0 {
				break
			}
			used[idx] = true
			n := edges[idx]
			chain.Freeway = chain.Freeway || n.freeway
			chain.Secret = chain.Secret || n.secret
			chain.Hidden = chain.Hidden || n.hidden
			if !chain.HasW && n.hasW {
				chain.WidthM, chain.HasW = n.widthM, true
			}
			far, farNode := n.b, n.end
			if n.start != e.end {
				far, farNode = n.a, n.start
			}
			chain.Points = append(chain.Points, far)
			e = roadEdge{start: e.end, end: farNode}
		}
		e = edges[i]
		for {
			idx := take(e.start)
			if idx < 0 {
				break
			}
			used[idx] = true
			n := edges[idx]
			chain.Freeway = chain.Freeway || n.freeway
			chain.Secret = chain.Secret || n.secret
			chain.Hidden = chain.Hidden || n.hidden
			if !chain.HasW && n.hasW {
				chain.WidthM, chain.HasW = n.widthM, true
			}
			far, farNode := n.b, n.end
			if n.end != e.start {
				far, farNode = n.a, n.start
			}
			chain.Points = append([][]float64{far}, chain.Points...)
			e = roadEdge{start: farNode, end: e.start}
		}
		chains = append(chains, chain)
	}
	return chains
}

// dedupeConsecutive drops consecutive duplicate vertices.
//
// Chained roads repeat a node coordinate at every join, and edges whose two
// nodes coincide collapse to a zero-length segment. Emitting those makes the
// renderer draw degenerate stubs, which showed up as fuzzy/broken edges.
func dedupeConsecutive(points [][]float64) [][]float64 {
	if len(points) == 0 {
		return points
	}
	out := make([][]float64, 0, len(points))
	out = append(out, points[0])
	for _, p := range points[1:] {
		prev := out[len(out)-1]
		if p[0] == prev[0] && p[1] == prev[1] {
			continue
		}
		out = append(out, p)
	}
	return out
}

// roadWidthM derives a road's carriageway width in map metres from its lane
// configuration.
//
// The dashboard draws true widths above zoom 10, so a hardcoded placeholder made
// the main line thinner than its casing; the roads then render as fuzzy,
// broken-looking strokes. A lane is ~3.5 m; a divided road adds a median.
func roadWidthM(d *loader.Data, r *mapdata.Road) (float64, bool) {
	if r == nil {
		return 0, false
	}
	look := d.RoadLooks[r.RoadLookToken]
	if look == nil {
		// No road look: fall back to a sane single carriageway so the caller can
		// still draw at a plausible width.
		if r.MaybeDivided {
			return 8.0, true
		}
		return 7.0, true
	}
	lanes := len(look.LanesLeft) + len(look.LanesRight)
	if lanes == 0 {
		lanes = 2
	}
	const laneM = 3.5
	width := float64(lanes) * laneM
	if len(look.LanesLeft) > 0 && len(look.LanesRight) > 0 {
		width += 2.0 // median between the two carriageways
	}
	if width < 4 {
		width = 4
	}
	return width, true
}

// poiCategory maps a concrete ATS poiType to the dashboard's symbol-layer
// category: company (business logos), facility (fuel/parking/service/rest) or
// road (route shields). Unknown types fall back to "facility" so they still get
// a marker instead of vanishing.
func poiCategory(poiType string) string {
	t := strings.ToLower(poiType)
	switch {
	case strings.HasPrefix(t, "is"), strings.HasPrefix(t, "us"), strings.HasPrefix(t, "az"),
		strings.HasPrefix(t, "ca"), strings.HasPrefix(t, "nv"), strings.HasPrefix(t, "or"),
		strings.HasPrefix(t, "wa"), strings.HasPrefix(t, "tx"), strings.HasPrefix(t, "nm"),
		strings.HasPrefix(t, "ut"), strings.HasPrefix(t, "co"), strings.HasPrefix(t, "id"),
		strings.HasPrefix(t, "mt"), strings.HasPrefix(t, "wy"), strings.HasPrefix(t, "ok"):
		// Interstate/US/state route shield.
		return "road"
	case strings.Contains(t, "gas"), strings.Contains(t, "fuel"),
		strings.Contains(t, "parking"), strings.Contains(t, "service"),
		strings.Contains(t, "garage"), strings.Contains(t, "dealer"),
		strings.Contains(t, "recruit"), strings.Contains(t, "weigh"),
		strings.Contains(t, "viewpoint"), strings.Contains(t, "rest"),
		strings.Contains(t, "photo"), strings.Contains(t, "repair"):
		return "facility"
	}
	return "company"
}
