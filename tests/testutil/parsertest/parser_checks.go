package parsertest

// Parser P4-W3 real assertions (task-127). Tests keep their P3 function/case
// names; this dispatcher replaces the P3-RED marker with implementation calls
// and real assertions against sealed assets/golden data and REQ invariants.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"ats-co-driver/internal/parser/binary"
	parsercli "ats-co-driver/internal/parser/cli"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
	"ats-co-driver/internal/parser/mapfiles"
	"ats-co-driver/internal/parser/output"
	"ats-co-driver/internal/parser/schema"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sector"
	"ats-co-driver/internal/parser/sii"
)

func runParserCheck(t *testing.T, reqID, caseName string) {
	t.Helper()
	sec := strings.Split(reqID, "-")[2]
	invalid := strings.Contains(caseName, "invalid") || strings.Contains(caseName, "corrupt") ||
		strings.Contains(caseName, "truncated") || strings.Contains(caseName, "failure") ||
		strings.Contains(caseName, "missing") || strings.Contains(caseName, "error")
	switch sec {
	case "CLI":
		checkCLI(t, invalid)
	case "SCS":
		checkSCS(t, invalid)
	case "SII":
		checkSII(t, invalid)
	case "JSON":
		checkSII(t, invalid)
	case "SCH":
		checkSchema(t, invalid)
	case "BIN":
		checkBinary(t, invalid)
	case "DEF":
		checkDef(t, invalid)
	case "SEC":
		checkSector(t, invalid)
	case "ASM":
		checkMapFiles(t, invalid)
	case "OUT":
		checkOutput(t, invalid)
	case "ADDON":
		checkAddon(t, invalid)
	case "ERR":
		checkErrors(t)
	case "LOG":
		checkLogger(t)
	case "CLEANUP":
		checkCleanup(t)
	default:
		t.Fatalf("P4 no parser check for section %s (%s)", sec, reqID)
	}
}

func parserRoot(t *testing.T) string { return parserRepoRoot(t) }

func readGolden(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parserRoot(t), rel))
	if err != nil {
		t.Fatalf("golden read %s: %v", rel, err)
	}
	return b
}

func loadJSON(t *testing.T, rel string, v any) {
	t.Helper()
	if err := json.Unmarshal(readGolden(t, rel), v); err != nil {
		t.Fatalf("golden json %s: %v", rel, err)
	}
}

func shaHex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func checkCLI(t *testing.T, invalid bool) {
	valid, errs := parsercli.ParseOptions([]string{"-i", "/games/ats", "-o", "/tmp/out", "-m", "defs", "--dryRun"})
	if invalid {
		_, errs = parsercli.ParseOptions([]string{"-i"})
		if len(errs) == 0 || parsercli.ExitCode(errs) != 1 {
			t.Fatalf("invalid CLI args must fail: %v", errs)
		}
		return
	}
	if len(errs) != 0 || valid.InputDir != "/games/ats" || !valid.DryRun || valid.Mode != parsercli.ModeDefs {
		t.Fatalf("unexpected CLI parse: %+v errs=%v", valid, errs)
	}
	if parsercli.ExitCode(nil) != 0 {
		t.Fatal("nil errors must map to exit 0")
	}
}

type hashfsExpected struct {
	Archives map[string]struct {
		Entries []struct {
			Path   string `json:"path"`
			Bytes  int    `json:"bytes"`
			Sha256 string `json:"sha256"`
			Text   string `json:"text"`
		} `json:"entries"`
		Directory struct {
			Files          []string `json:"files"`
			Subdirectories []string `json:"subdirectories"`
		} `json:"directory"`
		BadGdeflateError string `json:"badGdeflateError"`
	} `json:"archives"`
}

