package parsertest

// Real parser full-chain driver (test/diagnostic; writes only temp output).

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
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
	Counts       map[string]int
	Logs         []string
	L10n         int
}

// RunRealChain opens local ATS archives, runs def.Parse + sector parsing +
// mapfiles.PostProcess + WriteAssembly into a temp dir. The caller owns no data;
// output paths are reported for diagnostics only.
func RunRealChain(t *testing.T, dir string) (*RealChainResult, error) {
	t.Helper()
	res := &RealChainResult{}
	var archives []*scs.Archive
	all, _ := filepath.Glob(filepath.Join(dir, "*.scs"))
	sort.Strings(all)
	for _, p := range all {
		base := filepath.Base(p)
		if !(strings.HasPrefix(base, "base") || strings.HasPrefix(base, "def") || strings.HasPrefix(base, "dlc_") || strings.HasPrefix(base, "core") || strings.HasPrefix(base, "locale")) {
			continue
		}
		a, err := scs.Open(p)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", p, err)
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

	// Sectors from every archive (both .base and .aux, logical path dedupe).
	ignore := map[uint64]bool{}
	var sectorInputs []mapfiles.SectorInput
	seenPath := map[string]bool{}
	for ai := len(archives) - 1; ai >= 0; ai-- {
		arch := archives[ai]
		paths, byPath, err := WalkArchivePaths(t, arch)
		if err != nil {
			t.Logf("walk %s: %v", filepath.Base(arch.Path), err)
			continue
		}
		for _, p := range paths {
			if !strings.HasPrefix(p, "map/usa/") || strings.Count(p, "/") != 2 {
				continue
			}
			if !strings.HasSuffix(p, ".base") && !strings.HasSuffix(p, ".aux") {
				continue
			}
			if seenPath[p] {
				continue
			}
			seenPath[p] = true
			data, err := arch.ReadEntry(byPath[p])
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
	}
	l10n := loadL10n(t, entries)
	res.L10n = len(l10n)
	out, err := mapfiles.PostProcess(mapfiles.Input{Def: snap, Sectors: sectorInputs, MaxDLCGuard: 15, FilterDefReferences: true, L10n: l10n})
	if err != nil {
		return nil, err
	}
	res.Logs = out.Log
	res.MapKeys = len(out.MapData)
	res.POIs = len(out.POIs)
	counts := map[string]int{}
	for k, v := range out.MapData {
		if list, ok := v.([]any); ok {
			counts[k] = len(list)
		}
	}
	res.Counts = counts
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

// loadL10n reads locale/en_us SII localization arrays (key[]/val[]).
func loadL10n(t *testing.T, entries def.Entries) map[string]string {
	t.Helper()
	out := map[string]string{}
	files, err := entries.Files("locale/en_us")
	if err != nil {
		t.Logf("locale files: %v", err)
		return out
	}
	for _, f := range files {
		if f != "local.sii" && f != "local.override.sii" && f != "localization.sui" && f != "photoalbum.sui" {
			continue
		}
		data, err := entries.Read("locale/en_us/" + f)
		if err != nil {
			continue
		}
		keys, vals := parseLocaleArrays(data)
		for i := 0; i < len(keys) && i < len(vals); i++ {
			out[keys[i]] = vals[i]
		}
	}
	return out
}

func parseLocaleArrays(data []byte) (keys, vals []string) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		var dst *[]string
		switch {
		case strings.HasPrefix(line, "key[]:"):
			dst = &keys
			line = strings.TrimSpace(strings.TrimPrefix(line, "key[]:"))
		case strings.HasPrefix(line, "val[]:"):
			dst = &vals
			line = strings.TrimSpace(strings.TrimPrefix(line, "val[]:"))
		default:
			continue
		}
		if v, err := strconv.Unquote(line); err == nil {
			*dst = append(*dst, v)
		} else {
			*dst = append(*dst, strings.Trim(line, "\""))
		}
	}
	return keys, vals
}
