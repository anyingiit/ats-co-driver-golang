package testutil

// P3 parser-domain test helpers (P3-WP4 recovery / task-113).
// Added as a NEW file: do not modify existing testutil files from other WPs.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// RequireParserImpl marks a P3 parser test whose P4 implementation is not
// available yet. The P3 red baseline requires every parser test to fail with
// this precise marker so the gate can distinguish red-unimplemented from
// compile errors or accidental passes.
func RequireParserImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (parser implementation pending; see docs/refactor/phase-3-parser-generator-tests.md)", id)
}

// ParserGoldenRef registers a sealed golden v1 dependency for the parser domain.
// Status sealed means all Files are present under assets/golden; sealed-partial
// means only the listed subset is sealed (remaining variants are P5/local).
type ParserGoldenRef struct {
	ID       string
	Files    []string
	Status   string
	Purpose  string
	Consumer string
}

const (
	parserGoldenRoot = "assets/golden"
)

var parserMiniMapParser = []string{
	"assets/golden/fixtures/mini-map/parser/usa-achievements.json",
	"assets/golden/fixtures/mini-map/parser/usa-cargoes.json",
	"assets/golden/fixtures/mini-map/parser/usa-cities.json",
	"assets/golden/fixtures/mini-map/parser/usa-companies.json",
	"assets/golden/fixtures/mini-map/parser/usa-companyDefs.json",
	"assets/golden/fixtures/mini-map/parser/usa-countries.json",
	"assets/golden/fixtures/mini-map/parser/usa-cutscenes.json",
	"assets/golden/fixtures/mini-map/parser/usa-dividers.json",
	"assets/golden/fixtures/mini-map/parser/usa-elevation.json",
	"assets/golden/fixtures/mini-map/parser/usa-ferries.json",
	"assets/golden/fixtures/mini-map/parser/usa-mapAreas.json",
	"assets/golden/fixtures/mini-map/parser/usa-mileageTargets.json",
	"assets/golden/fixtures/mini-map/parser/usa-modelDescriptions.json",
	"assets/golden/fixtures/mini-map/parser/usa-models.json",
	"assets/golden/fixtures/mini-map/parser/usa-nodes.json",
	"assets/golden/fixtures/mini-map/parser/usa-pois.json",
	"assets/golden/fixtures/mini-map/parser/usa-prefabDescriptions.json",
	"assets/golden/fixtures/mini-map/parser/usa-prefabs.json",
	"assets/golden/fixtures/mini-map/parser/usa-roadLooks.json",
	"assets/golden/fixtures/mini-map/parser/usa-roads.json",
	"assets/golden/fixtures/mini-map/parser/usa-routes.json",
	"assets/golden/fixtures/mini-map/parser/usa-signDescriptions.json",
	"assets/golden/fixtures/mini-map/parser/usa-signs.json",
	"assets/golden/fixtures/mini-map/parser/usa-trajectories.json",
	"assets/golden/fixtures/mini-map/parser/usa-triggers.json",
}

var parserDefData = []string{
	"assets/golden/fixtures/mini-map/parser/usa-achievements.json",
	"assets/golden/fixtures/mini-map/parser/usa-cargoes.json",
	"assets/golden/fixtures/mini-map/parser/usa-cities.json",
	"assets/golden/fixtures/mini-map/parser/usa-companyDefs.json",
	"assets/golden/fixtures/mini-map/parser/usa-countries.json",
	"assets/golden/fixtures/mini-map/parser/usa-mileageTargets.json",
	"assets/golden/fixtures/mini-map/parser/usa-modelDescriptions.json",
	"assets/golden/fixtures/mini-map/parser/usa-prefabDescriptions.json",
	"assets/golden/fixtures/mini-map/parser/usa-roadLooks.json",
	"assets/golden/fixtures/mini-map/parser/usa-routes.json",
	"assets/golden/fixtures/mini-map/parser/usa-signDescriptions.json",
}

