package def

import (
	"ats-co-driver/internal/libs/jsonx"
)

func kv(key string, value any) jsonx.KV { return jsonx.KV{Key: key, Value: value} }

func jsonStrings(items []string) []any {
	out := make([]any, 0, len(items))
	for _, s := range items {
		out = append(out, s)
	}
	return out
}

func jsonInts(items []int) []any {
	out := make([]any, 0, len(items))
	for _, n := range items {
		out = append(out, float64(n))
	}
	return out
}

func jsonFloats(items [4]float64) []any {
	out := make([]any, 0, 4)
	for _, v := range items {
		out = append(out, v)
	}
	return out
}

// DefDataKeys is the mode=defs output key set (REQ-PARSER-OUT-002).
var DefDataKeys = []string{
	"countries", "companyDefs", "roadLooks", "prefabDescriptions",
	"modelDescriptions", "signDescriptions", "achievements", "routes",
	"mileageTargets", "cargoes",
}

// DefData renders the 10 DefData JSON payloads (REQ-PARSER-OUT-002) using the
// insertion-ordered jsonx value tree (byte-compatible ordering).
func (r *Result) DefData() map[string][]any {
	return map[string][]any{
		"countries":          r.CountriesJSON(),
		"companyDefs":        r.CompaniesJSON(),
		"roadLooks":          r.RoadLooksJSON(),
		"prefabDescriptions": r.PrefabsJSON(),
		"modelDescriptions":  r.ModelsJSON(),
		"signDescriptions":   r.SignsJSON(),
		"achievements":       r.AchievementsJSON(),
		"routes":             r.RoutesJSON(),
		"mileageTargets":     r.MileageTargetsJSON(),
		"cargoes":            r.CargoesJSON(),
	}
}

// CitiesJSON renders def cities for the MapData assembly (REQ-PARSER-OUT-005).
func (r *Result) CitiesJSON() []any {
	out := make([]any, 0, r.Cities.Len())
	r.Cities.Range(func(_ string, c *City) bool {
		entry := jsonx.KVList{kv("token", c.Token), kv("name", c.Name)}
		if c.NameLocalized != "" {
			entry = append(entry, kv("nameLocalized", c.NameLocalized))
		}
		entry = append(entry, kv("countryToken", c.CountryToken), kv("population", c.Population), kv("dlcGuard", float64(c.DLCGuard)))
		out = append(out, entry)
		return true
	})
	return out
}

// CompaniesJSON renders def company records (REQ-PARSER-OUT-007).
func (r *Result) CompaniesJSON() []any {
	out := make([]any, 0, r.Companies.Len())
	r.Companies.Range(func(_ string, c *Company) bool {
		out = append(out, jsonx.KVList{
			kv("token", c.Token), kv("name", c.Name),
			kv("cityTokens", jsonStrings(c.CityTokens)),
			kv("cargoInTokens", jsonStrings(c.CargoInTokens)),
			kv("cargoOutTokens", jsonStrings(c.CargoOutTokens)),
			kv("dlcGuard", float64(c.DLCGuard)),
		})
		return true
	})
	return out
}

// CountriesJSON renders def country records (REQ-PARSER-OUT-006).
func (r *Result) CountriesJSON() []any {
	out := make([]any, 0, r.Countries.Len())
	r.Countries.Range(func(_ string, c *Country) bool {
		zones := make([]any, 0, len(c.SecondaryTimeZones))
		for _, z := range c.SecondaryTimeZones {
			zones = append(zones, jsonx.KVList{
				kv("extent", []any{z.Extent[0], z.Extent[1], z.Extent[2], z.Extent[3]}),
				kv("timeZone", z.TimeZone),
			})
		}
		limits := jsonx.KVList{}
		if c.TruckSpeedLimits != nil {
			c.TruckSpeedLimits.Range(func(class string, l SpeedLimitEntry) bool {
				limits = append(limits, kv(class, jsonx.KVList{
					kv("limit", l.Limit), kv("maxLimit", l.MaxLimit), kv("urbanLimit", l.UrbanLimit),
				}))
				return true
			})
		}
		out = append(out, jsonx.KVList{
			kv("token", c.Token), kv("name", c.Name), kv("id", c.ID),
			kv("x", c.X), kv("y", c.Y), kv("code", c.Code),
			kv("fuelPrice", c.FuelPrice), kv("timeZone", c.TimeZone),
			kv("timeZoneName", c.TimeZoneName), kv("secondaryTimeZones", zones),
			kv("truckSpeedLimits", limits),
		})
		return true
	})
	return out
}

