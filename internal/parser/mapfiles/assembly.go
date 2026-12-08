package mapfiles

// ASM framework (REQ-PARSER-ASM-001..025) independent of the final def package
// API. The narrow adapter is DefSnapshot; parser-def will provide a converter
// once types.go/Result freeze. No import of internal/parser/def here.

import (
	"fmt"
	"sort"
	"strings"

	"ats-co-driver/internal/libs/jsonx"

	"ats-co-driver/internal/parser/output"
	"ats-co-driver/internal/parser/sector"
)

type SpawnPoint struct {
	X, Y float64
	Type string
}

type TriggerPoint struct {
	X, Y   float64
	Action string
}

type PrefabDef struct {
	Path          string
	Nodes         [][2]float64
	SpawnPoints   []SpawnPoint
	TriggerPoints []TriggerPoint
	OriginIndex   int
}

type FerryDef struct {
	Name          string
	NameLocalized string
}

type DefSnapshot struct {
	Cities     map[string]bool
	Countries  map[string]bool
	Companies  map[string]string
	RoadLooks  map[string]bool
	Prefabs    map[string]PrefabDef
	Models     map[string]bool
	Signs      map[string]bool
	Ferries    map[string]FerryDef
	Viewpoints map[string]string
	CitiesJSON []any
	Vegetation map[string]bool
	DefData    map[string][]any
}

type Input struct {
	Def                 DefSnapshot
	MaxDLCGuard         int
	FilterDefReferences bool
	Sectors             []SectorInput
	Icons               map[string]bool
	L10n                map[string]string
}

type SectorInput struct {
	Items []map[string]any
	Nodes []sector.Node
}

type Assembly struct {
	MapData map[string]any
	POIs    []any
	Log     []string
}

func (a *Assembly) logf(format string, args ...any) {
	a.Log = append(a.Log, fmt.Sprintf(format, args...))
}

