// Package pipeline is the parser CLI orchestration: .scs discovery, def/sector
// parsing, MapData assembly and output writing (P1 map-files-parser/index.ts
// equivalent; REQ-PARSER-CLI-*). The heavy lifting lives in the sibling
// packages (scs, def, sector, mapfiles, output); this package only wires them.
package pipeline

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/icons"
	"ats-co-driver/internal/parser/mapfiles"
	"ats-co-driver/internal/parser/output"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sector"
)

// Modes (REQ-PARSER-CLI-004).
const (
	ModeAll   = "all"
	ModeDefs  = "defs"
	ModeIcons = "icons"
)

// RequiredArchives always take part in parsing (REQ-PARSER-CLI-008).
var RequiredArchives = map[string]bool{
	"base.scs": true, "base_map.scs": true, "base_share.scs": true,
	"core.scs": true, "def.scs": true, "locale.scs": true, "version.scs": true,
}

// Options configures one parser run.
type Options struct {
	InputDir   string
	OutputDir  string
	Mode       string
	IncludeDlc bool
	DryRun     bool
	// Progress receives progress updates (stage, done, total).
	Progress func(stage string, done, total int)
	// Log receives warnings (nil discards).
	Log func(format string, args ...any)
}

// Result summarizes a parser run.
type Result struct {
	Map         string
	Version     string
	Application string
	Archives    int
	Entries     int
	Sectors     int
	Nodes       int
	Items       int
	MapKeys     int
	Written     int
}

var (
	// Test seams: tests can inject in-memory archives without writing .scs
	// fixtures to disk (default is the real filesystem path).
	discoverArchives = DiscoverArchives
	openArchive      = scs.Open
	assemble         = mapfiles.PostProcess

	appRe     = regexp.MustCompile("(?m)^[ \t]*application:[ \t]*\"?([A-Za-z0-9_]+)\"?")
	versionRe = regexp.MustCompile("(?m)^[ \t]*version:[ \t]*\"?([0-9][0-9.]*)\"?")
)

// DiscoverArchives lists the .scs files of dir that participate in parsing:
// the 7 required archives plus dlc_*.scs when includeDlc (REQ-PARSER-CLI-007/008).
func DiscoverArchives(dir string, includeDlc bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".scs") {
			continue
		}
		if RequiredArchives[name] || (includeDlc && strings.HasPrefix(name, "dlc")) {
			out = append(out, filepath.Join(dir, name))
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no parser archives (.scs) in %s", dir)
	}
	return out, nil
}

// ParseVersionSII extracts the base pack version/application strings from
// version.sii (the first pack unit carries the game version).
func ParseVersionSII(data []byte) (version, application string) {
	if m := versionRe.FindSubmatch(data); m != nil {
		version = string(m[1])
	}
	if m := appRe.FindSubmatch(data); m != nil {
		application = string(m[1])
	}
	return version, application
}

