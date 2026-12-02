// P3-WP2 libs (base/io/map) test helpers.
//
// Added as a NEW file for P3-WP2 so other WPs can keep evolving their own
// testutil files in parallel (plugin WP7, generator WP5, ...).
//
// Golden v1 (task-97) is SEALED under assets/golden/; this file resolves those
// assets from the repository root so tests are cwd-independent, and verifies
// the sealed data is present/parseable before the skeleton's P4 pending marker.
package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// LibsGoldenRootRel is the repository-relative root of the sealed golden v1.
const LibsGoldenRootRel = "assets/golden"

// libsRepoRoot resolves the clean-room repository root from this file location.
func libsRepoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	// <repo>/tests/testutil/libs.go -> <repo>
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// LibsGolden joins rel under the sealed golden root (assets/golden). The
// clean-room repo root is derived from this source file.
func LibsGolden(rel string) string {
	return filepath.Join(libsRepoRoot(), filepath.FromSlash(LibsGoldenRootRel), filepath.FromSlash(rel))
}

// RequireLibsImpl marks a P3-WP2 skeleton test whose implementation (P4) is not
// available yet. Every skeleton test fails with this marker so the red gate can
// verify the TBD inventory before P4 turns the tests green.
func RequireLibsImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (libs P3-WP2 skeleton; implementation pending, see docs/refactor/phase-3-plan.md WP1/WP2)", id)
}

// RequireFunc marks the point where a skeleton test will call the Go function
// named symbol. Only reached after P4 implements the behaviour; the skeleton
// then switches to golden assertions.
func RequireFunc(t *testing.T, symbol, golden string) {
	t.Helper()
	if golden == "" {
		t.Fatalf("P3-RED-UNIMPLEMENTED: %s (no golden reference recorded)", symbol)
	}
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (golden=%s)", symbol, golden)
}

// RequireLibsGoldenSealed verifies that the sealed golden v1 manifest exists and
// that every required libs golden file is present, non-empty and (for .json)
// parseable. It passes for valid sealed data; the calling test then keeps the
// P3 red marker so the 113/113 red baseline stays uniform until P4 lands.
func RequireLibsGoldenSealed(t *testing.T, domain string, files []string) {
	t.Helper()
	root := filepath.Join(libsRepoRoot(), filepath.FromSlash(LibsGoldenRootRel))
	manifest := filepath.Join(root, "MANIFEST.json")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatalf("P3-RED-GOLDEN-MISSING: %s: %v", manifest, err)
	}
	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		t.Fatalf("P3-RED-GOLDEN-INVALID: %s: %v", manifest, err)
	}
	if schema, _ := meta["$schema"].(string); schema == "" {
		t.Fatalf("P3-RED-GOLDEN-INVALID: %s: missing $schema", manifest)
	}
	missing := make([]string, 0)
	for _, rel := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			missing = append(missing, rel)
			continue
		}
		if filepath.Ext(path) == ".json" || filepath.Ext(path) == ".geojson" {
			body, err := os.ReadFile(path)
			if err != nil || !json.Valid(body) {
				missing = append(missing, rel+"(invalid-json)")
			}
		}
	}
	if len(missing) > 0 {
		t.Fatalf("P3-RED-GOLDEN-MISSING: domain=%s root=%s missing=%v", domain, root, missing)
	}
	t.Logf("sealed golden v1 verified for domain %s: %d files (manifest schema=%v)", domain, len(files), meta["$schema"])
}

// LoadGolden decodes a sealed libs golden JSON file into out.
func LoadGolden(t *testing.T, rel string, out any) {
	t.Helper()
	data, err := os.ReadFile(LibsGolden(rel))
	if err != nil {
		t.Fatalf("P3-RED-GOLDEN-MISSING: %s: %v", LibsGolden(rel), err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("P3-GOLDEN-INVALID: %s: %v", LibsGolden(rel), err)
	}
}

// NormalizeJSON round-trips data through encoding/json so comparisons are
// independent of insignificant whitespace (Go sorts object keys on marshal).
func NormalizeJSON(t *testing.T, data []byte) []byte {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("P3-JSON-INVALID: %v", err)
	}
	got, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("P3-JSON-MARSHAL: %v", err)
	}
	return got
}

// RequireFloat compares got/want with an absolute tolerance (ADR-017:
// map metre/game unit 1e-9, degrees 1e-12).
func RequireFloat(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > tol {
		t.Fatalf("%s: got %v want %v (|diff|=%v > tol=%v)", label, got, want, diff, tol)
	}
}

// HexUID formats a 64-bit uid per the libs JSON contract: lowercase hex, no 0x,
// no leading zeros, 0 -> "0".
func HexUID(uid uint64) string {
	return fmt.Sprintf("%x", uid)
}

// LoadGoldenBytes reads a sealed libs golden file and returns its bytes.
func LoadGoldenBytes(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(LibsGolden(rel))
	if err != nil {
		t.Fatalf("P4-GOLDEN-MISSING: %s: %v", LibsGolden(rel), err)
	}
	return data
}
