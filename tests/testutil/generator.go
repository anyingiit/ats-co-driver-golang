package testutil

// P3 generator-domain test helpers (P3-WP5 / task-110).
// Added as a NEW file: do not modify existing testutil files from other WPs.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// RequireGenImpl marks a P3 generator test whose P4 implementation is not
// available yet. The P3 red baseline requires every generator test to fail
// with this precise marker so the gate can distinguish red-unimplemented from
// compile errors or accidental passes.
func RequireGenImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (generator implementation pending; see docs/refactor/phase-3-parser-generator-tests.md)", id)
}

// RunGenSkeleton implements a table-driven P3 skeleton for one REQ: each
// declared case fails independently with P3-RED-UNIMPLEMENTED. P4 replaces
// the call site with real assertions while keeping the same REQ/function/case
// names. Golden ids are validated against the registry so a typo or missing
// declaration fails as P3-RED-GOLDEN-UNDECLARED rather than silently passing.
func RunGenSkeleton(t *testing.T, reqID, tbdGen, tbdIF string, goldenIDs []string, cases []string) {
	t.Helper()
	for _, gid := range goldenIDs {
		ref, ok := GenGoldenByID(gid)
		if !ok {
			t.Fatalf("P3-RED-GOLDEN-UNDECLARED: %s is not declared in testutil.GenGoldenRefs/GenReusedGoldenRefs (REQ %s)", gid, reqID)
		}
		t.Logf("golden %s status=%s purpose=%s", ref.ID, ref.Status, ref.Purpose)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			RequireGenImpl(t, fmt.Sprintf("%s#%s (%s / %s)", reqID, name, tbdGen, tbdIF))
		})
	}
}

// GenGoldenRef describes a generator golden dependency. Status values:
//   - sealed-reuse: the data is available in the sealed clean-room assets
//     (ReuseOf points at G-xx or fixtures/mini-map); do not regenerate it.
//   - pending-golden: expected data is specified by
//     phase-3-parser-generator-tests.md section 3.3 but not sealed yet;
//     P3/P4 must keep the reference and mark it pending in reports.
type GenGoldenRef struct {
	ID      string
	Purpose string
	Status  string
	ReuseOf string
	Files   []string
}

// GenGoldenRefs is the GG-01..GG-10 registry from
// docs/refactor/phase-3-parser-generator-tests.md section 3.3.
var GenGoldenRefs = []GenGoldenRef{
	{"GG-01", "graph JSON small sample (multi-DLC/one-way/serviceAreas/prefab turns/demo/debug)", "sealed-reuse", "G-05", []string{"assets/golden/G-05"}},
	{"GG-02", "map GeoJSON small sample (Bakersfield focus/synthetic minimal features)", "sealed-reuse", "G-05", []string{"assets/golden/G-05"}},
	{"GG-03", "spritesheet coordinates JSON + small PNG pixel digests", "sealed-reuse", "G-06", []string{"assets/golden/G-06"}},
	{"GG-04", "roundabouts JSON + debug small sample", "pending-golden", "", nil},
	{"GG-05", "serialization contract (GeoJSON line writer/two-decimal distance/Map/Set/array)", "sealed-reuse", "G-01,G-05", []string{"assets/golden/G-01", "assets/golden/G-05"}},
	{"GG-06", "MappedData input fixture (mini-map parser output) + focus/overrides variants", "sealed-reuse", "fixtures/mini-map", []string{"assets/golden/fixtures/mini-map"}},
	{"GG-07", "CLI outputs/exit codes/directory layout for 12 commands", "pending-golden", "", nil},
	{"GG-08", "outputs of the 8 non-product commands (extra-labels/footprints/contours/achievements/search/data-subset/ets2-villages/prefab-curves)", "pending-golden", "", nil},
	{"GG-09", "other GeoJSON conversions (achievements/populated places/extra labels/search/contours/prefab-curves/footprints)", "pending-golden", "", nil},
	{"GG-10", "determinism/performance vectors (same-input sha, bench baseline)", "pending-golden", "", nil},
}

// GenReusedGoldenRefs lists libs-map golden groups (G-01..G-09) that generator
// tests may reference instead of generating duplicate vectors.
var GenReusedGoldenRefs = []GenGoldenRef{
	{"G-01", "UID/number/C-printf encoding vectors", "sealed-reuse", "", []string{"assets/golden/G-01"}},
	{"G-02", "ATS/ETS2 LCC projection vectors", "sealed-reuse", "", []string{"assets/golden/G-02"}},
	{"G-03", "A* routing vectors", "sealed-reuse", "", []string{"assets/golden/G-03"}},
	{"G-04", "prefab transforms + linestring cases", "sealed-reuse", "", []string{"assets/golden/G-04"}},
	{"G-05", "graph/GeoJSON bytes + tiles", "sealed-reuse", "", []string{"assets/golden/G-05"}},
	{"G-06", "spritesheet coordinates + PNG", "sealed-reuse", "", []string{"assets/golden/G-06"}},
	{"G-07", "hashfs archive + CityHash64 vectors", "sealed-reuse", "", []string{"assets/golden/G-07"}},
	{"G-08", "SII/DDS/PPD/PMG opaque samples", "sealed-reuse", "", []string{"assets/golden/G-08"}},
	{"G-09", "plugin state/WS/log samples", "sealed-reuse", "", []string{"assets/golden/G-09"}},
}

