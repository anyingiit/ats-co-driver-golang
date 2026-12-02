package parsertest

// Real parser full-chain driver (test/diagnostic; writes only temp output).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/mapfiles"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sector"
)

type RealChainResult struct {
	Archives     int
	Entries      int
	DefCities    int
	DefPrefabs   int
	DefFerries   int
	SectorFiles  int
	SectorItems  int
	SectorNodes  int
	MapKeys      int
	POIs         int
	WrittenFiles int
	OutDir       string
}

// RunRealChain opens local ATS archives, runs def.Parse + sector parsing +
// mapfiles.PostProcess + WriteAssembly into a temp dir. The caller owns no data;
// output paths are reported for diagnostics only.
func RunRealChain(t *testing.T, dir string) (*RealChainResult, error) {
	t.Helper()
	res := &RealChainResult{}
	var archives []*scs.Archive
	for _, name := range []string{"base.scs", "base_map.scs", "def.scs", "dlc_arizona.scs", "dlc_nm.scs"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		a, err := scs.Open(p)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", name, err)
		}
		archives = append(archives, a)
		defer a.Close()
	}
	if len(archives) == 0 {
		return nil, fmt.Errorf("no archives in %s", dir)
	}
	res.Archives = len(archives)
	for _, a := range archives {
		res.Entries += len(a.Entries)
	}
	entries := def.NewArchiveEntries(archives...)
	defRes, err := def.Parse(entries, def.Options{Application: def.ATS})
	if err != nil {
		return nil, fmt.Errorf("def.Parse: %w", err)
	}
	res.DefCities = defRes.Cities.Len()
	res.DefPrefabs = defRes.Prefabs.Len()
	res.DefFerries = defRes.Ferries.Len()
	snap := mapfiles.SnapshotFromResult(defRes)

	// Sectors from the map archive.
	var baseMap *scs.Archive
	for i, a := range archives {
		_ = i
		if a.Path == filepath.Join(dir, "base_map.scs") {
			baseMap = a
		}
	}
	if baseMap == nil {
		baseMap = archives[0]
	}
	paths, byPath, err := WalkArchivePaths(t, baseMap)
	if err != nil {
		return nil, fmt.Errorf("walk: %w", err)
	}
	ignore := map[uint64]bool{}
	var sectorInputs []mapfiles.SectorInput
	for _, p := range paths {
		if !strings.HasSuffix(p, ".base") && !strings.HasSuffix(p, ".aux") {
			continue
		}
		data, err := baseMap.ReadEntry(byPath[p])
		if err != nil {
			continue
		}
		parsed, err := sector.ParseSector(data, ignore)
		if err != nil {
			t.Logf("sector %s: %v", p, err)
			continue
		}
		res.SectorFiles++
		res.SectorItems += len(parsed.Items)
		res.SectorNodes += len(parsed.Nodes)
		for _, n := range parsed.Nodes {
			ignore[n.UID] = true
		}
		sectorInputs = append(sectorInputs, mapfiles.SectorInput{Items: parsed.Items, Nodes: parsed.Nodes})
	}
	out, err := mapfiles.PostProcess(mapfiles.Input{Def: snap, Sectors: sectorInputs})
	if err != nil {
		return nil, err
	}
	res.MapKeys = len(out.MapData)
	res.POIs = len(out.POIs)
	outDir := t.TempDir()
	if err := mapfiles.WriteAssembly(outDir, "usa", out); err != nil {
		return nil, fmt.Errorf("write assembly: %w", err)
	}
	files, _ := filepath.Glob(filepath.Join(outDir, "*.json"))
	sort.Strings(files)
	res.WrittenFiles = len(files)
	res.OutDir = outDir
	return res, nil
}