// CargoesJSON renders def cargo records (REQ-PARSER-OUT-008).
func (r *Result) CargoesJSON() []any {
	out := make([]any, 0, r.Cargoes.Len())
	r.Cargoes.Range(func(_ string, c *Cargo) bool {
		out = append(out, c.jsonValue())
		return true
	})
	return out
}

func (c *Cargo) jsonValue() jsonx.KVList {
	entry := jsonx.KVList{kv("token", c.Token)}
	overridden := map[string]bool{}
	for _, item := range c.Raw {
		switch item.Key {
		case "name":
			entry = append(entry, kv("name", c.Name))
			overridden["name"] = true
		case "overweight":
			if c.Overweight {
				entry = append(entry, kv("overweight", true))
			}
			overridden["overweight"] = true
		case "valuable":
			if c.Valuable {
				entry = append(entry, kv("valuable", true))
			}
			overridden["valuable"] = true
		case "fragility":
			entry = append(entry, kv("fragility", c.Fragility))
			overridden["fragility"] = true
		case "unitLoadTime":
			entry = append(entry, kv("unitLoadTime", c.UnitLoadTime))
			overridden["unitLoadTime"] = true
		default:
			entry = append(entry, kv(item.Key, item.Value))
		}
	}
	if c.NameLocalized != "" && !overridden["nameLocalized"] {
		entry = append(entry, kv("nameLocalized", c.NameLocalized))
	}
	if !overridden["fragility"] {
		entry = append(entry, kv("fragility", c.Fragility))
	}
	if c.Overweight && !overridden["overweight"] {
		entry = append(entry, kv("overweight", true))
	}
	if c.Valuable && !overridden["valuable"] {
		entry = append(entry, kv("valuable", true))
	}
	if !overridden["unitLoadTime"] {
		entry = append(entry, kv("unitLoadTime", c.UnitLoadTime))
	}
	entry = append(entry, kv("dlcGuard", float64(c.DLCGuard)))
	return entry
}

// FerriesJSON renders def ferries for the MapData assembly (REQ-PARSER-OUT-009).
func (r *Result) FerriesJSON() []any {
	out := make([]any, 0, r.Ferries.Len())
	r.Ferries.Range(func(_ string, f *Ferry) bool {
		connections := make([]any, 0, len(f.Connections))
		for _, c := range f.Connections {
			points := make([]any, 0, len(c.IntermediatePoints))
			for _, p := range c.IntermediatePoints {
				points = append(points, jsonx.KVList{kv("x", p.X), kv("y", p.Y), kv("rotation", p.Rotation)})
			}
			conc := jsonx.KVList{
				kv("token", c.Token), kv("price", c.Price), kv("time", c.Time),
				kv("distance", c.Distance), kv("intermediatePoints", points),
				kv("dlcGuard", float64(c.DLCGuard)),
			}
			connections = append(connections, conc)
		}
		entry := jsonx.KVList{kv("token", f.Token), kv("name", f.Name)}
		if f.NameLocalized != "" {
			entry = append(entry, kv("nameLocalized", f.NameLocalized))
		}
		entry = append(entry, kv("connections", connections), kv("dlcGuard", float64(f.DLCGuard)))
		out = append(out, entry)
		return true
	})
	return out
}

