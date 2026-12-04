package mapdata

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
)

type fakeSource struct {
	has     bool
	text    string
	readErr error
}

func (f fakeSource) Has(string) bool { return f.has }
func (f fakeSource) ReadUTF8(string) (string, error) {
	if f.readErr != nil {
		return "", f.readErr
	}
	return f.text, nil
}
func (f fakeSource) Describe() string { return "fake" }

func writeDataFile(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeBaseFiles(t *testing.T, dir string) {
	t.Helper()
	writeDataFile(t, dir, "usa-cities.json", "[]")
	writeDataFile(t, dir, "usa-companies.json", "[]")
}

func TestScalarHelpersAndUIDPanic(t *testing.T) {
	if num(int(3)) != 3 {
		t.Fatalf("num(int) = %v", num(int(3)))
	}
	if !math.IsNaN(num("not-a-number")) {
		t.Fatal("num(string) should be NaN")
	}
	if str(7) != "" || boolean("yes") || len(asMap(5)) != 0 || asList(5) != nil {
		t.Fatal("scalar helper fallbacks")
	}
	if got := uids([]any{"1", "0x2"}); len(got) != 2 || got[1] != 2 {
		t.Fatalf("uids = %v", got)
	}
	if got := strList([]any{"a", 1.5}); len(got) != 2 || got[0] != "a" || got[1] != "" {
		t.Fatalf("strList = %v", got)
	}
	if got := dist2(0, 0, 3, 4); got != 5 {
		t.Fatalf("dist2 = %v", got)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("uid(invalid) did not panic")
			}
		}()
		_ = uid("zz")
	}()
}

