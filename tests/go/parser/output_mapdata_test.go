package parser

import (
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/parser/output"
)

func TestOutputMapdataBranches(t *testing.T) {
	if _, err := output.DatasetFromMap(nil); err == nil {
		t.Fatal("nil map must fail")
	}
	if _, err := output.DatasetFromMap(map[string]any{"nodes": 1}); err == nil {
		t.Fatal("non-array key must fail")
	}
	md, err := output.DatasetFromMap(map[string]any{"nodes": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := md.Raw["nodes"]; !ok {
		t.Fatal("nodes raw key missing")
	}
	if err := output.WriteTypedFiles(t.TempDir(), "usa", nil); err == nil {
		t.Fatal("nil mapdata must fail")
	}
	dir := t.TempDir()
	if err := output.WriteTypedFiles(dir, "usa", md); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "usa-nodes.json")); err != nil {
		t.Fatal(err)
	}
	// MkdirAll error: parent path is a regular file.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteTypedFiles(filepath.Join(blocker, "sub"), "usa", md); err == nil {
		t.Fatal("mkdir error expected")
	}
	// WriteArrayFile error: target file path is a directory.
	bad := t.TempDir()
	if err := os.Mkdir(filepath.Join(bad, "usa-nodes.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteTypedFiles(bad, "usa", md); err == nil {
		t.Fatal("write error expected")
	}
	_ = &mapdata.MappedData{}
}
