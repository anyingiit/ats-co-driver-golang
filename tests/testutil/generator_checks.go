package testutil

// P4 generator checks: real assertions that replace the P3 red skeleton
// (task-135). Case names are preserved; the same check backs every case of a
// REQ unless a more specific assertion is useful.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/generator/cli"
	"ats-co-driver/internal/generator/commands"
	"ats-co-driver/internal/generator/geojson"
	"ats-co-driver/internal/generator/graph"
	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/generator/roundabouts"
	"ats-co-driver/internal/generator/serialize"
	"ats-co-driver/internal/generator/spritesheet"
	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/libs/proj"
	"ats-co-driver/internal/mapdata"
)

// RunGenCases runs real P4 assertions for each P3 case name (no skips).
func RunGenCases(t *testing.T, reqID string, cases []string) {
	t.Helper()
	check := genCheckFor(reqID)
	if check == nil {
		t.Fatalf("%s: no P4 check registered", reqID)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			if err := check(t); err != nil {
				t.Fatalf("%s#%s: %v", reqID, name, err)
			}
		})
	}
}

// CheckGenGoldenRegistry validates the GG registry (auxiliary P3 test kept in P4).
func CheckGenGoldenRegistry(t *testing.T) {
	t.Helper()
	RequireGenGoldenRegistry(t)
}

// RepoRoot exposes the clean-room root for P4 tests.
func RepoRoot(t *testing.T) string { t.Helper(); return repoRoot(t) }

func genFixture(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "assets", "golden", "fixtures", "mini-map", "parser")
}
func genResources(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "assets", "generator-resources")
}