func TestParseHelpers(t *testing.T) {
	p := parsePrefabFull(map[string]any{"uid": "0x1", "token": "t", "nodeUids": []any{"0x2"}, "originNodeIndex": 2.0, "x": 1.0, "y": 2.0, "hidden": true, "ferryLinkUid": "0x9", "showSemaphores": true})
	if p.FerryLinkUID == nil || *p.FerryLinkUID != 9 {
		t.Fatalf("ferry link = %v", p.FerryLinkUID)
	}
	if !p.ShowSemaphores {
		t.Fatalf("showSemaphores = %v, want true", p.ShowSemaphores)
	}
	if p3 := parsePrefabFull(map[string]any{"uid": "0x1"}); p3.ShowSemaphores {
		t.Fatalf("showSemaphores default = %v, want false", p3.ShowSemaphores)
	}
	if p2 := parsePrefabFull(map[string]any{"ferryLinkUid": ""}); p2.FerryLinkUID != nil {
		t.Fatalf("empty ferry link = %v", p2.FerryLinkUID)
	}
	f := parseFerry(map[string]any{"token": "ferry", "uid": "0x1", "nodeUid": "0x2", "x": 1.0, "y": 2.0,
		"connections": []any{map[string]any{"token": "c", "nodeUid": "0x3", "x": 1.0, "y": 2.0, "distance": 5.0,
			"intermediatePoints": []any{[]any{1.0, 2.0}, []any{3.0, 4.0}}}}})
	if len(f.Connections) != 1 || len(f.Connections[0].IntermediatePoints) != 2 {
		t.Fatalf("ferry = %+v", f)
	}
	desc := parsePrefabDescription("token", map[string]any{
		"path": "p",
		"nodes": []any{map[string]any{"x": 1.0, "y": 2.0, "z": 3.0, "rotation": 4.0,
			"inputLanes": []any{1.0, 2.0}, "outputLanes": []any{3.0}}},
		"mapPoints": []any{map[string]any{"x": 1.0, "y": 2.0, "type": "t", "lanesLeft": []any{1.0}, "lanesRight": []any{2.0},
			"offset": 3.0, "color": 4.0, "roadOver": 5.0, "neighbors": []any{1.0, 2.0}}},
		// Traffic-light data: a prefab sign (stop-sign model 107) and a semaphore.
		"signs": []any{map[string]any{"x": 10.0, "y": 20.0, "z": 30.0, "rotation": 0.5, "model": "107", "part": "p"}},
		"semaphores": []any{map[string]any{"x": 1.0, "y": 2.0, "z": 3.0, "rotation": 0.25, "type": 2.0,
			"cycle": 30.0, "profile": "prof", "intervals": []any{15.0, 2.0}}},
		"navCurves": []any{
			map[string]any{"start": map[string]any{"x": 1.0, "y": 2.0, "rotation": 3.0},
				"end":       map[string]any{"x": 4.0, "y": 5.0, "rotation": 6.0},
				"prevLines": []any{1.0}, "nextLines": []any{2.0}, "semaphoreId": 7.0, "trafficRule": "rule"},
			map[string]any{"start": map[string]any{}, "end": map[string]any{}},
		},
	})
	if len(desc.Nodes) != 1 || len(desc.Nodes[0].InputLanes) != 2 || len(desc.Nodes[0].OutputLanes) != 1 {
		t.Fatalf("desc nodes = %+v", desc.Nodes)
	}
	if len(desc.MapPoints) != 1 || len(desc.MapPoints[0].Neighbors) != 2 {
		t.Fatalf("desc map points = %+v", desc.MapPoints)
	}
	if len(desc.Signs) != 1 || desc.Signs[0].Model != "107" || desc.Signs[0].Part != "p" {
		t.Fatalf("desc signs = %+v", desc.Signs)
	}
	if len(desc.Semaphores) != 1 || desc.Semaphores[0].Type != 2 || desc.Semaphores[0].Profile != "prof" {
		t.Fatalf("desc semaphores = %+v", desc.Semaphores)
	}
	if got := desc.Semaphores[0].Intervals; got != [4]float64{15, 2, 0, 0} {
		t.Fatalf("desc semaphore intervals = %v", got)
	}
	if len(desc.NavCurves) != 2 {
		t.Fatalf("desc nav curves = %+v", desc.NavCurves)
	}
	if desc.NavCurves[0].SemaphoreID == nil || *desc.NavCurves[0].SemaphoreID != 7 {
		t.Fatalf("semaphore = %v", desc.NavCurves[0].SemaphoreID)
	}
	if desc.NavCurves[0].TrafficRule == nil || *desc.NavCurves[0].TrafficRule != "rule" {
		t.Fatalf("traffic rule = %v", desc.NavCurves[0].TrafficRule)
	}
	if desc.NavCurves[1].SemaphoreID != nil || desc.NavCurves[1].TrafficRule != nil {
		t.Fatalf("curve defaults = %+v", desc.NavCurves[1])
	}
	if c := parseCity(map[string]any{"token": "city", "name": "City", "countryToken": "us", "x": 1.0, "y": 2.0}); c.Name != "City" {
		t.Fatalf("city = %+v", c)
	}
	if c := parseCountry(map[string]any{"token": "us", "code": "US", "name": "USA"}); c.Code != "US" {
		t.Fatalf("country = %+v", c)
	}
	if r := parseRoadLook(map[string]any{"token": "look", "lanesLeft": []any{"a"}, "lanesRight": []any{"b"}, "offset": 1.0}); len(r.LanesLeft) != 1 {
		t.Fatalf("road look = %+v", r)
	}
	if poi := parsePoi(map[string]any{"type": "t", "icon": "i", "x": 1.0, "y": 2.0, "nodeUid": "0x3", "label": "l", "prefabPath": "p", "itemNodeUids": []any{"0x4"}}); len(poi.ItemNodeUIDs) != 1 {
		t.Fatalf("poi = %+v", poi)
	}
	neighbor := parseNeighbor(map[string]any{"nodeUid": "0x2", "distance": 1.5, "duration": 2.5, "direction": "backward", "dlcGuard": 1.0, "isOneLaneRoad": true, "isFerry": true})
	if neighbor.NodeUID != 2 || !neighbor.IsFerry || neighbor.Direction != "backward" {
		t.Fatalf("neighbor = %+v", neighbor)
	}
	if node := parseNode(map[string]any{"uid": "0x1", "x": 1.0, "y": 2.0, "rotation": 3.0}); node.UID != 1 {
		t.Fatalf("node = %+v", node)
	}
	if road := parseRoad(map[string]any{"uid": "0x1", "startNodeUid": "0x2", "endNodeUid": "0x3", "roadLookToken": "look", "maybeDivided": true}); road.RoadLookToken != "look" || !road.MaybeDivided {
		t.Fatalf("road = %+v", road)
	}
	if company := parseCompany(map[string]any{"uid": "0x1", "prefabUid": "0x2", "nodeUid": "0x3", "token": "ACME", "x": 1.0, "y": 2.0}); company.Token != "ACME" {
		t.Fatalf("company = %+v", company)
	}
}

