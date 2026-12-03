package parser

// P5-GAP4a real-data parity vs P1 baseline (env-gated).
// CODRIVER_ATS_DIR points at the ATS install; CODRIVER_P1_PARSER_DIR defaults to
// the legacy parser output under Application Support.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ats-co-driver/tests/testutil/parsertest"
)

func readP1Counts(t *testing.T, dir string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, key := range []string{"nodes", "models", "cities", "companies", "prefabs", "ferries", "pois", "roads", "mapAreas", "countries", "signs", "elevation", "cutscenes", "triggers", "prefabDescriptions", "signDescriptions", "modelDescriptions", "companyDefs", "roadLooks", "cargoes", "achievements", "routes", "mileageTargets"} {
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
	t.Logf("got=%v want=%v sectors=%d l10n=%d", res.Counts, want, res.SectorFiles, res.L10n)
	for i, l := range res.Logs {
		if i >= 20 {
			break
		}
		t.Logf("log[%d] %s", i, l)
	}
	for _, key := range []string{"nodes", "models", "cities", "companies", "prefabs", "pois", "roads", "mapAreas", "countries", "signs", "elevation", "cutscenes", "triggers", "prefabDescriptions", "signDescriptions", "modelDescriptions", "companyDefs", "roadLooks", "cargoes", "achievements", "routes", "mileageTargets"} {
		if !withinPct(res.Counts[key], want[key], 0.005) {
			t.Errorf("%s parity: got %d want %d (>0.5%%)", key, res.Counts[key], want[key])
		}
	}
	// Semantic string parity for localized DefData/MapData files.
	for _, key := range []string{"countries", "cargoes", "cities", "companyDefs"} {
		p1 := readTokenMap(t, filepath.Join(p1dir, "usa-"+key+".json"))
		ours := readTokenMap(t, filepath.Join(res.OutDir, "usa-"+key+".json"))
		diff := 0
		for tok, pv := range p1 {
			ov, ok := ours[tok]
			if !ok {
				diff++
				continue
			}
			// String parity: name/nameLocalized (structural areas diff recorded separately).
			for _, field := range []string{"name", "nameLocalized"} {
				if !reflect.DeepEqual(pv[field], ov[field]) {
					diff++
					if diff <= 3 {
						t.Logf("%s token %s field %s P1=%v Go=%v", key, tok, field, pv[field], ov[field])
					}
				}
			}
		}
		if diff > 0 || len(p1) != len(ours) {
			t.Errorf("%s semantic diff: %d/%d (ours %d)", key, diff, len(p1), len(ours))
		}
	}
	// All-mode signDescriptions must be byte-identical with live P1 baseline.
	mineSign, err := os.ReadFile(filepath.Join(res.OutDir, "usa-signDescriptions.json"))
	if err != nil {
		t.Fatal(err)
	}
	wantSign, err := os.ReadFile(filepath.Join(p1dir, "usa-signDescriptions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(mineSign) != len(wantSign) || string(mineSign) != string(wantSign) {
		t.Fatalf("signDescriptions bytes %d vs %d (first diff %d)", len(mineSign), len(wantSign), firstDiff(mineSign, wantSign))
	}
	// Known gaps tracked by GAP4a report (prefabs depend on def PPD GAP4b,
	// pois depend on prefab/icon assembly, ferries baseline is empty).
	for _, key := range []string{"prefabs", "pois", "ferries", "roads", "mapAreas", "countries"} {
		if want[key] != 0 && !withinPct(res.Counts[key], want[key], 0.005) {
			t.Logf("known/remaining parity gap %s: got %d want %d", key, res.Counts[key], want[key])
		}
	}
}

func readTokenMap(t *testing.T, path string) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var list []map[string]any
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	out := map[string]map[string]any{}
	for _, e := range list {
		if tok, ok := e["token"].(string); ok {
			out[tok] = e
		}
	}
	return out
}
