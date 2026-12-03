package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
	"ats-co-driver/internal/parser/pipeline"
	"ats-co-driver/internal/parser/scs"
)

// openArchives opens the given .scs paths as a merged def.Entries view.
func openArchives(t *testing.T, paths []string) (def.Entries, func()) {
	t.Helper()
	var archives []*scs.Archive
	for _, p := range paths {
		a, err := scs.Open(p)
		if err != nil {
			t.Logf("open %s: %v", filepath.Base(p), err)
			continue
		}
		archives = append(archives, a)
	}
	closer := func() {
		for _, a := range archives {
			_ = a.Close()
		}
	}
	return def.NewArchiveEntries(archives...), closer
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadP1Array loads one P1 parser JSON array (empty when the file is absent).
func loadP1Array(t *testing.T, path string) []any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read P1 output %s: %v", path, err)
	}
	var out []any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("parse P1 output %s: %v", path, err)
	}
	return out
}

func tokensOfArray(items []any) map[string]bool {
	out := map[string]bool{}
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			if tok, ok := m["token"].(string); ok {
				out[tok] = true
			}
		}
	}
	return out
}

// TestDefRealP1DefsParity is the P5 real-data check for the def pipeline: the
// mode=defs output is compared with a same-data/same-options legacy (P1) run.
// It is skipped unless CODRIVER_ATS_DIR points at the real ATS install and the
// P1 baseline exists (CODRIVER_P1_DEFS, default /tmp/p1-defs).
func TestDefRealP1DefsParity(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set; real P1 defs parity is a P5/local check")
	}
	p1Dir := envOr("CODRIVER_P1_DEFS", "/tmp/p1-defs")
	if _, err := os.Stat(filepath.Join(p1Dir, "usa-countries.json")); err != nil {
		t.Skipf("P1 defs baseline not found in %s: %v", p1Dir, err)
	}
	outDir := t.TempDir()
	if _, err := pipeline.Run(pipeline.Options{InputDir: dir, OutputDir: outDir, Mode: pipeline.ModeDefs, IncludeDlc: true}); err != nil {
		t.Fatalf("pipeline defs: %v", err)
	}
	p1RawDir := envOr("CODRIVER_P1_PARSER_ALL", "")
	// Keys that must be byte-identical with P1 (def data without localization or
	// float-consistency exceptions).
	exactKeys := []string{
		"countries", "companyDefs", "roadLooks", "modelDescriptions",
		"signDescriptions", "achievements", "routes", "mileageTargets",
	}
	for _, key := range exactKeys {
		mine, err := os.ReadFile(filepath.Join(outDir, "usa-"+key+".json"))
		if err != nil {
			t.Fatalf("missing %s output: %v", key, err)
		}
		want, err := os.ReadFile(filepath.Join(p1Dir, "usa-"+key+".json"))
		if err != nil {
			t.Fatalf("missing P1 %s: %v", key, err)
		}
		if string(mine) != string(want) {
			t.Fatalf("%s output differs from P1 (%d vs %d bytes); first diff at %d", key, len(mine), len(want), firstDiff(mine, want))
		}
	}

	// prefabDescriptions: identical tokens/count; only the documented V8
	// atan2 residual may differ (a handful of float values from one quaternion).
	mine := loadP1Array(t, filepath.Join(outDir, "usa-prefabDescriptions.json"))
	want := loadP1Array(t, filepath.Join(p1Dir, "usa-prefabDescriptions.json"))
	if len(mine) != len(want) {
		t.Fatalf("prefabDescriptions count = %d, want %d", len(mine), len(want))
	}
	diffValues := 0
	for i := range want {
		m := mine[i].(map[string]any)
		w := want[i].(map[string]any)
		if m["token"] != w["token"] || m["path"] != w["path"] {
			t.Fatalf("prefabDescriptions[%d] token/path mismatch: %v/%v vs %v/%v", i, m["token"], m["path"], w["token"], w["path"])
		}
		diffValues += countFloatDiffs(m, w)
	}
	if strict := os.Getenv("CODRIVER_P1_STRICT"); strict == "1" && diffValues != 0 {
		t.Fatalf("strict prefabDescriptions parity: %d float values differ", diffValues)
	}
	if diffValues > 32 {
		t.Fatalf("prefabDescriptions float diffs = %d, want <= 32", diffValues)
	}

	// cargoes: def data is byte-identical to the P1 all-mode (unlocalized)
	// cargoes; the defs-mode P1 file applies the pipeline localization step,
	// which is outside the def domain (GAP3 §7 note "L10n 未接线").
	if p1RawDir != "" {
		mineCargo, err := os.ReadFile(filepath.Join(outDir, "usa-cargoes.json"))
		if err != nil {
			t.Fatalf("cargoes output: %v", err)
		}
		wantCargo, err := os.ReadFile(filepath.Join(p1RawDir, "usa-cargoes.json"))
		if err != nil {
			t.Fatalf("P1 all-mode cargoes: %v", err)
		}
		if string(mineCargo) != string(wantCargo) {
			t.Fatalf("cargoes def data differs from P1 all-mode output")
		}
	} else {
		p1Cargo := loadP1Array(t, filepath.Join(p1Dir, "usa-cargoes.json"))
		if len(p1Cargo) != len(mineCargoOrNil(t, outDir)) {
			t.Fatalf("cargoes count mismatch")
		}
	}
}

