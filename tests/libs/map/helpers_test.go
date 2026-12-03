package maplibs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func libsGolden(rel string) string {
	return filepath.Join(repoRoot(), "assets", "golden", filepath.FromSlash(rel))
}

func loadGolden(t *testing.T, rel string, out any) {
	t.Helper()
	body, err := os.ReadFile(libsGolden(rel))
	if err != nil {
		t.Fatalf("read golden %s: %v", rel, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("decode golden %s: %v", rel, err)
	}
}

func requireGoldenSealed(t *testing.T, domain string, files []string) {
	t.Helper()
	for _, rel := range files {
		info, err := os.Stat(libsGolden(rel))
		if err != nil || info.Size() == 0 {
			t.Fatalf("sealed golden %s missing/empty", rel)
		}
		if strings.HasSuffix(rel, ".json") || strings.HasSuffix(rel, ".geojson") {
			b, _ := os.ReadFile(libsGolden(rel))
			if !json.Valid(b) {
				t.Fatalf("sealed golden %s invalid JSON", rel)
			}
		}
	}
	t.Logf("sealed golden verified: %s (%d files)", domain, len(files))
}

func requireFloat(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	d := got - want
	if d < 0 {
		d = -d
	}
	if d > tol {
		t.Fatalf("%s: got %v want %v (|diff|=%v > tol=%v)", label, got, want, d, tol)
	}
}

func pendingImpl(t *testing.T) {
	t.Helper()
	t.Fatalf("P4-PENDING(task-126): slice not implemented yet - linestring/routing/prefabs remaining")
}
