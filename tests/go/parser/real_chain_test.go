package parser

// Real parser full-chain smoke (CODRIVER_ATS_DIR): def + sectors + ASM + 25/10
// output into a temp dir. Skipped by default.

import (
	"os"
	"testing"

	"ats-co-driver/tests/testutil/parsertest"
)

func TestParserRealFullChain(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	res, err := parsertest.RunRealChain(t, dir)
	if err != nil {
		t.Fatalf("real chain: %v", err)
	}
	t.Logf("archives=%d entries=%d def{cities=%d prefabs=%d ferries=%d} sectors=%d items=%d nodes=%d mapKeys=%d pois=%d written=%d out=%s",
		res.Archives, res.Entries, res.DefCities, res.DefPrefabs, res.DefFerries,
		res.SectorFiles, res.SectorItems, res.SectorNodes, res.MapKeys, res.POIs, res.WrittenFiles, res.OutDir)
	if res.WrittenFiles == 0 || res.MapKeys == 0 {
		t.Fatal("empty parser assembly")
	}
}
