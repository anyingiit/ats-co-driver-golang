// Package map_test — P3-WP10 MAP domain skeleton tests (clean-room, RED-first).
//
// Scope: 23 REQ-MAP entries reported P3Missing by tests/reports/req-test-matrix.json.
// The 17 already-covered / P5 / P6 entries are intentionally not duplicated here.
//
// Every top-level test calls requireMAPImpl, which first verifies its sealed
// golden/fixture references exist and then fails with P3-RED-UNIMPLEMENTED.
// P4 replaces the body with the real Go call + golden assertions.
package map_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// mapRepoRoot resolves the clean-room root from this package directory.
func mapRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("P3-RED-SETUP: cannot resolve helper source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// mapGoldenPath joins a path under the sealed golden v1 root.
func mapGoldenPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(mapRepoRoot(t), "assets", "golden", filepath.FromSlash(rel))
}

// mapMiniMapPath joins a path under the sealed mini-map fixture.
func mapMiniMapPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(mapRepoRoot(t), "docs", "evidence", "golden", "fixtures", "mini-map", filepath.FromSlash(rel))
}

// requireMAPImpl checks the referenced sealed inputs, then emits the P3 red marker.
// It intentionally stops before any implementation call.
func requireMAPImpl(t *testing.T, tbd string, goldens, fixtures []string) {
	t.Helper()
	for _, rel := range goldens {
		path := mapGoldenPath(t, rel)
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("P3-RED-GOLDEN-MISSING: %s (err=%v)", path, err)
		}
	}
	for _, rel := range fixtures {
		path := mapMiniMapPath(t, rel)
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("P3-RED-FIXTURE-MISSING: %s (err=%v)", path, err)
		}
	}
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (MAP P3-WP10 skeleton; goldens=%v fixtures=%v; implementation pending, see docs/refactor/reports/p3-wp10-map.md)", tbd, goldens, fixtures)
}
