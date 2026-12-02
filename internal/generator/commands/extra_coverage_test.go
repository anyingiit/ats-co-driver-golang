package commands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInternalCommandsExtraCoverage(t *testing.T) {
	fixture := fixtureDir()
	// data-subset success + write/read error branches.
	out := t.TempDir()
	ds, _ := Find("data-subset")
	if err := ds.Run(Args{Flags: map[string]string{"input": fixture, "output": out}}); err != nil {
		t.Fatalf("subset: %v", err)
	}
	block := filepath.Join(t.TempDir(), "block")
	os.WriteFile(block, []byte("x"), 0o644)
	if err := ds.Run(Args{Flags: map[string]string{"input": fixture, "output": block}}); err == nil {
		t.Fatalf("subset mkdir error")
	}
	// write failure: pre-create the target file path as a directory.
	out2 := t.TempDir()
	os.MkdirAll(filepath.Join(out2, "data-subset", "usa-nodes.json"), 0o755)
	if err := ds.Run(Args{Flags: map[string]string{"input": fixture, "output": out2}}); err == nil {
		t.Fatalf("subset write error")
	}
	// read failure: chmod a json file to 000.
	out3 := t.TempDir()
	in3 := t.TempDir()
	b, _ := os.ReadFile(filepath.Join(fixture, "usa-nodes.json"))
	os.WriteFile(filepath.Join(in3, "usa-nodes.json"), b, 0o000)
	_ = os.Chmod(filepath.Join(in3, "usa-nodes.json"), 0o000)
	if err := ds.Run(Args{Flags: map[string]string{"input": in3, "output": out3}}); err == nil {
		t.Fatalf("subset read error")
	}
	b, _ = os.ReadFile(filepath.Join(fixture, "usa-nodes.json"))
	if len(b) == 0 {
		t.Fatalf("fixture read")
	}
	// non-json + directory entries hit the continue branch.
	in4 := t.TempDir()
	os.WriteFile(filepath.Join(in4, "notes.txt"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(in4, "sub"), 0o755)
	os.WriteFile(filepath.Join(in4, "usa-nodes.json"), []byte("[]"), 0o644)
	if err := ds.Run(Args{Flags: map[string]string{"input": in4, "output": t.TempDir()}}); err != nil {
		t.Fatalf("subset mixed dir: %v", err)
	}
	// map command success through filesystem path.
	spec, _ := Find("map")
	if err := spec.Run(Args{Flags: map[string]string{"input": fixture, "output": t.TempDir()}}); err != nil {
		t.Fatalf("map: %v", err)
	}
}
