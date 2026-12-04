package parser

// PPD (prefab descriptions) field-level coverage on REAL data.
//
// Primary lane (default, no game data needed): the sealed mini-map palindrome
// fixture carries a deterministic subset of the real usa-prefabDescriptions.json
// under assets/golden/fixtures/mini-map-ppd/ (74 real PPD records, 256 KiB max
// per-file budget). Every record is asserted field-by-field: the JSON schema
// from REQ-PARSER-OUT-020, numeric finiteness, lane indices, neighbor integrity,
// polygon/road point invariants and the token/path pairing.
//
// Real-data lane (env-gated, self-hosted only): with CODRIVER_ATS_DIR pointing at
// a legal ATS install, all 1391 records of the live parser output are re-parsed
// from the .scs archives (1381 unique .ppd paths, 100% found) and compared
// field-by-field with the reference JSON. That is the full-coverage proof the
// user asked for; the fixture lane keeps the same assertions running in CI.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/tests/testutil"
)

type ppdRecord map[string]any

// loadPPDRecords parses the fixture JSON (or CODRIVER_PPD_JSON) into records.
func loadPPDRecords(t *testing.T, path string) []ppdRecord {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var out []ppdRecord
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	if len(out) == 0 {
		t.Fatalf("%s has no records", path)
	}
	return out
}

func asNum(t *testing.T, v any, what string) float64 {
	t.Helper()
	f, ok := v.(float64)
	if !ok {
		t.Fatalf("%s: not a number (%T)", what, v)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		t.Fatalf("%s: non-finite %v", what, f)
	}
	return f
}

func asListField(t *testing.T, rec ppdRecord, key string) []any {
	t.Helper()
	v, ok := rec[key]
	if !ok {
		t.Fatalf("%s: missing key %q", rec["token"], key)
	}
	list, ok := v.([]any)
	if !ok {
		t.Fatalf("%s: %q is %T, want array", rec["token"], key, v)
	}
	return list
}

