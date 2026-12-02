package gen_test

// P4-W4c: sealed GG golden assertions (golden v1.2 refreshed into
// assets/golden). Every expected value is read from the sealed data; the
// testutil registry + MANIFEST checks guarantee sha256/size integrity.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/tests/testutil"
)

func loadJSON[T any](t *testing.T, rel string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(testutil.LoadGenGolden(t, rel), &v); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return v
}

type ggGraphEntry struct {
	UID string `json:"uid"`
}
type ggNeighbor struct {
	NodeUID   string  `json:"nodeUid"`
	Distance  float64 `json:"distance"`
	Duration  float64 `json:"duration"`
	Direction string  `json:"direction"`
	DlcGuard  int     `json:"dlcGuard"`
}
type ggNeighbors struct {
	Forward  []ggNeighbor `json:"forward"`
	Backward []ggNeighbor `json:"backward"`
}

type ggGraphDoc struct {
	Graph        [][]json.RawMessage `json:"graph"`
	ServiceAreas [][]json.RawMessage `json:"serviceAreas"`
}

func TestGenGoldenGG01GraphSealed(t *testing.T) {
	raw := testutil.LoadGenGolden(t, "GG-01-graph/usa-graph.json")
	var doc ggGraphDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("graph json: %v", err)
	}
	if len(doc.Graph) == 0 {
		t.Fatalf("graph empty")
	}
	for _, entry := range doc.Graph {
		if len(entry) != 2 {
			t.Fatalf("graph entry shape: %d", len(entry))
		}
		var uid string
		if err := json.Unmarshal(entry[0], &uid); err != nil || uid == "" {
			t.Fatalf("uid: %v %q", err, uid)
		}
		var n ggNeighbors
		if err := json.Unmarshal(entry[1], &n); err != nil {
			t.Fatalf("neighbors %s: %v", uid, err)
		}
		for _, e := range append(append([]ggNeighbor{}, n.Forward...), n.Backward...) {
			if e.NodeUID == "" {
				t.Fatalf("neighbor uid empty (%s)", uid)
			}
			if e.Direction != "forward" && e.Direction != "backward" {
				t.Fatalf("direction=%q", e.Direction)
			}
			if e.Distance < 0 || e.Duration < 0 {
				t.Fatalf("negative stats")
			}
			// golden writer rounds distance to 2 decimals.
			if e.Distance != float64(int64(e.Distance*100+0.5))/100 && e.Distance != float64(int64(e.Distance*100))/100 {
				t.Fatalf("distance not 2-decimal rounded: %v", e.Distance)
			}
		}
	}
	// determinism cross-check: GG-10 records the sha of this exact graph.
	vectors := loadJSON[map[string]any](t, "GG-10-determinism/vectors.json")
	checks := vectors["checks"].(map[string]any)
	sum := sha256.Sum256(raw)
	if got := hex.EncodeToString(sum[:]); got != checks["graphSha256"] {
		t.Fatalf("graph sha=%s, GG-10 says %v", got, checks["graphSha256"])
	}
	if checks["graphSameInputShaEqual"] != true {
		t.Fatalf("GG-10 determinism flag false")
	}
	// debug + demo companions are sealed and deterministic JSON.
	debug := testutil.LoadGenGolden(t, "GG-01-graph/graph-debug.geojson")
	var dbg map[string]any
	if err := json.Unmarshal(debug, &dbg); err != nil || dbg["type"] != "FeatureCollection" {
		t.Fatalf("debug geojson: %v", err)
	}
	demo := loadJSON[map[string]any](t, "GG-01-graph/usa-graph-demo.json")
	if _, ok := demo["demoGraph"]; !ok {
		t.Fatalf("demo graph missing")
	}
}

