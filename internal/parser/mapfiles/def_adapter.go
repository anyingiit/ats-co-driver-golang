package mapfiles

// Narrow def adapter (DEF API frozen d1da4ee). Keeps the ASM core free of the
// full def type surface; only this file imports internal/parser/def.

import (
	"fmt"

	"ats-co-driver/internal/parser/def"
)

// SnapshotFromResult converts the frozen def.Result into the narrow ASM view.
func SnapshotFromResult(r *def.Result) DefSnapshot {
	out := DefSnapshot{
		Cities:     map[string]bool{},
		Countries:  map[string]bool{},
		Companies:  map[string]string{},
		RoadLooks:  map[string]bool{},
		Prefabs:    map[string]PrefabDef{},
		Models:     map[string]bool{},
		Signs:      map[string]bool{},
		Ferries:    map[string]FerryDef{},
		Viewpoints: map[string]string{},
		Vegetation: map[string]bool{},
		DefData:    r.DefData(),
		CitiesJSON: r.CitiesJSON(),
	}
	if r.Cities != nil {
		for _, c := range r.Cities.Values() {
			out.Cities[c.Token] = true
		}
	}
	if r.Countries != nil {
		for _, c := range r.Countries.Values() {
			out.Countries[c.Token] = true
		}
	}
	if r.Companies != nil {
		for _, c := range r.Companies.Values() {
			out.Companies[c.Token] = c.Name
		}
	}
	if r.RoadLooks != nil {
		for _, v := range r.RoadLooks.Values() {
			out.RoadLooks[v.Token] = true
		}
	}
	if r.Models != nil {
		for _, v := range r.Models.Values() {
			out.Models[v.Token] = true
		}
	}
	if r.Signs != nil {
		for _, v := range r.Signs.Values() {
			out.Signs[v.Token] = true
		}
	}
	if r.Prefabs != nil {
		for _, v := range r.Prefabs.Values() {
			pd := PrefabDef{Path: v.Path, OriginIndex: 0}
			for _, n := range v.Nodes {
				pd.Nodes = append(pd.Nodes, [2]float64{n.X, n.Y})
			}
			for _, sp := range v.SpawnPoints {
				pd.SpawnPoints = append(pd.SpawnPoints, SpawnPoint{X: sp.X, Y: sp.Y, Type: spawnTypeName(sp.Type)})
			}
			for _, tp := range v.TriggerPoints {
				pd.TriggerPoints = append(pd.TriggerPoints, TriggerPoint{X: tp.X, Y: tp.Y, Action: tp.Action})
			}
			out.Prefabs[v.Token] = pd
		}
	}
	if r.Ferries != nil {
		for _, v := range r.Ferries.Values() {
			out.Ferries[v.Token] = FerryDef{Name: v.Name, NameLocalized: v.NameLocalized}
		}
	}
	if r.Viewpoints != nil {
		for _, uid := range r.Viewpoints.UIDs() {
			if name, ok := r.Viewpoints.Get(uid); ok {
				out.Viewpoints[fmt.Sprintf("%d", uid)] = name
			}
		}
	}
	if r.Vegetation != nil {
		for _, t := range r.Vegetation.Tokens() {
			out.Vegetation[t] = true
		}
	}
	return out
}

func spawnTypeName(v float64) string {
	switch int(v) {
	case 3:
		return "GasPos"
	case 4:
		return "ServicePos"
	case 6:
		return "WeightStationPos"
	case 7:
		return "TruckDealerPos"
	case 15:
		return "BuyPos"
	case 16:
		return "RecruitmentPos"
	case 10:
		return "Parking"
	}
	return fmt.Sprintf("Spawn%d", int(v))
}
