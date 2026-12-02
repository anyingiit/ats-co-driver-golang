package parser

import (
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/scs"
)

func openGoldenArchive(t *testing.T, name string) *scs.Archive {
	t.Helper()
	path := filepath.Join("..", "..", "..", "assets", "golden", "G-07", "hashfs", name)
	archive, err := scs.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", name, err)
	}
	t.Cleanup(func() { _ = archive.Close() })
	return archive
}

// TestDefArchiveEntries covers the scs→def Entries adapter (REQ-PARSER-SCS-024/025).
func TestDefArchiveEntries(t *testing.T) {
	basic := openGoldenArchive(t, "basic.scs")
	compressed := openGoldenArchive(t, "compressed-tables.scs")
	entries := def.NewArchiveEntries(basic, compressed)

	files, err := entries.Files("def/sub")
	if err != nil {
		t.Fatalf("Files(def/sub): %v", err)
	}
	if strings.Join(files, ",") != "a.txt,b.txt" {
		t.Fatalf("def/sub files = %v", files)
	}
	subs, err := entries.Subdirectories("def/sub")
	if err != nil {
		t.Fatalf("Subdirectories(def/sub): %v", err)
	}
	if strings.Join(subs, ",") != "nested,deeper" {
		t.Fatalf("def/sub subdirs = %v", subs)
	}
	// Cached listing returns the same ordered view.
	filesAgain, err := entries.Files("def/sub")
	if err != nil || strings.Join(filesAgain, ",") != "a.txt,b.txt" {
		t.Fatalf("cached listing = %v err=%v", filesAgain, err)
	}
	data, err := entries.Read("def/a.txt")
	if err != nil || string(data) != "hello" {
		t.Fatalf("read def/a.txt = %q err=%v", data, err)
	}
	if _, err := entries.Read("def/missing.txt"); err == nil {
		t.Fatal("missing file must fail")
	}
	if _, err := entries.Files("no/such/dir"); err == nil {
		t.Fatal("missing dir must fail")
	}
	if _, err := entries.Subdirectories("no/such/dir"); err == nil {
		t.Fatal("missing subdirectory dir must fail")
	}
	// A single archive still works as an Entries view.
	single := def.NewArchiveEntries(compressed)
	if data, err := single.Read("def/z.txt"); err != nil || string(data) != "zlib hello" {
		t.Fatalf("single archive read = %q err=%v", data, err)
	}
}

// TestDefSmallExportedAPI covers the frozen helper surface used by ASM/mapfiles.
func TestDefSmallExportedAPI(t *testing.T) {
	parsed, err := def.ParseSII([]byte("SiiNunit { unit_city : .city { name: \"Austin\" } }"))
	if err != nil {
		t.Fatalf("ParseSII: %v", err)
	}
	if parsed["unitCity"] == nil {
		t.Fatalf("ParseSII result = %v", parsed)
	}
	if err := def.ValidateDirs(func(dir string) bool { return dir != "def/world" }); err == nil {
		t.Fatal("ValidateDirs must fail for a missing dir")
	}
	if err := def.ValidateDirs(func(string) bool { return true }); err != nil {
		t.Fatalf("ValidateDirs: %v", err)
	}
	if len(def.RequiredDirs) != 4 {
		t.Fatalf("RequiredDirs = %v", def.RequiredDirs)
	}
	if len(def.DefDataKeys) != 10 {
		t.Fatalf("DefDataKeys = %v", def.DefDataKeys)
	}

	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	// Ordered API (values/map/range/has) and set/uid-map helpers.
	if len(result.Countries.Values()) != 2 || len(result.Countries.AsMap()) != 2 {
		t.Fatalf("countries view mismatch")
	}
	var visited int
	result.Countries.Range(func(_ string, _ *def.Country) bool { visited++; return false })
	if visited != 1 {
		t.Fatalf("Range early stop visited = %d", visited)
	}
	if !result.Companies.Has("foo") || result.Companies.Has("nope") {
		t.Fatal("Ordered Has mismatch")
	}
	if !result.Vegetation.Has("v4") || !result.Vegetation.Has("v5") || result.Vegetation.Has("v1") {
		t.Fatal("TokenSet Has mismatch")
	}
	if len(result.Viewpoints.UIDs()) != 3 {
		t.Fatalf("UIDNames UIDs = %v", result.Viewpoints.UIDs())
	}
	if _, ok := result.Viewpoints.Get(0x57AFB0841BAC0000); !ok {
		t.Fatal("UIDNames Get failed")
	}
}