func TestGenGoldenGG02MapSealed(t *testing.T) {
	b := testutil.LoadGenGolden(t, "GG-02-geojson/usa-map.geojson")
	// P1 writeGeojsonFile format: first line "{" then type/features.
	if !bytes.HasPrefix(b, []byte("{\n\"type\": \"FeatureCollection\",\n\"features\":[")) {
		t.Fatalf("unexpected GeoJSON writer prefix: %q", string(b[:64]))
	}
	var fc struct {
		Type     string
		Features []struct {
			Type       string         `json:"type"`
			Properties map[string]any `json:"properties"`
			Geometry   map[string]any `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(b, &fc); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if fc.Type != "FeatureCollection" || len(fc.Features) != 8 {
		t.Fatalf("features=%d", len(fc.Features))
	}
	types := map[string]int{}
	for _, f := range fc.Features {
		if f.Type != "Feature" || f.Geometry == nil || f.Properties == nil {
			t.Fatalf("bad feature: %+v", f)
		}
		types[f.Properties["type"].(string)]++
	}
	want := map[string]int{"debug": 4, "road": 2, "country": 1, "poi": 1}
	if !reflect.DeepEqual(types, want) {
		t.Fatalf("types=%v want=%v", types, want)
	}
	// GG-10 records the same map feature count.
	v := loadJSON[map[string]any](t, "GG-10-determinism/vectors.json")
	if int(v["checks"].(map[string]any)["mapFeatureCount"].(float64)) != len(fc.Features) {
		t.Fatalf("GG-10 mapFeatureCount mismatch")
	}
}

func TestGenGoldenGG04RoundaboutsSealed(t *testing.T) {
	var r struct {
		PrefabTokens []string `json:"prefabTokens"`
		Descs        []any    `json:"descs"`
	}
	if err := json.Unmarshal(testutil.LoadGenGolden(t, "GG-04-roundabouts/usa-roundabouts.json"), &r); err != nil {
		t.Fatalf("%v", err)
	}
	if r.PrefabTokens == nil || len(r.PrefabTokens) != 0 {
		t.Fatalf("prefabTokens=%v", r.PrefabTokens)
	}
	if r.Descs == nil || len(r.Descs) != 0 {
		t.Fatalf("descs=%v", r.Descs)
	}
}

func TestGenGoldenGG07CLISealed(t *testing.T) {
	var c struct {
		Schema         string   `json:"schema"`
		Normalizations []string `json:"normalizations"`
		Commands       []struct {
			Command  string   `json:"command"`
			Args     []string `json:"args"`
			ExitCode int      `json:"exitCode"`
			Stdout   string   `json:"stdout"`
			Stderr   string   `json:"stderr"`
		} `json:"commands"`
		UnknownCommand map[string]any `json:"unknownCommand"`
	}
	if err := json.Unmarshal(testutil.LoadGenGolden(t, "GG-07-cli/cli-contract.json"), &c); err != nil {
		t.Fatalf("%v", err)
	}
	if c.Schema != "golden/gg-cli/v1" || len(c.Normalizations) == 0 {
		t.Fatalf("schema=%q", c.Schema)
	}
	want := []string{"map", "graph", "spritesheet", "roundabouts", "extra-labels", "footprints", "contours", "achievements", "search", "data-subset", "ets2-villages", "prefab-curves"}
	got := []string{}
	for _, x := range c.Commands {
		got = append(got, x.Command)
		if x.ExitCode != 0 {
			t.Fatalf("%s help exit=%d", x.Command, x.ExitCode)
		}
		if !strings.Contains(x.Stdout, x.Command) {
			t.Fatalf("%s help stdout lacks command name", x.Command)
		}
		if strings.Contains(x.Stdout, "\x1b[") {
			t.Fatalf("%s stdout has ANSI", x.Command)
		}
		if strings.Contains(x.Stdout, "/Users/") {
			t.Fatalf("%s stdout has absolute path", x.Command)
		}
	}
	sort.Strings(got)
	sortedWant := append([]string{}, want...)
	sort.Strings(sortedWant)
	if !reflect.DeepEqual(got, sortedWant) {
		t.Fatalf("commands=%v", got)
	}
	if _, ok := c.UnknownCommand["exitCode"]; !ok {
		t.Fatalf("unknownCommand exitCode missing")
	}
}

func TestGenGoldenGG0809ConvertersSealed(t *testing.T) {
	var status struct {
		Schema        string              `json:"schema"`
		Sealed        string              `json:"sealed"`
		NotApplicable []map[string]string `json:"notApplicable"`
	}
	if err := json.Unmarshal(testutil.LoadGenGolden(t, "GG-08-commands/command-status.json"), &status); err != nil {
		t.Fatalf("%v", err)
	}
	if status.Schema != "golden/gg-commands/v1" || len(status.NotApplicable) != 4 {
		t.Fatalf("status=%+v", status)
	}
	counts := map[string]int{"footprints.geojson": 1, "contours.geojson": 5, "prefab-curves.geojson": 0, "achievements.geojson": 0}
	for file, want := range counts {
		g8 := testutil.LoadGenGolden(t, "GG-08-commands/"+file)
		g9 := testutil.LoadGenGolden(t, "GG-09-conversions/"+file)
		if !bytes.Equal(g8, g9) {
			t.Fatalf("%s: GG-08 and GG-09 differ", file)
		}
		var fc struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.Unmarshal(g8, &fc); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if len(fc.Features) != want {
			t.Fatalf("%s features=%d want=%d", file, len(fc.Features), want)
		}
	}
}

func TestGenGoldenGG10DeterminismSealed(t *testing.T) {
	var v struct {
		Schema  string             `json:"schema"`
		Checks  map[string]any     `json:"checks"`
		Timings map[string]float64 `json:"timingsMs"`
		Note    string             `json:"note"`
	}
	if err := json.Unmarshal(testutil.LoadGenGolden(t, "GG-10-determinism/vectors.json"), &v); err != nil {
		t.Fatalf("%v", err)
	}
	if v.Schema != "golden/gg-determinism/v1" {
		t.Fatalf("schema=%q", v.Schema)
	}
	checks := v.Checks
	if checks["graphSameInputShaEqual"] != true || checks["mapSameInputStable"] != true {
		t.Fatalf("checks=%v", checks)
	}
	if checks["mapFeatureCount"].(float64) != 8 {
		t.Fatalf("mapFeatureCount=%v", checks["mapFeatureCount"])
	}
	if len(v.Timings) != 2 {
		t.Fatalf("timings=%v", v.Timings)
	}
	if !strings.Contains(v.Note, "informational") {
		t.Fatalf("note=%q", v.Note)
	}
}

func TestGenGoldenGGRegistrySealedStatus(t *testing.T) {
	sealed := []string{"GG-01", "GG-02", "GG-04", "GG-07", "GG-08", "GG-09", "GG-10"}
	for _, id := range sealed {
		ref, ok := testutil.GenGoldenByID(id)
		if !ok {
			t.Fatalf("%s missing", id)
		}
		if ref.Status != "sealed" {
			t.Fatalf("%s status=%q", id, ref.Status)
		}
		if len(ref.Files) == 0 {
			t.Fatalf("%s no files", id)
		}
	}
	for _, id := range []string{"GG-03", "GG-05", "GG-06"} {
		ref, _ := testutil.GenGoldenByID(id)
		if ref.Status != "sealed-reuse" {
			t.Fatalf("%s status=%q", id, ref.Status)
		}
	}
}
