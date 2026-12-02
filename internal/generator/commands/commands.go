// Package commands implements the 12 generator subcommands (REQ-GEN-017..028).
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

// Spec is one generator subcommand.
type Spec struct {
	Name        string
	Description string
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

var extraKeys = []string{"mapAreas", "signs", "models", "modelDescriptions", "achievements", "mileageTargets", "companyDefs", "cargoes"}

func loadInput(a Args) (*loader.Data, error) {
	in := a.input()
	if in == "" {
		return nil, fmt.Errorf("--input is required")
	}
	return loader.Load(in, a.mapName(), loader.Options{Keys: extraKeys, IncludeHidden: true})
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
	return writeFeatures(a, "map.geojson", features)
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
	g, s := graphMaps(res)
	return serialize.WriteGraphFile(filepath.Join(a.outDir(), "graph.json"), g, s)
}
func runSpritesheet(a Args) error {
	dir := a.input()
	if dir == "" {
		return fmt.Errorf("--input is required")
	}
	icons, err := spritesheet.LoadDir(dir)
	if err != nil {
		return err
	}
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
	return serialize.WriteRoundaboutsFile(filepath.Join(a.outDir(), "roundabouts.json"), tokens, descs)
}
func runAchievements(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, "achievements.geojson", geojson.Achievements(d, d.Achievements))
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
	return writeFeatures(a, "footprints.geojson", geojson.Footprints(d))
}
func runContours(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, "contours.geojson", geojson.Contours(d))
}
func runSearch(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, "search.geojson", geojson.Search(d))
}
func runPrefabCurves(a Args) error {
	d, err := loadInput(a)
	if err != nil {
		return err
	}
	return writeFeatures(a, "prefab-curves.geojson", geojson.PrefabCurves(d))
}
func runDataSubset(a Args) error {
	in := a.input()
	if in == "" {
		return fmt.Errorf("--input is required")
	}
	if a.DryRun {
		return nil
	}
	out := filepath.Join(a.outDir(), "data-subset")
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
		return fmt.Errorf("--input is required")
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

// All returns the 12 subcommands.
func All() []Spec {
	return []Spec{
		{"map", "Generate map GeoJSON", runMap},
		{"graph", "Generate routing graph", runGraph},
		{"spritesheet", "Generate spritesheet atlas", runSpritesheet},
		{"roundabouts", "Analyze roundabouts", runRoundabouts},
		{"extra-labels", "Generate extra labels", runExtraLabels},
		{"footprints", "Generate footprints", runFootprints},
		{"contours", "Generate contours", runContours},
		{"achievements", "Generate achievements", runAchievements},
		{"search", "Generate search layer", runSearch},
		{"data-subset", "Copy a data subset", runDataSubset},
		{"ets2-villages", "Generate ETS2 villages", runEts2Villages},
		{"prefab-curves", "Generate prefab curves", runPrefabCurves},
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

// Parse parses flags ("--key=value"/"--key value", "--dry-run", "--force") and positionals.
func Parse(args []string) (Args, error) {
	a := Args{Flags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--dry-run":
			a.DryRun = true
		case arg == "--force":
			a.Force = true
		case strings.HasPrefix(arg, "--"):
			kv := strings.TrimPrefix(arg, "--")
			if kv == "" || strings.HasPrefix(kv, "=") {
				return Args{}, fmt.Errorf("invalid flag %q", arg)
			}
			if eq := strings.IndexByte(kv, '='); eq >= 0 {
				a.Flags[kv[:eq]] = kv[eq+1:]
			} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				a.Flags[kv] = args[i+1]
				i++
			} else {
				a.Flags[kv] = "true"
			}
		default:
			a.Positional = append(a.Positional, arg)
		}
	}
	return a, nil
}