// PostProcess assembles parser sector output into the 25-key MapData document
// plus POIs (ASM-001..010). Missing def references are warnings, not errors.
func PostProcess(in Input) (*Assembly, error) {
	a := &Assembly{MapData: map[string]any{}, POIs: []any{}}
	for _, key := range output.MapDataKeys {
		a.MapData[key] = []any{}
	}
	for _, key := range output.DefDataKeys {
		a.MapData[key] = []any{}
	}
	nodesByUID := map[uint64]sector.Node{}
	itemsByUID := map[uint64]map[string]any{}
	for _, s := range in.Sectors {
		for _, n := range s.Nodes {
			nodesByUID[n.UID] = n
		}
		for _, it := range s.Items {
			if uid, ok := it["uid"].(uint64); ok {
				itemsByUID[uid] = it
			}
		}
	}
	// ATS flags roads that have a terrain/building/curve divider running
	// alongside them. The generator uses that flag (not laneOffset alone) to
	// decide whether a road is a dual carriageway. The scan is per sector,
	// matching the reference parser, so only nearby candidates are compared.
	for _, s := range in.Sectors {
		type seg struct{ a, b uint64 }
		var dividers []seg
		for _, it := range s.Items {
			typ, _ := it["type"].(int)
			if typ != 1 && typ != 2 && typ != 44 {
				continue
			}
			a, _ := it["startNodeUid"].(uint64)
			b, _ := it["endNodeUid"].(uint64)
			if a != 0 && b != 0 {
				dividers = append(dividers, seg{a, b})
			}
		}
		if len(dividers) == 0 {
			continue
		}
		const threshold = 2.0
		near := func(u, v uint64) bool {
			a, b := nodesByUID[u], nodesByUID[v]
			dx, dy := a.X-b.X, a.Y-b.Y
			return dx*dx+dy*dy < threshold*threshold
		}
		for _, it := range s.Items {
			if typ, _ := it["type"].(int); typ != 3 {
				continue
			}
			rs, _ := it["startNodeUid"].(uint64)
			re, _ := it["endNodeUid"].(uint64)
			for _, d := range dividers {
				if (near(rs, d.a) && near(re, d.b)) || (near(rs, d.b) && near(re, d.a)) {
					it["maybeDivided"] = true
					break
				}
			}
		}
	}

	referenced := map[uint64]bool{}
	elevation := map[uint64]bool{}
	add := func(key string, v any) {
		list, _ := a.MapData[key].([]any)
		a.MapData[key] = append(list, v)
	}
	checkNodes := func(v any) []uint64 {
		var uids []uint64
		switch x := v.(type) {
		case uint64:
			uids = []uint64{x}
		case []uint64:
			uids = x
		}
		for _, uid := range uids {
			if _, ok := nodesByUID[uid]; !ok {
				a.logf("unknown nodeUid %d", uid)
			}
			referenced[uid] = true
		}
		return uids
	}
	prefabsByUID := map[uint64]map[string]any{}
	referencedPrefabs := map[string]bool{}
	referencedSigns := map[string]bool{}
	cityByToken := map[string]map[string]any{}
	citySeen := map[string]bool{}
	for _, c := range in.Def.CitiesJSON {
		m := map[string]any{}
		switch v := c.(type) {
		case map[string]any:
			m = v
		case jsonx.KVList:
			for _, kv := range v {
				m[kv.Key] = kv.Value
			}
		default:
			continue
		}
		if tok, ok := m["token"].(string); ok {
			if token, ok := m["nameLocalized"].(string); ok && token != "" {
				key := strings.ReplaceAll(token, "@", "")
				if loc, ok := in.L10n[key]; ok {
					m["name"] = loc
				}
				delete(m, "nameLocalized")
			}
			if in.MaxDLCGuard > 0 {
				if g, ok := m["dlcGuard"].(float64); ok && int(g) > in.MaxDLCGuard {
					continue
				}
			}
			cityByToken[tok] = m
		}
	}
	ferryItems := map[string]map[string]any{}
	for _, it := range orderedItems(itemsByUID) {
		typ, _ := it["type"].(int)
		uid, _ := it["uid"].(uint64)
		switch typ {
		case 12: // CityArea: merge into def city (cities key)
			tok, _ := it["token"].(string)
			c, ok := cityByToken[tok]
			if !ok {
				a.logf("unknown city area token %s", tok)
				break
			}
			areas, _ := c["areas"].([]any)
			areas = append(areas, it)
			c["areas"] = areas
			if hidden, _ := it["hidden"].(bool); !hidden {
				c["x"] = it["x"]
				c["y"] = it["y"]
				c["width"] = it["width"]
				c["height"] = it["height"]
			}
			citySeen[tok] = true
		case 3: // Road
			token, _ := it["roadLookToken"].(string)
			if !in.Def.RoadLooks[token] && token != "" {
				a.logf("unknown roadLookToken %s", token)
			}
			checkNodes(it["startNodeUid"])
			checkNodes(it["endNodeUid"])
			for _, v := range []any{it["startNodeUid"], it["endNodeUid"]} {
				if uid, ok := v.(uint64); ok {
					elevation[uid] = true
				}
			}
			add("roads", it)
		case 4: // Prefab
			token, _ := it["token"].(string)
			if _, ok := in.Def.Prefabs[token]; !ok {
				a.logf("skipping prefab without def %s", token)
				continue
			}
			checkNodes(it["nodeUids"])
			if nu, ok := it["nodeUids"].([]uint64); ok {
				for _, n := range nu {
					elevation[n] = true
				}
			}
			prefabsByUID[uid] = it
			referencedPrefabs[token] = true
			add("prefabs", it)
		case 42: // MapArea
			checkNodes(it["nodeUids"])
			if nu, ok := it["nodeUids"].([]uint64); ok {
				for _, n := range nu {
					elevation[n] = true
				}
			}
			add("mapAreas", it)
		case 18: // MapOverlay
			checkNodes(it["nodeUid"])
			a.addOverlayPOI(it, nodesByUID, in.Icons, in.Def, in.L10n)
		case 19: // Ferry
			checkNodes(it["nodeUid"])
			token, _ := it["token"].(string)
			if _, ok := in.Def.Ferries[token]; !ok {
				a.logf("unknown ferry token %s", token)
			}
			ferryItems[token] = it
			a.addFerryPOI(it, nodesByUID, token, in.Def, in.L10n)
		case 6: // Company
			checkNodes(it["nodeUid"])
			token, _ := it["token"].(string)
			if _, ok := in.Def.Companies[token]; !ok {
				a.logf("unknown company token %s", token)
			}
			add("companies", it)
			a.addCompanyPOI(it, nodesByUID, prefabsByUID, token, in.Def, in.Icons)
		case 46: // Cutscene
			checkNodes(it["nodeUid"])
			add("cutscenes", it)
			a.addCutscenePOI(it, nodesByUID, in.Def, in.L10n)
		case 34: // Trigger
			checkNodes(it["nodeUids"])
			add("triggers", it)
			if actions, ok := it["actions"].([]any); ok {
				for _, act := range actions {
					pair, _ := act.([]any)
					if len(pair) == 2 && pair[0] == "hud_parking" {
						x, _ := it["x"].(float64)
						y, _ := it["y"].(float64)
						a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "facility", "icon": "parking_ico", "fromItemType": "trigger", "dlcGuard": it["dlcGuard"], "itemNodeUids": it["nodeUids"]})
						break
					}
				}
			}
		case 36: // Sign
			checkNodes(it["nodeUid"])
			token, _ := it["token"].(string)
			if _, ok := in.Def.Signs[token]; !ok {
				a.logf("skipping unknown sign token %s", token)
				continue
			}
			referencedSigns[token] = true
			add("signs", it)
		case 5: // Model
			token, _ := it["token"].(string)
			if !in.Def.Models[token] {
				if in.Def.Vegetation[token] {
					if uid, ok := it["nodeUid"].(uint64); ok {
						elevation[uid] = true
					}
					continue
				}
				a.logf("unknown model token %s", token)
				continue
			}
			checkNodes(it["nodeUid"])
			add("models", it)
		case 41: // Trajectory
			checkNodes(it["nodeUids"])
			add("trajectories", it)
		case 1: // Terrain: elevation only
			for _, k := range []string{"startNodeUid", "endNodeUid"} {
				if uid, ok := it[k].(uint64); ok {
					elevation[uid] = true
				}
			}
		case 2, 44: // Building/Curve: dividers + elevation
			add("dividers", it)
			for _, k := range []string{"startNodeUid", "endNodeUid"} {
				if uid, ok := it[k].(uint64); ok {
					elevation[uid] = true
				}
			}
		}
	}
	a.addPrefabPOIs(prefabsByUID, nodesByUID, in.Def)
	cities := make([]any, 0, len(cityByToken))
	tokens := make([]string, 0, len(cityByToken))
	for tok := range cityByToken {
		tokens = append(tokens, tok)
	}
	sort.Strings(tokens)
	for _, tok := range tokens {
		if !citySeen[tok] {
			continue
		}
		cities = append(cities, cityByToken[tok])
	}
	a.MapData["cities"] = cities
	ferries := []any{}
	ftokens := make([]string, 0, len(in.Def.Ferries))
	for tok := range in.Def.Ferries {
		ftokens = append(ftokens, tok)
	}
	sort.Strings(ftokens)
	for _, tok := range ftokens {
		defFerry := in.Def.Ferries[tok]
		fi, ok := ferryItems[tok]
		if !ok {
			a.logf("skipping unknown ferry %s", tok)
			continue
		}
		var x, y float64
		if nUID, ok := fi["nodeUid"].(uint64); ok {
			if n, ok := nodesByUID[nUID]; ok {
				x, y = n.X, n.Y
			}
		}
		ferries = append(ferries, map[string]any{
			"token": tok, "name": defFerry.Name, "nameLocalized": defFerry.NameLocalized,
			"train": fi["train"], "uid": fi["uid"], "nodeUid": fi["nodeUid"],
			"prefabUid": fi["prefabUid"], "x": x, "y": y, "connections": []any{},
		})
	}
	a.MapData["ferries"] = ferries
	nodesOut := make([]any, 0, len(referenced))
	refUIDs := make([]uint64, 0, len(referenced))
	for uid := range referenced {
		refUIDs = append(refUIDs, uid)
	}
	sort.Slice(refUIDs, func(i, j int) bool { return refUIDs[i] < refUIDs[j] })
	for _, uid := range refUIDs {
		n, ok := nodesByUID[uid]
		if !ok {
			continue
		}
		nodesOut = append(nodesOut, map[string]any{
			"uid": n.UID, "x": n.X, "y": n.Y, "z": n.Z,
			"rotation": n.Rotation, "forwardItemUid": n.ForwardItemUID,
			"backwardItemUid":  n.BackwardItemUID,
			"forwardCountryId": n.ForwardCountryID, "backwardCountryId": n.BackwardCountryID,
		})
	}
	a.MapData["nodes"] = nodesOut
	elevOut := make([]any, 0, len(elevation))
	keys := make([]uint64, 0, len(elevation))
	for uid := range elevation {
		keys = append(keys, uid)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, uid := range keys {
		if n, ok := nodesByUID[uid]; ok {
			elevOut = append(elevOut, []any{n.X, n.Y, n.Z})
		}
	}
	a.MapData["elevation"] = elevOut
	a.MapData["pois"] = a.POIs
	for _, key := range output.DefDataKeys {
		v, ok := in.Def.DefData[key]
		if !ok {
			continue
		}
		switch key {
		case "prefabDescriptions":
			if in.FilterDefReferences {
				v = filterDefByToken(v, referencedPrefabs)
			}
		case "signDescriptions":
			if in.FilterDefReferences {
				v = filterDefByToken(v, referencedSigns)
			}
		}
		a.MapData[key] = v
	}
	return a, nil
}

