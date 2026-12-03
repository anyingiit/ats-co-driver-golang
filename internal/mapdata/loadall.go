package mapdata

import (
	"sync"

	"ats-co-driver/internal/libs/ioutil"
)

// AllKeys is the full parser output key set (25 MapData + 10 DefData).
var AllKeys = []string{
	"nodes", "elevation", "roads", "ferries", "prefabs", "companies", "models",
	"mapAreas", "pois", "dividers", "trajectories", "triggers", "signs", "cutscenes", "cities",
	"countries", "companyDefs", "roadLooks", "prefabDescriptions", "modelDescriptions",
	"signDescriptions", "achievements", "routes", "mileageTargets", "cargoes",
}

// LoadAll reads every parser output key from dir, tolerating keys whose file is
// missing (partial maps/fixtures). Later keys merge into one MappedData.
func LoadAll(dir string) (*MappedData, error) {
	out := &MappedData{Map: "usa", Nodes: map[uint64]*Node{}, Roads: map[uint64]*Road{},
		Prefabs: map[uint64]*Prefab{}, Companies: map[uint64]*Company{}, Ferries: map[string]*Ferry{},
		RoadLooks: map[string]*RoadLook{}, PrefabDescriptions: map[string]*PrefabDescription{},
		Cities: map[string]*City{}, Countries: map[string]*Country{}, Raw: map[string][]any{}, Loaded: map[string]bool{}}
	src := ioutil.FromDir(dir)
	var firstErr error
	for _, key := range AllKeys {
		md, err := ReadMapData(src, "usa", Options{Keys: []string{key}})
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out.Loaded[key] = true
		if len(md.Raw[key]) > 0 {
			out.Raw[key] = md.Raw[key]
		}
		for uid, n := range md.Nodes {
			out.Nodes[uid] = n
		}
		for uid, r := range md.Roads {
			out.Roads[uid] = r
		}
		for uid, p := range md.Prefabs {
			out.Prefabs[uid] = p
		}
		for uid, c := range md.Companies {
			out.Companies[uid] = c
		}
		for token, f := range md.Ferries {
			out.Ferries[token] = f
		}
		for token, r := range md.RoadLooks {
			out.RoadLooks[token] = r
		}
		for token, d := range md.PrefabDescriptions {
			out.PrefabDescriptions[token] = d
		}
		for token, c := range md.Cities {
			out.Cities[token] = c
		}
		for token, c := range md.Countries {
			out.Countries[token] = c
		}
		if len(md.Pois) > 0 {
			out.Pois = append(out.Pois, md.Pois...)
		}
		if len(md.Elevation) > 0 {
			out.Elevation = md.Elevation
		}
	}
	return out, firstErr
}

// DLCState is the minimal map DLC runtime: owned DLC set, rebuild counter and
// change subscriptions (used by mapdata WS broadcast / hot reload; REQ-MAP-028..030).
type DLCState struct {
	mu       sync.Mutex
	owned    map[string]bool
	rebuilds int
	subs     []func()
}

// NewDLCState returns an empty DLC runtime.
func NewDLCState() *DLCState { return &DLCState{owned: map[string]bool{}} }

// SetOwned replaces the owned DLC set; returns true when it changed.
func (d *DLCState) SetOwned(names []string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	next := map[string]bool{}
	for _, n := range names {
		next[n] = true
	}
	changed := len(next) != len(d.owned)
	if !changed {
		for n := range next {
			if !d.owned[n] {
				changed = true
				break
			}
		}
	}
	if changed {
		d.owned = next
	}
	return changed
}

// Owned returns a copy of the owned DLC set.
func (d *DLCState) Owned() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, 0, len(d.owned))
	for n := range d.owned {
		out = append(out, n)
	}
	return out
}

// Reload bumps the rebuild counter and notifies subscribers.
func (d *DLCState) Reload() {
	d.mu.Lock()
	d.rebuilds++
	subs := append([]func(){}, d.subs...)
	d.mu.Unlock()
	for _, f := range subs {
		f()
	}
}

// Rebuilds returns the rebuild counter.
func (d *DLCState) Rebuilds() int { d.mu.Lock(); defer d.mu.Unlock(); return d.rebuilds }

// Subscribe registers a mapdata-changed callback.
func (d *DLCState) Subscribe(f func()) { d.mu.Lock(); d.subs = append(d.subs, f); d.mu.Unlock() }