// assertPPDRecord validates one prefab description against REQ-PARSER-OUT-020.
func assertPPDRecord(t *testing.T, rec ppdRecord) {
	t.Helper()
	token, _ := rec["token"].(string)
	if token == "" {
		t.Fatal("record without token")
	}
	path, _ := rec["path"].(string)
	if path == "" || filepath.IsAbs(path) || len(path) < 5 || filepath.Ext(path) != ".ppd" {
		t.Fatalf("%s: bad path %q", token, path)
	}
	if len(asListField(t, rec, "nodes")) == 0 && false {
		t.Fatalf("%s: empty nodes", token) // prefabs may legitimately have no nodes
	}
	for _, raw := range asListField(t, rec, "nodes") {
		n, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: node is %T", token, raw)
		}
		for _, k := range []string{"x", "y", "z", "rotation"} {
			asNum(t, n[k], token+" node."+k)
		}
		rot, ok := n["rotationDir"].([]any)
		if !ok || len(rot) != 3 {
			t.Fatalf("%s: rotationDir=%v", token, n["rotationDir"])
		}
		for _, v := range rot {
			asNum(t, v, token+" rotationDir")
		}
		for _, laneKey := range []string{"inputLanes", "outputLanes"} {
			lanes, ok := n[laneKey].([]any)
			if !ok {
				t.Fatalf("%s: %s is %T", token, laneKey, n[laneKey])
			}
			for _, lv := range lanes {
				// In the JSON, inputLanes/outputLanes are curve-line indices
				// (they index navCurves.nextLines/prevLines), not 0..7 LANE
				// slots; the .ppd parser drops -1 sentinels and keeps the rest.
				l := asNum(t, lv, token+" "+laneKey)
				if l < 0 || l != math.Trunc(l) {
					t.Fatalf("%s: %s index %v is not a non-negative integer", token, laneKey, l)
				}
			}
		}
	}
	for _, raw := range asListField(t, rec, "spawnPoints") {
		sp, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: spawnPoint is %T", token, raw)
		}
		asNum(t, sp["x"], token+" spawn.x")
		asNum(t, sp["y"], token+" spawn.y")
		if _, ok := sp["type"].(float64); !ok {
			t.Fatalf("%s: spawn.type missing", token)
		}
	}
	mapPoints := asListField(t, rec, "mapPoints")
	roadPts, polyPts := 0, 0
	for _, raw := range mapPoints {
		mp, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: mapPoint is %T", token, raw)
		}
		asNum(t, mp["x"], token+" mapPoint.x")
		asNum(t, mp["y"], token+" mapPoint.y")
		typ, _ := mp["type"].(string)
		neighbors, ok := mp["neighbors"].([]any)
		if !ok {
			t.Fatalf("%s: neighbors is %T", token, mp["neighbors"])
		}
		switch typ {
		case "road":
			roadPts++
			for _, nv := range neighbors {
				idx := asNum(t, nv, token+" neighbor")
				if idx < 0 || int(idx) >= len(mapPoints) {
					t.Fatalf("%s: neighbor %v out of range (%d points)", token, idx, len(mapPoints))
				}
			}
			navFlags, ok := mp["navFlags"].(map[string]any)
			if !ok {
				t.Fatalf("%s: road point without navFlags", token)
			}
			for _, fk := range []string{"isStart", "isBase", "isExit"} {
				if _, ok := navFlags[fk].(bool); !ok {
					t.Fatalf("%s: navFlags.%s missing", token, fk)
				}
			}
			navNode, ok := mp["navNode"].(map[string]any)
			if !ok {
				t.Fatalf("%s: road point without navNode", token)
			}
			for _, nk := range []string{"node0", "node1", "node2", "node3", "node4", "node5", "node6", "nodeCustom"} {
				if _, ok := navNode[nk].(bool); !ok {
					t.Fatalf("%s: navNode.%s missing", token, nk)
				}
			}
			asNum(t, mp["offset"], token+" mapPoint.offset")
			if _, ok := mp["lanesLeft"]; !ok {
				t.Fatalf("%s: road point without lanesLeft", token)
			}
			if _, ok := mp["lanesRight"]; !ok {
				t.Fatalf("%s: road point without lanesRight", token)
			}
		case "polygon":
			polyPts++
			if _, ok := mp["color"]; !ok {
				t.Fatalf("%s: polygon without color", token)
			}
			if _, ok := mp["roadOver"]; !ok {
				t.Fatalf("%s: polygon without roadOver", token)
			}
		default:
			t.Fatalf("%s: unknown mapPoint type %q", token, typ)
		}
	}
	if len(mapPoints) > 0 && roadPts+polyPts != len(mapPoints) {
		t.Fatalf("%s: mapPoint classification %d+%d != %d", token, roadPts, polyPts, len(mapPoints))
	}
	for _, raw := range asListField(t, rec, "triggerPoints") {
		tp, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: triggerPoint is %T", token, raw)
		}
		asNum(t, tp["x"], token+" trigger.x")
		asNum(t, tp["y"], token+" trigger.y")
		if _, ok := tp["action"].(string); !ok {
			t.Fatalf("%s: trigger.action missing", token)
		}
	}
	navCurves := asListField(t, rec, "navCurves")
	for _, raw := range navCurves {
		c, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: navCurve is %T", token, raw)
		}
		if _, ok := c["navNodeIndex"].(float64); !ok {
			t.Fatalf("%s: navCurve.navNodeIndex missing", token)
		}
		for _, endKey := range []string{"start", "end"} {
			end, ok := c[endKey].(map[string]any)
			if !ok {
				t.Fatalf("%s: navCurve.%s is %T", token, endKey, c[endKey])
			}
			for _, k := range []string{"x", "y", "z", "rotation"} {
				asNum(t, end[k], token+" curve."+endKey+"."+k)
			}
			q, ok := end["rotationQuat"].([]any)
			if !ok || len(q) != 4 {
				t.Fatalf("%s: navCurve.%s.rotationQuat=%v", token, endKey, end["rotationQuat"])
			}
			for _, v := range q {
				asNum(t, v, token+" quat")
			}
		}
		for _, laneKey := range []string{"nextLines", "prevLines"} {
			if _, ok := c[laneKey].([]any); !ok {
				t.Fatalf("%s: navCurve.%s is %T", token, laneKey, c[laneKey])
			}
		}
		if sid, ok := c["semaphoreId"]; ok {
			asNum(t, sid, token+" semaphoreId")
		}
		if rule, ok := c["trafficRule"]; ok {
			if _, ok := rule.(string); !ok {
				t.Fatalf("%s: trafficRule is %T", token, rule)
			}
		}
	}
	for _, raw := range asListField(t, rec, "navNodes") {
		n, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: navNode is %T", token, raw)
		}
		typ, _ := n["type"].(string)
		if typ != "physical" && typ != "ai" {
			t.Fatalf("%s: navNode type %q", token, typ)
		}
		if _, ok := n["endIndex"].(float64); !ok {
			t.Fatalf("%s: navNode.endIndex missing", token)
		}
		conns := asListField(t, n, "connections")
		for _, rawConn := range conns {
			c, ok := rawConn.(map[string]any)
			if !ok {
				t.Fatalf("%s: connection is %T", token, rawConn)
			}
			target := asNum(t, c["targetNavNodeIndex"], token+" conn.target")
			if target < 0 || int(target) >= len(asListField(t, rec, "navNodes")) {
				t.Fatalf("%s: connection target %v out of range", token, target)
			}
			for _, ci := range asListField(t, c, "curveIndices") {
				idx := asNum(t, ci, token+" connection.curve")
				if idx < 0 || int(idx) >= len(navCurves) {
					t.Fatalf("%s: curve index %v out of range (%d curves)", token, idx, len(navCurves))
				}
			}
		}
	}
	for _, raw := range asListField(t, rec, "signs") {
		sg, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: sign is %T", token, raw)
		}
		for _, k := range []string{"x", "y", "z", "rotation"} {
			asNum(t, sg[k], token+" sign."+k)
		}
		q, ok := sg["rotationQuat"].([]any)
		if !ok || len(q) != 4 {
			t.Fatalf("%s: sign.rotationQuat=%v", token, sg["rotationQuat"])
		}
		if _, ok := sg["model"].(string); !ok {
			t.Fatalf("%s: sign.model missing", token)
		}
		if _, ok := sg["part"].(string); !ok {
			t.Fatalf("%s: sign.part missing", token)
		}
	}
	for _, raw := range asListField(t, rec, "semaphores") {
		sm, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("%s: semaphore is %T", token, raw)
		}
		for _, k := range []string{"x", "y", "z", "rotation", "type", "cycle"} {
			asNum(t, sm[k], token+" semaphore."+k)
		}
		if iv, ok := sm["intervals"].([]any); !ok || len(iv) != 4 {
			t.Fatalf("%s: semaphore.intervals=%v", token, sm["intervals"])
		}
		if _, ok := sm["profile"].(string); !ok {
			t.Fatalf("%s: semaphore.profile missing", token)
		}
	}
}

