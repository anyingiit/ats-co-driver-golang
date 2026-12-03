package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withToolsIO(t *testing.T) (*bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	oldOut, oldErr := stdoutW, stderrW
	out, errb := &bytes.Buffer{}, &bytes.Buffer{}
	stdoutW, stderrW = out, errb
	t.Cleanup(func() { stdoutW, stderrW = oldOut, oldErr })
	return out, errb
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func goldenHashfsFixture(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "assets", "golden", "G-07", "hashfs", "basic.scs")
	if _, err := os.Stat(p); err != nil {
		t.Skipf("golden hashfs fixture missing: %v", err)
	}
	return p
}

func goldenMiniParser(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "assets", "golden", "fixtures", "mini-map", "parser")
	if _, err := os.Stat(p); err != nil {
		t.Skipf("mini-map parser fixture missing: %v", err)
	}
	return p
}

func writeIconPNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunParserToolHelpAndErrors(t *testing.T) {
	out, errb := withToolsIO(t)
	if code := runParserTool(nil); code != 0 || !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("help: code=%d out=%q", code, out.String())
	}
	out.Reset()
	errb.Reset()
	if code := runParserTool([]string{"-i", "x"}); code != 1 || !strings.Contains(errb.String(), "-o/--outputDir") {
		t.Fatalf("missing output: code=%d err=%q", code, errb.String())
	}
	errb.Reset()
	if code := runParserTool([]string{"-i", "x", "-o", "y", "-m", "bogus"}); code != 1 || !strings.Contains(errb.String(), "invalid mode") {
		t.Fatalf("bad mode: code=%d err=%q", code, errb.String())
	}
	errb.Reset()
	if code := runParserTool([]string{"-i", filepath.Join(t.TempDir(), "missing"), "-o", t.TempDir()}); code != 1 || !strings.Contains(errb.String(), "parser:") {
		t.Fatalf("missing dir: code=%d err=%q", code, errb.String())
	}
	errb.Reset()
	if code := runParserTool([]string{"-i", "x", "-o", "y", "--bogus"}); code != 1 {
		t.Fatalf("unknown flag: code=%d", code)
	}
}

