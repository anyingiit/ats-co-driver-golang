//go:build !windows

package generator_integration_test

// P4-W4d: generator↔parser integration end-to-end tests.
// - parser output fixture (sealed mini-map) -> internal/mapdata typed carrier ->
//   internal/generator graph/map
// - CLI end-to-end: ats-co-driver tools generator graph|map|spritesheet
// - two-run determinism and error paths
// - real ATS archive probe (read-only; no game data is copied)

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"

	"ats-co-driver/internal/generator/geojson"
	"ats-co-driver/internal/generator/graph"
	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/tests/testutil"
)

var (
	buildOnce sync.Once
	binPath   string
	buildErr  error
)

func repoRoot(t *testing.T) string { t.Helper(); return testutil.RepoRoot(t) }
func fixtureDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "assets", "golden", "fixtures", "mini-map", "parser")
}
func goldenPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "assets", "golden", rel)
}

func cliBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "ats-co-driver-bin-")
		if err != nil {
			buildErr = err
			return
		}
		binPath = filepath.Join(dir, "ats-co-driver")
		cmd := exec.Command("go", "build", "-o", binPath, "./cmd/ats-co-driver")
		cmd.Dir = repoRoot(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			buildErr = fmt.Errorf("go build: %v\n%s", err, out)
		}
	})
	if buildErr != nil {
		t.Fatalf("%v", buildErr)
	}
	return binPath
}

type cliResult struct {
	Stdout, Stderr string
	Exit           int
	Wall           time.Duration
	MaxrssKB       int64
}

func runCLI(t *testing.T, args ...string) cliResult {
	t.Helper()
	cmd := exec.Command(cliBinary(t), args...)
	cmd.Dir = repoRoot(t)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	start := time.Now()
	err := cmd.Run()
	res := cliResult{Stdout: out.String(), Stderr: errb.String(), Wall: time.Since(start)}
	if ee, ok := err.(*exec.ExitError); ok {
		res.Exit = ee.ExitCode()
	}
	if cmd.ProcessState != nil {
		if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
			res.MaxrssKB = ru.Maxrss
			if runtime.GOOS == "darwin" {
				res.MaxrssKB = ru.Maxrss / 1024 // Darwin reports bytes; Linux reports KiB.
			}
		}
	}
	return res
}

func shaFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func assertGraphSchema(t *testing.T, raw []byte) (int, int) {
	t.Helper()
	var doc struct {
		Graph        [][]json.RawMessage `json:"graph"`
		ServiceAreas [][]json.RawMessage `json:"serviceAreas"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("graph json: %v", err)
	}
	if doc.Graph == nil || doc.ServiceAreas == nil {
		t.Fatalf("graph/serviceAreas arrays missing")
	}
	for _, pair := range doc.Graph {
		if len(pair) != 2 {
			t.Fatalf("graph pair len=%d", len(pair))
		}
		var uid string
		if err := json.Unmarshal(pair[0], &uid); err != nil || uid == "" {
			t.Fatalf("uid: %v", err)
		}
		var n struct {
			Forward  []map[string]any `json:"forward"`
			Backward []map[string]any `json:"backward"`
		}
		if err := json.Unmarshal(pair[1], &n); err != nil {
			t.Fatalf("neighbors %s: %v", uid, err)
		}
		for _, e := range append(append([]map[string]any{}, n.Forward...), n.Backward...) {
			for _, k := range []string{"nodeUid", "distance", "duration", "direction", "dlcGuard"} {
				if _, ok := e[k]; !ok {
					t.Fatalf("neighbor missing %s: %v", k, e)
				}
			}
		}
	}
	return len(doc.Graph), len(doc.ServiceAreas)
}

func assertGeoJSONSchema(t *testing.T, raw []byte) ([]string, int) {
	t.Helper()
	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Type       string         `json:"type"`
			Properties map[string]any `json:"properties"`
			Geometry   map[string]any `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		t.Fatalf("geojson: %v", err)
	}
	if fc.Type != "FeatureCollection" || len(fc.Features) == 0 {
		t.Fatalf("featurecollection features=%d", len(fc.Features))
	}
	types := []string{}
	for _, f := range fc.Features {
		if f.Type != "Feature" {
			t.Fatalf("feature type=%q", f.Type)
		}
		if f.Properties == nil || f.Geometry == nil {
			t.Fatalf("feature missing props/geometry")
		}
		if f.Geometry["type"] == nil || f.Geometry["coordinates"] == nil {
			t.Fatalf("geometry missing type/coordinates")
		}
		if typ, ok := f.Properties["type"].(string); ok {
			types = append(types, typ)
		}
	}
	return types, len(fc.Features)
}