func TestReadArrayErrors(t *testing.T) {
	if _, err := readArray(ioutil.FromDir(t.TempDir()), "missing.json"); err == nil {
		t.Fatal("missing file accepted")
	}
	if _, err := readArray(fakeSource{has: true, readErr: errors.New("read failed")}, "x.json"); err == nil {
		t.Fatal("read error accepted")
	}
	dir := t.TempDir()
	writeDataFile(t, dir, "bad.json", "{bad")
	if _, err := readArray(ioutil.FromDir(dir), "bad.json"); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	writeDataFile(t, dir, "obj.json", "{}")
	if _, err := readArray(ioutil.FromDir(dir), "obj.json"); err == nil {
		t.Fatal("non-array JSON accepted")
	}
	src := fakeSource{has: true, text: "[1]"}
	list, err := readArray(src, "x.json")
	if err != nil || len(list) != 1 {
		t.Fatalf("fake source array = %v/%v", list, err)
	}
	if src.Describe() != "fake" || !src.Has("x") {
		t.Fatal("fake source accessors")
	}
}

func TestReadMapDataErrorsAndOverrides(t *testing.T) {
	if _, err := ReadMapData(ioutil.FromDir(t.TempDir()), "usa", Options{}); err == nil {
		t.Fatal("empty keys accepted")
	}
	baseDir := t.TempDir()
	writeBaseFiles(t, baseDir)
	for _, key := range []string{"nodes", "roads", "prefabs", "ferries", "countries", "pois", "elevation", "roadLooks", "prefabDescriptions", "models"} {
		if _, err := ReadMapData(ioutil.FromDir(baseDir), "usa", Options{Keys: []string{key}}); err == nil {
			t.Fatalf("missing %s file accepted", key)
		}
	}

	dir := t.TempDir()
	writeBaseFiles(t, dir)
	missing := filepath.Join(dir, "missing-overrides.json")
	if _, err := ReadMapData(ioutil.FromDir(dir), "usa", Options{Keys: []string{"nodes"}, DataOverridesJSONPath: &missing}); err == nil {
		t.Fatal("missing overrides file accepted")
	}
	unsupported := filepath.Join(dir, "unsupported.json")
	writeDataFile(t, dir, "unsupported.json", "[{\"type\":\"other\"}]")
	if _, err := ReadMapData(ioutil.FromDir(dir), "usa", Options{Keys: []string{"nodes"}, DataOverridesJSONPath: &unsupported}); err == nil {
		t.Fatal("unsupported override accepted")
	}

	forceDir := t.TempDir()
	writeBaseFiles(t, forceDir)
	writeDataFile(t, forceDir, "usa-roads.json", "[{\"uid\":\"0x1\",\"x\":0,\"y\":0,\"hidden\":true}]")
	overridePath := filepath.Join(forceDir, "overrides.json")
	writeDataFile(t, forceDir, "overrides.json", "[{\"type\":\"forceSecret\",\"roadAndPrefabUids\":[\"1\"]}]")
	md, err := ReadMapData(ioutil.FromDir(forceDir), "usa", Options{Keys: []string{"roads"}, DataOverridesJSONPath: &overridePath})
	if err != nil {
		t.Fatalf("forceSecret read: %v", err)
	}
	road := md.Roads[1]
	if road == nil || road.Hidden || !road.Secret {
		t.Fatalf("forceSecret road = %+v", road)
	}

	prefabDir := t.TempDir()
	writeBaseFiles(t, prefabDir)
	writeDataFile(t, prefabDir, "usa-prefabs.json", "[{\"uid\":\"0x2\",\"x\":0,\"y\":0,\"hidden\":true}]")
	prefabOverride := filepath.Join(prefabDir, "overrides.json")
	writeDataFile(t, prefabDir, "overrides.json", "[{\"type\":\"forceSecret\",\"roadAndPrefabUids\":[\"0x2\"]}]")
	md, err = ReadMapData(ioutil.FromDir(prefabDir), "usa", Options{Keys: []string{"prefabs"}, DataOverridesJSONPath: &prefabOverride})
	if err != nil {
		t.Fatalf("forceSecret prefab read: %v", err)
	}
	prefab := md.Prefabs[2]
	if prefab == nil || prefab.Hidden || !prefab.Secret {
		t.Fatalf("forceSecret prefab = %+v", prefab)
	}

	if _, err := ReadMapData(ioutil.FromDir(baseDir), "usa", Options{Keys: []string{"nodes"}, Focus: &FocusOptions{Type: "weird"}}); err == nil {
		t.Fatal("unsupported focus accepted")
	}
	if _, err := ReadMapData(ioutil.FromDir(baseDir), "usa", Options{Keys: []string{"nodes"}, Focus: &FocusOptions{Type: "city", City: "Nowhere"}}); err == nil {
		t.Fatal("unknown focus city accepted")
	}
}