func orderedItems(m map[uint64]map[string]any) []map[string]any {
	uids := make([]uint64, 0, len(m))
	for uid := range m {
		uids = append(uids, uid)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	out := make([]map[string]any, 0, len(uids))
	for _, uid := range uids {
		out = append(out, m[uid])
	}
	return out
}

func (a *Assembly) addOverlayPOI(it map[string]any, nodes map[uint64]sector.Node, icons map[string]bool, def DefSnapshot, l10n map[string]string) {
	typ, _ := it["overlayType"].(int)
	token, _ := it["token"].(string)
	x, _ := it["x"].(float64)
	y, _ := it["y"].(float64)
	switch typ {
	case 0:
		if token == "" || (icons != nil && !icons[token]) {
			a.logf("unknown road overlay token %q. skipping.", token)
			return
		}
		a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "road", "icon": token, "nodeUid": it["nodeUid"]})
	case 1:
		a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "facility", "icon": "parking_ico", "fromItemType": "mapOverlay"})
	case 4:
		labelKey := "landmark_" + token
		label, ok := l10n[labelKey]
		if !ok {
			if vp, ok2 := def.Viewpoints[labelKey]; ok2 {
				label, ok = l10n[vp]
			}
		}
		if !ok {
			a.logf("missing landmark info for item %s", token)
		}
		a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "landmark", "icon": "photo_sight_captured", "label": label})
	}
}

