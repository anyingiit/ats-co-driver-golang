package serialize

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInternalSerializeExtraCoverage(t *testing.T) {
	dir := t.TempDir()
	if err := WriteGraphFile(filepath.Join(dir, "g.json"), nil, map[uint64]map[string]any{1: {"bad": make(chan int)}}); err == nil {
		t.Fatalf("graph marshal error")
	}
	if err := WriteRoundaboutsFile(filepath.Join(dir, "r.json"), nil, []map[string]any{{"x": make(chan int)}}); err == nil {
		t.Fatalf("roundabouts marshal error")
	}
	// os.WriteFile error: path is an existing directory.
	d := filepath.Join(dir, "adir")
	os.MkdirAll(d, 0o755)
	if err := WriteArrayFile(d, 1); err == nil {
		t.Fatalf("write dir error")
	}
}