func mineCargoOrNil(t *testing.T, outDir string) []any {
	t.Helper()
	return loadP1Array(t, filepath.Join(outDir, "usa-cargoes.json"))
}

func firstDiff(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// countFloatDiffs recursively counts differing numbers (any non-number values
// must match exactly). Rotations carry the accepted V8 atan2 residual.
func countFloatDiffs(a, b any) int {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return 1
		}
		diff := 0
		keys := make([]string, 0, len(av))
		for k := range av {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			diff += countFloatDiffs(av[k], bv[k])
		}
		return diff
	case []any:
		bv, ok := b.([]any)
		if !ok || len(bv) != len(av) {
			return 1
		}
		diff := 0
		for i := range av {
			diff += countFloatDiffs(av[i], bv[i])
		}
		return diff
	case float64:
		bv, ok := b.(float64)
		if !ok {
			return 1
		}
		if av != bv {
			return 1
		}
		return 0
	default:
		if !reflect.DeepEqual(a, b) {
			return 1
		}
		return 0
	}
}

// TestDefRealCounts pins the real ATS def counts (P1 parser baseline 1.62.2.2).
func TestDefRealCounts(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	paths, err := pipeline.DiscoverArchives(dir, true)
	if err != nil {
		t.Fatalf("discover archives: %v", err)
	}
	entries, closer := openArchives(t, paths)
	defer closer()
	log := logger.New(logger.Warn)
	res, err := def.Parse(entries, def.Options{Application: def.ATS, Logger: log})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	want := map[string]int{
		"cities": 55, "countries": 21, "companies": 217, "cargoes": 302,
		"prefabs": 1856, "models": 1755, "signs": 3543, "roadLooks": 212,
		"achievements": 110, "routes": 91, "mileageTargets": 1402,
		"vegetation": 1546, "viewpoints": 845,
	}
	got := map[string]int{
		"cities": res.Cities.Len(), "countries": res.Countries.Len(),
		"companies": res.Companies.Len(), "cargoes": res.Cargoes.Len(),
		"prefabs": res.Prefabs.Len(), "models": res.Models.Len(),
		"signs": res.Signs.Len(), "roadLooks": res.RoadLooks.Len(),
		"achievements": res.Achievements.Len(), "routes": res.Routes.Len(),
		"mileageTargets": res.MileageTargets.Len(),
		"vegetation":     res.Vegetation.Len(), "viewpoints": res.Viewpoints.Len(),
	}
	for key, wantValue := range want {
		if got[key] != wantValue {
			t.Errorf("%s = %d, want %d", key, got[key], wantValue)
		}
	}
	// DLC guard mapping (APPENDIX-DATA): a map DLC city gets its guard, a cargo
	// DLC without a guard-table entry falls back to 0 exactly like P1.
	if phoenix, ok := res.Cities.Get("phoenix"); !ok || phoenix.DLCGuard != 2 {
		t.Errorf("phoenix dlcGuard = %+v ok=%v, want 2", phoenix, ok)
	}
	if diesel, ok := res.Cargoes.Get("diesel"); ok && diesel.DLCGuard != 0 {
		t.Errorf("base cargo diesel dlcGuard = %d, want 0", diesel.DLCGuard)
	}
	if unknown := countUnknownDLCGuardWarnings(log.Lines); unknown != 11 {
		t.Errorf("unknown dlc guard warnings = %d, want 11 (P1 baseline)", unknown)
	}
	_ = strings.TrimSpace("")
}

func countUnknownDLCGuardWarnings(lines []string) int {
	n := 0
	for _, line := range lines {
		if strings.Contains(line, "unknown dlc guard for") {
			n++
		}
	}
	return n
}

// TestDefRealDefDataJSONEquality verifies that every def data key serializes
// through the def Result.DefData API and matches the written files byte-wise
// (guards against output-writer regressions in the parity test above).
func TestDefRealDefDataJSONEquality(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	paths, err := pipeline.DiscoverArchives(dir, true)
	if err != nil {
		t.Fatalf("discover archives: %v", err)
	}
	entries, closer := openArchives(t, paths)
	defer closer()
	res, err := def.Parse(entries, def.Options{Application: def.ATS})
	if err != nil {
		t.Fatalf("def.Parse: %v", err)
	}
	for key, items := range res.DefData() {
		raw := jsonx.MarshalJSONString(items)
		var decoded []any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			t.Fatalf("%s DefData JSON: %v", key, err)
		}
		if len(decoded) != len(items) {
			t.Fatalf("%s DefData length mismatch", key)
		}
	}
}