func (a *Assembly) addFerryPOI(it map[string]any, nodes map[uint64]sector.Node, token string, def DefSnapshot, l10n map[string]string) {
	uid, _ := it["nodeUid"].(uint64)
	n, ok := nodes[uid]
	if !ok {
		return
	}
	ferry := def.Ferries[token]
	label := ferry.Name
	if ferry.NameLocalized != "" {
		if l, ok := l10n[ferry.NameLocalized]; ok {
			label = l
		}
	}
	kind := "ferry"
	icon := "port_overlay"
	if train, _ := it["train"].(bool); train {
		kind, icon = "train", "train_ico"
	}
	a.POIs = append(a.POIs, map[string]any{"x": n.X, "y": n.Y, "type": kind, "icon": icon, "label": label})
}

func (a *Assembly) addCompanyPOI(it map[string]any, nodes map[uint64]sector.Node, prefabs map[uint64]map[string]any, token string, def DefSnapshot, icons map[string]bool) {
	if icons != nil && !icons[token] {
		a.logf("unknown company icon %s", token)
		return
	}
	uid, _ := it["nodeUid"].(uint64)
	n, ok := nodes[uid]
	if !ok {
		return
	}
	name, ok := def.Companies[token]
	if !ok {
		a.logf("unknown company name for token %s", token)
	}
	a.POIs = append(a.POIs, map[string]any{"x": n.X, "y": n.Y, "type": "company", "icon": token, "label": name, "cityToken": it["cityToken"]})
	_ = prefabs
}