// GenGoldenByID looks up GG-xx or G-xx in the generator golden registries.
func GenGoldenByID(id string) (GenGoldenRef, bool) {
	for _, ref := range GenGoldenRefs {
		if ref.ID == id {
			return ref, true
		}
	}
	for _, ref := range GenReusedGoldenRefs {
		if ref.ID == id {
			return ref, true
		}
	}
	return GenGoldenRef{}, false
}

// RequireGenGoldenRegistry validates the GG-01..GG-10 declaration and the
// sealed asset paths for reuse entries. It intentionally does not require
// pending-golden data; P3 records that state instead of fabricating values.
func RequireGenGoldenRegistry(t *testing.T) {
	t.Helper()
	root := repoRoot(t)
	if len(GenGoldenRefs) != 10 {
		t.Fatalf("P3-RED-GOLDEN-REGISTRY: want 10 GG entries, got %d", len(GenGoldenRefs))
	}
	for i, ref := range GenGoldenRefs {
		want := fmt.Sprintf("GG-%02d", i+1)
		if ref.ID != want {
			t.Fatalf("P3-RED-GOLDEN-REGISTRY: entry %d is %s, want %s", i, ref.ID, want)
		}
		if ref.Status != "sealed-reuse" && ref.Status != "pending-golden" {
			t.Fatalf("P3-RED-GOLDEN-REGISTRY: %s has invalid status %q", ref.ID, ref.Status)
		}
		if ref.Status == "sealed-reuse" {
			if ref.ReuseOf == "" {
				t.Fatalf("P3-RED-GOLDEN-REGISTRY: %s sealed-reuse without ReuseOf", ref.ID)
			}
			for _, rel := range ref.Files {
				if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
					t.Fatalf("P3-RED-GOLDEN-REUSE-MISSING: %s asset %s: %v", ref.ID, rel, err)
				}
			}
		}
	}
	for _, ref := range GenReusedGoldenRefs {
		for _, rel := range ref.Files {
			if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
				t.Fatalf("P3-RED-GOLDEN-REUSE-MISSING: %s asset %s: %v", ref.ID, rel, err)
			}
		}
	}
}

// repoRoot returns the clean-room repository root independent of the test
// working directory (tests run in their package directory).
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if ok {
		root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			return root
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("cannot determine clean-room root: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("cannot find go.mod above %s", filepath.Dir(file))
		}
		dir = parent
	}
}

// LoadGenFixture reads a sealed generator fixture: assets/golden/<rel> first,
// then tests/fixtures/generator/<rel> for synthetic builders added by P4.
func LoadGenFixture(t *testing.T, rel string) []byte {
	t.Helper()
	root := repoRoot(t)
	candidates := []string{
		filepath.Join(root, "assets", "golden", rel),
		filepath.Join(root, "tests", "fixtures", "generator", rel),
	}
	for _, candidate := range candidates {
		b, err := os.ReadFile(candidate)
		if err == nil {
			return b
		}
	}
	t.Fatalf("P3-RED-FIXTURE-MISSING: generator fixture %q not found under %v", rel, candidates)
	return nil
}

// LoadGenMappedDataParserFile reads one mini-map parser JSON file
// (assets/golden/fixtures/mini-map/parser/<name>) used by loader/serializer tests.
func LoadGenMappedDataParserFile(t *testing.T, name string) []byte {
	t.Helper()
	return LoadGenFixture(t, filepath.Join("fixtures", "mini-map", "parser", name))
}

// CompareGenJSON compares JSON values after canonical re-encoding. Array order
// is preserved (generator contracts depend on input/feature order); object key
// order is not significant for this helper (use DiffGenBytes for byte layout).
func CompareGenJSON(t *testing.T, want, got []byte) {
	t.Helper()
	var w, g any
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("invalid want JSON: %v", err)
	}
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("invalid got JSON: %v", err)
	}
	wb, _ := json.Marshal(w)
	gb, _ := json.Marshal(g)
	if !bytes.Equal(wb, gb) {
		t.Fatalf("JSON mismatch\nwant: %s\ngot:  %s", wb, gb)
	}
}

// DiffGenBytes returns the first differing byte position with context.
func DiffGenBytes(want, got []byte) string {
	n := len(want)
	if len(got) < n {
		n = len(got)
	}
	for i := 0; i < n; i++ {
		if want[i] != got[i] {
			lo := i - 8
			if lo < 0 {
				lo = 0
			}
			hi := i + 8
			if hi > n {
				hi = n
			}
			return fmt.Sprintf("first diff at byte %d: want %q got %q", i, want[lo:hi], got[lo:hi])
		}
	}
	return fmt.Sprintf("length differs: want %d bytes, got %d bytes", len(want), len(got))
}

// RunGenCLI runs the product CLI (go run ./cmd/ats-co-driver) from the
// clean-room root and returns stdout/stderr/exit code. P3 skeleton tests do
// not call it yet (implementation pending); P4 CLI tests use it as-is.
func RunGenCLI(t *testing.T, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	root := repoRoot(t)
	cmd := exec.Command("go", append([]string{"run", "./cmd/ats-co-driver"}, args...)...)
	cmd.Dir = root
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	if err == nil {
		return out.String(), errOut.String(), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return out.String(), errOut.String(), ee.ExitCode()
	}
	t.Fatalf("P3-RED-CLI-PENDING: cannot run ./cmd/ats-co-driver: %v", err)
	return "", "", -1
}
