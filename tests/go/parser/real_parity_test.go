package parser

// P5-GAP4a real-data parity vs P1 baseline (env-gated).
// CODRIVER_ATS_DIR points at the ATS install; CODRIVER_P1_PARSER_DIR defaults to
// the legacy parser output under Application Support.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/tests/testutil/parsertest"
)

func readP1Counts(t *testing.T, dir string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, key := range []string{"nodes", "models", "cities", "companies", "prefabs", "ferries", "pois", "roads", "mapAreas", "countries", "signs", "elevation", "cutscenes", "triggers"} {
		data, err := os.ReadFile(filepath.Join(dir, "usa-"+key+".json"))
		if err != nil {
			continue
		}
		var list []any
		if err := json.Unmarshal(data, &list); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		out[key] = len(list)
	}
	return out
}

func withinPct(got, want int, pct float64) bool {
	if want == 0 {
		return got == 0
	}
	return math.Abs(float64(got-want))/float64(want) <= pct
}

func TestParserRealParity(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	p1dir := os.Getenv("CODRIVER_P1_PARSER_DIR")
	if p1dir == "" {
		home, _ := os.UserHomeDir()
		p1dir = filepath.Join(home, "Library", "Application Support", "ATS Co-Driver", "map", "parser")
	}
	if _, err := os.Stat(p1dir); err != nil {
		t.Skipf("P1 baseline not found: %v", err)
	}
	want := readP1Counts(t, p1dir)
	res, err := parsertest.RunRealChain(t, dir)
	if err != nil {
		t.Fatalf("real chain: %v", err)
	}
	t.Logf("got=%v want=%v sectors=%d logs=%d", res.Counts, want, res.SectorFiles, len(res.Logs))
	for i, l := range res.Logs {
		if i >= 20 {
			break
		}
		t.Logf("log[%d] %s", i, l)
	}
	for _, key := range []string{"nodes", "models", "cities", "companies", "prefabs", "pois", "roads", "mapAreas", "countries", "signs", "elevation", "cutscenes", "triggers"} {
		if !withinPct(res.Counts[key], want[key], 0.005) {
			t.Errorf("%s parity: got %d want %d (>0.5%%)", key, res.Counts[key], want[key])
		}
	}
	// Known gaps tracked by GAP4a report (prefabs depend on def PPD GAP4b,
	// pois depend on prefab/icon assembly, ferries baseline is empty).
	for _, key := range []string{"prefabs", "pois", "ferries", "roads", "mapAreas", "countries"} {
		if want[key] != 0 && !withinPct(res.Counts[key], want[key], 0.005) {
			t.Logf("known/remaining parity gap %s: got %d want %d", key, res.Counts[key], want[key])
		}
	}
}
