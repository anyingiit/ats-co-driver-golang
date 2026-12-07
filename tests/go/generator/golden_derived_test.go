package gen_test

// P4-W4b derived golden assertions: every expected value here is computed from
// the sealed mini-map fixture + documented generator contracts (projection,
// duration formula, shelf packing, serialization skeleton), not hand-copied
// from an unrelated golden file.

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ats-co-driver/internal/generator/commands"
	"ats-co-driver/internal/generator/geojson"
	"ats-co-driver/internal/generator/graph"
	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/generator/serialize"
	"ats-co-driver/internal/generator/spritesheet"
	"ats-co-driver/internal/libs/proj"
	"ats-co-driver/internal/mapdata"
	"ats-co-driver/tests/testutil"
)

func loadFixture(t *testing.T) *loader.Data {
	t.Helper()
	d, err := loader.Load(filepath.Join(testutil.RepoRoot(t), "assets", "golden", "fixtures", "mini-map", "parser"), "usa", loader.Options{Keys: []string{"mapAreas", "signs", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs", "cargoes"}, IncludeHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDerivedGoldenLoader(t *testing.T) {
	d := loadFixture(t)
	if got := len(d.Nodes); got != 4 {
		t.Fatalf("nodes=%d", got)
	}
	if d.Nodes[1] == nil || d.Nodes[1].X != 110 || d.Nodes[1].Y != 110 {
		t.Fatalf("node1=%+v", d.Nodes[1])
	}
	if d.Nodes[2] != nil {
		t.Fatalf("node2 must be trimmed by mapdata reference pruning")
	}
	if len(d.Roads) != 3 || len(d.Prefabs) != 3 || len(d.Cities) != 2 || len(d.Ferries) != 1 {
		t.Fatalf("counts roads=%d prefabs=%d cities=%d ferries=%d", len(d.Roads), len(d.Prefabs), len(d.Cities), len(d.Ferries))
	}
	if len(d.MapAreas) != 2 || len(d.Models) != 2 || len(d.Achievements) != 1 || len(d.MileageTargets) != 2 {
		t.Fatalf("extras mapAreas=%d models=%d achievements=%d mileage=%d", len(d.MapAreas), len(d.Models), len(d.Achievements), len(d.MileageTargets))
	}
	if d.Cities["city_a"].Name != "Alpha" {
		t.Fatalf("city name=%q", d.Cities["city_a"].Name)
	}
	if got := d.CompanyDefs; len(got) != 3 {
		t.Fatalf("companyDefs=%d", len(got))
	}
	if len(d.Loaded) == 0 {
		t.Fatalf("Loaded empty")
	}
}

func TestDerivedGoldenMap(t *testing.T) {
	d := loadFixture(t)
	features, err := geojson.MapFeatureCollection(d)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, f := range features {
		p := f["properties"].(map[string]any)
		counts[p["type"].(string)]++
	}
	// Roads are chained into continuous polylines, so the fixture's three road
	// edges collapse to ONE feature: edge 10 connects two distinct nodes, while
	// the other two are self-loops (start == end) whose geometry degenerates to a
	// single point and is dropped.
	want := map[string]int{"city": 2, "road": 1, "prefab": 3, "mapArea": 2, "poi": 14, "ferry": 1}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("feature counts=%v want=%v", counts, want)
	}
	// City Alpha is exactly proj.FromAtsCoordsToWgs84(100,100).
	expected := proj.FromAtsCoordsToWgs84(100, 100)
	for _, f := range features {
		p := f["properties"].(map[string]any)
		if p["type"] != "city" || p["name"] != "Alpha" {
			continue
		}
		coords := f["geometry"].(map[string]any)["coordinates"].([]float64)
		if math.Abs(coords[0]-expected[0]) > 1e-9 || math.Abs(coords[1]-expected[1]) > 1e-9 {
			t.Fatalf("city coords=%v want=%v", coords, expected)
		}
	}
}

func TestDerivedGoldenGraph(t *testing.T) {
	d := loadFixture(t)
	res, err := graph.Build(d)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Graph) != 4 {
		t.Fatalf("graph nodes=%d", len(res.Graph))
	}
	sa := res.ServiceAreas[1]
	if sa == nil {
		t.Fatalf("serviceAreas[1] missing: %v", res.ServiceAreas)
	}
	if !reflect.DeepEqual(sa.Facilities, []string{"parking_ico"}) || sa.ItemUID != 0x40 || sa.ItemType != 2 || sa.Description != "service area: parking" {
		t.Fatalf("serviceArea=%+v", *sa)
	}
	var ferry *graph.Neighbor
	for i := range res.Graph[1].Forward {
		if res.Graph[1].Forward[i].IsFerry {
			ferry = &res.Graph[1].Forward[i]
		}
	}
	if ferry == nil {
		t.Fatalf("ferry edge missing: %+v", res.Graph[1].Forward)
	}
	wantDist := math.Hypot(120-110, 120-110)
	wantDur := wantDist / (30 * 0.44704)
	if math.Abs(ferry.Distance-wantDist) > 1e-9 || math.Abs(ferry.Duration-wantDur) > 1e-9 || ferry.NodeUID != 5 || ferry.Direction != "forward" {
		t.Fatalf("ferry=%+v want dist=%v dur=%v", *ferry, wantDist, wantDur)
	}
	if res.Warnings.InconsistentRoadLinks != 8 {
		t.Fatalf("warnings=%+v", res.Warnings)
	}
	b1, _ := json.Marshal(graph.Demo(d, res))
	if !bytes.Contains(b1, []byte("demoGraph")) {
		t.Fatalf("demo shape")
	}
}

func TestDerivedGoldenSerialize(t *testing.T) {
	dir := t.TempDir()
	features := []map[string]any{{"type": "Feature", "properties": map[string]any{"type": "city"}, "geometry": map[string]any{"type": "Point", "coordinates": []float64{1, 2}}}}
	path := filepath.Join(dir, "map.geojson")
	if err := serialize.WriteGeoJSON(path, features); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	want := "{\"type\":\"FeatureCollection\",\"features\":[\n" + "{\"geometry\":{\"coordinates\":[1,2],\"type\":\"Point\"},\"properties\":{\"type\":\"city\"},\"type\":\"Feature\"}" + "\n]}"
	if string(b) != want {
		t.Fatalf("geojson bytes:\n got %q\nwant %q", b, want)
	}
	arr := filepath.Join(dir, "a.json")
	if err := serialize.WriteArrayFile(arr, map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	ab, _ := os.ReadFile(arr)
	if string(ab) != "{\n  \"a\": 1\n}" {
		t.Fatalf("array bytes=%q", ab)
	}
	gpath := filepath.Join(dir, "g.json")
	if err := serialize.WriteGraphFile(gpath, map[uint64]map[string]any{1: {"forward": []map[string]any{{"distance": 1.234, "duration": 0.1, "nodeUid": "5", "direction": "forward", "dlcGuard": 0}}}}, nil); err != nil {
		t.Fatal(err)
	}
	gb, _ := os.ReadFile(gpath)
	if !bytes.Contains(gb, []byte("\"distance\": 1.23")) {
		t.Fatalf("graph distance not rounded: %s", gb)
	}
}

func TestDerivedGoldenSpritesheet(t *testing.T) {
	icons, err := spritesheet.LoadDir(filepath.Join(testutil.RepoRoot(t), "assets", "generator-resources"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := spritesheet.Pack(icons, 512)
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{"dot.png", "dotdot.png", "railcrossing.png", "roadwork.png", "stopsign.png", "trafficlight.png", "triangle.png"}
	got := []string{}
	for _, s := range res.Sprites {
		got = append(got, s.Name)
	}
	if !reflect.DeepEqual(got, wantNames) {
		t.Fatalf("sprites=%v want=%v", got, wantNames)
	}
	wantPos := [][2]int{{0, 0}, {20, 0}, {40, 0}, {104, 0}, {168, 0}, {232, 0}, {280, 0}}
	for i, s := range res.Sprites {
		if s.X != wantPos[i][0] || s.Y != wantPos[i][1] {
			t.Fatalf("sprite %s pos=(%d,%d) want=%v", s.Name, s.X, s.Y, wantPos[i])
		}
	}
	if res.Width != 344 || res.Height != 64 || res.Width2x != 688 || res.Height2x != 128 {
		t.Fatalf("atlas=%dx%d @2x=%dx%d", res.Width, res.Height, res.Width2x, res.Height2x)
	}
	dir := t.TempDir()
	if err := spritesheet.Write(dir, res); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"sprites.json", "sprites.png", "sprites@2x.png"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
}

func TestDerivedGoldenPrefabCurves(t *testing.T) {
	sid := 7
	rule := "stop"
	d := &loader.Data{MappedData: &mapdata.MappedData{PrefabDescriptions: map[string]*mapdata.PrefabDescription{
		"prefabdesc_a": {Token: "prefabdesc_a", NavCurves: []mapdata.NavCurve{
			{StartX: 10, StartY: 20, EndX: 30, EndY: 40, StartRot: 1, EndRot: 2, SemaphoreID: &sid, TrafficRule: &rule},
			{StartX: 50, StartY: 60, EndX: 70, EndY: 80},
		}},
	}}}
	features := geojson.PrefabCurves(d)
	if len(features) != 2 {
		t.Fatalf("curves=%d", len(features))
	}
	props := features[0]["properties"].(map[string]any)
	if props["token"] != "prefabdesc_a" || props["curveIndex"] != 0 || props["semaphoreId"] != 7 || props["trafficRule"] != "stop" {
		t.Fatalf("props=%v", props)
	}
	coords := features[0]["geometry"].(map[string]any)["coordinates"].([][]float64)
	want := proj.FromAtsCoordsToWgs84(10, 20)
	if math.Abs(coords[0][0]-want[0]) > 1e-9 || math.Abs(coords[0][1]-want[1]) > 1e-9 {
		t.Fatalf("curve start=%v want=%v", coords[0], want)
	}
	if len(features[1]["properties"].(map[string]any)) != 5 {
		t.Fatalf("optional props must be absent: %v", features[1]["properties"])
	}
}

func TestDerivedGoldenContours(t *testing.T) {
	pts := [][3]float64{}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			pts = append(pts, [3]float64{float64(x) * 100, float64(y) * 100, float64(x + y)})
		}
	}
	d := &loader.Data{MappedData: &mapdata.MappedData{Elevation: pts}}
	f := geojson.Contours(d)
	if len(f) == 0 {
		t.Fatalf("expected contour lines")
	}
	for _, x := range f {
		props := x["properties"].(map[string]any)
		level := props["elevation"].(float64)
		if level <= 0 || level >= 4 {
			t.Fatalf("level=%v", level)
		}
		coords := x["geometry"].(map[string]any)["coordinates"].([][]float64)
		if len(coords) != 2 {
			t.Fatalf("segment coords=%d", len(coords))
		}
	}
	if len(geojson.Contours(d)) != len(f) {
		t.Fatalf("contours not deterministic")
	}
}

func TestDerivedGoldenEts2Villages(t *testing.T) {
	text := "name;countryCode;xCoord;yCoord;zCoord;notes\nGostivar;MK;41910;-30;48410;x\nLučko;HR;19690;-20;28030;y\n"
	features, err := geojson.Ets2Villages(csv.NewReader(strings.NewReader(text)))
	if err != nil {
		t.Fatal(err)
	}
	if len(features) != 2 {
		t.Fatalf("villages=%d", len(features))
	}
	props := features[0]["properties"].(map[string]any)
	if props["name"] != "Gostivar" || props["country"] != "MK" {
		t.Fatalf("props=%v", props)
	}
	if _, err := geojson.Ets2Villages(csv.NewReader(strings.NewReader("h;h;h;h;h\nn;c;bad;-1;-1;x\n"))); err == nil {
		t.Fatalf("invalid x must error")
	}
}

func TestDerivedGoldenCommandErrors(t *testing.T) {
	for _, name := range cliNames(t) {
		spec, _ := commands.Find(name)
		if err := spec.Run(commands.Args{Flags: map[string]string{}, DryRun: true}); err == nil {
			t.Fatalf("%s: missing input must error", name)
		}
	}
	args, err := commands.Parse([]string{"--input", "x", "--force", "pos1", "--output=o"})
	if err != nil {
		t.Fatal(err)
	}
	if args.Input() != "x" || !args.Force || len(args.Positional) != 1 || args.OutDir() != "o" {
		t.Fatalf("parse=%+v", args)
	}
}
func cliNames(t *testing.T) []string {
	t.Helper()
	names := []string{}
	for _, s := range commands.All() {
		names = append(names, s.Name)
	}
	return names
}