func TestRunParserToolGoldenIconsAndDryRun(t *testing.T) {
	out, _ := withToolsIO(t)
	in := t.TempDir()
	data, err := os.ReadFile(goldenHashfsFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(in, "base.scs"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(t.TempDir(), "parser-out")
	if code := runParserTool([]string{"-i", in, "-o", outDir, "-m", "icons"}); code != 0 {
		t.Fatalf("icons: code=%d out=%q err=%q", code, out.String(), "")
	}
	if !strings.Contains(out.String(), "done.") || !strings.Contains(out.String(), "%") {
		t.Fatalf("icons stdout: %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "icons", "usa-icons.png")); err != nil {
		t.Fatalf("icons output: %v", err)
	}
	// dryRun: parse runs, nothing is written.
	out.Reset()
	dryOut := filepath.Join(t.TempDir(), "dry-out")
	if code := runParserTool([]string{"-i", in, "-o", dryOut, "-m", "icons", "--dryRun"}); code != 0 {
		t.Fatalf("dryRun: code=%d", code)
	}
	if !strings.Contains(out.String(), "dry run complete.") {
		t.Fatalf("dryRun stdout: %q", out.String())
	}
	if _, err := os.Stat(dryOut); !os.IsNotExist(err) {
		t.Fatalf("dryRun must not write output: %v", err)
	}
}

func TestBridgeGeneratorArgs(t *testing.T) {
	got := bridgeGeneratorArgs([]string{"-m", "usa", "-i", "in", "-o", "out", "--type", "geojson", "--dry-run"})
	want := "--map usa --input in --output out --type geojson --dry-run"
	if strings.Join(got, " ") != want {
		t.Fatalf("bridged = %q want %q", strings.Join(got, " "), want)
	}
	got = bridgeGeneratorArgs([]string{"--inputDir", "p", "--outputDir", "g", "--map", "europe"})
	if strings.Join(got, " ") != "--input p --output g --map europe" {
		t.Fatalf("long aliases: %v", got)
	}
	got = bridgeGeneratorArgs([]string{"-m"})
	if strings.Join(got, " ") != "--map " {
		t.Fatalf("missing value: %v", got)
	}
}

func TestBridgeSpritesheetInput(t *testing.T) {
	parserDir := filepath.Join(t.TempDir(), "parser")
	if err := os.MkdirAll(filepath.Join(parserDir, "icons"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := bridgeSpritesheetInput([]string{"--input", parserDir, "--output", "o"})
	if got[1] != filepath.Join(parserDir, "icons") {
		t.Fatalf("input = %q", got[1])
	}
	empty := t.TempDir()
	got = bridgeSpritesheetInput([]string{"--input", empty, "--output", "o"})
	if got[1] != empty {
		t.Fatalf("no icons dir: %q", got[1])
	}
	got = bridgeSpritesheetInput([]string{"--output", "o"})
	if strings.Join(got, " ") != "--output o" {
		t.Fatalf("no input: %v", got)
	}
}

func TestFinalizeGeneratorOutputs(t *testing.T) {
	outDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outDir, "graph.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	finalizeGeneratorOutputs("graph", []string{"--map", "usa", "--output", outDir})
	if _, err := os.Stat(filepath.Join(outDir, "usa-graph.json")); err != nil {
		t.Fatalf("graph rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "graph.json")); !os.IsNotExist(err) {
		t.Fatal("graph.json must be renamed away")
	}
	euDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(euDir, "map.geojson"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	finalizeGeneratorOutputs("map", []string{"--map", "europe", "--output", euDir})
	if _, err := os.Stat(filepath.Join(euDir, "ets2.geojson")); err != nil {
		t.Fatalf("ets2 rename: %v", err)
	}
	// Missing source is a no-op.
	finalizeGeneratorOutputs("graph", []string{"--output", t.TempDir()})
	finalizeGeneratorOutputs("unknown", []string{"--output", t.TempDir()})
}

func TestRunGeneratorToolLauncherContract(t *testing.T) {
	t.Setenv("CODRIVER_LAUNCHER_TOOLS", "1")
	out, errb := withToolsIO(t)
	parserDir := filepath.Join(t.TempDir(), "parser")
	copyTree(t, goldenMiniParser(t), parserDir)
	genDir := filepath.Join(t.TempDir(), "gen")
	if code := runGeneratorTool([]string{"graph", "-m", "usa", "-i", parserDir, "-o", genDir}); code != 0 {
		t.Fatalf("graph: code=%d out=%q err=%q", code, out.String(), errb.String())
	}
	if _, err := os.Stat(filepath.Join(genDir, "usa-graph.json")); err != nil {
		t.Fatalf("usa-graph.json: %v", err)
	}
	if code := runGeneratorTool([]string{"map", "-m", "usa", "-i", parserDir, "-o", genDir, "--type", "geojson"}); code != 0 {
		t.Fatalf("map: code=%d out=%q err=%q", code, out.String(), errb.String())
	}
	if _, err := os.Stat(filepath.Join(genDir, "ats.geojson")); err != nil {
		t.Fatalf("ats.geojson: %v", err)
	}
	writeIconPNG(t, filepath.Join(parserDir, "icons", "icon.png"))
	spriteDir := filepath.Join(t.TempDir(), "sprites")
	if code := runGeneratorTool([]string{"spritesheet", "-m", "usa", "-i", parserDir, "-o", spriteDir}); code != 0 {
		t.Fatalf("spritesheet: code=%d out=%q err=%q", code, out.String(), errb.String())
	}
	if _, err := os.Stat(filepath.Join(spriteDir, "sprites.json")); err != nil {
		t.Fatalf("sprites.json: %v", err)
	}
}

// TestRunGeneratorToolDefaultNaming locks the standalone tools CLI contract:
// without the launcher marker the P4 names (graph.json) are kept, so the
// generator integration tests and P5 harness see the documented CLI surface.
func TestRunGeneratorToolDefaultNaming(t *testing.T) {
	old, had := os.LookupEnv("CODRIVER_LAUNCHER_TOOLS")
	os.Unsetenv("CODRIVER_LAUNCHER_TOOLS")
	t.Cleanup(func() {
		if had {
			os.Setenv("CODRIVER_LAUNCHER_TOOLS", old)
		}
	})
	_, _ = withToolsIO(t)
	parserDir := filepath.Join(t.TempDir(), "parser")
	copyTree(t, goldenMiniParser(t), parserDir)
	outDir := filepath.Join(t.TempDir(), "gen")
	if code := runGeneratorTool([]string{"graph", "--input", parserDir, "--output", outDir}); code != 0 {
		t.Fatalf("graph: code=%d", code)
	}
	if _, err := os.Stat(filepath.Join(outDir, "graph.json")); err != nil {
		t.Fatalf("standalone graph.json missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "usa-graph.json")); !os.IsNotExist(err) {
		t.Fatalf("standalone CLI must not use the launcher rename: %v", err)
	}
}

func TestRunGeneratorToolHelpAndUnknown(t *testing.T) {
	out, errb := withToolsIO(t)
	if code := runGeneratorTool(nil); code != 1 {
		t.Fatalf("no args: code=%d", code)
	}
	if code := runGeneratorTool([]string{"--help"}); code != 0 || !strings.Contains(out.String(), "commands:") {
		t.Fatalf("help: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := runGeneratorTool([]string{"nope"}); code != 1 || !strings.Contains(errb.String(), "unknown command") {
		t.Fatalf("unknown: code=%d err=%q", code, errb.String())
	}
}
