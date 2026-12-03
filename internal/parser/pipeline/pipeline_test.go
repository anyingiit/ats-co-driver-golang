package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func goldenArchive(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "..", "assets", "golden", "G-07", "hashfs", "basic.scs")
	if _, err := os.Stat(p); err != nil {
		t.Skipf("golden hashfs fixture missing: %v", err)
	}
	return p
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverArchives(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"base.scs", "def.scs", "dlc_texas.scs", "other.scs", "note.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "dir.scs"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := DiscoverArchives(dir, true)
	if err != nil {
		t.Fatalf("DiscoverArchives: %v", err)
	}
	names := []string{}
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	if strings.Join(names, ",") != "base.scs,def.scs,dlc_texas.scs" {
		t.Fatalf("includeDlc: %v", names)
	}
	got, err = DiscoverArchives(dir, false)
	if err != nil {
		t.Fatalf("DiscoverArchives no dlc: %v", err)
	}
	names = names[:0]
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	if strings.Join(names, ",") != "base.scs,def.scs" {
		t.Fatalf("no dlc: %v", names)
	}
	if _, err := DiscoverArchives(t.TempDir(), true); err == nil {
		t.Fatal("empty dir must error")
	}
	if _, err := DiscoverArchives(filepath.Join(dir, "missing"), true); err == nil {
		t.Fatal("missing dir must error")
	}
}

func TestPickMapName(t *testing.T) {
	cases := []struct {
		paths []string
		want  string
	}{
		{nil, ""},
		{[]string{"map/academy/midwest_town.mbd", "map/usa.mbd"}, "usa"},
		{[]string{"map/usa.mbd", "map/europe.mbd"}, "europe"},
		{[]string{"map/academy/midwest_town.mbd"}, "midwest_town"},
		{[]string{"map/foo.mbd", "map/bar.mbd"}, "bar"},
	}
	for _, c := range cases {
		if got := pickMapName(c.paths); got != c.want {
			t.Fatalf("pickMapName(%v) = %q want %q", c.paths, got, c.want)
		}
	}
}

func TestParseVersionSII(t *testing.T) {
	data := []byte("SiiNunit\n{\nfs_pack_set : _nameless.178.d460 {\n application: ats\n version: \"1.62.2.2\"\n platforms: 1\n}\n}\n")
	version, app := ParseVersionSII(data)
	if version != "1.62.2.2" || app != "ats" {
		t.Fatalf("ats: %q %q", version, app)
	}
	data = []byte("SiiNunit\n{\npack : _nameless.1 {\n application: eut2\n version: \"1.51.1\"\n}\n}")
	if version, app := ParseVersionSII(data); version != "1.51.1" || app != "eut2" {
		t.Fatalf("eut2: %q %q", version, app)
	}
	if version, app := ParseVersionSII([]byte("nothing")); version != "" || app != "" {
		t.Fatalf("empty: %q %q", version, app)
	}
}

