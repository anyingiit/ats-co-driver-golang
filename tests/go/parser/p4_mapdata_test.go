package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"ats-co-driver/internal/generator/geojson"
	genloader "ats-co-driver/internal/generator/loader"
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

func loadParserFixtureDoc(t *testing.T, dir string) map[string]any {
	t.Helper()
	doc := map[string]any{}
	for _, key := range append(append([]string{}, parseroutput.MapDataKeys...), parseroutput.DefDataKeys...) {
		path := filepath.Join(dir, "usa-"+key+".json")
		body, err := os.ReadFile(path)
		if err != nil {
			continue // optional/partial fixture key
		}
		var list []any
		if err := json.Unmarshal(body, &list); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		doc[key] = list
	}
	return doc
}

// REQ: REQ-PARSER-ASM-001/OUT-001/002; REQ-LIB-046..073
// GOLDEN: PG-14/15 (parser output shape); G-05 (mapdata -> generator byte contract)
func TestParserW1eMapDataTypedOutput(t *testing.T) {
	fixtureDir := filepath.Join(w1eRepoRoot(t), "docs", "evidence", "golden", "fixtures", "mini-map", "parser")
	doc := loadParserFixtureDoc(t, fixtureDir)
	if len(doc) == 0 {
		t.Fatal("empty parser fixture document")
	}

	// Assembly boundary returns the formal mapdata carrier, not a temporary
	// parser document type.
	typed, err := mapfiles.AssembleTyped(doc)
	if err != nil {
		t.Fatalf("mapfiles.AssembleTyped: %v", err)
	}
	if len(typed.Raw) != len(doc) {
		t.Fatalf("typed Raw keys=%d doc=%d", len(typed.Raw), len(doc))
	}

	// Every parser key is written through mapdata.WriteArrayFile; JSON values
	// must round-trip exactly (structural; fixture input is compact).
	outDir := t.TempDir()
	if err := parseroutput.WriteTypedFiles(outDir, "usa", typed); err != nil {
		t.Fatalf("WriteTypedFiles: %v", err)
	}
	for key, want := range doc {
		path := filepath.Join(outDir, "usa-"+key+".json")
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing typed output %s: %v", key, err)
		}
		var got any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode typed output %s: %v", key, err)
		}
		wantBytes, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var wantNorm any
		if err := json.Unmarshal(wantBytes, &wantNorm); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, wantNorm) {
			t.Fatalf("typed output %s differs from parser value", key)
		}
	}

	// Full chain: typed parser output -> mapdata loader -> generator features
	// (generator switched to mapdata in W4b).
	loaded, err := genloader.Load(outDir, "usa", genloader.Options{})
	if err != nil {
		t.Fatalf("generator loader from typed parser output: %v", err)
	}
	features, err := geojson.MapFeatureCollection(loaded)
	if err != nil {
		t.Fatalf("generator MapFeatureCollection: %v", err)
	}
	if len(features) == 0 {
		t.Fatal("parser->mapdata->generator produced no features")
	}
	_ = mapdata.AllKeys // mapdata is the single schema authority for the key set
}
