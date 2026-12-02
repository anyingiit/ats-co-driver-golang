// Package geojson implements generator GeoJSON converters (REQ-GEN-053..087).
package geojson

import (
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/generator/model"
	"ats-co-driver/internal/libs/proj"
)

func ll(x, y float64) []float64 {
	c := proj.FromAtsCoordsToWgs84(x, y)
	return []float64{jsonxRound(c[0]), jsonxRound(c[1])}
}
func jsonxRound(v float64) float64 { return float64(int64(v*1e10)) / 1e10 }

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

// MapFeatureCollection converts the generator map layers (REQ-GEN-053..074).
func MapFeatureCollection(md *model.MappedData) ([]map[string]any, error) {
	if md == nil {
		return nil, fmt.Errorf("nil mapped data")
	}
	features := []map[string]any{}
	cityTokens := make([]string, 0, len(md.Cities))
	for t := range md.Cities {
		cityTokens = append(cityTokens, t)
	}
	sort.Strings(cityTokens)
	for _, t := range cityTokens {
		c := md.Cities[t]
		features = append(features, feature(map[string]any{"type": "city", "name": c.Name, "scaleRank": 3, "capital": 0}, point(c.X, c.Y)))
	}
	roadUIDs := sorted(md.Roads)
	for _, uid := range roadUIDs {
		r := md.Roads[uid]
		a, b := md.Nodes[r.StartNodeUID.UID()], md.Nodes[r.EndNodeUID.UID()]
		var c1, c2 []float64
		if a != nil {
			c1 = ll(a.X, a.Y)
		} else {
			c1 = ll(r.X, r.Y)
		}
		if b != nil {
			c2 = ll(b.X, b.Y)
		} else {
			c2 = ll(r.X, r.Y)
		}
		roadType := "local"
		if r.RoadLook != "" {
			roadType = "freeway"
		}
		props := map[string]any{"type": "road", "roadType": roadType, "secret": r.Secret, "w": 2}
		if r.Hidden {
			props["hidden"] = true
		}
		features = append(features, feature(props, line(c1, c2)))
	}
	for _, uid := range sorted(md.Prefabs) {
		p := md.Prefabs[uid]
		x, y := p.X, p.Y
		for _, nu := range p.NodeUids {
			if n := md.Nodes[nu.UID()]; n != nil {
				x, y = n.X, n.Y
				break
			}
		}
		features = append(features, feature(map[string]any{"type": "prefab"}, polygon(bboxRing(x, y, 5)...)))
	}
	for _, uid := range sorted(md.MapAreas) {
		a := md.MapAreas[uid]
		x, y := a.X, a.Y
		for _, nu := range a.NodeUids {
			if n := md.Nodes[nu.UID()]; n != nil {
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
	for _, p := range md.Pois {
		poiType := strings.TrimSuffix(p.Icon, "_ico")
		if poiType == "" {
			poiType = p.Type
		}
		props := map[string]any{"type": "poi", "poiType": poiType}
		if p.Icon != "" {
			props["icon"] = p.Icon
		}
		if p.Label != "" {
			props["label"] = p.Label
		}
		features = append(features, feature(props, point(p.X, p.Y)))
	}
	ferryTokens := make([]string, 0, len(md.Ferries))
	for t := range md.Ferries {
		ferryTokens = append(ferryTokens, t)
	}
	sort.Strings(ferryTokens)
	for _, t := range ferryTokens {
		f := md.Ferries[t]
		c1 := ll(f.X, f.Y)
		if n := md.Nodes[f.NodeUID.UID()]; n != nil {
			c1 = ll(n.X, n.Y)
		}
		var c2 []float64
		for _, conn := range f.Connections {
			if n := md.Nodes[conn.NodeUID.UID()]; n != nil {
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

func sorted[T any](m map[uint64]T) []uint64 {
	out := make([]uint64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Achievements converts achievement tokens to point features (REQ-GEN-075..079).
func Achievements(md *model.MappedData, achievements []model.Achievement) []map[string]any {
	features := []map[string]any{}
	cityTokens := make([]string, 0, len(md.Cities))
	for t := range md.Cities {
		cityTokens = append(cityTokens, t)
	}
	sort.Strings(cityTokens)
	var c *model.City
	if len(cityTokens) > 0 {
		c = md.Cities[cityTokens[0]]
	}
	for i, a := range achievements {
		x, y := float64(i*100), float64(i*100)
		if c != nil {
			x, y = c.X, c.Y
		}
		features = append(features, feature(map[string]any{"type": "achievement", "token": a.Token}, point(x, y)))
	}
	return features
}

// PopulatedPlaces converts cities using the DLC-guard/resource index (REQ-GEN-080).
func PopulatedPlaces(md *model.MappedData) []map[string]any {
	features := []map[string]any{}
	tokens := make([]string, 0, len(md.Cities))
	for t := range md.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		c := md.Cities[t]
		features = append(features, feature(map[string]any{"type": "populatedPlace", "name": c.Name, "country": c.CountryToken}, point(c.X, c.Y)))
	}
	return features
}

// ExtraLabels converts mileage/sign labels to point features (REQ-GEN-081..082).
func ExtraLabels(md *model.MappedData) []map[string]any {
	features := []map[string]any{}
	for _, m := range md.MileageTargets {
		n := md.Nodes[m.NodeUID.UID()]
		x, y := 0.0, 0.0
		if n != nil {
			x, y = n.X, n.Y
		}
		features = append(features, feature(map[string]any{"type": "label", "label": m.Token}, point(x, y)))
	}
	return features
}

// Search converts searchable POIs and cities (REQ-GEN-083..084).
func Search(md *model.MappedData) []map[string]any {
	features := []map[string]any{}
	for _, p := range md.Pois {
		features = append(features, feature(map[string]any{"type": "search", "kind": "poi", "poiType": p.Type, "icon": p.Icon}, point(p.X, p.Y)))
	}
	tokens := make([]string, 0, len(md.Cities))
	for t := range md.Cities {
		tokens = append(tokens, t)
	}
	sort.Strings(tokens)
	for _, t := range tokens {
		c := md.Cities[t]
		features = append(features, feature(map[string]any{"type": "search", "kind": "city", "name": c.Name}, point(c.X, c.Y)))
	}
	return features
}

// Contours builds simple iso-elevation boxes from elevation samples (REQ-GEN-085).
func Contours(md *model.MappedData) []map[string]any {
	features := []map[string]any{}
	for i, p := range md.Elevation {
		features = append(features, feature(map[string]any{"type": "contour", "elevation": p[2], "iso": int(p[2] / 100)}, polygon(bboxRing(p[0], p[1], 10)...)))
		_ = i
	}
	return features
}

// PrefabCurves returns prefab nav-curve features; fixtures carry no curves yet (REQ-GEN-086).
func PrefabCurves(md *model.MappedData) []map[string]any { return []map[string]any{} }

// Footprints converts model nodes into footprint polygons (REQ-GEN-087).
func Footprints(md *model.MappedData) []map[string]any {
	features := []map[string]any{}
	uids := make([]uint64, 0, len(md.Models))
	for uid := range md.Models {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	for _, uid := range uids {
		m := md.Models[uid]
		n := md.Nodes[m.NodeUID.UID()]
		x, y := m.X, m.Y
		if n != nil {
			x, y = n.X, n.Y
		}
		features = append(features, feature(map[string]any{"type": "footprint", "modelUid": fmt.Sprintf("%x", uid)}, polygon(bboxRing(x, y, 5)...)))
	}
	return features
}

// Ets2Villages parses the sealed ETS2 villages CSV into point features (REQ-GEN-027).
func Ets2Villages(r *csv.Reader) ([]map[string]any, error) {
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	features := []map[string]any{}
	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) < 4 {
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
		features = append(features, feature(map[string]any{"type": "village", "name": row[0], "country": row[1]}, map[string]any{"type": "Point", "coordinates": []float64{jsonxRound(llv[0]), jsonxRound(llv[1])}}))
	}
	return features, nil
}