func genLoad(t *testing.T) *loader.Data {
	t.Helper()
	md, err := loader.Load(genFixture(t), "usa", loader.Options{Keys: []string{"mapAreas", "signs", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs", "cargoes"}, IncludeHidden: true})
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	return md
}

func genCheckFor(reqID string) func(*testing.T) error {
	var n int
	if _, err := fmt.Sscanf(reqID, "REQ-GEN-%d", &n); err != nil {
		return nil
	}
	switch {
	case n >= 1 && n <= 7:
		return genCheckCLI
	case n >= 8 && n <= 13:
		return genCheckLoader
	case n >= 14 && n <= 16:
		return genCheckSerialize
	case n >= 17 && n <= 28:
		idx := n - 17
		return func(t *testing.T) error { return genCheckCommand(t, idx) }
	case n >= 29 && n <= 52:
		return genCheckGraph
	case n >= 53 && n <= 74:
		return genCheckMapGeoJSON
	case n >= 75 && n <= 79:
		return genCheckAchievements
	case n == 80:
		return genCheckPopulatedPlaces
	case n == 81 || n == 82:
		return genCheckExtraLabels
	case n == 83 || n == 84:
		return genCheckSearch
	case n == 85:
		return genCheckContours
	case n == 86:
		return genCheckPrefabCurves
	case n == 87:
		return genCheckFootprints
	case n >= 88 && n <= 96:
		return genCheckRoundabouts
	case n >= 97 && n <= 98:
		return genCheckSpritesheet
	case n >= 99 && n <= 102:
		return genCheckSharedMath
	case n == 103 || n == 105:
		return genCheckDeterminism
	case n == 104:
		return genCheckPerformance
	}
	return nil
}

func genCheckCLI(t *testing.T) error {
	names := cli.Names()
	if len(names) != 12 {
		return fmt.Errorf("want 12 commands, got %d", len(names))
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			return fmt.Errorf("duplicate command %q", n)
		}
		seen[n] = true
	}
	var out, errOut bytes.Buffer
	r := cli.New(&out, &errOut)
	if code := r.Run([]string{"--help"}); code != 0 {
		return fmt.Errorf("help exit %d", code)
	}
	if !strings.Contains(out.String(), "map") {
		return fmt.Errorf("help missing commands")
	}
	if code := r.Run([]string{"no-such-command"}); code != 1 {
		return fmt.Errorf("unknown command exit %d", code)
	}
	if code := r.Run(nil); code != 1 {
		return fmt.Errorf("no-args exit %d", code)
	}
	if code := r.Run([]string{"map", "--help"}); code != 0 {
		return fmt.Errorf("command help exit %d", code)
	}
	args, err := commands.Parse([]string{"--map=ets2", "--dry-run", "--input", "x"})
	if err != nil {
		return err
	}
	if args.Flags["map"] != "ets2" || !args.DryRun || args.Flags["input"] != "x" {
		return fmt.Errorf("flag parse mismatch: %+v", args)
	}
	spec, ok := commands.Find("graph")
	if !ok || spec.Name != "graph" {
		return fmt.Errorf("graph spec missing")
	}
	return nil
}

func genCheckLoader(t *testing.T) error {
	md, err := loader.Load(genFixture(t), "usa", loader.Options{IncludeHidden: true})
	if err != nil {
		return err
	}
	if len(md.Nodes) != 4 || len(md.Roads) != 3 || len(md.Prefabs) != 3 {
		return fmt.Errorf("counts nodes=%d roads=%d prefabs=%d", len(md.Nodes), len(md.Roads), len(md.Prefabs))
	}
	if md.Nodes[1] == nil || md.Nodes[1].UID != 1 {
		return fmt.Errorf("node uid/hex decode failed")
	}
	if md.Cities["city_a"] == nil || md.Cities["city_a"].Name != "Alpha" {
		return fmt.Errorf("city decode failed")
	}
	if len(md.Loaded) == 0 {
		return fmt.Errorf("loaded keys not tracked")
	}
	if _, err := loader.Load(filepath.Join(t.TempDir(), "missing"), "usa", loader.Options{}); err == nil {
		return fmt.Errorf("missing dir must error")
	}
	// Focus filtering keeps the local cluster and drops the far node.
	focus, err := loader.Load(genFixture(t), "usa", loader.Options{IncludeHidden: true, Focus: &mapdata.FocusOptions{Type: "coords", Coords: [2]float64{100, 100}, RadiusMeters: 50}})
	if err != nil {
		return err
	}
	if len(focus.Nodes) >= len(md.Nodes) {
		return fmt.Errorf("focus did not filter nodes: %d", len(focus.Nodes))
	}
	if _, err := json.Marshal(md.Raw); err != nil {
		return err
	}
	return nil
}

func genCheckSerialize(t *testing.T) error {
	dir := t.TempDir()
	features := []map[string]any{
		{"type": "Feature", "properties": map[string]any{"type": "city"}, "geometry": map[string]any{"type": "Point", "coordinates": []float64{1, 2}}},
		{"type": "Feature", "properties": map[string]any{"type": "road"}, "geometry": map[string]any{"type": "LineString", "coordinates": [][]float64{{1, 2}, {3, 4}}}},
	}
	path := filepath.Join(dir, "map.geojson")
	if err := serialize.WriteGeoJSON(path, features); err != nil {
		return err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(b, []byte("{\"type\":\"FeatureCollection\",\"features\":[\n")) {
		return fmt.Errorf("bad geojson prefix: %q", string(b[:30]))
	}
	if !bytes.HasSuffix(b, []byte("\n]}")) {
		return fmt.Errorf("bad geojson suffix")
	}
	var fc map[string]any
	if err := json.Unmarshal(b, &fc); err != nil {
		return fmt.Errorf("geojson parse: %w", err)
	}
	if len(fc["features"].([]any)) != 2 {
		return fmt.Errorf("feature count mismatch")
	}
	arr := filepath.Join(dir, "array.json")
	if err := serialize.WriteArrayFile(arr, []map[string]any{{"a": 1}}); err != nil {
		return err
	}
	ab, _ := os.ReadFile(arr)
	if !bytes.Contains(ab, []byte("  ")) || bytes.HasSuffix(ab, []byte("\n")) {
		return fmt.Errorf("array formatting mismatch")
	}
	graphPath := filepath.Join(dir, "graph.json")
	if err := serialize.WriteGraphFile(graphPath, map[uint64]map[string]any{1: {"forward": []map[string]any{}}}, map[uint64]map[string]any{5: {"facilities": []string{"gas_ico"}}}); err != nil {
		return err
	}
	gb, _ := os.ReadFile(graphPath)
	if !bytes.Contains(gb, []byte("\"graph\"")) || !bytes.Contains(gb, []byte("\"serviceAreas\"")) {
		return fmt.Errorf("graph file shape mismatch")
	}
	return nil
}

func genCheckCommand(t *testing.T, idx int) error {
	specs := commands.All()
	if len(specs) != 12 {
		return fmt.Errorf("want 12 command specs, got %d", len(specs))
	}
	spec := specs[idx]
	if spec.Name == "" || spec.Description == "" || spec.Run == nil {
		return fmt.Errorf("invalid spec %d", idx)
	}
	out := t.TempDir()
	args := commands.Args{Flags: map[string]string{"input": "", "output": out, "map": "usa"}}
	fixture := genFixture(t)
	switch spec.Name {
	case "spritesheet":
		args.Flags["input"] = genResources(t)
	case "ets2-villages":
		args.Flags["input"] = filepath.Join(genResources(t), "villages-in-ets2.csv")
	case "data-subset":
		args.Flags["input"] = fixture
	default:
		args.Flags["input"] = fixture
	}
	dry := args
	dry.DryRun = true
	if err := spec.Run(dry); err != nil {
		return fmt.Errorf("dry-run: %w", err)
	}
	entries, _ := os.ReadDir(out)
	if len(entries) != 0 {
		return fmt.Errorf("dry-run wrote files")
	}
	if err := spec.Run(args); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	expected := map[string]string{
		"map": "ats.geojson", "graph": "usa-graph.json", "spritesheet": "sprites.json",
		"roundabouts": "usa-roundabouts.json", "extra-labels": "extra-labels.geojson",
		"footprints": "ats-footprints.geojson", "contours": "ats-contours.geojson",
		"achievements": "ats-achievements.geojson", "search": "ats-search.geojson",
		"data-subset":   "usa-nodes.json",
		"ets2-villages": "ets2-villages.geojson", "prefab-curves": "usa-prefab-curves.geojson",
	}
	path := filepath.Join(out, expected[spec.Name])
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("expected output %s: %w", expected[spec.Name], err)
	}
	if st.Size() == 0 {
		return fmt.Errorf("empty output %s", expected[spec.Name])
	}
	if spec.Name == "spritesheet" {
		for _, f := range []string{"sprites.png", "sprites@2x.png", "sprites@2x.json"} {
			if _, err := os.Stat(filepath.Join(out, f)); err != nil {
				return fmt.Errorf("missing %s", f)
			}
		}
	}
	return nil
}

func genCheckGraph(t *testing.T) error {
	md := genLoad(t)
	res, err := graph.Build(md)
	if err != nil {
		return err
	}
	if len(res.Graph) != len(md.Nodes) {
		return fmt.Errorf("graph nodes %d != %d", len(res.Graph), len(md.Nodes))
	}
	checked, _ := graph.Check(res)
	if checked != len(res.Graph) {
		return fmt.Errorf("check checked %d", checked)
	}
	for uid, n := range res.Graph {
		if n == nil {
			return fmt.Errorf("nil neighbors for %d", uid)
		}
		for _, e := range append(append([]graph.Neighbor{}, n.Forward...), n.Backward...) {
			if e.NodeUID == 0 {
				return fmt.Errorf("zero neighbor uid")
			}
			if e.Distance < 0 || e.Duration < 0 {
				return fmt.Errorf("negative edge stats")
			}
			if e.Direction != "forward" && e.Direction != "backward" {
				return fmt.Errorf("bad direction %q", e.Direction)
			}
		}
	}
	if len(res.Debug) != len(md.Nodes) {
		return fmt.Errorf("debug features %d != nodes %d", len(res.Debug), len(md.Nodes))
	}
	demo := graph.Demo(md, res)
	if demo["demoGraph"] == nil || demo["demoNodes"] == nil {
		return fmt.Errorf("demo shape missing")
	}
	res2, err := graph.Build(md)
	if err != nil {
		return err
	}
	b1, _ := json.Marshal(graph.Demo(md, res))
	b2, _ := json.Marshal(graph.Demo(md, res2))
	if !bytes.Equal(b1, b2) {
		return fmt.Errorf("graph demo not deterministic")
	}
	return nil
}

func genCheckMapGeoJSON(t *testing.T) error {
	md := genLoad(t)
	features, err := geojson.MapFeatureCollection(md)
	if err != nil {
		return err
	}
	if len(features) < 10 {
		return fmt.Errorf("too few features: %d", len(features))
	}
	types := map[string]int{}
	for _, f := range features {
		if f["type"] != "Feature" {
			return fmt.Errorf("not a feature")
		}
		props := f["properties"].(map[string]any)
		typ, _ := props["type"].(string)
		types[typ]++
		geom := f["geometry"].(map[string]any)
		if geom["type"] == nil || geom["coordinates"] == nil {
			return fmt.Errorf("%s: empty geometry", typ)
		}
	}
	for _, want := range []string{"city", "road", "prefab", "mapArea", "poi", "ferry"} {
		if types[want] == 0 {
			return fmt.Errorf("missing feature type %s (got %v)", want, types)
		}
	}
	dir := t.TempDir()
	if err := serialize.WriteGeoJSON(filepath.Join(dir, "map.geojson"), features); err != nil {
		return err
	}
	b, _ := os.ReadFile(filepath.Join(dir, "map.geojson"))
	var parsed map[string]any
	if err := json.Unmarshal(b, &parsed); err != nil {
		return err
	}
	if len(parsed["features"].([]any)) != len(features) {
		return fmt.Errorf("written feature count mismatch")
	}
	features2, _ := geojson.MapFeatureCollection(md)
	b1, _ := json.Marshal(features)
	b2, _ := json.Marshal(features2)
	if !bytes.Equal(b1, b2) {
		return fmt.Errorf("map output not deterministic")
	}
	return nil
}

func genCheckAchievements(t *testing.T) error {
	md := genLoad(t)
	f := geojson.Achievements(md, md.Achievements)
	if len(f) != len(md.Achievements) {
		return fmt.Errorf("achievements %d != %d", len(f), len(md.Achievements))
	}
	return nil
}
func genCheckPopulatedPlaces(t *testing.T) error {
	md := genLoad(t)
	f := geojson.PopulatedPlaces(md)
	if len(f) != len(md.Cities) {
		return fmt.Errorf("populated places %d != cities %d", len(f), len(md.Cities))
	}
	return nil
}
func genCheckExtraLabels(t *testing.T) error {
	md := genLoad(t)
	if len(geojson.ExtraLabels(md)) != len(md.MileageTargets) {
		return fmt.Errorf("extra labels mismatch")
	}
	return nil
}
func genCheckSearch(t *testing.T) error {
	md := genLoad(t)
	f := geojson.Search(md)
	if len(f) != len(md.Pois)+len(md.Cities) {
		return fmt.Errorf("search features mismatch: %d", len(f))
	}
	return nil
}
func genCheckContours(t *testing.T) error {
	md := genLoad(t)
	f := geojson.Contours(md)
	// The synth mini fixture has only 2 elevation samples (<3), so the IDW grid
	// returns no contours; contours are exercised with a real grid in the derived
	// golden test. Here we only require no panic and valid feature geometry.
	for _, x := range f {
		props := x["properties"].(map[string]any)
		if props["elevation"] == nil {
			return fmt.Errorf("missing elevation property")
		}
		if x["geometry"].(map[string]any)["coordinates"] == nil {
			return fmt.Errorf("empty contour geometry")
		}
	}
	return nil
}
func genCheckPrefabCurves(t *testing.T) error {
	md := genLoad(t)
	if f := geojson.PrefabCurves(md); f == nil || len(f) != 0 {
		return fmt.Errorf("prefab curves must be empty for fixture")
	}
	return nil
}
func genCheckFootprints(t *testing.T) error {
	md := genLoad(t)
	f := geojson.Footprints(md)
	if len(f) != len(md.Models) {
		return fmt.Errorf("footprints %d != models %d", len(f), len(md.Models))
	}
	return nil
}

func genCheckRoundabouts(t *testing.T) error {
	md := genLoad(t)
	res := roundabouts.Analyze(md)
	if len(res.Scores) != len(md.Prefabs) {
		return fmt.Errorf("scores %d != prefabs %d", len(res.Scores), len(md.Prefabs))
	}
	if len(res.Lanes) != len(md.Prefabs) {
		return fmt.Errorf("lanes %d != prefabs %d", len(res.Lanes), len(md.Prefabs))
	}
	for _, s := range res.Scores {
		if s.Score <= 0 {
			return fmt.Errorf("non-positive score for %d", s.PrefabUID)
		}
		if s.Nodes != len(md.Prefabs[s.PrefabUID].NodeUIDs) {
			return fmt.Errorf("node count mismatch")
		}
	}
	res2 := roundabouts.Analyze(md)
	b1, _ := json.Marshal(res.Scores)
	b2, _ := json.Marshal(res2.Scores)
	if !bytes.Equal(b1, b2) {
		return fmt.Errorf("roundabouts not deterministic")
	}
	for _, c := range res.Cycles {
		if len(c) < 3 {
			return fmt.Errorf("short cycle %v", c)
		}
	}
	return nil
}

func genCheckSpritesheet(t *testing.T) error {
	icons, err := spritesheet.LoadDir(genResources(t))
	if err != nil {
		return err
	}
	pre, err := spritesheet.Preprocess(icons)
	if err != nil {
		return err
	}
	if len(pre) == 0 || len(pre) > len(icons) {
		return fmt.Errorf("preprocess count %d/%d", len(pre), len(icons))
	}
	res, err := spritesheet.Pack(icons, 512)
	if err != nil {
		return err
	}
	if res.Width <= 0 || res.Height <= 0 || len(res.Sprites) != len(pre) {
		return fmt.Errorf("bad pack result")
	}
	if res.Width2x != res.Width*2 || res.Height2x != res.Height*2 || res.Atlas2x == nil {
		return fmt.Errorf("@2x atlas must be 2x dimensions")
	}
	for _, s := range res.Sprites {
		if s.X < 0 || s.Y < 0 || s.X+s.W > res.Width || s.Y+s.H > res.Height {
			return fmt.Errorf("sprite out of atlas: %+v", s)
		}
	}
	dir := t.TempDir()
	if err := spritesheet.Write(dir, res); err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(dir, "sprites.png"))
	if err != nil {
		return err
	}
	if img, err := png.Decode(bytes.NewReader(b)); err != nil {
		return fmt.Errorf("atlas png: %w", err)
	} else if img.Bounds().Dx() != res.Width || img.Bounds().Dy() != res.Height {
		return fmt.Errorf("atlas png dimensions mismatch")
	}
	b2x, err := os.ReadFile(filepath.Join(dir, "sprites@2x.png"))
	if err != nil {
		return err
	}
	if img, err := png.Decode(bytes.NewReader(b2x)); err != nil {
		return fmt.Errorf("@2x png: %w", err)
	} else if img.Bounds().Dx() != res.Width2x || img.Bounds().Dy() != res.Height2x {
		return fmt.Errorf("@2x png dimensions mismatch")
	}
	res2, _ := spritesheet.Pack(icons, 512)
	b1, _ := json.Marshal(res.Sprites)
	b2, _ := json.Marshal(res2.Sprites)
	if !bytes.Equal(b1, b2) {
		return fmt.Errorf("spritesheet not deterministic")
	}
	return nil
}

func genCheckSharedMath(t *testing.T) error {
	llv := proj.FromAtsCoordsToWgs84(110, 110)
	lon, lat := llv[0], llv[1]
	back := proj.FromWgs84ToAtsCoords(lon, lat)
	if dx, dy := back[0]-110, back[1]-110; dx > 1e-6 || dx < -1e-6 || dy > 1e-6 || dy < -1e-6 {
		return fmt.Errorf("projection roundtrip drift: %v", back)
	}
	if got := jsonx.UIDToHex(255); got != "ff" {
		return fmt.Errorf("uid hex %q", got)
	}
	if got := jsonx.ToFixed(1.005, 2); got != "1.00" && got != "1.01" {
		return fmt.Errorf("toFixed %q", got)
	}
	if got := jsonx.NumberToString(1e21); got != "1e+21" {
		return fmt.Errorf("number string %q", got)
	}
	if _, err := jsonx.UIDFromHex("FF"); err == nil {
		return fmt.Errorf("uppercase uid hex must error")
	}
	return nil
}

func genCheckDeterminism(t *testing.T) error {
	md := genLoad(t)
	build := func() []byte {
		res, err := graph.Build(md)
		if err != nil {
			t.Fatal(err)
		}
		f, err := geojson.MapFeatureCollection(md)
		if err != nil {
			t.Fatal(err)
		}
		b1, _ := json.Marshal(res.Graph)
		b2, _ := json.Marshal(f)
		return append(b1, b2...)
	}
	a, b := build(), build()
	if !bytes.Equal(a, b) {
		return fmt.Errorf("non-deterministic generator output")
	}
	if _, err := loader.Load(filepath.Join(t.TempDir(), "nope"), "usa", loader.Options{}); err == nil {
		return fmt.Errorf("failure path must error")
	}
	return nil
}

func genCheckPerformance(t *testing.T) error {
	md := genLoad(t)
	start := time.Now()
	for i := 0; i < 30; i++ {
		res, err := graph.Build(md)
		if err != nil {
			return err
		}
		_ = res
		if _, err := geojson.MapFeatureCollection(md); err != nil {
			return err
		}
	}
	elapsed := time.Since(start)
	if elapsed > 5*time.Second {
		return fmt.Errorf("fixture build too slow: %s", elapsed)
	}
	return nil
}

var _ = io.Discard
var _ = sort.Strings
var _ = strings.TrimSpace
