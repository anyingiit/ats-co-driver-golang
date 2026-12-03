package parser

// Real sector sampling (CODRIVER_ATS_DIR set): walk the real archive directory
// tree, locate .base/.aux sector files, and parse a sample with the SEC-full
// parser. Skipped by default (P4 gate does not require local game data).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sector"
	"ats-co-driver/tests/testutil/parsertest"
)

func TestSectorRealArchiveSample(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	archive := ""
	for _, name := range []string{"base_map.scs", "base.scs", "dlc_arizona.scs"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			archive = p
			break
		}
	}
	if archive == "" {
		t.Skip("no ATS archive found")
	}
	a, err := scs.Open(archive)
	if err != nil {
		t.Fatalf("%s: %v", archive, err)
	}
	defer a.Close()
	paths, entries, err := parsertest.WalkArchivePaths(t, a)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	var sectors []string
	for _, p := range paths {
		if strings.HasSuffix(p, ".base") || strings.HasSuffix(p, ".aux") {
			sectors = append(sectors, p)
		}
	}
	t.Logf("archive=%s entries=%d walked=%d sectors=%d", archive, len(a.Entries), len(paths), len(sectors))
	if len(sectors) == 0 {
		t.Skip("no sector files in archive")
	}
	ok, bad := 0, 0
	for i, p := range sectors {
		if i >= 20 {
			break
		}
		data, err := a.ReadEntry(entries[p])
		if err != nil {
			bad++
			continue
		}
		if _, err := sector.ParseSector(data, map[uint64]bool{}); err != nil {
			bad++
			t.Logf("sector %s parse error: %v", p, err)
			continue
		}
		ok++
	}
	t.Logf("sector sample ok=%d bad=%d", ok, bad)
	if ok == 0 {
		t.Fatalf("no real sector parsed (bad=%d)", bad)
	}
}