// ParserGoldenRefs is the PG-01..PG-16 registry. Files point at sealed
// assets/golden artifacts (obtained from the main-repo tools/gen-goldens
// pipeline, task-97); Status sealed-partial documents the remaining P5/local
// variants (real PPD/PMG, 3nk, parser icons/map4k, Bakersfield).
var ParserGoldenRefs = []ParserGoldenRef{
	{"PG-01", []string{"assets/golden/G-07/hashfs/basic.scs", "assets/golden/G-07/hashfs/compressed-tables.scs", "assets/golden/G-07/hashfs-expected.json"}, "sealed", "hashfs v2 archive/entry/metadata + compressed tables", "scs_archive_test.go"},
	{"PG-02", []string{"assets/golden/G-07/cityhash-vectors.json"}, "sealed", "CityHash64 vectors (path keys)", "addon_ports_test.go, scs_archive_test.go"},
	{"PG-03", []string{"assets/golden/G-07/hashfs/basic.scs", "assets/golden/G-07/hashfs/compressed-tables.scs", "assets/golden/G-07/hashfs-expected.json"}, "sealed", "GDeflate entries embedded in hashfs fixtures; expected parse results", "addon_ports_test.go, scs_archive_test.go"},
	{"PG-04", []string{"assets/golden/G-08/sii/simple.sii", "assets/golden/G-08/sii/types.sii", "assets/golden/G-08/sii/comments-and-includes.sii"}, "sealed", "SII text syntax/token/escape/include samples", "sii_parser_test.go, sii_json_test.go"},
	{"PG-05", []string{"assets/golden/G-08/sii/types.sii"}, "sealed-partial", "binary-float/hex/bigint token forms in SII text; 3nk encrypted variant not sealed (P5/local)", "sii_parser_test.go, sii_json_test.go"},
	{"PG-06", []string{"assets/golden/G-08/sii-expected.json"}, "sealed", "SII to JSON conversion expectations", "sii_json_test.go, sii_schema_test.go"},
	{"PG-07", []string{"assets/golden/G-08/sii-expected.json"}, "sealed-partial", "valid conversion output; invalid-schema vectors derived from REQ (no standalone schema golden)", "sii_schema_test.go"},
	{"PG-08", []string{"assets/golden/G-08/pmg/synthetic-pmg.bin"}, "sealed-partial", "opaque synthetic PMG header bytes; real PMG parser-level golden deferred to P5", "model_pmg_test.go"},
	{"PG-09", []string{"assets/golden/G-08/ppd/synthetic-pma.bin", "assets/golden/G-08/ppd-pmg-note.json"}, "sealed-partial", "opaque synthetic PPD/PMA bytes; real v25 PPD golden deferred to P5", "prefab_ppd_test.go, binary_parser_test.go"},
	{"PG-10", []string{"assets/golden/G-08/dds/bgra88.dds", "assets/golden/G-08/dds/bgra91.dds", "assets/golden/G-08/dds/dxt5.dds", "assets/golden/G-08/dds/bgra88.png", "assets/golden/G-08/dds/bgra91.png", "assets/golden/G-08/dds/dxt5.png", "assets/golden/G-08/dds-expected.json"}, "sealed", "DDS BGRA91/BGRA88/DXT5 bytes + decoded PNG expectations", "dds_test.go, icons_test.go"},
	{"PG-11", []string{"assets/golden/G-06/sprites-coordinates.json", "assets/golden/G-06/sprites.png", "assets/golden/G-06/inputs.json"}, "sealed-partial", "spritesheet coordinates/pixels available; parser icon/map4k golden not sealed (P5)", "icons_test.go"},
	{"PG-12", parserDefData, "sealed", "DefData subset parsed from the sealed mini-map", "def_parser_test.go, map_files_parser_test.go"},
	{"PG-13", []string{"assets/golden/fixtures/mini-map/parser/usa-nodes.json", "assets/golden/fixtures/mini-map/parser/usa-roads.json", "assets/golden/fixtures/mini-map/parser/usa-prefabs.json"}, "sealed-partial", "mini-map parser outputs available; raw sector (.base/.aux) byte golden not sealed (P5)", "sector_parser_test.go"},
	{"PG-14", parserMiniMapParser, "sealed", "MapData 25 JSON from the sealed mini-map; Bakersfield real crop deferred to P5", "map_files_parser_test.go, output_contract_test.go"},
	{"PG-15", append([]string{"assets/golden/G-01/jsnum-vectors.json", "assets/golden/G-01/uid-vectors.json"}, parserMiniMapParser...), "sealed", "JSON number/UID formatting + output file set", "output_contract_test.go, cli_contract_test.go"},
	{"PG-16", []string{"assets/golden/G-07/hashfs-expected.json", "assets/golden/G-08/ppd-pmg-note.json"}, "sealed-partial", "error cases for bad gdeflate/compressed tables; full ERR matrix derived from REQ", "errors_test.go, cli_contract_test.go"},
}