// Run executes one parser mode and (unless DryRun) writes the outputs.
func Run(opts Options) (*Result, error) {
	mode := opts.Mode
	if mode == "" {
		mode = ModeAll
	}
	switch mode {
	case ModeAll, ModeDefs, ModeIcons:
	default:
		return nil, fmt.Errorf("invalid mode %q (choices: defs, icons, all)", mode)
	}
	logf := opts.Log
	if logf == nil {
		logf = func(string, ...any) {}
	}
	progress := opts.Progress
	if progress == nil {
		progress = func(string, int, int) {}
	}
	files, err := discoverArchives(opts.InputDir, opts.IncludeDlc)
	if err != nil {
		return nil, err
	}
	res := &Result{Archives: len(files)}
	var archives []*scs.Archive
	defer func() {
		for _, a := range archives {
			_ = a.Close()
		}
	}()
	for _, f := range files {
		a, err := openArchive(f)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", filepath.Base(f), err)
		}
		archives = append(archives, a)
		res.Entries += len(a.Entries)
	}
	entries := def.NewArchiveEntries(archives...)
	version, application := readVersion(entries, logf)
	res.Version = version
	res.Application = application
	res.Map = mapFromApplication(application)
	progress("archives", len(files), len(files))

	// Icons are needed by both icons mode and map assembly (company/road
	// overlay POI filtering), so decode them before the expensive def/sector
	// passes. Non-decodable textures are warnings; a completely missing icon
	// set is fatal because every map needs its POI sprites.
	var iconPNGs map[string][]byte
	var iconSet map[string]bool
	if mode == ModeIcons || mode == ModeAll {
		sources, err := icons.Scan(entries, res.Map)
		if err != nil {
			return nil, err
		}
		if !opts.DryRun {
			var warnings []string
			iconPNGs, warnings, err = icons.Build(entries, sources)
			if err != nil {
				return nil, err
			}
			for _, w := range warnings {
				logf("%s", w)
			}
			iconSet = make(map[string]bool, len(iconPNGs))
			for key := range iconPNGs {
				iconSet[key] = true
			}
		} else {
			iconSet = make(map[string]bool, len(sources))
			for key := range sources {
				iconSet[key] = true
			}
		}
	}

	if mode == ModeIcons {
		// icons mode needs neither def nor sectors (REQ-PARSER-CLI-004).
		if opts.DryRun {
			progress("write", 1, 1)
			return res, nil
		}
		if _, err := writeOutputs(opts.OutputDir, res.Map, mode, nil, version, progress); err != nil {
			return nil, err
		}
		if err := icons.Write(filepath.Join(opts.OutputDir, "icons"), iconPNGs); err != nil {
			return nil, err
		}
		res.Written = countFiles(opts.OutputDir)
		return res, nil
	}

	defRes, err := def.Parse(entries, def.Options{Application: applicationFor(application)})
	if err != nil {
		return nil, fmt.Errorf("parse def: %w", err)
	}
	snap := mapfiles.SnapshotFromResult(defRes)
	progress("def", 1, 1)

	var sectors []mapfiles.SectorInput
	if mode == ModeAll {
		// Only the canonical ATS/ETS2 map overrides the version-derived name.
		if name := detectMapName(archives); name == "usa" || name == "europe" {
			res.Map = name
		}
		var sectors2 []mapfiles.SectorInput
		var nSectors, nNodes, nItems int
		sectors2, nSectors, nNodes, nItems, err = parseSectors(archives, logf, progress)
		if err != nil {
			return nil, err
		}
		sectors = sectors2
		res.Sectors, res.Nodes, res.Items = nSectors, nNodes, nItems
		if res.Sectors == 0 {
			return nil, fmt.Errorf("no map sectors found in %s", opts.InputDir)
		}
	}
	assembly, err := assemble(mapfiles.Input{Def: snap, Sectors: sectors, Icons: iconSet, FilterDefReferences: mode == ModeAll})
	if err != nil {
		return nil, fmt.Errorf("assemble map: %w", err)
	}
	res.MapKeys = len(assembly.MapData)
	progress("assemble", 1, 1)
	if opts.DryRun {
		progress("write", 1, 1)
		return res, nil
	}
	if _, err := writeOutputs(opts.OutputDir, res.Map, mode, assembly, version, progress); err != nil {
		return nil, err
	}
	if mode == ModeAll {
		if err := icons.Write(filepath.Join(opts.OutputDir, "icons"), iconPNGs); err != nil {
			return nil, err
		}
	}
	res.Written = countFiles(opts.OutputDir)
	return res, nil
}

func readVersion(entries def.Entries, logf func(string, ...any)) (version, application string) {
	data, err := entries.Read("version.sii")
	if err != nil {
		logf("version.sii not found, version.txt will be omitted: %v", err)
		return "", ""
	}
	version, application = ParseVersionSII(data)
	if version == "" {
		logf("version.sii has no version field")
	}
	return version, application
}

func applicationFor(application string) def.Application {
	if application == "eut2" || application == "ets2" {
		return def.ETS2
	}
	return def.ATS
}

