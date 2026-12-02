package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/parser/mapfiles"
	parseroutput "ats-co-driver/internal/parser/output"
)

func w1eRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

// REQ: REQ-PARSER-ASM-001/OUT-001/002; REQ-LIB-046..073
// GOLDEN: PG-14/15 (parser output shape); G-05 (mapdata -> generator byte contract, covered by libs/io/generator suites)
func TestParserW1eMapDataTypedOutput(t *testing.T) {
	fixtureDir := filepath.Join(w1eRepoRoot(t), "docs", "evidence", "golden", "fixtures", "mini-map", "parser")
	md, err := mapdata.LoadAll(fixtureDir)
	if err != nil {
		t.Fatalf("mapdata.LoadAll: %v", err)
	}
	if len(md.Raw) == 0 || len(md.Nodes) == 0 {
		t.Fatalf("typed mapdata empty: raw=%d nodes=%d", len(md.Raw), len(md.Nodes))
	}

	// The parser assembly boundary now returns the formal mapdata carrier.
	doc := make(map[string]any, len(md.Raw))
	for k, v := range md.Raw {
		doc[k] = v
	}
	typed, err := mapfiles.AssembleTyped(doc)
	if err != nil {
		t.Fatalf("mapfiles.Assemble: %v", err)
	}
	if !reflect.DeepEqual(typed.Raw, md.Raw) {
		t.Fatal("Assemble round-trip Raw mismatch")
	}

	// Every parser key is written through mapdata.WriteArrayFile and decodes to
	// the same JSON value (structural byte contract; fixture input is compact).
	outDir := t.TempDir()
	if err := parseroutput.WriteTypedFiles(outDir, "usa", typed); err != nil {
		t.Fatalf("WriteTypedFiles: %v", err)
	}
	written := 0
	for key, want := range md.Raw {
		path := filepath.Join(outDir, "usa-"+key+".json")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing typed output %s: %v", key, err)
		}
		var got any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode typed output %s: %v", key, err)
		}
		// Compare normalized JSON trees (input fixture may be compact).
		var wantNorm any
		wantBytes, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(wantBytes, &wantNorm); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, wantNorm) {
			t.Fatalf("typed output %s differs from parser value", key)
		}
		written++
	}
	if written != len(md.Raw) {
		t.Fatalf("written=%d raw=%d", written, len(md.Raw))
	}
}
