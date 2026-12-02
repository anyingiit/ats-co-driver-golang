// Package loader reads parser JSON output into model.MappedData (REQ-GEN-008..013).
package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ats-co-driver/internal/generator/model"
)

// Options controls required keys and focus filtering (subset of REQ-GEN-005..013).
type Options struct {
	Keys        []string
	FocusX      float64
	FocusY      float64
	FocusRadius float64
	HasFocus    bool
}

// Load reads <map>-<key>.json files from dir. Cities and companies are always loaded.
func Load(dir, mapName string, opts Options) (*model.MappedData, error) {
	keys := append([]string{"cities", "companies"}, opts.Keys...)
	seen := map[string]bool{}
	md := model.New()
	md.Map = mapName
	var missing []string
	for _, key := range keys {
		if seen[key] {
			continue
		}
		seen[key] = true
		name := fmt.Sprintf("%s-%s.json", mapName, key)
		path := filepath.Join(dir, name)
		b, err := os.ReadFile(path)
		if err != nil {
			missing = append(missing, name)
			continue
		}
		if err := decode(md, key, b); err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		md.Raw[key] = json.RawMessage(append([]byte(nil), b...))
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing JSON files in %s: %s", dir, strings.Join(missing, ", "))
	}
	if opts.HasFocus && opts.FocusRadius > 0 {
		FilterFocus(md, opts.FocusX, opts.FocusY, opts.FocusRadius)
	}
	return md, nil
}

func decode(md *model.MappedData, key string, b []byte) error {
	plain := func(dst any) error { return json.Unmarshal(b, dst) }
	switch key {
	case "nodes":
		var xs []*model.Node
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Nodes[x.UID.UID()] = x
		}
	case "roads":
		var xs []*model.Road
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Roads[x.UID.UID()] = x
		}
	case "prefabs":
		var xs []*model.Prefab
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Prefabs[x.UID.UID()] = x
		}
	case "companies":
		var xs []*model.Company
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Companies[x.UID.UID()] = x
		}
	case "companyDefs":
		return plain(&md.CompanyDefs)
	case "cities":
		var xs []*model.City
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Cities[x.Token] = x
		}
	case "countries":
		var xs []*model.Country
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Countries[x.Token] = x
		}
	case "ferries":
		var xs []*model.Ferry
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Ferries[x.Token] = x
		}
	case "mapAreas":
		var xs []*model.MapArea
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.MapAreas[x.UID.UID()] = x
		}
	case "pois":
		return plain(&md.Pois)
	case "signs":
		var xs []*model.Sign
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Signs[x.UID.UID()] = x
		}
	case "models":
		var xs []*model.Model
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.Models[x.UID.UID()] = x
		}
	case "modelDescriptions":
		var xs []*model.ModelDescription
		if err := plain(&xs); err != nil {
			return err
		}
		for _, x := range xs {
			md.ModelDescriptions[x.Token] = x
		}
	case "achievements":
		return plain(&md.Achievements)
	case "cargoes":
		return plain(&md.Cargoes)
	case "mileageTargets":
		return plain(&md.MileageTargets)
	case "elevation":
		return plain(&md.Elevation)
	default:
		return nil // file present but not modelled yet (cutscenes/dividers/triggers/...)
	}
	return nil
}

// FilterFocus drops nodes/areas outside the focus radius plus padding (REQ-GEN-010).
func FilterFocus(md *model.MappedData, x, y, radius float64) {
	keep := func(px, py, extra float64) bool {
		dx, dy := px-x, py-y
		return dx*dx+dy*dy <= (radius+extra)*(radius+extra)
	}
	for uid, n := range md.Nodes {
		if !keep(n.X, n.Y, 1000) {
			delete(md.Nodes, uid)
		}
	}
	for uid, a := range md.MapAreas {
		if !keep(a.X, a.Y, 200) {
			delete(md.MapAreas, uid)
		}
	}
	for uid, r := range md.Roads {
		if !keep(r.X, r.Y, 0) {
			delete(md.Roads, uid)
		}
	}
}
