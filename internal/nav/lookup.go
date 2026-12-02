package nav

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type CityItem struct {
	Token string
	Name  string
	X, Y  float64
}

type SignItem struct {
	UID     string
	NodeUID string
	X, Y    float64
}

type PoiItem struct {
	Type         string
	Icon         string
	NodeUID      string
	ItemNodeUids []string
	X, Y         float64
}

type CompanyItem struct {
	Token string
	Name  string
	X, Y  float64
}

type NavigationData struct {
	Graph   GraphData
	NodeLUT NodeLUT
	Cities  []CityItem
	Signs   []SignItem
	Pois    []PoiItem
}

// LoadNavigationData loads a sealed mini-map fixture directory (parser/*.json + gen/usa-graph.json).
func LoadNavigationData(root string) (NavigationData, error) {
	nd := NavigationData{}
	if b, err := os.ReadFile(filepath.Join(root, "gen", "usa-graph.json")); err == nil {
		g, lut, err := LoadGraph(b)
		if err == nil {
			nd.Graph, nd.NodeLUT = g, lut
		}
	}
	read := func(name string, v any) {
		b, err := os.ReadFile(filepath.Join(root, "parser", name))
		if err == nil {
			_ = json.Unmarshal(b, v)
		}
	}
	read("usa-cities.json", &nd.Cities)
	read("usa-signs.json", &nd.Signs)
	read("usa-pois.json", &nd.Pois)
	return nd, nil
}

func GuardOk(enabled map[int]bool, guard int) bool {
	if guard == 0 {
		return true
	}
	if enabled == nil {
		return true
	}
	return enabled[guard]
}

func UsableNodes(graph GraphData, enabled map[int]bool) map[NodeUid]bool {
	out := map[NodeUid]bool{}
	for uid, ns := range graph {
		ok := false
		for _, e := range append(append([]Neighbor{}, ns.Forward...), ns.Backward...) {
			if GuardOk(enabled, e.DlcGuard) {
				ok = true
				break
			}
		}
		out[uid] = ok
	}
	return out
}

func OwnedStateNames(files []string) []string {
	set := map[string]bool{}
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".scs")
		if i := strings.Index(base, "dlc_"); i >= 0 {
			code := strings.ToUpper(base[i+4:])
			if len(code) == 2 {
				set[code] = true
			}
		}
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func BuildSignIndex(signs []SignItem) map[string][]SignItem {
	idx := map[string][]SignItem{}
	for _, s := range signs {
		idx[s.NodeUID] = append(idx[s.NodeUID], s)
	}
	return idx
}

func BuildPoiIndex(pois []PoiItem) map[string][]PoiItem {
	idx := map[string][]PoiItem{}
	for _, p := range pois {
		key := p.Icon
		if key == "" {
			key = p.Type
		}
		idx[key] = append(idx[key], p)
	}
	return idx
}

func FilterPois(pois []PoiItem, icons map[string]bool) []PoiItem {
	var out []PoiItem
	for _, p := range pois {
		if icons == nil || icons[p.Icon] {
			out = append(out, p)
		}
	}
	return out
}

type GameState struct {
	Game    MapKind
	Paused  bool
	Minutes float64
	Valid   bool
}

func ToGameState(game string, paused bool, minutes float64) (GameState, error) {
	g := GameState{Game: MapKind(game), Paused: paused, Minutes: minutes}
	if !g.Game.Valid() {
		return GameState{}, fmt.Errorf("unknown map %q", game)
	}
	if minutes < 0 {
		return GameState{}, fmt.Errorf("negative game minutes")
	}
	g.Valid = true
	return g, nil
}

type ThemeMode string

const (
	ThemeLight ThemeMode = "light"
	ThemeDark  ThemeMode = "dark"
)

func ToThemeMode(gameHour float64) ThemeMode {
	h := NormalizeDeg(gameHour)
	if h >= 6 && h < 18 {
		return ThemeLight
	}
	return ThemeDark
}