// ParserGoldenByID returns the registry entry for a golden id.
func ParserGoldenByID(id string) (ParserGoldenRef, bool) {
	for _, g := range ParserGoldenRefs {
		if g.ID == id {
			return g, true
		}
	}
	return ParserGoldenRef{}, false
}

// RequireParserGoldenRegistry verifies that every PG-01..PG-16 entry is sealed
// (or sealed-partial) and that every referenced asset exists under the
// clean-room root. Called by RunParserSkeleton per test for early drift
// detection, and available to the P3 domain gate.
func RequireParserGoldenRegistry(t *testing.T) {
	t.Helper()
	root := parserRepoRoot(t)
	for _, ref := range ParserGoldenRefs {
		if ref.Status == "" || strings.HasPrefix(ref.Status, "pending") {
			t.Fatalf("P3-RED-GOLDEN-PENDING: %s is %q; golden v1 must be sealed under assets/golden", ref.ID, ref.Status)
		}
		for _, rel := range ref.Files {
			if !strings.HasPrefix(rel, parserGoldenRoot+"/") {
				t.Fatalf("P3-RED-GOLDEN-PATH: %s path %q is outside %s", ref.ID, rel, parserGoldenRoot)
			}
			if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
				t.Fatalf("P3-RED-GOLDEN-MISSING: %s references %s: %v", ref.ID, rel, err)
			}
		}
	}
}

// RunParserSkeleton implements a table-driven P3 skeleton: golden ids are
// validated against the sealed registry, then each declared case fails
// independently with P3-RED-UNIMPLEMENTED. P4 replaces the call site with real
// assertions while keeping the same REQ/function/case names.
func RunParserSkeleton(t *testing.T, reqID, tbdID string, goldenIDs, cases []string) {
	t.Helper()
	for _, gid := range goldenIDs {
		ref, ok := ParserGoldenByID(gid)
		if !ok {
			t.Fatalf("P3-RED-GOLDEN-UNDECLARED: %s referenced by %s", gid, reqID)
		}
		if strings.HasPrefix(ref.Status, "pending") {
			t.Fatalf("P3-RED-GOLDEN-PENDING: %s is %q", gid, ref.Status)
		}
	}
	RequireParserGoldenRegistry(t)
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			RequireParserImpl(t, reqID+"#"+name+" ("+tbdID+")")
		})
	}
}

// LoadParserFixture reads a sealed parser golden file relative to the
// clean-room root (for example assets/golden/G-08/sii/simple.sii).
func LoadParserFixture(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parserRepoRoot(t), rel))
	if err != nil {
		t.Fatalf("missing parser golden/fixture %s: %v", rel, err)
	}
	return b
}

// CompareParserJSON compares JSON values after canonical re-encoding and
// returns a readable diff. Array order/key order are preserved by the parser
// contract, so byte-layout assertions should use DiffParserBytes instead.
func CompareParserJSON(t *testing.T, want, got []byte) {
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

// DiffParserBytes returns the first differing byte position with context.
func DiffParserBytes(want, got []byte) string {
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
			return fmt.Sprintf("first diff at byte %d: want %x got %x", i, want[lo:i+8], got[lo:i+8])
		}
	}
	if len(want) != len(got) {
		return fmt.Sprintf("length mismatch: want %d bytes, got %d bytes", len(want), len(got))
	}
	return ""
}

// RunParserCLI executes the (future) parser CLI as a subprocess for T3 black-box
// tests. P4 provides cmd/ats-co-driver; the helper keeps HOME/ENV isolation.
func RunParserCLI(t *testing.T, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	base := append([]string{"run", "./go/cmd/ats-co-driver", "tools", "parser"}, args...)
	cmd := exec.Command("go", base...)
	cmd.Dir = parserRepoRoot(t)
	cmd.Env = append(os.Environ(), "CODRIVER_TEST_ISOLATED=1")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err == nil {
		return out.String(), errb.String(), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return out.String(), errb.String(), ee.ExitCode()
	}
	t.Fatalf("parser CLI failed to start: %v", err)
	return "", "", -1
}

func parserRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("clean-room go.mod not found above %s", dir)
		}
		dir = parent
	}
}