// RoadLooksJSON renders def road looks (REQ-PARSER-OUT-019).
func (r *Result) RoadLooksJSON() []any {
	out := make([]any, 0, r.RoadLooks.Len())
	r.RoadLooks.Range(func(_ string, l *RoadLook) bool {
		entry := jsonx.KVList{
			kv("token", l.Token), kv("name", l.Name),
			kv("lanesLeft", jsonStrings(l.LanesLeft)), kv("lanesRight", jsonStrings(l.LanesRight)),
		}
		if l.Offset != nil {
			entry = append(entry, kv("offset", *l.Offset))
		}
		if l.LaneOffset != nil {
			entry = append(entry, kv("laneOffset", *l.LaneOffset))
		}
		if l.ShoulderSpaceLeft != nil {
			entry = append(entry, kv("shoulderSpaceLeft", *l.ShoulderSpaceLeft))
		}
		if l.ShoulderSpaceRight != nil {
			entry = append(entry, kv("shoulderSpaceRight", *l.ShoulderSpaceRight))
		}
		out = append(out, entry)
		return true
	})
	return out
}

// SignsJSON renders def sign descriptions (REQ-PARSER-OUT-021).
func (r *Result) SignsJSON() []any {
	out := make([]any, 0, r.Signs.Len())
	r.Signs.Range(func(_ string, s *SignDescription) bool {
		out = append(out, jsonx.KVList{
			kv("token", s.Token), kv("name", s.Name), kv("modelDesc", s.ModelDesc),
			kv("category", s.Category), kv("editable", s.Editable),
		})
		return true
	})
	return out
}

// ModelsJSON renders def building models (REQ-PARSER-OUT-021).
func (r *Result) ModelsJSON() []any {
	out := make([]any, 0, r.Models.Len())
	r.Models.Range(func(_ string, m *ModelDescription) bool {
		out = append(out, jsonx.KVList{
			kv("token", m.Token), kv("path", m.Path),
			kv("center", jsonx.KVList{kv("x", m.Center[0]), kv("y", m.Center[1])}),
			kv("start", jsonx.KVList{kv("x", m.Start[0]), kv("y", m.Start[1])}),
			kv("end", jsonx.KVList{kv("x", m.End[0]), kv("y", m.End[1])}),
			kv("height", m.Height),
		})
		return true
	})
	return out
}

// PrefabsJSON renders prefab descriptions (REQ-PARSER-OUT-020).
func (r *Result) PrefabsJSON() []any {
	out := make([]any, 0, r.Prefabs.Len())
	r.Prefabs.Range(func(_ string, p *PrefabDescription) bool {
		out = append(out, p.jsonValue())
		return true
	})
	return out
}

