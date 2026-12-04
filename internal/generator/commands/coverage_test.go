package commands

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}
func fixtureDir() string {
	return filepath.Join(repoRoot(), "assets", "golden", "fixtures", "mini-map", "parser")
}
func resourcesDir() string {
	return filepath.Join(repoRoot(), "assets", "generator-resources")
}

func TestInternalCommandsCoverage(t *testing.T) {
	for _, s := range All() {
		if err := s.Run(Args{Flags: map[string]string{}}); err == nil {
			t.Fatalf("%s missing input", s.Name)
		}
	}
	if _, ok := Find("nope"); ok {
		t.Fatalf("find unknown")
	}
	// error paths: bad input for every loader-based command.
	for _, name := range []string{"map", "graph", "roundabouts", "extra-labels", "footprints", "contours", "achievements", "search", "prefab-curves"} {
		spec, _ := Find(name)
		if err := spec.Run(Args{Flags: map[string]string{"input": filepath.Join(t.TempDir(), "missing"), "output": t.TempDir()}}); err == nil {
			t.Fatalf("%s bad input", name)
		}
	}
	// output path invalid (parent is a file).
	block := filepath.Join(t.TempDir(), "blocked")
	os.WriteFile(block, []byte("x"), 0o644)
	for _, name := range []string{"map", "graph", "roundabouts", "extra-labels", "footprints", "contours", "achievements", "search", "prefab-curves"} {
		spec, _ := Find(name)
		if err := spec.Run(Args{Flags: map[string]string{"input": fixtureDir(), "output": block}}); err == nil {
			t.Fatalf("%s write error expected", name)
		}
	}
	// spritesheet error paths.
	sp, _ := Find("spritesheet")
	if err := sp.Run(Args{Flags: map[string]string{"input": filepath.Join(t.TempDir(), "missing")}}); err == nil {
		t.Fatalf("bad icon dir")
	}
	empty := t.TempDir()
	if err := sp.Run(Args{Flags: map[string]string{"input": empty, "output": t.TempDir()}}); err == nil {
		t.Fatalf("empty icon dir must error")
	}
	bad := t.TempDir()
	os.WriteFile(filepath.Join(bad, "x.png"), []byte("not-png"), 0o644)
	if err := sp.Run(Args{Flags: map[string]string{"input": bad, "output": t.TempDir()}}); err == nil {
		t.Fatalf("bad png")
	}
	// "<input>/icons" is used as the icon directory when it exists (the game's PPD output lays icons
	// out that way), so the resolved dir must follow the subdirectory instead of the parent.
	nested := t.TempDir()
	icons := filepath.Join(nested, "icons")
	if err := os.MkdirAll(icons, 0o755); err != nil {
		t.Fatal(err)
	}
	copyIcon := func(name string) {
		src := filepath.Join(repoRoot(), "assets", "icons", name)
		data, err := os.ReadFile(src)
		if err != nil {
			t.Skipf("fixture icon %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(icons, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyIcon("icon-1024.png")
	copyIcon("raw.png")
	copyIcon("codriver.ico")
	outNested := t.TempDir()
	if err := sp.Run(Args{Flags: map[string]string{"input": nested, "output": outNested}}); err != nil {
		t.Fatalf("icons subdirectory: %v", err)
	}
	if entries, _ := os.ReadDir(outNested); len(entries) == 0 {
		t.Fatal("icons subdirectory produced no output")
	}
	// ets2/errors.
	ev, _ := Find("ets2-villages")
	if err := ev.Run(Args{Flags: map[string]string{"input": filepath.Join(t.TempDir(), "missing")}}); err == nil {
		t.Fatalf("missing csv")
	}
	badcsv := filepath.Join(t.TempDir(), "v.csv")
	os.WriteFile(badcsv, []byte("h;h;h;h;h\na;b;bad;0;0;x\n"), 0o644)
	if err := ev.Run(Args{Flags: map[string]string{"input": badcsv, "output": t.TempDir()}}); err == nil {
		t.Fatalf("bad csv row")
	}
	// data-subset error.
	ds, _ := Find("data-subset")
	if err := ds.Run(Args{Flags: map[string]string{"input": filepath.Join(t.TempDir(), "missing")}}); err == nil {
		t.Fatalf("missing subset input")
	}
	blockInput := filepath.Join(t.TempDir(), "f")
	os.WriteFile(blockInput, []byte("x"), 0o644)
	if err := ds.Run(Args{Flags: map[string]string{"input": blockInput}}); err == nil {
		t.Fatalf("subset input file error")
	}
	// graphMaps service areas + empty.
	g, s := graphMaps(nil)
	if len(g) != 0 || len(s) != 0 {
		t.Fatalf("nil graph maps")
	}
	// Args helpers / Parse edge cases.
	a := Args{Flags: map[string]string{"output": "o"}}
	if a.outDir() != "o" || a.OutDir() != "o" || a.Input() != "" {
		t.Fatalf("args helpers")
	}
	if a.flag("x", "d") != "d" || a.mapName() != "usa" {
		t.Fatalf("flag helpers")
	}
	if _, err := Parse([]string{"--input"}); err != nil {
		t.Fatalf("parse err=%v", err)
	}
	p, _ := Parse([]string{"--flag=1", "--force", "pos", "--input", "i"})
	if p.Flags["flag"] != "1" || !p.Force || len(p.Positional) != 1 {
		t.Fatalf("parse=%+v", p)
	}
}