// TestGeneratorParserMapdataChain exercises the sealed parser fixture ->
// internal/mapdata typed carrier -> generator graph/map chain, and compares
// the produced document schemas with GG-01/GG-02 v1.2 sealed layouts.
func TestGeneratorParserMapdataChain(t *testing.T) {
	parserOut := fixtureDir(t)
	keys := []string{"nodes", "roads", "prefabs", "companies", "cities", "countries", "ferries", "pois", "elevation", "roadLooks", "prefabDescriptions", "mapAreas", "signs", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs"}
	md, err := mapdata.ReadMapData(ioutil.FromDir(parserOut), "usa", mapdata.Options{Keys: keys, IncludeHiddenRoadsAndPrefabs: true})
	if err != nil {
		t.Fatalf("mapdata loader: %v", err)
	}
	if len(md.Nodes) == 0 || len(md.Roads) == 0 {
		t.Fatalf("mapdata empty nodes=%d roads=%d", len(md.Nodes), len(md.Roads))
	}
	// GG-06 mini-map fixture is the same sealed parser output; the typed carrier
	// must expose the same entities the generator loader consumes.
	if _, err := os.Stat(goldenPath(t, "fixtures/mini-map/parser")); err != nil {
		t.Fatalf("GG-06 fixture missing: %v", err)
	}
	d, err := loader.Load(parserOut, "usa", loader.Options{Keys: []string{"mapAreas", "signs", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs"}, IncludeHidden: true})
	if err != nil {
		t.Fatalf("generator loader: %v", err)
	}
	if len(d.Nodes) != len(md.Nodes) || len(d.Roads) != len(md.Roads) || len(d.Prefabs) != len(md.Prefabs) {
		t.Fatalf("typed carrier drift: loader nodes=%d roads=%d prefabs=%d vs mapdata %d/%d/%d", len(d.Nodes), len(d.Roads), len(d.Prefabs), len(md.Nodes), len(md.Roads), len(md.Prefabs))
	}
	// GG-01 graph doc schema.
	goldenGraphRaw, err := os.ReadFile(goldenPath(t, "GG-01-graph/usa-graph.json"))
	if err != nil {
		t.Fatalf("GG-01: %v", err)
	}
	ggNodes, ggAreas := assertGraphSchema(t, goldenGraphRaw)
	if ggNodes == 0 {
		t.Fatalf("GG-01 graph empty")
	}
	res, err := graph.Build(d)
	if err != nil {
		t.Fatalf("graph build: %v", err)
	}
	if len(res.Graph) != len(d.Nodes) {
		t.Fatalf("graph nodes=%d", len(res.Graph))
	}
	// Same schema for the Go-generated document.
	graphJSON, err := json.Marshal(map[string]any{"graph": graphPairs(res), "serviceAreas": serviceAreaPairs(res)})
	if err != nil {
		t.Fatalf("marshal graph: %v", err)
	}
	goNodes, _ := assertGraphSchema(t, graphJSON)
	if goNodes == 0 {
		t.Fatalf("go graph empty")
	}
	// GG-02 map doc schema.
	goldenMapRaw, err := os.ReadFile(goldenPath(t, "GG-02-geojson/usa-map.geojson"))
	if err != nil {
		t.Fatalf("GG-02: %v", err)
	}
	ggTypes, ggFeatures := assertGeoJSONSchema(t, goldenMapRaw)
	if ggFeatures != 8 {
		t.Fatalf("GG-02 features=%d", ggFeatures)
	}
	features, err := geojson.MapFeatureCollection(d)
	if err != nil {
		t.Fatalf("map conversion: %v", err)
	}
	mapRaw, err := json.Marshal(map[string]any{"type": "FeatureCollection", "features": features})
	if err != nil {
		t.Fatalf("marshal map: %v", err)
	}
	goTypes, goFeatures := assertGeoJSONSchema(t, mapRaw)
	if goFeatures == 0 {
		t.Fatalf("go map empty")
	}
	// Structural comparison: both docs are GeoJSON FeatureCollections; common
	// generator feature type "road" must be present in both.
	contains := func(xs []string, want string) bool {
		for _, x := range xs {
			if x == want {
				return true
			}
		}
		return false
	}
	if !contains(ggTypes, "road") || !contains(goTypes, "road") {
		t.Fatalf("feature type intersect: gg=%v go=%v", ggTypes, goTypes)
	}
	t.Logf("chain ok: mapdata nodes=%d roads=%d; loader nodes=%d; GG-01 graph nodes=%d areas=%d; GG-02 features=%d types=%v; go graph nodes=%d map features=%d types=%v", len(md.Nodes), len(md.Roads), len(d.Nodes), ggNodes, ggAreas, ggFeatures, ggTypes, goNodes, goFeatures, goTypes)
}

func serviceAreaPairs(res *graph.Result) [][]any {
	out := [][]any{}
	keys := make([]uint64, 0, len(res.ServiceAreas))
	for uid := range res.ServiceAreas {
		keys = append(keys, uid)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, uid := range keys {
		a := res.ServiceAreas[uid]
		out = append(out, []any{fmt.Sprintf("%x", uid), map[string]any{"facilities": a.Facilities, "itemUid": fmt.Sprintf("%x", a.ItemUID), "itemType": a.ItemType, "description": a.Description}})
	}
	return out
}

func graphPairs(res *graph.Result) [][]any {
	out := [][]any{}
	keys := make([]uint64, 0, len(res.Graph))
	for uid := range res.Graph {
		keys = append(keys, uid)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	conv := func(xs []graph.Neighbor) []map[string]any {
		out := []map[string]any{}
		for _, e := range xs {
			out = append(out, map[string]any{"nodeUid": fmt.Sprintf("%x", e.NodeUID), "distance": e.Distance, "duration": e.Duration, "direction": e.Direction, "dlcGuard": e.DlcGuard})
		}
		return out
	}
	for _, uid := range keys {
		n := res.Graph[uid]
		out = append(out, []any{fmt.Sprintf("%x", uid), map[string]any{"forward": conv(n.Forward), "backward": conv(n.Backward)}})
	}
	return out
}

// TestGeneratorCLIEndToEnd runs the real CLI: tools generator graph|map|
// spritesheet, twice, and checks output structure + stable sha + GG schema.
func TestGeneratorCLIEndToEnd(t *testing.T) {
	parserOut := fixtureDir(t)
	run := func(out string, extra ...string) cliResult {
		args := append([]string{"tools", "generator"}, extra...)
		args = append(args, "--input", parserOut, "--output", out)
		return runCLI(t, args...)
	}
	// graph twice -> byte-identical graph.json.
	out1, out2 := t.TempDir(), t.TempDir()
	r1 := run(out1, "graph")
	r2 := run(out2, "graph")
	if r1.Exit != 0 || r2.Exit != 0 {
		t.Fatalf("graph exit=%d/%d stderr=%s%s", r1.Exit, r2.Exit, r1.Stderr, r2.Stderr)
	}
	g1, g2 := filepath.Join(out1, "usa-graph.json"), filepath.Join(out2, "usa-graph.json")
	graw, err := os.ReadFile(g1)
	if err != nil {
		t.Fatalf("graph output: %v", err)
	}
	if _, err := os.Stat(g2); err != nil {
		t.Fatalf("graph 2 missing")
	}
	if shaFile(t, g1) != shaFile(t, g2) {
		t.Fatalf("graph not deterministic across CLI runs")
	}
	if n, _ := assertGraphSchema(t, graw); n == 0 {
		t.Fatalf("graph schema empty")
	}
	// map twice -> same structure + stable sha.
	m1, m2 := t.TempDir(), t.TempDir()
	mr1 := run(m1, "map")
	mr2 := run(m2, "map")
	if mr1.Exit != 0 || mr2.Exit != 0 {
		t.Fatalf("map exit=%d/%d stderr=%s%s", mr1.Exit, mr2.Exit, mr1.Stderr, mr2.Stderr)
	}
	mp1, mp2 := filepath.Join(m1, "ats.geojson"), filepath.Join(m2, "ats.geojson")
	mraw, err := os.ReadFile(mp1)
	if err != nil {
		t.Fatalf("map output: %v", err)
	}
	if shaFile(t, mp1) != shaFile(t, mp2) {
		t.Fatalf("map not deterministic across CLI runs")
	}
	types, n := assertGeoJSONSchema(t, mraw)
	if n == 0 {
		t.Fatalf("map schema empty")
	}
	// spritesheet twice -> stable file shas.
	icons := filepath.Join(repoRoot(t), "assets", "generator-resources")
	s1, s2 := t.TempDir(), t.TempDir()
	sr1 := runCLI(t, "tools", "generator", "spritesheet", "--input", icons, "--output", s1)
	sr2 := runCLI(t, "tools", "generator", "spritesheet", "--input", icons, "--output", s2)
	if sr1.Exit != 0 || sr2.Exit != 0 {
		t.Fatalf("spritesheet exit=%d/%d stderr=%s%s", sr1.Exit, sr2.Exit, sr1.Stderr, sr2.Stderr)
	}
	for _, f := range []string{"sprites.json", "sprites.png", "sprites@2x.png"} {
		if shaFile(t, filepath.Join(s1, f)) != shaFile(t, filepath.Join(s2, f)) {
			t.Fatalf("spritesheet %s not deterministic", f)
		}
	}
	// GG structural comparison: CLI graph/map use the same document schema as
	// the sealed GG-01/GG-02 files.
	ggGraph, _ := os.ReadFile(goldenPath(t, "GG-01-graph/usa-graph.json"))
	if _, ggAreas := assertGraphSchema(t, ggGraph); ggAreas < 0 {
		t.Fatalf("GG-01 schema")
	}
	ggMap, _ := os.ReadFile(goldenPath(t, "GG-02-geojson/usa-map.geojson"))
	if _, ggN := assertGeoJSONSchema(t, ggMap); ggN != 8 {
		t.Fatalf("GG-02 features=%d", ggN)
	}
	t.Logf("CLI e2e ok: graph sha=%s map sha=%s sprites=%d; graph wall=%s map wall=%s graph RSS=%dKB map RSS=%dKB; map types=%v", shaFile(t, g1), shaFile(t, mp1), 3, r1.Wall, mr1.Wall, r1.MaxrssKB, mr1.MaxrssKB, types)
}

// TestGeneratorCLIErrorPaths covers missing input, bad JSON, unknown commands
// and parser CLI contracts (parser pipeline itself is a documented gap).
func TestGeneratorCLIErrorPaths(t *testing.T) {
	// missing --input
	if r := runCLI(t, "tools", "generator", "graph", "--output", t.TempDir()); r.Exit == 0 {
		t.Fatalf("missing input must fail: %s", r.Stdout)
	}
	// bad JSON in input dir (cities is read first)
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "usa-cities.json"), []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := runCLI(t, "tools", "generator", "graph", "--input", bad, "--output", t.TempDir()); r.Exit == 0 {
		t.Fatalf("bad json must fail")
	}
	// unknown generator command / no command
	if r := runCLI(t, "tools", "generator", "nope"); r.Exit == 0 {
		t.Fatalf("unknown command must fail")
	}
	if r := runCLI(t, "tools", "generator"); r.Exit == 0 {
		t.Fatalf("no command must fail")
	}
	// parser CLI contracts (real pipeline wired in P5-GAP3).
	if r := runCLI(t, "tools", "parser", "--help"); r.Exit != 0 {
		t.Fatalf("parser help exit=%d", r.Exit)
	}
	if r := runCLI(t, "tools", "parser", "-i"); r.Exit == 0 {
		t.Fatalf("parser missing value must fail")
	}
	r := runCLI(t, "tools", "parser", "-i", "/nonexistent", "-o", t.TempDir())
	if r.Exit != 1 || !bytes.Contains([]byte(r.Stderr), []byte("parser:")) {
		t.Fatalf("parser missing input contract changed: exit=%d stderr=%s", r.Exit, r.Stderr)
	}
	if r := runCLI(t, "tools", "nope"); r.Exit != 2 {
		t.Fatalf("unknown tool exit=%d", r.Exit)
	}
}

// TestGeneratorRealATSProbe probes the installed ATS archives read-only and
// records performance of the generator on the sealed fixture. Full real map
// parsing is gated by the parser pipeline (P4-W3b pending); the report marks
// this as the remaining integration gap.
func TestGeneratorRealATSProbe(t *testing.T) {
	home, _ := os.UserHomeDir()
	ats := filepath.Join(home, "Library", "Application Support", "Steam", "steamapps", "common", "American Truck Simulator")
	probe := "real ATS installation not found; generator performance measured on sealed fixture only"
	realOK := false
	if st, err := os.Stat(ats); err == nil && st.IsDir() {
		baseMap := filepath.Join(ats, "base_map.scs")
		if _, err := os.Stat(baseMap); err == nil {
			start := time.Now()
			a, err := scs.Open(baseMap)
			if err != nil {
				t.Fatalf("parser scs.Open(%s): %v", baseMap, err)
			}
			elapsed := time.Since(start)
			if len(a.Entries) == 0 {
				t.Fatalf("real archive entries=0")
			}
			realOK = true
			probe = fmt.Sprintf("real ATS probe: base_map.scs entries=%d open=%s (read-only header/entry tables; no game data copied)", len(a.Entries), elapsed)
		}
	}
	// Generator performance on the sealed fixture (always executed).
	parserOut := fixtureDir(t)
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	start := time.Now()
	d, err := loader.Load(parserOut, "usa", loader.Options{Keys: []string{"mapAreas", "signs", "models", "modelDescriptions"}, IncludeHidden: true})
	if err != nil {
		t.Fatalf("loader: %v", err)
	}
	res, err := graph.Build(d)
	if err != nil {
		t.Fatalf("graph: %v", err)
	}
	features, err := geojson.MapFeatureCollection(d)
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m1)
	t.Logf("generator fixture perf: wall=%s heap_delta=%dKB sys=%dKB nodes=%d features=%d", elapsed, (m1.TotalAlloc-m0.TotalAlloc)/1024, m1.Sys/1024, len(res.Graph), len(features))
	t.Log(probe)
	if !realOK {
		t.Log("real ATS graph/map run skipped: parser pipeline (P4-W3b) pending; sealed fixture used and documented")
	}
}