func (a *Assembly) addCutscenePOI(it map[string]any, nodes map[uint64]sector.Node, def DefSnapshot, l10n map[string]string) {
	if flags, _ := it["flags"].(int); flags&0xff != 0 {
		return
	}
	uid, _ := it["uid"].(uint64)
	token, ok := def.Viewpoints[fmt.Sprintf("%d", uid)]
	if !ok {
		a.logf("missing viewpoint info for item %d", uid)
		return
	}
	label := l10n[token]
	x, _ := it["x"].(float64)
	y, _ := it["y"].(float64)
	a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "viewpoint", "icon": "viewpoint", "label": label})
}

func (a *Assembly) addPrefabPOIs(prefabs map[uint64]map[string]any, nodes map[uint64]sector.Node, def DefSnapshot) {
	for uid, it := range prefabs {
		token, _ := it["token"].(string)
		pd := def.Prefabs[token]
		for _, tp := range pd.TriggerPoints {
			if tp.Action != "hud_parking" {
				continue
			}
			x, y := tp.X, tp.Y
			if nu, ok := it["nodeUids"].([]uint64); ok && len(nu) > 0 {
				if n, ok := nodes[nu[0]]; ok {
					x, y = n.X, n.Y
				}
			}
			a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "facility", "icon": "parking_ico", "prefabUid": uid, "prefabPath": pd.Path, "fromItemType": "prefab"})
		}
		for _, sp := range pd.SpawnPoints {
			icon := ""
			switch sp.Type {
			case "GasPos":
				icon = "gas_ico"
			case "ServicePos":
				icon = "service_ico"
			case "WeightStationPos":
				icon = "weigh_station_ico"
			case "TruckDealerPos":
				icon = "dealer_ico"
			case "BuyPos":
				icon = "garage_large_ico"
			case "RecruitmentPos":
				icon = "recruitment_ico"
			}
			if icon == "" {
				continue
			}
			x, y := sp.X, sp.Y
			if nu, ok := it["nodeUids"].([]uint64); ok && len(nu) > 0 {
				if n, ok := nodes[nu[0]]; ok {
					x, y = n.X, n.Y
				}
			}
			a.POIs = append(a.POIs, map[string]any{"x": x, "y": y, "type": "facility", "icon": icon, "prefabUid": uid, "prefabPath": pd.Path})
		}
	}
}

func defEntryToken(v any) string {
	switch e := v.(type) {
	case jsonx.KVList:
		for _, kv := range e {
			if kv.Key == "token" {
				if s, ok := kv.Value.(string); ok {
					return s
				}
			}
		}
	case map[string]any:
		if s, ok := e["token"].(string); ok {
			return s
		}
	}
	return ""
}

func filterDefByToken(v any, refs map[string]bool) []any {
	list := v.([]any)
	out := make([]any, 0, len(list))
	for _, e := range list {
		if refs[defEntryToken(e)] {
			out = append(out, e)
		}
	}
	return out
}

// WriteAssembly writes the 25 MapData + 10 DefData files through the typed
// mapdata carrier (ASM output boundary; def carrier later filled by adapter).
func WriteAssembly(dir, mapName string, a *Assembly) error {
	if a == nil {
		return fmt.Errorf("nil assembly")
	}
	md, err := output.DatasetFromMap(a.MapData)
	if err != nil {
		return err
	}
	return output.WriteTypedFiles(dir, mapName, md)
}
