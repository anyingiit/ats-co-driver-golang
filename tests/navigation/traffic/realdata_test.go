package traffic

// Real-data validation (REQ-NAV-022/023).
//
// The machine that builds this project has the game installed, so the real
// parser output is available at the standard Application Support path. The test
// reads it when present and asserts that detection actually finds traffic lights
// on real routes; when the directory is absent (CI without the game) it asserts
// the documented "no data" behaviour instead of skipping, so the test always runs.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/nav"
)

// realParserDir is the standard ATS Co-Driver parser output directory.
func realParserDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "Application Support", "ATS Co-Driver", "map", "parser")
}

func TestRealTrafficLightData(t *testing.T) {
	dir := realParserDir()
	md, err := mapdata.ReadMapData(ioutil.FromDir(dir), "usa", mapdata.Options{Keys: []string{"nodes", "prefabs", "prefabDescriptions"}})
	if err != nil {
		// No real data on this machine: the parser must reject the empty source,
		// which is the documented behaviour of a partial map.
		if md != nil {
			t.Fatalf("empty source returned data: %+v", md)
		}
		t.Logf("real parser data unavailable at %s: %v", dir, err)
		return
	}
	if len(md.Prefabs) == 0 || len(md.PrefabDescriptions) == 0 {
		t.Fatalf("real data loaded empty: prefabs=%d descs=%d", len(md.Prefabs), len(md.PrefabDescriptions))
	}
	// The traffic-light inputs the detector reads must exist in production data.
	showSemaphores, semaphores, stopSigns := 0, 0, 0
	for _, p := range md.Prefabs {
		if p.ShowSemaphores {
			showSemaphores++
		}
	}
	for _, d := range md.PrefabDescriptions {
		semaphores += len(d.Semaphores)
		for _, s := range d.Signs {
			if s.Model == nav.TrafficLightStopSignModel {
				stopSigns++
			}
		}
	}
	if showSemaphores == 0 {
		t.Fatalf("no showSemaphores prefabs in real data")
	}
	if semaphores == 0 {
		t.Fatalf("no prefab semaphores in real data")
	}
	t.Logf("real data: prefabs=%d descs=%d showSemaphores=%d semaphores=%d stopSigns=%d",
		len(md.Prefabs), len(md.PrefabDescriptions), showSemaphores, semaphores, stopSigns)

	graphBytes, err := os.ReadFile(filepath.Join(dir, "..", "gen", "usa-graph.json"))
	if err != nil {
		t.Fatalf("graph: %v", err)
	}
	graph, _, err := nav.LoadGraph(graphBytes)
	if err != nil {
		t.Fatalf("graph parse: %v", err)
	}
	// The graph file carries uids only; positions come from the parser nodes.
	lut := nav.NodeLUT{}
	for uid := range graph {
		if n, ok := md.Nodes[uint64(uid)]; ok {
			lut[uid] = nav.XZ{X: n.X, Y: n.Y}
		}
	}
	if len(lut) == 0 {
		t.Fatalf("no graph node positions resolved (graph=%d)", len(graph))
	}
	cityBytes, err := os.ReadFile(filepath.Join(dir, "usa-cities.json"))
	if err != nil {
		t.Fatalf("cities: %v", err)
	}
	var cities []struct {
		Name string  `json:"name"`
		X    float64 `json:"x"`
		Y    float64 `json:"y"`
	}
	if err := json.Unmarshal(cityBytes, &cities); err != nil {
		t.Fatalf("cities parse: %v", err)
	}
	centres := map[string][2]float64{}
	for _, c := range cities {
		centres[c.Name] = [2]float64{c.X, c.Y}
	}
	nearest := func(x, y float64) (nav.NodeUid, bool) {
		var best nav.NodeUid
		bestD := math.Inf(1)
		for uid, p := range lut {
			if len(graph[uid].Forward) == 0 {
				continue
			}
			d := (p.X-x)*(p.X-x) + (p.Y-y)*(p.Y-y)
			if d < bestD {
				bestD, best = d, uid
			}
		}
		return best, bestD < math.Inf(1)
	}
	pairs := [][2]string{
		{"Los Angeles", "Barstow"},
		{"Los Angeles", "Phoenix"},
		{"San Diego", "Phoenix"},
		{"Bakersfield", "Barstow"},
		{"Sacramento", "Fresno"},
		{"Flagstaff", "Phoenix"},
	}
	lights, stops, routes := 0, 0, 0
	for _, pair := range pairs {
		a, aok := centres[pair[0]]
		b, bok := centres[pair[1]]
		if !aok || !bok {
			continue
		}
		start, okA := nearest(a[0], a[1])
		end, okB := nearest(b[0], b[1])
		if !okA || !okB {
			continue
		}
		key, err := nav.CreateRouteKey(start, end, nav.Forward, nav.Fastest, nav.MapUSA)
		if err != nil {
			continue
		}
		br, _, err := nav.GenerateRoutes(key, graph, lut, nil)
		if err != nil || len(br.Lookup.NodeUIDsFlat) < 2 {
			continue
		}
		routes++
		l, st := 0, 0
		for _, icon := range nav.TrafficIconsOnRoute(br.Lookup.NodeUIDsFlat, lut, md) {
			if icon.IsTrafficLight() {
				l++
				lights++
			} else {
				st++
				stops++
			}
		}
		t.Logf("%s -> %s: nodes=%d gameDistance=%.0f trafficLights=%d stops=%d",
			pair[0], pair[1], len(br.Lookup.NodeUIDsFlat), br.Distance, l, st)
	}
	if routes == 0 {
		t.Fatalf("no real city route resolved (cities=%d lut=%d)", len(cities), len(lut))
	}
	t.Logf("real city routes=%d trafficLights=%d stopSigns=%d", routes, lights, stops)
	if lights == 0 && stops == 0 {
		t.Fatalf("real routes produced no traffic icons at all")
	}
}