func (p *PrefabDescription) jsonValue() jsonx.KVList {
	nodes := make([]any, 0, len(p.Nodes))
	for _, n := range p.Nodes {
		nodes = append(nodes, jsonx.KVList{
			kv("x", n.X), kv("y", n.Y), kv("z", n.Z), kv("rotation", n.Rotation),
			kv("rotationDir", []any{n.RotationDir[0], n.RotationDir[1], n.RotationDir[2]}),
			kv("inputLanes", jsonInts(n.InputLanes)), kv("outputLanes", jsonInts(n.OutputLanes)),
		})
	}
	spawns := make([]any, 0, len(p.SpawnPoints))
	for _, s := range p.SpawnPoints {
		spawns = append(spawns, jsonx.KVList{kv("type", s.Type), kv("x", s.X), kv("y", s.Y)})
	}
	points := make([]any, 0, len(p.MapPoints))
	for i := range p.MapPoints {
		points = append(points, p.MapPoints[i].jsonValue())
	}
	triggers := make([]any, 0, len(p.TriggerPoints))
	for _, t := range p.TriggerPoints {
		triggers = append(triggers, jsonx.KVList{kv("x", t.X), kv("y", t.Y), kv("action", t.Action)})
	}
	curves := make([]any, 0, len(p.NavCurves))
	for _, c := range p.NavCurves {
		entry := jsonx.KVList{
			kv("navNodeIndex", c.NavNodeIndex),
			kv("start", c.Start.jsonValue()), kv("end", c.End.jsonValue()),
			kv("nextLines", jsonInts(c.NextLines)), kv("prevLines", jsonInts(c.PrevLines)),
		}
		if c.SemaphoreID != nil {
			entry = append(entry, kv("semaphoreId", *c.SemaphoreID))
		}
		if c.TrafficRule != nil {
			entry = append(entry, kv("trafficRule", *c.TrafficRule))
		}
		curves = append(curves, entry)
	}
	navNodes := make([]any, 0, len(p.NavNodes))
	for _, n := range p.NavNodes {
		conns := make([]any, 0, len(n.Connections))
		for _, c := range n.Connections {
			conns = append(conns, jsonx.KVList{
				kv("targetNavNodeIndex", c.TargetNavNodeIndex),
				kv("curveIndices", jsonInts(c.CurveIndices)),
			})
		}
		navNodes = append(navNodes, jsonx.KVList{kv("type", n.Type), kv("endIndex", n.EndIndex), kv("connections", conns)})
	}
	signs := make([]any, 0, len(p.Signs))
	for _, s := range p.Signs {
		signs = append(signs, jsonx.KVList{
			kv("x", s.X), kv("y", s.Y), kv("z", s.Z), kv("rotation", s.Rotation),
			kv("rotationQuat", jsonFloats(s.RotationQuat)), kv("model", s.Model), kv("part", s.Part),
		})
	}
	semaphores := make([]any, 0, len(p.Semaphores))
	for _, s := range p.Semaphores {
		semaphores = append(semaphores, jsonx.KVList{
			kv("x", s.X), kv("y", s.Y), kv("z", s.Z), kv("rotation", s.Rotation),
			kv("rotationQuat", jsonFloats(s.RotationQuat)), kv("type", s.Type),
			kv("intervals", jsonFloats(s.Intervals)), kv("cycle", s.Cycle), kv("profile", s.Profile),
		})
	}
	return jsonx.KVList{
		kv("token", p.Token), kv("path", p.Path), kv("nodes", nodes),
		kv("spawnPoints", spawns), kv("mapPoints", points), kv("triggerPoints", triggers),
		kv("navCurves", curves), kv("navNodes", navNodes), kv("signs", signs),
		kv("semaphores", semaphores),
	}
}

func (r XYZRotation) jsonValue() jsonx.KVList {
	return jsonx.KVList{
		kv("x", r.X), kv("y", r.Y), kv("z", r.Z), kv("rotation", r.Rotation),
		kv("rotationQuat", jsonFloats(r.RotationQuat)),
	}
}

func (p *MapPoint) jsonValue() jsonx.KVList {
	entry := jsonx.KVList{
		kv("x", p.X), kv("y", p.Y), kv("z", p.Z), kv("neighbors", jsonInts(p.Neighbors)),
		kv("type", p.Type),
	}
	if p.Type == "polygon" {
		entry = append(entry, kv("color", p.Color), kv("roadOver", p.RoadOver))
		return entry
	}
	entry = append(entry,
		kv("navFlags", jsonx.KVList{
			kv("isStart", p.NavFlags.IsStart), kv("isBase", p.NavFlags.IsBase), kv("isExit", p.NavFlags.IsExit),
		}),
		kv("navNode", jsonx.KVList{
			kv("node0", p.NavNode.Node0), kv("node1", p.NavNode.Node1), kv("node2", p.NavNode.Node2),
			kv("node3", p.NavNode.Node3), kv("node4", p.NavNode.Node4), kv("node5", p.NavNode.Node5),
			kv("node6", p.NavNode.Node6), kv("nodeCustom", p.NavNode.NodeCustom),
		}),
		kv("lanesLeft", p.LanesLeft), kv("lanesRight", p.LanesRight), kv("offset", p.Offset),
	)
	return entry
}

// RoutesJSON renders special transport routes (REQ-PARSER-OUT-011).
func (r *Result) RoutesJSON() []any {
	out := make([]any, 0, r.Routes.Len())
	r.Routes.Range(func(_ string, rt *Route) bool {
		entry := jsonx.KVList{kv("token", rt.Token)}
		if rt.raw != nil {
			entry = append(entry, rt.raw...)
		} else {
			entry = append(entry, kv("fromCity", rt.FromCity), kv("toCity", rt.ToCity))
		}
		entry = append(entry, kv("cargoTokens", jsonStrings(rt.CargoTokens)))
		out = append(out, entry)
		return true
	})
	return out
}

