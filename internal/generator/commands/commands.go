// Package commands implements the 12 generator subcommands with the P1
// tools-generator CLI semantics (short flags -m/-i/-o/-t, P1 output file names,
// parser icons/ spritesheet input). REQ-GEN-017..028, REQ-LAUNCH-MAP-009.
package commands

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ats-co-driver/internal/generator/geojson"
	"ats-co-driver/internal/generator/graph"
	"ats-co-driver/internal/generator/loader"
	"ats-co-driver/internal/generator/roundabouts"
	"ats-co-driver/internal/generator/serialize"
	"ats-co-driver/internal/generator/spritesheet"
)

// Args is the parsed command line shared by all subcommands.
type Args struct {
	Flags      map[string]string
	Positional []string
	DryRun     bool
	Force      bool
}

// Flag is one P1-compatible option (short/long/type/help) advertised by --help.
type Flag struct {
	Short string
	Long  string
	Type  string
	Help  string
}

// Spec is one generator subcommand.
type Spec struct {
	Name        string
	Description string
	Flags       []Flag
	Run         func(Args) error
}

// Input/OutDir expose normalized flags for tests and callers.
func (a Args) Input() string  { return a.input() }
func (a Args) OutDir() string { return a.outDir() }

func (a Args) flag(name, def string) string {
	if v, ok := a.Flags[name]; ok {
		return v
	}
	return def
}
func (a Args) input() string { return a.flag("input", "") }
func (a Args) outDir() string {
	if v := a.flag("output", ""); v != "" {
		return v
	}
	return "out"
}
func (a Args) mapName() string { return a.flag("map", "usa") }
func gamePrefix(mapName string) string {
	if mapName == "europe" {
		return "ets2"
	}
	return "ats"
}

