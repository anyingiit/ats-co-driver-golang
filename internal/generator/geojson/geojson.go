// Package geojson implements generator GeoJSON converters (REQ-GEN-053..087).
package geojson

import (
	"encoding/csv"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/libs/geom"
	libsmap "ats-co-driver/internal/libs/map"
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
	countryNames := make([]string, 0, len(d.Countries))
	for t := range d.Countries {
		countryNames = append(countryNames, t)
	}
	sort.Strings(countryNames)
	for _, t := range countryNames {
		c := d.Countries[t]
		if c.X == 0 && c.Y == 0 {
			continue
		}
		features = append(features, feature(map[string]any{"type": "country", "name": c.Name}, point(c.X, c.Y)))
	}
	var pendingRoads []roadFeature
	// Roads: one spline per road edge, split into two carriageways when the
	// road look has a lane offset. The original generator does the same; it is
	// what keeps divided highways smooth and correctly separated instead of
	// producing one thin, disconnected line per node pair.
	for _, uid := range sortedUIDs(d.Roads) {
		r := d.Roads[uid]
		start, end := d.Nodes[r.StartNodeUID], d.Nodes[r.EndNodeUID]
		if start == nil || end == nil {
			continue
		}
		look := d.RoadLooks[r.RoadLookToken]
		points := libsmap.RoadLineString(start, end, r)
		roadType := string(libsmap.RoadTypeUnknown)
		leftLanes, rightLanes := 0, 0
		laneOffset, shoulderL, shoulderR := 0.0, 0.0, 0.0
		if look != nil {
			roadType = string(libsmap.GetRoadType(look))
			leftLanes, rightLanes = len(look.LanesLeft), len(look.LanesRight)
			laneOffset, shoulderL, shoulderR = look.LaneOffset, look.ShoulderSpaceLeft, look.ShoulderSpaceRight
		}
		offset := 0.0
		if look != nil {
			offset = look.Offset
			if r.MaybeDivided && look.LaneOffset != 0 {
				offset = look.LaneOffset
			}
		}
		baseProps := map[string]any{
			"type": "road", "roadType": roadType,
			"leftLanes": leftLanes, "rightLanes": rightLanes,
			"shoulderSpaceLeft": shoulderL, "shoulderSpaceRight": shoulderR,
			"hidden": r.Hidden, "secret": r.Secret,
			"lookToken": r.RoadLookToken, "dlcGuard": r.DlcGuard,
			"startNodeUid": hexUID(r.StartNodeUID), "endNodeUid": hexUID(r.EndNodeUID),
		}
		if laneOffset != 0 {
			baseProps["laneOffset"] = laneOffset
		}
		id := hexUID(uid)
		if offset == 0 {
			pendingRoads = append(pendingRoads, roadFeature{props: baseProps, coords: projectPositions(points), start: r.StartNodeUID, end: r.EndNodeUID, id: id})
			continue
		}
		half := offset/2 + float64(leftLanes+rightLanes)/4*4.5
		for _, side := range []struct {
			offset float64
			zero   string
		}{{-half, "leftLanes"}, {half, "rightLanes"}} {
			props := cloneProps(baseProps)
			props[side.zero] = 0
			shifted := libsmap.LineOffset(points, side.offset)
			pendingRoads = append(pendingRoads, roadFeature{props: props, coords: projectPositions(shifted), start: r.StartNodeUID, end: r.EndNodeUID, id: id})
		}
	}
	// Prefab entry/exit roads inherit the type of the mainline road they meet,
	// so the coalescing pass below can merge them into one continuous feature.
	roadTypeByNode := map[uint64]string{}
	for _, rf := range pendingRoads {
		rt, _ := rf.props["roadType"].(string)
		if rf.start != 0 {
			roadTypeByNode[rf.start] = rt
		}
		if rf.end != 0 {
			roadTypeByNode[rf.end] = rt
		}
	}
	var vJunctionRoads []roadFeature
	for _, uid := range sortedUIDs(d.Prefabs) {
		p := d.Prefabs[uid]
		desc := d.PrefabDescriptions[p.Token]
		if desc == nil || len(desc.Nodes) == 0 || len(p.NodeUIDs) == 0 || d.Nodes[p.NodeUIDs[0]] == nil {
			continue
		}
		roadStrings, polygons, vJunction := libsmap.ToRoadStringsAndPolygons(desc)
		id := hexUID(uid)
		prefabRoads := make([]roadFeature, 0, len(roadStrings))
		for i, rs := range roadStrings {
			if len(rs.Points) < 2 {
				continue
			}
			coords := make([][]float64, 0, len(rs.Points))
			for _, pt := range rs.Points {
				coords = append(coords, llFromMap(pt, p, desc, d.Nodes))
			}
			startUID := prefabRoadNode(rs.Points[0], p, desc, d.Nodes)
			endUID := prefabRoadNode(rs.Points[len(rs.Points)-1], p, desc, d.Nodes)
			roadType := "local"
			if rt, ok := roadTypeByNode[startUID]; ok {
				roadType = rt
			} else if rt, ok := roadTypeByNode[endUID]; ok {
				roadType = rt
			}
			props := map[string]any{
				"type": "road", "roadType": roadType, "dlcGuard": p.DlcGuard,
				"secret": p.Secret, "prefab": p.Token, "prefabPath": desc.Path,
				"offset": rs.Offset, "leftLanes": rs.LanesLeft, "rightLanes": rs.LanesRight,
				"hidden":       p.Hidden,
				"startNodeUid": hexUID(startUID), "endNodeUid": hexUID(endUID),
			}
			prefabRoads = append(prefabRoads, roadFeature{props: props, coords: coords, start: startUID, end: endUID, id: id + "road" + strconv.Itoa(i)})
		}
		if vJunction {
			// The original fuses a V-junction's two stubs into the adjacent
			// mainline roads instead of drawing them (see fuseVJunctions).
			vJunctionRoads = append(vJunctionRoads, prefabRoads...)
			continue
		}
		for i, poly := range polygons {
			if len(poly.Points) < 3 {
				continue
			}
			ring := make([][]float64, 0, len(poly.Points)+1)
			for _, pt := range poly.Points {
				ring = append(ring, llFromMap(pt, p, desc, d.Nodes))
			}
			ring = append(ring, ring[0])
			props := map[string]any{
				"type": "prefab", "dlcGuard": p.DlcGuard, "secret": p.Secret,
				"zIndex": poly.ZIndex, "color": poly.Color,
			}
			features = append(features, featureWithID(props, polygon(ring...), id+"poly"+strconv.Itoa(i)))
		}
		pendingRoads = append(pendingRoads, prefabRoads...)
	}
	fuseVJunctions(d, &pendingRoads, vJunctionRoads)
	for _, rf := range coalesceRoads(pendingRoads) {
		features = append(features, featureWithID(rf.props, map[string]any{"type": "LineString", "coordinates": rf.coords}, rf.id))
	}
	for _, a := range d.MapAreas {
		ring := make([][]float64, 0, len(a.NodeUIDs)+1)
		for _, nu := range a.NodeUIDs {
			if n := d.Nodes[nu]; n != nil {
				ring = append(ring, ll(n.X, n.Y))
			}
		}
		if len(ring) < 3 {
			continue
		}
		ring = append(ring, ring[0])
		color := "green"
		if a.Color != 0 {
			color = "blue"
		}
		features = append(features, feature(map[string]any{"type": "mapArea", "color": color}, polygon(ring...)))
	}
	for _, p := range d.Pois {
		props := map[string]any{
			"type": "poi", "sprite": p.Icon, "poiType": p.Type, "dlcGuard": p.DlcGuard,
		}
		if p.Label != "" {
			props["poiName"] = p.Label
			props["label"] = p.Label
		}
		if p.PrefabUID != 0 {
			props["prefabUid"] = hexUID(p.PrefabUID)
		}
		features = append(features, feature(props, point(p.X, p.Y)))
	}
	for _, uid := range sortedUIDs(d.Prefabs) {
		p := d.Prefabs[uid]
		if p.Hidden {
			continue
		}
		desc := d.PrefabDescriptions[p.Token]
		if desc == nil {
			continue
		}
		var sprite string
		var x, y float64
		switch {
		case strings.Contains(desc.Path, "/roadwork/"):
			sprite = "roadwork"
			if len(p.NodeUIDs) == 2 {
				if a, b := d.Nodes[p.NodeUIDs[0]], d.Nodes[p.NodeUIDs[1]]; a != nil && b != nil {
					x, y = (a.X+b.X)/2, (a.Y+b.Y)/2
				}
			}
		case strings.Contains(desc.Path, "_xrail_"):
			sprite = "railcrossing"
			var sx, sy float64
			n := 0
			for _, nu := range p.NodeUIDs {
				if node := d.Nodes[nu]; node != nil {
					sx += node.X
					sy += node.Y
					n++
				}
			}
			if n > 0 {
				x, y = sx/float64(n), sy/float64(n)
			}
		}
		if sprite != "" {
			features = append(features, feature(map[string]any{
				"type": "traffic", "sprite": sprite, "secret": p.Secret, "dlcGuard": p.DlcGuard,
			}, point(x, y)))
		}
	}
	for _, s := range d.Signs {
		desc := d.SignDescriptions[s.Token]
		if desc == nil {
			continue
		}
		name := strings.ToLower(desc.Name)
		if !strings.HasPrefix(desc.ModelDesc, "/model/sign/navigation") {
			continue
		}
		if !(strings.Contains(name, "exit") && !strings.Contains(name, "exit mph")) && !strings.Contains(name, "side board green") {
			continue
		}
		items := normalizeSignText(s.TextItems)
		if hasDistanceText(items) {
			continue
		}
		if strings.Contains(name, "side board green") {
			if len(items) > 3 {
				continue
			}
			var filtered []string
			for _, t := range items {
				if !strings.HasPrefix(t, "/") {
					filtered = append(filtered, t)
				}
			}
			if len(filtered) != 1 || !exitNumberRe.MatchString(filtered[0]) {
				continue
			}
			items = filtered
		}
		var exitItems []string
		for _, t := range items {
			if exitTextRe.MatchString(t) {
				exitItems = append(exitItems, t)
			}
		}
		if len(exitItems) == 0 {
			continue
		}
		nameOut := strings.ReplaceAll(exitItems[0], "EXIT", "")
		nameOut = strings.ReplaceAll(nameOut, "exit", "")
		nameOut = strings.Join(strings.Fields(nameOut), "")
		x, y := s.X, s.Y
		if n := d.Nodes[s.NodeUID]; n != nil {
			x, y = n.X, n.Y
		}
		features = append(features, feature(map[string]any{"type": "exit", "name": nameOut, "dlcGuard": s.DlcGuard}, point(x, y)))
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

var (
	exitNumberRe = regexp.MustCompile(`^\d+\s*[A-Z]?$`)
	exitTextRe   = regexp.MustCompile(`(?i)^\s*(EXIT\s+)?(\d+\s*)+[A-Z]?\s*$`)
	distanceRe   = regexp.MustCompile(`(?i)\d+\s+(MILE|FT)`)
)

func normalizeSignText(items []string) []string {
	br := regexp.MustCompile(`(?i)<br>`)
	tag := regexp.MustCompile(`<[^>]*>`)
	out := make([]string, 0, len(items))
	for _, t := range items {
		t = br.ReplaceAllString(t, " ")
		t = tag.ReplaceAllString(t, "")
		out = append(out, t)
	}
	return out
}

func hasDistanceText(items []string) bool {
	for _, t := range items {
		if distanceRe.MatchString(t) {
			return true
		}
	}
	return false
}

type roadFeature struct {
	props      map[string]any
	coords     [][]float64
	start, end uint64
	id         string
}

type roadEndpoint struct {
	feature int
	atStart bool
}

// fuseVJunctions ports the original's V-junction handling: a V-junction has no
// polygon of its own, so its two 2-point stubs are dropped and the adjacent
// mainline road endpoints are nudged together instead. Drawing the stubs
// verbatim left visible gaps at every shallow fork.
func fuseVJunctions(d *loader.Data, roadsPtr *[]roadFeature, vRoads []roadFeature) {
	roads := *roadsPtr
	if len(vRoads) == 0 || len(roads) == 0 {
		return
	}
	prefabNodes := map[uint64]bool{}
	for _, p := range d.Prefabs {
		for _, uid := range p.NodeUIDs {
			prefabNodes[uid] = true
		}
	}
	endpointOf := func(i int, atStart bool) []float64 {
		if atStart {
			return roads[i].coords[0]
		}
		return roads[i].coords[len(roads[i].coords)-1]
	}
	var index []roadEndpoint
	for i := range roads {
		if roads[i].start != 0 && prefabNodes[roads[i].start] {
			index = append(index, roadEndpoint{feature: i, atStart: true})
		}
		if roads[i].end != 0 && prefabNodes[roads[i].end] {
			index = append(index, roadEndpoint{feature: i, atStart: false})
		}
		if strings.Contains(roads[i].id, "road") {
			// Prefab-internal road strings are movable too; add both ends.
			index = append(index, roadEndpoint{feature: i, atStart: true}, roadEndpoint{feature: i, atStart: false})
		}
	}
	near := func(p []float64, exclude int) (roadEndpoint, bool) {
		best, bestDist := roadEndpoint{}, math.Inf(1)
		for _, e := range index {
			if e.feature == exclude {
				continue
			}
			q := endpointOf(e.feature, e.atStart)
			dx, dy := q[0]-p[0], q[1]-p[1]
			if d2 := dx*dx + dy*dy; d2 < bestDist {
				bestDist, best = d2, e
			}
		}
		return best, !math.IsInf(bestDist, 1)
	}
	canMove := func(e roadEndpoint) bool {
		rf := roads[e.feature]
		if strings.Contains(rf.id, "road") {
			return false
		}
		l, r := toInt(rf.props["leftLanes"]), toInt(rf.props["rightLanes"])
		return l == 0 || r == 0
	}
	set := func(e roadEndpoint, p []float64) {
		rf := &roads[e.feature]
		copied := []float64{p[0], p[1]}
		if e.atStart {
			rf.coords[0] = copied
		} else {
			rf.coords[len(rf.coords)-1] = copied
		}
	}
	for _, v := range vRoads {
		if len(v.coords) < 2 {
			continue
		}
		a, okA := near(v.coords[0], -1)
		b, okB := near(v.coords[len(v.coords)-1], a.feature)
		if !okA || !okB || a.feature == b.feature {
			roads = append(roads, v)
			continue
		}
		switch {
		case canMove(a) && canMove(b):
			ap, bp := endpointOf(a.feature, a.atStart), endpointOf(b.feature, b.atStart)
			mid := []float64{(ap[0] + bp[0]) / 2, (ap[1] + bp[1]) / 2}
			set(a, mid)
			set(b, mid)
		case canMove(b):
			set(b, endpointOf(a.feature, a.atStart))
		case canMove(a):
			set(a, endpointOf(b.feature, b.atStart))
		default:
			roads = append(roads, v)
		}
	}
	*roadsPtr = roads
}

// coalesceRoads joins adjacent edges whose node and road properties match.
// Without this the map has tens of thousands of short features and the
// renderer shows tiny seams at every node.
func coalesceRoads(in []roadFeature) []roadFeature {
	if len(in) == 0 {
		return nil
	}
	byStart := map[uint64][]int{}
	byEnd := map[uint64][]int{}
	for i, rf := range in {
		if rf.start != 0 {
			byStart[rf.start] = append(byStart[rf.start], i)
		}
		if rf.end != 0 {
			byEnd[rf.end] = append(byEnd[rf.end], i)
		}
	}
	used := make([]bool, len(in))
	nudgeAdjacentEnds := func(groups map[uint64][]int, atStart bool) {
		coord := func(rf roadFeature) []float64 {
			if atStart {
				return rf.coords[0]
			}
			return rf.coords[len(rf.coords)-1]
		}
		set := func(rf *roadFeature, p []float64) {
			if atStart {
				rf.coords[0] = p
			} else {
				rf.coords[len(rf.coords)-1] = p
			}
		}
		for _, idxs := range groups {
			if len(idxs) < 2 {
				continue
			}
			visited := map[int]bool{}
			for _, ai := range idxs {
				if visited[ai] {
					continue
				}
				visited[ai] = true
				ap := coord(in[ai])
				for _, bi := range idxs {
					if bi == ai || visited[bi] || in[ai].props["roadType"] != in[bi].props["roadType"] {
						continue
					}
					bp := coord(in[bi])
					if math.Hypot(ap[0]-bp[0], ap[1]-bp[1]) >= 1 {
						continue
					}
					visited[bi] = true
					mid := []float64{(ap[0] + bp[0]) / 2, (ap[1] + bp[1]) / 2}
					set(&in[ai], mid)
					set(&in[bi], mid)
					break
				}
			}
		}
	}
	// Roads that share a start or end node cannot be coalesced, but their
	// endpoints can be made coincident so the join looks continuous.
	nudgeAdjacentEnds(byStart, true)
	nudgeAdjacentEnds(byEnd, false)
	connectable := func(a, b map[string]any) bool {
		if a["dlcGuard"] != b["dlcGuard"] || a["secret"] != b["secret"] {
			return false
		}
		if ah, _ := a["hidden"].(bool); ah {
			if bh, _ := b["hidden"].(bool); bh {
				return true
			}
		}
		if reflect.DeepEqual(a, b) {
			return true
		}
		if a["roadType"] != b["roadType"] || a["hidden"] != b["hidden"] {
			return false
		}
		al, ar := toInt(a["leftLanes"]), toInt(a["rightLanes"])
		bl, br := toInt(b["leftLanes"]), toInt(b["rightLanes"])
		if (al == -1 && ar == -1) || (bl == -1 && br == -1) {
			return true
		}
		if al == 0 || ar == 0 {
			lanes := al
			if lanes == 0 {
				lanes = ar
			}
			if absInt(bl-lanes) <= 1 || absInt(br-lanes) <= 1 {
				return true
			}
		}
		if bl == 0 || br == 0 {
			lanes := bl
			if lanes == 0 {
				lanes = br
			}
			if absInt(al-lanes) <= 1 || absInt(ar-lanes) <= 1 {
				return true
			}
		}
		return false
	}
	take := func(cands []int, props map[string]any, tip []float64, otherAtStart bool) int {
		for _, idx := range cands {
			if used[idx] {
				continue
			}
			if !connectable(props, in[idx].props) {
				continue
			}
			other := in[idx].coords[len(in[idx].coords)-1]
			if otherAtStart {
				other = in[idx].coords[0]
			}
			if math.Hypot(tip[0]-other[0], tip[1]-other[1]) >= 2.5 {
				continue
			}
			used[idx] = true
			return idx
		}
		return -1
	}
	out := make([]roadFeature, 0, len(in)/2)
	for i := range in {
		if used[i] {
			continue
		}
		used[i] = true
		base := in[i]
		chain := roadFeature{props: base.props, coords: append([][]float64{}, base.coords...), start: base.start, end: base.end, id: base.id}
		for {
			idx := take(byStart[chain.end], chain.props, chain.coords[len(chain.coords)-1], true)
			if idx < 0 {
				break
			}
			next := in[idx]
			a, b := chain.coords[len(chain.coords)-1], next.coords[0]
			mid := []float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
			chain.coords = append(chain.coords[:len(chain.coords)-1], mid)
			chain.coords = append(chain.coords, next.coords[1:]...)
			chain.end = next.end
		}
		for {
			idx := take(byEnd[chain.start], chain.props, chain.coords[0], false)
			if idx < 0 {
				break
			}
			next := in[idx]
			a, b := next.coords[len(next.coords)-1], chain.coords[0]
			mid := []float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
			head := append([][]float64{}, next.coords[:len(next.coords)-1]...)
			head = append(head, mid)
			chain.coords = append(head, chain.coords[1:]...)
			chain.start = next.start
		}
		out = append(out, chain)
	}
	return out
}

func projectPositions(points []geom.Position) [][]float64 {
	coords := make([][]float64, 0, len(points))
	for _, p := range points {
		coords = append(coords, ll(p[0], p[1]))
	}
	return coords
}

func hexUID(uid uint64) string { return strconv.FormatUint(uid, 16) }

func featureWithID(props, geometry map[string]any, id string) map[string]any {
	f := feature(props, geometry)
	if id != "" {
		f["id"] = id
	}
	return f
}

func toInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case float64:
		return int(x)
	}
	return 0
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func cloneProps(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func lineStringFromPositions(points []geom.Position) map[string]any {
	coords := make([][]float64, 0, len(points))
	for _, p := range points {
		coords = append(coords, ll(p[0], p[1]))
	}
	return map[string]any{"type": "LineString", "coordinates": coords}
}

func prefabRoadNode(pt [2]float64, p *mapdata.Prefab, desc *mapdata.PrefabDescription, nodes map[uint64]*mapdata.Node) uint64 {
	mapped := libsmap.ToMapPosition(pt, p, desc, nodes)
	var best uint64
	bestDist := 10.0
	for _, uid := range p.NodeUIDs {
		n := nodes[uid]
		if n == nil {
			continue
		}
		d := math.Hypot(mapped[0]-n.X, mapped[1]-n.Y)
		if d < bestDist {
			bestDist, best = d, uid
		}
	}
	return best
}

func llFromMap(pt [2]float64, p *mapdata.Prefab, desc *mapdata.PrefabDescription, nodes map[uint64]*mapdata.Node) []float64 {
	mapped := libsmap.ToMapPosition(pt, p, desc, nodes)
	return ll(mapped[0], mapped[1])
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