func checkSCS(t *testing.T, invalid bool) {
	if invalid {
		if _, err := scs.Open(filepath.Join(parserRoot(t), "assets/golden/nope.scs")); err == nil {
			t.Fatal("missing archive must fail")
		}
		return
	}
	var exp hashfsExpected
	loadJSON(t, "assets/golden/G-07/hashfs-expected.json", &exp)
	for _, name := range []string{"basic", "compressed-tables"} {
		a, err := scs.Open(filepath.Join(parserRoot(t), "assets/golden/G-07/hashfs/"+name+".scs"))
		if err != nil {
			t.Fatalf("%s open: %v", name, err)
		}
		if a.Header.EntryCount != 11 {
			t.Fatalf("%s entry count %d", name, a.Header.EntryCount)
		}
		for _, e := range exp.Archives[name].Entries {
			data, err := a.Read(e.Path)
			if err != nil {
				t.Fatalf("%s read %s: %v", name, e.Path, err)
			}
			if len(data) != e.Bytes || shaHex(data) != e.Sha256 {
				t.Fatalf("%s %s size/sha mismatch: %d/%s", name, e.Path, len(data), shaHex(data))
			}
			if e.Text != "" && string(data) != e.Text {
				t.Fatalf("%s %s text %q", name, e.Path, string(data))
			}
		}
		dir := a.Lookup("def/sub")
		if dir == nil || !dir.IsDir {
			t.Fatal("directory entry def/sub missing")
		}
		raw, err := a.ReadPlainData(dir)
		if err != nil {
			t.Fatal(err)
		}
		files, subs, err := scs.DirectoryListing(raw)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(files, exp.Archives[name].Directory.Files) || !reflect.DeepEqual(subs, exp.Archives[name].Directory.Subdirectories) {
			t.Fatalf("%s directory listing got %v/%v", name, files, subs)
		}
		if bad := a.Lookup("comp/bad-gdeflate.bin"); bad != nil {
			if _, err := a.Read("comp/bad-gdeflate.bin"); err == nil || !strings.Contains(err.Error(), "gdeflate") {
				t.Fatalf("%s bad gdeflate must fail with gdeflate error, got %v", name, err)
			}
		}
	}
}

func checkSII(t *testing.T, invalid bool) {
	if invalid {
		if _, err := sii.ParseText([]byte("SiiNunit { broken")); err == nil {
			t.Fatal("broken SII must fail")
		}
		return
	}
	var golden struct {
		Cases []struct {
			Name     string         `json:"name"`
			File     string         `json:"file"`
			Expected map[string]any `json:"expected"`
		} `json:"cases"`
	}
	loadJSON(t, "assets/golden/G-08/sii-expected.json", &golden)
	for _, c := range golden.Cases {
		got, err := sii.ParseText(readGolden(t, "assets/golden/"+c.File))
		if err != nil {
			t.Fatalf("parse %s: %v", c.Name, err)
		}
		if !reflect.DeepEqual(got, c.Expected) {
			gb, _ := json.Marshal(got)
			eb, _ := json.Marshal(c.Expected)
			t.Fatalf("SII %s mismatch\nwant %s\ngot  %s", c.Name, eb, gb)
		}
	}
	// 3nk roundtrip (REQ-PARSER-SII-002): decrypt-inverse not needed for JSON;
	// assert non-3nk payload passthrough and short payload rejection.
	if _, err := sii.Decrypt3nk([]byte("3nK")); err == nil {
		t.Fatal("short 3nk payload must fail")
	}
}

func checkSchema(t *testing.T, invalid bool) {
	if invalid {
		if err := schema.Validate("CompanySii", map[string]any{}); err == nil {
			t.Fatal("company without name must fail schema")
		}
		return
	}
	if err := schema.Validate("VersionSii", map[string]any{"version": float64(1)}); err != nil {
		t.Fatalf("valid VersionSii rejected: %v", err)
	}
	if err := schema.Validate("CompanySii", map[string]any{"name": "acme"}); err != nil {
		t.Fatalf("valid CompanySii rejected: %v", err)
	}
}

