package commands

import (
	"os"
	"path/filepath"
	"strings"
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
	os.MkdirAll(filepath.Join(out2, "usa-nodes.json"), 0o755)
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
	// Europe map output prefix + dry-run map branch.
	mapOut := t.TempDir()
	euro := t.TempDir()
	ents, _ := os.ReadDir(fixture)
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(fixture, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		n := e.Name()
		if strings.HasPrefix(n, "usa-") {
			n = "europe-" + strings.TrimPrefix(n, "usa-")
		}
		if err := os.WriteFile(filepath.Join(euro, n), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := spec.Run(Args{Flags: map[string]string{"input": euro, "output": mapOut, "map": "europe"}}); err != nil {
		t.Fatalf("map europe: %v", err)
	}
	if _, err := os.Stat(filepath.Join(mapOut, "ets2.geojson")); err != nil {
		t.Fatalf("ets2 output: %v", err)
	}
	if err := spec.Run(Args{DryRun: true, Flags: map[string]string{"input": fixture, "output": t.TempDir()}}); err != nil {
		t.Fatalf("map dry-run: %v", err)
	}
	// P1 parity helpers: Europe prefix, demo graph, parser aliases.
	if gamePrefix("europe") != "ets2" || gamePrefix("usa") != "ats" {
		t.Fatalf("gamePrefix")
	}
	demoOut := t.TempDir()
	graph, _ := Find("graph")
	if err := graph.Run(Args{Flags: map[string]string{"input": fixture, "output": demoOut, "demo": "true"}}); err != nil {
		t.Fatalf("graph demo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(demoOut, "usa-graph-demo.json")); err != nil {
		t.Fatalf("graph demo output: %v", err)
	}
	p, err := Parse([]string{"--includeHidden", "--force", "--dryRun", "--input", "i", "--output", "o"})
	if err != nil || p.Flags["includeHidden"] != "true" || !p.Force || !p.DryRun {
		t.Fatalf("parse bool aliases: %+v err=%v", p, err)
	}
	p, err = Parse([]string{"-force", "--weird=1", "pos", "--dry-run"})
	if err != nil || !p.Force || p.Flags["weird"] != "1" || !p.DryRun || len(p.Positional) != 1 {
		t.Fatalf("parse generic: %+v err=%v", p, err)
	}
}