// MileageTargetsJSON renders mileage targets (REQ-PARSER-OUT-012).
func (r *Result) MileageTargetsJSON() []any {
	out := make([]any, 0, r.MileageTargets.Len())
	r.MileageTargets.Range(func(_ string, m *MileageTarget) bool {
		entry := jsonx.KVList{
			kv("token", m.Token), kv("editorName", m.EditorName), kv("defaultName", m.DefaultName),
			kv("nameVariants", jsonStrings(m.NameVariants)), kv("distanceOffset", m.DistanceOffset),
		}
		if m.NodeUID != nil {
			entry = append(entry, kv("nodeUid", jsonx.UIDToHex(*m.NodeUID)))
		}
		if m.X != nil {
			entry = append(entry, kv("x", *m.X))
		}
		if m.Y != nil {
			entry = append(entry, kv("y", *m.Y))
		}
		if m.SearchRadius != nil {
			entry = append(entry, kv("searchRadius", *m.SearchRadius))
		}
		out = append(out, entry)
		return true
	})
	return out
}

// AchievementsJSON renders achievements keyed by achievement name
// (REQ-PARSER-OUT-010).
func (r *Result) AchievementsJSON() []any {
	out := make([]any, 0, r.Achievements.Len())
	r.Achievements.Range(func(_ string, a *Achievement) bool {
		out = append(out, a.jsonValue())
		return true
	})
	return out
}

func (a *Achievement) jsonValue() jsonx.KVList {
	entry := jsonx.KVList{kv("token", a.Token), kv("type", a.Type)}
	switch a.Type {
	case "visitCityData":
		entry = append(entry, kv("cities", jsonStrings(a.Cities)))
		if a.HasCountryName {
			entry = append(entry, kv("countryName", a.CountryName))
		}
	case "deliveryLogData":
		locations := make([]any, 0, len(a.Locations))
		for _, l := range a.Locations {
			if l.Type == "company" {
				locations = append(locations, jsonx.KVList{
					kv("type", "company"), kv("company", l.Company), kv("city", l.City),
				})
			} else {
				locations = append(locations, jsonx.KVList{kv("type", "city"), kv("city", l.City)})
			}
		}
		entry = append(entry, kv("locations", locations), kv("cargos", jsonStrings(a.Cargos)))
	case "delivery":
		delivery := jsonx.KVList{kv("type", a.Delivery.Type)}
		switch a.Delivery.Type {
		case "company":
			companies := make([]any, 0, len(a.Delivery.Companies))
			for _, c := range a.Delivery.Companies {
				companies = append(companies, jsonx.KVList{
					kv("company", c.Company), kv("locationType", c.LocationType), kv("locationToken", c.LocationToken),
				})
			}
			delivery = append(delivery, kv("companies", companies))
		case "city":
			cities := make([]any, 0, len(a.Delivery.Cities))
			for _, c := range a.Delivery.Cities {
				cities = append(cities, jsonx.KVList{kv("cityToken", c.CityToken)})
			}
			delivery = append(delivery, kv("cities", cities))
		}
		entry = append(entry, kv("delivery", delivery))
	case "eachCompanyData", "deliverCargoData":
		companies := make([]any, 0, len(a.Companies))
		for _, c := range a.Companies {
			companies = append(companies, jsonx.KVList{kv("company", c.Company), kv("city", c.City)})
		}
		entry = append(entry, kv("role", a.Role), kv("companies", companies))
	case "triggerData":
		entry = append(entry, kv("param", a.Param), kv("count", a.Count))
	case "eachDeliveryPoint":
		entry = append(entry, kv("sources", jsonStrings(a.Sources)), kv("targets", jsonStrings(a.Targets)))
	case "ferryData":
		entry = append(entry, kv("ferryType", a.FerryType))
		if a.FerryType == "all" {
			entry = append(entry, kv("endpointA", a.EndpointA), kv("endpointB", a.EndpointB))
		}
	case "limitData":
		entry = append(entry, kv("achievementName", a.AchievementName))
	}
	return entry
}