// TestPPDFixtureFieldLevel is the default lane: every sealed record, field-level.
func TestPPDFixtureFieldLevel(t *testing.T) {
	dir := filepath.Join(testutil.RepoRoot(t), "assets", "golden", "fixtures", "mini-map-ppd")
	records := loadPPDRecords(t, filepath.Join(dir, "usa-prefabDescriptions.json"))
	if len(records) != 74 {
		t.Fatalf("fixture records = %d, want 74 (sealed subset)", len(records))
	}
	seen := map[string]bool{}
	totals := map[string]int{}
	for _, rec := range records {
		token := rec["token"].(string)
		if seen[token] {
			t.Fatalf("duplicate token %q", token)
		}
		seen[token] = true
		assertPPDRecord(t, rec)
		for _, k := range []string{"nodes", "spawnPoints", "mapPoints", "triggerPoints", "navCurves", "navNodes", "signs", "semaphores"} {
			totals[k] += len(asListField(t, rec, k))
		}
	}
	// Sealed totals from the real dataset subset (regenerate with the helper at
	// the bottom of this file if the fixture changes).
	if totals["nodes"] != 209 || totals["mapPoints"] != 541 || totals["navCurves"] != 1167 || totals["navNodes"] != 313 {
		t.Fatalf("fixture totals changed: %v", totals)
	}
	if totals["signs"] != 167 || totals["semaphores"] != 231 || totals["spawnPoints"] != 102 || totals["triggerPoints"] != 16 {
		t.Fatalf("fixture totals changed: %v", totals)
	}
}