func TestGraphAndRoundaboutReaders(t *testing.T) {
	if _, err := ReadGraphData(ioutil.FromDir(t.TempDir()), "usa"); err == nil {
		t.Fatal("missing graph file accepted")
	}
	gd, err := ReadGraphDataJSON("{\"graph\":[[],[1],\"x\",[\"1\",{\"forward\":[{\"nodeUid\":\"2\",\"distance\":1,\"duration\":2,\"direction\":\"forward\",\"dlcGuard\":1,\"isOneLaneRoad\":true,\"isFerry\":true}],\"backward\":[]}]]," +
		"\"serviceAreas\":[[1],[],[\"0x5\",{\"itemUid\":\"0x6\",\"itemType\":2,\"description\":\"d\",\"facilities\":[\"fuel\",\"parking\"]}]]}")
	if err != nil {
		t.Fatalf("graph JSON: %v", err)
	}
	if len(gd.Nodes) != 1 || len(gd.Nodes[0].Neighbors.Forward) != 1 {
		t.Fatalf("graph nodes = %+v", gd.Nodes)
	}
	if len(gd.ServiceAreas) != 1 || len(gd.ServiceAreas[0].Area.Facilities) != 2 {
		t.Fatalf("service areas = %+v", gd.ServiceAreas)
	}
	if got := gd.Lookup(); len(got) != 1 {
		t.Fatalf("lookup = %v", got)
	}

	if _, err := ReadRoundaboutsData(ioutil.FromDir(t.TempDir()), "usa"); err == nil {
		t.Fatal("missing roundabouts file accepted")
	}
	if _, err := ReadRoundaboutsDataJSON("{bad"); err == nil {
		t.Fatal("invalid roundabouts JSON accepted")
	}
	if _, err := ReadGraphDataJSON("{bad"); err == nil {
		t.Fatal("invalid graph JSON accepted")
	}
	rd, err := ReadRoundaboutsDataJSON("{\"prefabTokens\":[\"t\",1],\"descs\":[{\"cycleNodeUids\":[\"0x1\",\"0x2\"],\"paths\":[[1],[\"0x3\",[[1],[\"0x4\",{\"exitIndex\":1,\"rotateStartIndex\":2,\"numInnerNodes\":3,\"angle\":90.5}]]]]}]}")
	if err != nil {
		t.Fatalf("roundabouts JSON: %v", err)
	}
	if len(rd.PrefabTokens) != 2 || len(rd.Descs) != 1 || len(rd.Descs[0].Paths) != 1 {
		t.Fatalf("roundabouts = %+v", rd)
	}
	if len(rd.Descs[0].Paths[0].Exits) != 1 || rd.Descs[0].Paths[0].Exits[0].Exit.Angle != 90.5 {
		t.Fatalf("roundabout exits = %+v", rd.Descs[0].Paths[0].Exits)
	}
	if rd.DescsIndex[4] != 0 {
		t.Fatalf("descs index = %v", rd.DescsIndex)
	}
}