func mapFromApplication(application string) string {
	if applicationFor(application) == def.ETS2 {
		return "europe"
	}
	return "usa"
}

// detectMapName finds the .mbd map descriptor (usa.mbd / europe.mbd) in the
// map archives (REQ-PARSER-CLI-012). The base map also ships auxiliary map
// descriptors (e.g. map/academy/midwest_town.mbd), so the top-level
// map/<name>.mbd wins.
func detectMapName(archives []*scs.Archive) string {
	var candidates []string
	for _, a := range archives {
		if !isMapArchive(a.Path) {
			continue
		}
		paths, err := walkArchive(a)
		if err != nil {
			continue
		}
		for p := range paths {
			if strings.HasSuffix(strings.ToLower(p), ".mbd") {
				candidates = append(candidates, p)
			}
		}
		if name := pickMapName(candidates); name == "usa" || name == "europe" {
			return name
		}
	}
	return pickMapName(candidates)
}

// pickMapName selects the map from .mbd descriptor paths: known ATS/ETS2 map
// names first, then a top-level map/<name>.mbd, then the first sorted path.
func pickMapName(mbdPaths []string) string {
	if len(mbdPaths) == 0 {
		return ""
	}
	sorted := append([]string(nil), mbdPaths...)
	sort.Strings(sorted)
	for _, p := range sorted {
		switch strings.ToLower(path.Base(p)) {
		case "usa.mbd":
			return "usa"
		case "europe.mbd", "ets2.mbd":
			return "europe"
		}
	}
	for _, p := range sorted {
		if strings.Count(strings.TrimPrefix(p, "/"), "/") == 1 {
			return strings.TrimSuffix(path.Base(p), path.Ext(p))
		}
	}
	return strings.TrimSuffix(path.Base(sorted[0]), path.Ext(sorted[0]))
}

func isMapArchive(p string) bool {
	base := strings.ToLower(filepath.Base(p))
	return base == "base_map.scs" || strings.HasPrefix(base, "dlc")
}

func parseSectors(archives []*scs.Archive, logf func(string, ...any), progress func(string, int, int)) ([]mapfiles.SectorInput, int, int, int, error) {
	var inputs []mapfiles.SectorInput
	type sectorRef struct {
		a     *scs.Archive
		entry *scs.Entry
	}
	// Logical path union: a sector file present in several archives is parsed
	// once (later archives win), mirroring def.ArchiveEntries semantics and P1
	// CombinedEntries (REQ-PARSER-SCS-024/025).
	refs := map[string]sectorRef{}
	for _, a := range archives {
		if !isMapArchive(a.Path) {
			continue
		}
		paths, err := walkArchive(a)
		if err != nil {
			return nil, 0, 0, 0, fmt.Errorf("walk %s: %w", filepath.Base(a.Path), err)
		}
		for p, e := range paths {
			if strings.HasSuffix(p, ".base") || strings.HasSuffix(p, ".aux") {
				refs[p] = sectorRef{a: a, entry: e}
			}
		}
	}
	names := make([]string, 0, len(refs))
	for p := range refs {
		names = append(names, p)
	}
	sort.Strings(names)
	totalFiles := len(names)
	ignore := map[uint64]bool{}
	totalNodes, totalItems := 0, 0
	for i, p := range names {
		ref := refs[p]
		data, err := ref.a.ReadEntry(ref.entry)
		if err != nil {
			logf("sector %s: %v", p, err)
			progress("sectors", i+1, totalFiles)
			continue
		}
		parsed, err := sector.ParseSector(data, ignore)
		if err != nil {
			logf("sector %s: %v", p, err)
			progress("sectors", i+1, totalFiles)
			continue
		}
		// Compound "pushNodes" bypass the sector parser ignore set; filter
		// every emitted node once more so the JSON has one entry per UID.
		kept := parsed.Nodes[:0]
		for _, n := range parsed.Nodes {
			if ignore[n.UID] {
				continue
			}
			ignore[n.UID] = true
			kept = append(kept, n)
		}
		parsed.Nodes = kept
		totalNodes += len(parsed.Nodes)
		totalItems += len(parsed.Items)
		inputs = append(inputs, mapfiles.SectorInput{Items: parsed.Items, Nodes: parsed.Nodes})
		progress("sectors", i+1, totalFiles)
	}
	return inputs, totalFiles, totalNodes, totalItems, nil
}