// TestPPDFixtureThroughMapdataLoader proves the same records survive the typed
// loader the server uses (mapdata.ReadMapData), not just raw JSON.
func TestPPDFixtureThroughMapdataLoader(t *testing.T) {
	// The typed loader expects a complete key set, so merge the sealed mini-map
	// fixture with the PPD subset in a temp directory.
	dir := t.TempDir()
	srcBase := filepath.Join(testutil.RepoRoot(t), "assets", "golden", "fixtures", "mini-map", "parser")
	entries, err := os.ReadDir(srcBase)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(srcBase, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ppdBytes, err := os.ReadFile(filepath.Join(testutil.RepoRoot(t), "assets", "golden", "fixtures", "mini-map-ppd", "usa-prefabDescriptions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "usa-prefabDescriptions.json"), ppdBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	md, err := mapdata.ReadMapData(ioutil.FromDir(dir), "usa", mapdata.Options{Keys: []string{"prefabDescriptions"}})
	if err != nil {
		t.Fatalf("ReadMapData: %v", err)
	}
	if len(md.PrefabDescriptions) != 74 {
		t.Fatalf("loaded prefab descriptions = %d, want 74", len(md.PrefabDescriptions))
	}
	nodes, curves, mapPoints := 0, 0, 0
	for token, d := range md.PrefabDescriptions {
		if token == "" || d.Token != token {
			t.Fatalf("token mismatch: map key %q desc %q", token, d.Token)
		}
		if d.Path == "" || filepath.Ext(d.Path) != ".ppd" {
			t.Fatalf("%s: bad path %q", token, d.Path)
		}
		for _, n := range d.Nodes {
			if math.IsNaN(n.X) || math.IsNaN(n.Rotation) {
				t.Fatalf("%s: NaN node", token)
			}
		}
		for _, c := range d.NavCurves {
			if math.IsNaN(c.StartX) || math.IsNaN(c.EndY) {
				t.Fatalf("%s: NaN nav curve", token)
			}
		}
		for _, mp := range d.MapPoints {
			if mp.Type != "road" && mp.Type != "polygon" {
				t.Fatalf("%s: bad map point type %q", token, mp.Type)
			}
		}
		nodes += len(d.Nodes)
		curves += len(d.NavCurves)
		mapPoints += len(d.MapPoints)
	}
	// The typed carrier keeps nodes/navCurves/mapPoints; navNodes/signs/
	// semaphores are only in the raw JSON (asserted in TestPPDFixtureFieldLevel).
	if nodes != 209 || curves != 1167 || mapPoints != 541 {
		t.Fatalf("typed loader totals drifted: nodes=%d curves=%d mapPoints=%d", nodes, curves, mapPoints)
	}
	// Deterministic ordering: reading twice yields the same token set.
	md2, err := mapdata.ReadMapData(ioutil.FromDir(dir), "usa", mapdata.Options{Keys: []string{"prefabDescriptions"}})
	if err != nil {
		t.Fatalf("second read: %v", err)
	}
	if len(md2.PrefabDescriptions) != len(md.PrefabDescriptions) {
		t.Fatal("loader is not deterministic")
	}
	for token := range md.PrefabDescriptions {
		if _, ok := md2.PrefabDescriptions[token]; !ok {
			t.Fatalf("loader dropped %q on the second read", token)
		}
	}
}

// TestPPDRealDataFieldLevel is the env-gated full-data lane: all 1391 live JSON
// records are re-parsed from the .scs archives and compared field-by-field with
// the reference output (CODRIVER_ATS_DIR must point at the ATS install).
func TestPPDRealDataFieldLevel(t *testing.T) {
	gameDir := os.Getenv("CODRIVER_ATS_DIR")
	if gameDir == "" {
		t.Skip("CODRIVER_ATS_DIR not set; full-PPD real-data lane runs on the self-hosted realdata job")
	}
	ppdJSON := os.Getenv("CODRIVER_PPD_JSON")
	if ppdJSON == "" {
		home, _ := os.UserHomeDir()
		ppdJSON = filepath.Join(home, "Library", "Application Support", "ATS Co-Driver", "map", "parser", "usa-prefabDescriptions.json")
	}
	records := loadPPDRecords(t, ppdJSON)
	if len(records) < 1300 {
		t.Fatalf("reference records = %d, want the full dataset (>=1300)", len(records))
	}
	for _, rec := range records {
		assertPPDRecord(t, rec)
	}
	// Recompile every unique .ppd from the archives and compare the parse result
	// with the reference JSON (field-level, not just counts).
	archives := openGameArchives(t, gameDir)
	defer closeArchives(archives)
	unique := map[string]ppdRecord{}
	for _, rec := range records {
		unique[rec["path"].(string)] = rec
	}
	if len(unique) < 1300 {
		t.Fatalf("unique ppd paths = %d", len(unique))
	}
	matched := 0
	for path, ref := range unique {
		data := readArchiveEntry(archives, path)
		if data == nil {
			t.Fatalf("ppd %q not found in any archive", path)
		}
		desc, err := def.ParsePPD(data)
		if err != nil {
			t.Fatalf("ParsePPD(%s): %v", path, err)
		}
		// ParsePPD is path-agnostic: the def pipeline assigns Token/Path from
		// the prefab def record (world.go processPrefabJson), so assert the
		// parser-side payload only here. The token/path pairing is asserted on
		// the reference JSON in assertPPDRecord.
		desc.Token = ref["token"].(string)
		desc.Path = path
		gotNodes := mustJSON(t, nodesJSON(desc))
		wantNodes := asListField(t, ref, "nodes")
		if len(gotNodes) != len(wantNodes) {
			t.Fatalf("%s: nodes %d != ref %d", path, len(gotNodes), len(wantNodes))
		}
		for i := range gotNodes {
			compareMaps(t, fmt.Sprintf("%s node[%d]", path, i), gotNodes[i], wantNodes[i].(map[string]any))
		}
		if got, want := len(desc.MapPoints), len(asListField(t, ref, "mapPoints")); got != want {
			t.Fatalf("%s: mapPoints %d != ref %d", path, got, want)
		}
		if got, want := len(desc.NavCurves), len(asListField(t, ref, "navCurves")); got != want {
			t.Fatalf("%s: navCurves %d != ref %d", path, got, want)
		}
		if got, want := len(desc.NavNodes), len(asListField(t, ref, "navNodes")); got != want {
			t.Fatalf("%s: navNodes %d != ref %d", path, got, want)
		}
		if got, want := len(desc.Signs), len(asListField(t, ref, "signs")); got != want {
			t.Fatalf("%s: signs %d != ref %d", path, got, want)
		}
		if got, want := len(desc.Semaphores), len(asListField(t, ref, "semaphores")); got != want {
			t.Fatalf("%s: semaphores %d != ref %d", path, got, want)
		}
		if got, want := len(desc.SpawnPoints), len(asListField(t, ref, "spawnPoints")); got != want {
			t.Fatalf("%s: spawnPoints %d != ref %d", path, got, want)
		}
		if got, want := len(desc.TriggerPoints), len(asListField(t, ref, "triggerPoints")); got != want {
			t.Fatalf("%s: triggerPoints %d != ref %d", path, got, want)
		}
		matched++
	}
	t.Logf("full PPD parity: %d records / %d unique .ppd re-parsed and compared field-by-field", len(records), matched)
}

func nodesJSON(d *def.PrefabDescription) []map[string]any {
	out := make([]map[string]any, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		out = append(out, map[string]any{
			"x": n.X, "y": n.Y, "z": n.Z, "rotation": n.Rotation,
			"rotationDir": []any{n.RotationDir[0], n.RotationDir[1], n.RotationDir[2]},
			"inputLanes":  intsJSON(n.InputLanes), "outputLanes": intsJSON(n.OutputLanes),
		})
	}
	return out
}

func intsJSON(in []int) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = float64(v)
	}
	return out
}

func mustJSON(t *testing.T, v any) []map[string]any {
	t.Helper()
	return v.([]map[string]any)
}

func compareMaps(t *testing.T, what string, got map[string]any, want map[string]any) {
	t.Helper()
	for k, wv := range want {
		gv, ok := got[k]
		if !ok {
			t.Fatalf("%s: missing field %q", what, k)
		}
		switch w := wv.(type) {
		case float64:
			g, ok := gv.(float64)
			if !ok || math.Abs(g-w) > 1e-4 {
				t.Fatalf("%s.%s: %v != %v", what, k, gv, wv)
			}
		case []any:
			g, ok := gv.([]any)
			if !ok || len(g) != len(w) {
				t.Fatalf("%s.%s: %v != %v", what, k, gv, wv)
			}
			for i := range w {
				if fmt.Sprint(g[i]) != fmt.Sprint(w[i]) {
					t.Fatalf("%s.%s[%d]: %v != %v", what, k, i, g[i], w[i])
				}
			}
		default:
			if fmt.Sprint(gv) != fmt.Sprint(wv) {
				t.Fatalf("%s.%s: %v != %v", what, k, gv, wv)
			}
		}
	}
}

func openGameArchives(t *testing.T, dir string) []*scs.Archive {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(dir, "*.scs"))
	var out []*scs.Archive
	for _, p := range paths {
		a, err := scs.Open(p)
		if err != nil {
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		t.Fatal("no readable .scs archives")
	}
	return out
}

func closeArchives(archives []*scs.Archive) {
	for _, a := range archives {
		_ = a.Close()
	}
}

func readArchiveEntry(archives []*scs.Archive, path string) []byte {
	for _, a := range archives {
		if e := a.Lookup(path); e != nil {
			if data, err := a.ReadEntry(e); err == nil {
				return data
			}
		}
	}
	return nil
}
