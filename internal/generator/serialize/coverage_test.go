package serialize

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInternalSerializeCoverage(t *testing.T) {
	dir := t.TempDir()
	if err := WriteArrayFile(filepath.Join(dir, "a.json"), make(chan int)); err == nil {
		t.Fatalf("marshal error")
	}
	if err := WriteGeoJSON(filepath.Join(dir, "b.geojson"), []map[string]any{{"bad": make(chan int)}}); err == nil {
		t.Fatalf("geojson marshal error")
	}
	block := filepath.Join(t.TempDir(), "block")
	os.WriteFile(block, []byte("x"), 0o644)
	if err := WriteArrayFile(filepath.Join(block, "x.json"), 1); err == nil {
		t.Fatalf("mkdir error")
	}
	if err := WriteRoundaboutsFile(filepath.Join(block, "x.json"), nil, nil); err == nil {
		t.Fatalf("roundabouts mkdir error")
	}
	if err := WriteGraphFile(filepath.Join(block, "x.json"), nil, nil); err == nil {
		t.Fatalf("graph mkdir error")
	}
	if err := WriteGraphFile(filepath.Join(dir, "g.json"), map[uint64]map[string]any{1: {"forward": []map[string]any{{"distance": 1.0, "duration": 2.0, "nodeUid": "5", "direction": "forward", "dlcGuard": 0}}}}, map[uint64]map[string]any{1: {"x": 1}}); err != nil {
		t.Fatalf("graph write: %v", err)
	}
	if err := WriteRoundaboutsFile(filepath.Join(dir, "r.json"), []string{"a"}, []map[string]any{{"x": 1}}); err != nil {
		t.Fatalf("roundabouts: %v", err)
	}
	if got := RoundDistance(1.2345); got != 1.23 {
		t.Fatalf("round=%v", got)
	}
}