var extraKeys = []string{"mapAreas", "signs", "signDescriptions", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs", "cargoes"}

func loadInput(a Args) (*loader.Data, error) {
	in := a.input()
	if in == "" {
		return nil, fmt.Errorf("-i/--inputDir is required")
	}
	return loader.Load(in, a.mapName(), loader.Options{Keys: extraKeys})
}

func writeFeatures(a Args, file string, features []map[string]any) error {
	if a.DryRun {
		return nil
	}
	return serialize.WriteGeoJSON(filepath.Join(a.outDir(), file), features)
}

func runMap(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	features, _ := geojson.MapFeatureCollection(d)
	if a.DryRun {
		return nil
	}
	return serialize.WriteGeoJSON(filepath.Join(a.outDir(), gamePrefix(a.mapName())+".geojson"), features)
}
func runGraph(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	res, _ := graph.Build(d)
	if a.DryRun {
		return nil
	}
	out := filepath.Join(a.outDir(), a.mapName()+"-graph.json")
	if a.Flags["demo"] == "true" {
		out = filepath.Join(a.outDir(), a.mapName()+"-graph-demo.json")
	}
	g, sa := graphMaps(res)
	if err := serialize.WriteGraphFile(out, g, sa); err != nil {
		return err
	}
	return nil
}
func runSpritesheet(a Args) error {
	dir := a.input()
	if dir == "" {
		return fmt.Errorf("-i/--inputDir is required")
	}
	root := dir
	if st, err := os.Stat(filepath.Join(dir, "icons")); err == nil && st.IsDir() {
		dir = filepath.Join(dir, "icons")
	}
	var icons []spritesheet.Icon
	poiPath := filepath.Join(root, a.mapName()+"-pois.json")
	if data, err := os.ReadFile(poiPath); err == nil {
		names, err := spritesheet.POIIconNames(data)
		if err != nil {
			return err
		}
		icons, err = spritesheet.LoadSelected(dir, names)
		if err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	} else {
		// Standalone resources directory (old CLI contract): pack every PNG.
		var err error
		icons, err = spritesheet.LoadDir(dir)
		if err != nil {
			return err
		}
	}
	builtins, err := spritesheet.Builtins()
	if err != nil {
		return err
	}
	icons = append(builtins, icons...)
	res, err := spritesheet.Pack(icons, 512)
	if err != nil {
		return err
	}
	if a.DryRun {
		return nil
	}
	return spritesheet.Write(a.outDir(), res)
}
func runRoundabouts(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	res := roundabouts.Analyze(d)
	if a.DryRun {
		return nil
	}
	tokens := []string{}
	for _, p := range d.Prefabs {
		tokens = append(tokens, fmt.Sprintf("%x", p.UID))
	}
	sort.Strings(tokens)
	descs := []map[string]any{}
	for _, s := range res.Scores {
		descs = append(descs, map[string]any{"prefabUid": s.PrefabUID, "score": s.Score, "nodes": s.Nodes, "facilities": s.Facilities})
	}
	return serialize.WriteRoundaboutsFile(filepath.Join(a.outDir(), a.mapName()+"-roundabouts.json"), tokens, descs)
}
func runAchievements(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, gamePrefix(a.mapName())+"-achievements.geojson", geojson.Achievements(d, d.Achievements))
}
func runExtraLabels(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, "extra-labels.geojson", geojson.ExtraLabels(d))
}
func runFootprints(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, gamePrefix(a.mapName())+"-footprints.geojson", geojson.Footprints(d))
}
func runContours(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, gamePrefix(a.mapName())+"-contours.geojson", geojson.Contours(d))
}
func runSearch(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, gamePrefix(a.mapName())+"-search.geojson", geojson.Search(d))
}
func runPrefabCurves(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, a.mapName()+"-prefab-curves.geojson", geojson.PrefabCurves(d))
}
func runDataSubset(a Args) error {
	in := a.input()
	if in == "" {
		return fmt.Errorf("-i/--inputDir is required")
	}
	if a.DryRun {
		return nil
	}
	out := a.outDir()
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(in)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(in, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
func runEts2Villages(a Args) error {
	in := a.input()
	if in == "" {
		return fmt.Errorf("-i/--inputDir is required")
	}
	f, err := os.Open(in)
	if err != nil {
		return err
	}
	defer f.Close()
	features, err := geojson.Ets2Villages(csv.NewReader(f))
	if err != nil {
		return err
	}
	return writeFeatures(a, "ets2-villages.geojson", features)
}

func graphMaps(res *graph.Result) (map[uint64]map[string]any, map[uint64]map[string]any) {
	g := map[uint64]map[string]any{}
	if res == nil {
		return g, map[uint64]map[string]any{}
	}
	conv := func(xs []graph.Neighbor) []map[string]any {
		out := []map[string]any{}
		for _, e := range xs {
			out = append(out, map[string]any{"nodeUid": fmt.Sprintf("%x", e.NodeUID), "distance": e.Distance, "duration": e.Duration, "direction": e.Direction, "dlcGuard": e.DlcGuard})
		}
		return out
	}
	for uid, n := range res.Graph {
		g[uid] = map[string]any{"forward": conv(n.Forward), "backward": conv(n.Backward)}
	}
	s := map[uint64]map[string]any{}
	for uid, a := range res.ServiceAreas {
		s[uid] = map[string]any{"facilities": a.Facilities, "itemUid": fmt.Sprintf("%x", a.ItemUID), "itemType": a.ItemType, "description": a.Description}
	}
	return g, s
}

var commonFlags = []Flag{
	{Short: "-m", Long: "--map", Type: "strings", Help: "Source map. Can only specify one."},
	{Short: "-i", Long: "--inputDir", Type: "string", Help: "Path to dir containing parser-generated JSON files"},
	{Short: "-o", Long: "--outputDir", Type: "string", Help: "Path to dir output files should be written to"},
}

// All returns the 12 subcommands with P1-compatible flags/help.
func All() []Spec {
	return []Spec{
		{"map", "Generates {ats,ets2}.geojson from map-parser JSON files", append(append([]Flag{}, commonFlags...),
			Flag{Short: "-t", Long: "--type", Type: "strings", Help: "Type of files to write (only geojson is implemented)"},
			Flag{Short: "-f", Long: "--focusCity", Type: "string", Help: "City to focus on"},
			Flag{Short: "-c", Long: "--focusGameCoords", Type: "string", Help: "Game coords x,y focus"},
			Flag{Short: "-r", Long: "--focusRadius", Type: "number", Help: "Focus radius in meters"},
			Flag{Short: "-h", Long: "--includeHidden", Type: "boolean", Help: "Include hidden roads/prefabs"},
			Flag{Short: "-d", Long: "--includeDebug", Type: "boolean", Help: "Include debug features"},
			Flag{Long: "--skipCoalescing", Type: "boolean", Help: "Skip road coalescing"},
			Flag{Long: "--dataOverridesPath", Type: "string", Help: "Path to overrides.json file"},
			Flag{Long: "--minAttrs", Type: "boolean", Help: "Don't write unused GeoJSON attrs in pmtiles/mbtiles"},
			Flag{Long: "--dryRun", Type: "boolean", Help: "Don't write any files"}), runMap},
		{"graph", "Generates routing graph data from map-parser JSON files", append(append([]Flag{}, commonFlags...),
			Flag{Short: "-c", Long: "--check", Type: "boolean", Help: "Run a simple validity check"},
			Flag{Short: "-d", Long: "--demo", Type: "boolean", Help: "Output a graph tailored for the demo-app"},
			Flag{Long: "--dryRun", Type: "boolean", Help: "Don't write any files"},
			Flag{Long: "--debugType", Type: "string", Help: "Output graph-debug.geojson (overview|detail)"}), runGraph},
		{"spritesheet", "Creates spritesheet from parser icons", append(append([]Flag{}, commonFlags...),
			Flag{Long: "--dryRun", Type: "boolean", Help: "Don't write any files"}), runSpritesheet},
		{"roundabouts", "Generates {map}-roundabouts.json from map-parser JSON files", append(append([]Flag{}, commonFlags...),
			Flag{Short: "-g", Long: "--graphDir", Type: "string", Help: "Path to dir containing {map}-graph.json"},
			Flag{Long: "--debug", Type: "boolean", Help: "Write debug geojson"}), runRoundabouts},
		{"extra-labels", "Generates extra-labels.geojson", append(append([]Flag{}, commonFlags...),
			Flag{Short: "-t", Long: "--meta", Type: "strings", Help: "Paths to metadata JSON files"}, Flag{Long: "--no-meta", Type: "boolean", Help: "Do not use default metadata"}, Flag{Short: "-a", Long: "--all", Type: "boolean", Help: "Write all labels"}, Flag{Short: "-j", Long: "--json", Type: "boolean", Help: "Write extra-labels.json metadata"}, Flag{Long: "--token", Type: "string", Help: "Dump debug info for a mileage target token"}), runExtraLabels},
		{"footprints", "Generates {ats,ets2}-footprints.geojson", append(append([]Flag{}, commonFlags...), Flag{Short: "-t", Long: "--type", Type: "strings", Help: "Type of files to write"}, Flag{Long: "--dryRun", Type: "boolean"}), runFootprints},
		{"contours", "Generates {ats,ets2}-contours.geojson", append(append([]Flag{}, commonFlags...), Flag{Short: "-t", Long: "--type", Type: "strings", Help: "Type of files to write"}, Flag{Long: "--dryRun", Type: "boolean"}), runContours},
		{"achievements", "Generates {ats,ets2}-achievements.geojson", append(append([]Flag{}, commonFlags...), Flag{Long: "--dryRun", Type: "boolean"}), runAchievements},
		{"search", "Generates {ats,ets2}-search.geojson", append(append([]Flag{}, commonFlags...), Flag{Short: "-x", Long: "--extraLabels", Type: "string", Help: "Path to extra-labels.geojson"}), runSearch},
		{"data-subset", "Generates a map data subset", append(append([]Flag{}, commonFlags...), Flag{Short: "-f", Long: "--focusCity", Type: "string"}, Flag{Short: "-c", Long: "--focusGameCoords", Type: "string"}, Flag{Short: "-r", Long: "--focusRadius", Type: "number"}, Flag{Long: "--dryRun", Type: "boolean"}), runDataSubset},
		{"ets2-villages", "Generates ets2-villages.geojson", []Flag{{Short: "-i", Long: "--inputDir", Type: "string", Help: "Path to dir containing parser-generated JSON files"}, {Short: "-o", Long: "--outputDir", Type: "string", Help: "Path to dir ets2-villages.geojson should be written to"}}, runEts2Villages},
		{"prefab-curves", "Generates {map}-prefab-curves.geojson", append(append([]Flag{}, commonFlags...), Flag{Short: "-f", Long: "--focusCity", Type: "string"}, Flag{Short: "-c", Long: "--focusGameCoords", Type: "string"}, Flag{Short: "-r", Long: "--focusRadius", Type: "number"}), runPrefabCurves},
	}
}

// Find returns a spec by name.
func Find(name string) (Spec, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Spec{}, false
}

var aliases = map[string]string{
	"-m": "map", "--map": "map",
	"-i": "input", "--inputDir": "input", "--input": "input", "--input-dir": "input",
	"-o": "output", "--outputDir": "output", "--output": "output", "--output-dir": "output",
	"-g": "graphDir", "--graphDir": "graphDir", "--graph-dir": "graphDir",
	"-t": "type", "--type": "type",
	"-f": "focusCity", "--focusCity": "focusCity",
	"-c": "focusGameCoords", "--focusGameCoords": "focusGameCoords",
	"-r": "focusRadius", "--focusRadius": "focusRadius",
	"-h": "help", "--help": "help",
	"--debugType": "debugType", "-x": "extraLabels", "--extraLabels": "extraLabels", "--meta": "meta", "--token": "token", "--dataOverridesPath": "dataOverridesPath",
}
var boolAliases = map[string]string{
	"-c": "check", "--check": "check",
	"-d": "demo", "--demo": "demo",
	"--dryRun": "dryRun", "--dry-run": "dryRun", "-n": "dryRun", "--force": "force",
	"--includeHidden": "includeHidden", "-h": "includeHidden",
	"--includeDebug": "includeDebug", "--skipCoalescing": "skipCoalescing",
	"--debug": "debug", "--no-meta": "no-meta", "-a": "all", "--all": "all", "-j": "json", "--json": "json", "--minAttrs": "minAttrs",
}

// Parse parses P1 short/long flags and aliases; --key=value form is supported.
func Parse(args []string) (Args, error) {
	a := Args{Flags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var key, val string
		if arg == "--" {
			return Args{}, fmt.Errorf("invalid option %q", arg)
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			if eq := strings.IndexByte(arg, '='); eq >= 0 {
				key, val = arg[:eq], arg[eq+1:]
			} else {
				key = arg
				if _, isBool := boolAliases[key]; isBool {
					val = "true"
				} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
					val = args[i+1]
					i++
				} else {
					val = "true"
				}
			}
			if canonical, ok := aliases[key]; ok {
				if canonical == "help" {
					a.Flags["help"] = "true"
					continue
				}
				a.Flags[canonical] = val
				continue
			}
			if canonical, ok := boolAliases[key]; ok {
				if key == "--dryRun" || key == "--dry-run" || key == "-n" {
					a.DryRun = true
				}
				if canonical == "force" || key == "--force" {
					a.Force = true
				}
				a.Flags[canonical] = "true"
				continue
			}
			// Generic P4-compatible flags are tolerated (--flag=value); P1 flags above
			// remain authoritative. This keeps the stable CLI surface for plugins.
			key = strings.TrimLeft(key, "-")
			a.Flags[key] = val
			if key == "force" {
				a.Force = true
			}
			continue
		}
		a.Positional = append(a.Positional, arg)
	}
	return a, nil
}