func TestRunErrors(t *testing.T) {
	if _, err := Run(Options{InputDir: filepath.Join(t.TempDir(), "missing"), Mode: ModeIcons}); err == nil {
		t.Fatal("missing input dir must error")
	}
	if _, err := Run(Options{InputDir: t.TempDir(), Mode: ModeIcons}); err == nil {
		t.Fatal("no archives must error")
	}
	junk := t.TempDir()
	if err := os.WriteFile(filepath.Join(junk, "base.scs"), []byte("not-a-hashfs"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(Options{InputDir: junk, OutputDir: t.TempDir(), Mode: ModeIcons}); err == nil || !strings.Contains(err.Error(), "open") {
		t.Fatalf("junk archive: %v", err)
	}
	if _, err := Run(Options{InputDir: junk, Mode: "bogus"}); err == nil || !strings.Contains(err.Error(), "invalid mode") {
		t.Fatalf("invalid mode: %v", err)
	}
}

func TestRunIconsGoldenFixture(t *testing.T) {
	in := t.TempDir()
	copyFile(t, goldenArchive(t), filepath.Join(in, "base.scs"))
	out := filepath.Join(t.TempDir(), "out")
	var stages []string
	res, err := Run(Options{
		InputDir: in, OutputDir: out, Mode: ModeIcons,
		Progress: func(stage string, done, total int) { stages = append(stages, stage) },
	})
	if err != nil {
		t.Fatalf("Run icons: %v", err)
	}
	if res.Map != "usa" || res.Archives != 1 || res.Written == 0 {
		t.Fatalf("result: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(out, "icons", "usa-icons.png")); err != nil {
		t.Fatalf("placeholder icon: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "usa-version.txt")); !os.IsNotExist(err) {
		t.Fatalf("version.txt must be omitted without version.sii: %v", err)
	}
	joined := strings.Join(stages, ",")
	if !strings.Contains(joined, "archives") || !strings.Contains(joined, "write") {
		t.Fatalf("progress stages: %v", stages)
	}
}

func TestRunIconsDryRunWritesNothing(t *testing.T) {
	in := t.TempDir()
	copyFile(t, goldenArchive(t), filepath.Join(in, "base.scs"))
	out := filepath.Join(t.TempDir(), "out")
	if _, err := Run(Options{InputDir: in, OutputDir: out, Mode: ModeIcons, DryRun: true}); err != nil {
		t.Fatalf("dryRun: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("dryRun must not create output: %v", err)
	}
}

func TestRunDefsMissingDefErrors(t *testing.T) {
	in := t.TempDir()
	copyFile(t, goldenArchive(t), filepath.Join(in, "base.scs"))
	if _, err := Run(Options{InputDir: in, OutputDir: t.TempDir(), Mode: ModeDefs}); err == nil || !strings.Contains(err.Error(), "parse def") {
		t.Fatalf("defs without def tree: %v", err)
	}
}

// TestRunRealATSDir is the optional P5 real-data parser CLI check.
func TestP1SchemaUIDs(t *testing.T) {
	in := map[string]any{
		"nodes": []any{
			map[string]any{"uid": uint64(0x4c2cd5c0fe1e073c), "forwardItemUid": uint64(0), "x": 1.5},
		},
		"prefabs": []any{
			map[string]any{"uid": uint64(258), "nodeUids": []uint64{1, 255}},
		},
		"plain": []any{map[string]any{"dlcGuard": 3, "originNodeIndex": 0}},
	}
	out := p1Schema(in)
	node := out["nodes"].([]any)[0].(map[string]any)
	if node["uid"] != "4c2cd5c0fe1e073c" {
		t.Fatalf("node uid = %v", node["uid"])
	}
	if node["forwardItemUid"] != "0" {
		t.Fatalf("forwardItemUid = %v", node["forwardItemUid"])
	}
	if node["x"] != 1.5 {
		t.Fatalf("x = %v", node["x"])
	}
	prefab := out["prefabs"].([]any)[0].(map[string]any)
	if prefab["uid"] != "102" {
		t.Fatalf("prefab uid = %v", prefab["uid"])
	}
	uids := prefab["nodeUids"].([]any)
	if uids[0] != "1" || uids[1] != "ff" {
		t.Fatalf("nodeUids = %v", uids)
	}
	plain := out["plain"].([]any)[0].(map[string]any)
	if plain["dlcGuard"] != 3 || plain["originNodeIndex"] != 0 {
		t.Fatalf("plain = %v", plain)
	}
}

func TestRunRealATSDir(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	out := t.TempDir()
	res, err := Run(Options{InputDir: dir, OutputDir: out, Mode: ModeDefs, IncludeDlc: false})
	if err != nil {
		t.Fatalf("real defs: %v", err)
	}
	if res.Version == "" || res.Map != "usa" || res.Application != "ats" {
		t.Fatalf("real result: %+v", res)
	}
	data, err := os.ReadFile(filepath.Join(out, "usa-version.txt"))
	if err != nil || string(data) != res.Version {
		t.Fatalf("version.txt: %q %v (want %q)", data, err, res.Version)
	}
	for _, name := range []string{"usa-countries.json", "usa-companyDefs.json", "usa-prefabDescriptions.json"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
}