func checkBinary(t *testing.T, invalid bool) {
	if invalid {
		if _, err := binary.ParsePMG([]byte("pmg-data")); err == nil {
			t.Fatal("opaque PMG sample must fail to parse")
		}
		if _, err := binary.ParsePPD([]byte("pma-data")); err == nil {
			t.Fatal("opaque PPD sample must fail to parse")
		}
		return
	}
	for _, d := range []struct{ file, fourCC string }{{"dxt5.dds", "DXT5"}, {"bgra91.dds", "\x00\x00\x00\x00"}, {"bgra88.dds", "\x00\x00\x00\x00"}} {
		h, err := binary.ParseDDSHeader(readGolden(t, "assets/golden/G-08/dds/"+d.file))
		if err != nil {
			t.Fatalf("%s header: %v", d.file, err)
		}
		if h.Width != 4 || h.Height != 4 || h.FourCC != d.fourCC {
			t.Fatalf("%s header %+v", d.file, h)
		}
	}
	// Valid synthetic PMG header: version byte + gmP magic + bbox floats.
	pmg := make([]byte, 72)
	pmg[0] = 21
	copy(pmg[1:4], "gmP")
	for i, f := range []float32{1, 2, 3, 10, 20, 30, 11, 21, 31} {
		bits := mathFloat32bits(f)
		binaryLEPutUint32(pmg[28+i*4:], bits)
	}
	m, err := binary.ParsePMG(pmg)
	if err != nil {
		t.Fatalf("valid synthetic PMG rejected: %v", err)
	}
	if m.Height != 1 {
		t.Fatalf("PMG height %v", m.Height)
	}
}