// walkArchive indexes an archive by walking hashfs directory listings.
// Logical paths use forward slashes and exclude the leading slash.
func walkArchive(a *scs.Archive) (map[string]*scs.Entry, error) {
	out := map[string]*scs.Entry{}
	root := a.Lookup("")
	if root == nil {
		return nil, fmt.Errorf("archive has no root directory entry")
	}
	var walk func(prefix string, dir *scs.Entry) error
	walk = func(prefix string, dir *scs.Entry) error {
		raw, err := a.ReadPlainData(dir)
		if err != nil {
			return err
		}
		files, subdirs, err := scs.DirectoryListing(raw)
		if err != nil {
			return err
		}
		for _, name := range files {
			full := path.Join(prefix, name)
			if e := a.Lookup(full); e != nil {
				out[full] = e
			}
		}
		for _, name := range subdirs {
			full := path.Join(prefix, name)
			e := a.Lookup(full)
			if e == nil {
				continue
			}
			if err := walk(full, e); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk("", root); err != nil {
		return nil, err
	}
	return out, nil
}

func writeOutputs(outDir, mapName, mode string, assembly *mapfiles.Assembly, version string, progress func(string, int, int)) (int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0, err
	}
	if assembly != nil {
		md, err := output.DatasetFromMap(p1Schema(assembly.MapData))
		if err != nil {
			return 0, err
		}
		if mode == ModeDefs {
			if err := output.WriteDefDataFiles(outDir, mapName, md); err != nil {
				return 0, err
			}
		} else {
			if err := output.WriteMapDataFiles(outDir, mapName, md); err != nil {
				return 0, err
			}
		}
	}
	if version != "" {
		if err := os.WriteFile(filepath.Join(outDir, mapName+"-version.txt"), []byte(version), 0o644); err != nil {
			return 0, err
		}
	}
	progress("write", 1, 1)
	return countFiles(outDir), nil
}

func countFiles(dir string) int {
	n := 0
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if e.IsDir() {
			sub, err := os.ReadDir(filepath.Join(dir, e.Name()))
			if err == nil {
				n += len(sub)
			}
			continue
		}
		n++
	}
	return n
}

// p1Schema converts the assembly document to the legacy MapData JSON schema
// consumed by internal/mapdata (and therefore the generator/server): UIDs are
// lowercase hex strings, not numbers (REQ-LIB-004; P1 convertSiiToJson).
func p1Schema(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = p1Value(v, k)
	}
	return out
}

func p1Value(v any, key string) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = p1Value(val, k)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = p1Value(val, key)
		}
		return out
	case []map[string]any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = p1Value(val, key)
		}
		return out
	default:
		if isUIDField(key) {
			return uidString(v)
		}
		return v
	}
}

func isUIDField(key string) bool {
	k := strings.ToLower(key)
	return k == "uid" || strings.HasSuffix(k, "uid") || strings.HasSuffix(k, "uids")
}

func uidString(v any) any {
	switch x := v.(type) {
	case uint64:
		return jsonx.UIDToHex(x)
	case int:
		if x < 0 {
			return v
		}
		return jsonx.UIDToHex(uint64(x))
	case int64:
		if x < 0 {
			return v
		}
		return jsonx.UIDToHex(uint64(x))
	case float64:
		if x < 0 || x != float64(uint64(x)) {
			return v
		}
		return jsonx.UIDToHex(uint64(x))
	case []uint64:
		out := make([]any, len(x))
		for i, u := range x {
			out[i] = jsonx.UIDToHex(u)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = uidString(item)
		}
		return out
	default:
		return v
	}
}

// ContentHash is a stable hash of a file's bytes (test/debug helper).
func ContentHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
