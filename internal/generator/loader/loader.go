// Package loader adapts internal/mapdata to the generator pipeline.
// The canonical parsed data types are internal/mapdata; generator-only raw
// layers (mapAreas/signs/models/achievements/...) are lifted from mapdata.Raw.
package loader

import (
	"fmt"
	"strings"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

// MapArea is a raw mapAreas layer entry (not modelled by internal/mapdata yet).
type MapArea struct {
	UID      uint64
	NodeUIDs []uint64
	X, Y     float64
	Color    int
}
type Sign struct {
	UID, NodeUID uint64
	X, Y         float64
	Token        string
	TextItems    []string
	DlcGuard     int
}

type SignDescription struct {
	Token, Name, ModelDesc string
}
type Model struct {
	UID, NodeUID uint64
	X, Y         float64
}
type Vec2 struct{ X, Y float64 }
type ModelDescription struct {
	Token              string
	Center, Start, End Vec2
	Height             float64
}
type Achievement struct{ Token string }
type MileageTarget struct {
	Token   string
	NodeUID uint64
}
type CompanyDef struct {
	Token      string
	CityTokens []string
}

// Data is the mapdata.MappedData plus generator-only raw layers.
type Data struct {
	*mapdata.MappedData
	MapAreas          []MapArea
	Signs             []Sign
	Models            []Model
	ModelDescriptions map[string]*ModelDescription
	SignDescriptions  map[string]*SignDescription
	Achievements      []Achievement
	MileageTargets    []MileageTarget
	CompanyDefs       []CompanyDef
}

// Options controls the mapdata loader plus extra raw layers.
type Options struct {
	Keys          []string // additional raw keys (mapAreas/signs/models/...)
	IncludeHidden bool
	Focus         *mapdata.FocusOptions
}

var coreKeys = []string{
	"nodes", "roads", "prefabs", "companies", "cities", "countries", "ferries",
	"pois", "elevation", "roadLooks", "prefabDescriptions",
}

// Load reads parser JSON from dir through internal/mapdata.ReadMapData.
func Load(dir, mapName string, opts Options) (*Data, error) {
	keys := append(append([]string{}, coreKeys...), opts.Keys...)
	md, err := mapdata.ReadMapData(ioutil.FromDir(dir), mapName, mapdata.Options{
		Keys: keys, IncludeHiddenRoadsAndPrefabs: opts.IncludeHidden, Focus: opts.Focus,
	})
	if err != nil {
		return nil, fmt.Errorf("mapdata: %w", err)
	}
	d := &Data{MappedData: md, ModelDescriptions: map[string]*ModelDescription{}, SignDescriptions: map[string]*SignDescription{}}
	d.liftRaw()
	return d, nil
}

func str(v any) string           { s, _ := v.(string); return s }
func num(v any) float64          { f, _ := v.(float64); return f }
func asMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func asList(v any) []any         { l, _ := v.([]any); return l }
func hexUID(v any) uint64 {
	s := strings.TrimPrefix(str(v), "0x")
	if s == "" {
		return 0
	}
	var u uint64
	for _, c := range s {
		u <<= 4
		switch {
		case c >= '0' && c <= '9':
			u |= uint64(c - '0')
		case c >= 'a' && c <= 'f':
			u |= uint64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			u |= uint64(c-'A') + 10
		}
	}
	return u
}
func uids(v any) []uint64 {
	out := []uint64{}
	for _, x := range asList(v) {
		out = append(out, hexUID(x))
	}
	return out
}

func (d *Data) liftRaw() {
	if raw, ok := d.Raw["mapAreas"]; ok {
		for _, v := range raw {
			m := asMap(v)
			d.MapAreas = append(d.MapAreas, MapArea{UID: hexUID(m["uid"]), NodeUIDs: uids(m["nodeUids"]), X: num(m["x"]), Y: num(m["y"]), Color: int(num(m["color"]))})
		}
	}
	if raw, ok := d.Raw["signs"]; ok {
		for _, v := range raw {
			m := asMap(v)
			s := Sign{UID: hexUID(m["uid"]), NodeUID: hexUID(m["nodeUid"]), X: num(m["x"]), Y: num(m["y"]), Token: str(m["token"]), DlcGuard: int(num(m["dlcGuard"]))}
			for _, t := range asList(m["textItems"]) {
				s.TextItems = append(s.TextItems, str(t))
			}
			d.Signs = append(d.Signs, s)
		}
	}
	if raw, ok := d.Raw["signDescriptions"]; ok {
		for _, v := range raw {
			m := asMap(v)
			d.SignDescriptions[str(m["token"])] = &SignDescription{Token: str(m["token"]), Name: str(m["name"]), ModelDesc: str(m["modelDesc"])}
		}
	}
	if raw, ok := d.Raw["models"]; ok {
		for _, v := range raw {
			m := asMap(v)
			d.Models = append(d.Models, Model{UID: hexUID(m["uid"]), NodeUID: hexUID(m["nodeUid"]), X: num(m["x"]), Y: num(m["y"])})
		}
	}
	if raw, ok := d.Raw["modelDescriptions"]; ok {
		for _, v := range raw {
			m := asMap(v)
			tok := str(m["token"])
			d.ModelDescriptions[tok] = &ModelDescription{Token: tok, Center: vec(m["center"]), Start: vec(m["start"]), End: vec(m["end"]), Height: num(m["height"])}
		}
	}
	if raw, ok := d.Raw["achievements"]; ok {
		for _, v := range raw {
			d.Achievements = append(d.Achievements, Achievement{Token: str(asMap(v)["token"])})
		}
	}
	if raw, ok := d.Raw["mileageTargets"]; ok {
		for _, v := range raw {
			m := asMap(v)
			d.MileageTargets = append(d.MileageTargets, MileageTarget{Token: str(m["token"]), NodeUID: hexUID(m["nodeUid"])})
		}
	}
	if raw, ok := d.Raw["companyDefs"]; ok {
		for _, v := range raw {
			m := asMap(v)
			cd := CompanyDef{Token: str(m["token"])}
			for _, t := range asList(m["cityTokens"]) {
				cd.CityTokens = append(cd.CityTokens, str(t))
			}
			d.CompanyDefs = append(d.CompanyDefs, cd)
		}
	}
}

func vec(v any) Vec2 { m := asMap(v); return Vec2{X: num(m["x"]), Y: num(m["y"])} }