func TestWriters(t *testing.T) {
	dir := t.TempDir()
	gd := &GraphData{
		Nodes:        []GraphNode{{UID: 1, Neighbors: Neighbors{Forward: []*Neighbor{{NodeUID: 2, Distance: 1.234, Duration: 2, IsOneLaneRoad: true, IsFerry: true, Direction: "forward", DlcGuard: 1}}}}},
		ServiceAreas: []ServiceAreaEntry{{UID: 5, Area: ServiceArea{ItemUID: 6, ItemType: 1, Description: "d", Facilities: []string{"fuel"}}}},
	}
	if err := WriteGraphFile(filepath.Join(dir, "graph.json"), gd); err != nil {
		t.Fatalf("WriteGraphFile: %v", err)
	}
	descs := []RoundaboutDesc{{CycleNodeUIDs: []uint64{1, 2}, Paths: []RoundaboutPath{{EntryUID: 3, Exits: []RoundaboutExitEntry{{UID: 4, Exit: RoundaboutExit{ExitIndex: 1, RotateStartIndex: 2, NumInnerNodes: 3, Angle: 45}}}}}}}
	if err := WriteRoundaboutsFile(filepath.Join(dir, "roundabouts.json"), []string{"t"}, descs); err != nil {
		t.Fatalf("WriteRoundaboutsFile: %v", err)
	}
	if err := WriteGeojsonFile(filepath.Join(dir, "map.geojson"), []any{map[string]any{"type": "Feature"}, map[string]any{"type": "Feature2"}}); err != nil {
		t.Fatalf("WriteGeojsonFile: %v", err)
	}
	if err := WriteArrayFile(filepath.Join(dir, "array.json"), map[string]any{"a": 1}); err != nil {
		t.Fatalf("WriteArrayFile: %v", err)
	}
	// Unsupported values panic inside the ordered JSON renderer (documented
	// jsonx behavior); WriteArrayFile itself has no error branch for this.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("WriteArrayFile(channel) did not panic")
			}
		}()
		_ = WriteArrayFile(filepath.Join(dir, "bad.json"), make(chan int))
	}()
}

func TestLoadAllAndDLCState(t *testing.T) {
	out, err := LoadAll(t.TempDir())
	if err == nil || out == nil {
		t.Fatalf("empty LoadAll = %p/%v", out, err)
	}
	partial := t.TempDir()
	writeBaseFiles(t, partial)
	out, err = LoadAll(partial)
	if out == nil || err == nil {
		t.Fatalf("partial LoadAll = %p/%v", out, err)
	}

	dlc := NewDLCState()
	if dlc.SetOwned(nil) {
		t.Fatal("empty owned set reported a change")
	}
	if !dlc.SetOwned([]string{"a"}) {
		t.Fatal("adding owned DLC not reported")
	}
	if dlc.SetOwned([]string{"a"}) {
		t.Fatal("same owned DLC reported a change")
	}
	if !dlc.SetOwned([]string{"b"}) {
		t.Fatal("same-size different DLC not reported")
	}
	if got := dlc.Owned(); len(got) != 1 || got[0] != "b" {
		t.Fatalf("owned = %v", got)
	}
	var notified int
	dlc.Subscribe(func() { notified++ })
	dlc.Reload()
	if notified != 1 || dlc.Rebuilds() != 1 {
		t.Fatalf("reload notified=%d rebuilds=%d", notified, dlc.Rebuilds())
	}
}

// TestSemaphoreIntervalsTruncated covers the guard that stops copying once the fixed-size
// Intervals array is full. Real prefab descriptions can carry longer interval lists (the array is
// a [4]float64), so the overflow branch is reachable with real data, not just defensive code.
func TestSemaphoreIntervalsTruncated(t *testing.T) {
	const raw = `[{"token":"t","path":"p","semaphores":[
		{"x":1,"y":2,"z":3,"rotation":0,"type":0,"cycle":1,"profile":"a","intervals":[1,2,3,4,5,6]}]}]`
	var descs []any
	if err := json.Unmarshal([]byte(raw), &descs); err != nil {
		t.Fatal(err)
	}
	m, _ := descs[0].(map[string]any)
	d := parsePrefabDescription("t", m)
	if d == nil {
		t.Fatal("description not parsed")
	}
	if len(d.Semaphores) != 1 {
		t.Fatalf("semaphores = %d", len(d.Semaphores))
	}
	want := [4]float64{1, 2, 3, 4}
	if d.Semaphores[0].Intervals != want {
		t.Fatalf("intervals = %v, want %v (overflow must be truncated, not panic)", d.Semaphores[0].Intervals, want)
	}
}