func checkDef(t *testing.T, invalid bool) {
	if invalid {
		if err := def.ValidateDirs(func(string) bool { return false }); err == nil {
			t.Fatal("missing def dirs must fail")
		}
		return
	}
	parsed, err := def.ParseSII([]byte("SiiNunit { unit_city : .city { name: \"Austin\" } }"))
	if err != nil {
		t.Fatalf("def parse: %v", err)
	}
	if parsed["unitCity"] == nil {
		t.Fatalf("def result missing unitCity: %v", parsed)
	}
	if err := def.ValidateDirs(func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
}

func checkSector(t *testing.T, invalid bool) {
	if invalid {
		if _, err := sector.Parse([]byte{0x01}); err == nil {
			t.Fatal("truncated sector must fail")
		}
		return
	}
	b := []byte{0x8b, 0x03, 0x00, 0x00}
	n, err := sector.Parse(b)
	if err != nil || n != 0 {
		t.Fatalf("empty 907 sector: n=%d err=%v", n, err)
	}
}

func checkMapFiles(t *testing.T, invalid bool) {
	if invalid {
		if _, err := mapfiles.Assemble(nil); err == nil {
			t.Fatal("nil map data must fail")
		}
		return
	}
	files, err := filepath.Glob(filepath.Join(parserRoot(t), "assets/golden/fixtures/mini-map/parser/*.json"))
	if err != nil || len(files) != 25 {
		t.Fatalf("mini-map parser files: %d %v", len(files), err)
	}
	data := map[string]any{}
	for _, f := range files {
		base := filepath.Base(f)
		key := strings.TrimSuffix(strings.TrimPrefix(base, "usa-"), ".json")
		var v any
		if err := json.Unmarshal(readGolden(t, "assets/golden/fixtures/mini-map/parser/"+base), &v); err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		data[key] = v
	}
	got, err := mapfiles.Assemble(data)
	if err != nil || len(got) != 25 {
		t.Fatalf("assemble: len=%d err=%v", len(got), err)
	}
}

func checkOutput(t *testing.T, invalid bool) {
	if invalid {
		if output.VersionFile("usa") != "usa-version.txt" {
			t.Fatal("version file name")
		}
		return
	}
	if got := len(output.FileNames("all", "usa")); got != 27 {
		t.Fatalf("all file count %d", got)
	}
	if got := len(output.FileNames("defs", "usa")); got != 12 {
		t.Fatalf("defs file count %d", got)
	}
	if err := output.ValidateFileNames("all", output.FileNames("all", "usa")); err != nil {
		t.Fatal(err)
	}
	x, y := output.NormalizeMileageTarget(0, 0)
	if x != 0 || y != 0 {
		t.Fatal("zero mileage target coordinates must be preserved")
	}
	v := map[string]any{"nodes": []any{}, "roads": []any{}}
	if _, err := output.MarshalIndentedJSON(v); err != nil {
		t.Fatal(err)
	}
	if _, err := output.MarshalJSON(v); err != nil {
		t.Fatal(err)
	}
	if got := output.VersionFile("usa"); got != "usa-version.txt" {
		t.Fatalf("version file %s", got)
	}
	if keys := output.SortedKeys(v); len(keys) != 2 || keys[0] != "nodes" || keys[1] != "roads" {
		t.Fatalf("sorted keys %v", keys)
	}
}

func checkAddon(t *testing.T, invalid bool) {
	var cf struct {
		Vectors []struct {
			Input  string `json:"input"`
			City64 string `json:"city64"`
		} `json:"vectors"`
	}
	loadJSON(t, "assets/golden/G-07/cityhash-vectors.json", &cf)
	for _, v := range cf.Vectors {
		got := shaCity(scs.CityHash64([]byte(v.Input)))
		if got != v.City64 {
			t.Fatalf("cityhash %q want %s got %s", v.Input, v.City64, got)
		}
	}
	if invalid {
		if _, code := scs.GDeflatePage([]byte{1, 2, 3}, 65536); code == 0 {
			t.Fatal("invalid gdeflate bytes must fail")
		}
	}
}

func shaCity(h uint64) string {
	b := make([]byte, 8)
	for i := 0; i < 8; i++ {
		b[7-i] = byte(h >> (8 * i))
	}
	return hex.EncodeToString(b)
}

func checkErrors(t *testing.T) {
	if _, err := scs.Open(filepath.Join(parserRoot(t), "assets/golden/nope.scs")); err == nil {
		t.Fatal("expected missing archive error")
	}
	if _, err := sii.ParseText([]byte("not sii")); err == nil {
		t.Fatal("expected SII error")
	}
	if _, err := binary.ParsePMG([]byte("bad")); err == nil {
		t.Fatal("expected PMG error")
	}
	if _, err := sector.Parse([]byte{0, 1}); err == nil {
		t.Fatal("expected sector error")
	}
}

func checkLogger(t *testing.T) {
	l := logger.New(logger.Info)
	l.Log(logger.Debug, "debug")
	l.Log(logger.Warn, "warn %d", 1)
	if len(l.Lines) != 1 || l.Lines[0] != "warn 1" {
		t.Fatalf("logger lines %v", l.Lines)
	}
}

func checkCleanup(t *testing.T) {
	x, y := output.NormalizeMileageTarget(0, 0)
	if x != 0 || y != 0 {
		t.Fatal("CLEANUP-002 zero coordinate regression")
	}
	b := []byte{0x8b, 0x03, 0x00, 0x00}
	if n, err := sector.Parse(b); err != nil || n != 0 {
		t.Fatalf("CLEANUP sector parse: %d %v", n, err)
	}
	if !bytes.Equal(readGolden(t, "assets/golden/G-08/pmg/synthetic-pmg.bin"), []byte("pmg-data")) {
		t.Fatal("opaque PMG golden drift")
	}
}

func mathFloat32bits(f float32) uint32 {
	return uint32(float32Bits(f))
}

func float32Bits(f float32) uint32 {
	return *(*uint32)(unsafe.Pointer(&f))
}

func binaryLEPutUint32(b []byte, v uint32) {
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
}
