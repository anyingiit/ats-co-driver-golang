// Package mapdata implements the parser JSON data schema, loader, graph/
// roundabouts readers and the writer byte contracts (REQ-LIB-046..073,
// REQ-MAP-003/016/023, REQ-GEN-009/013/014/015).
package mapdata

import (
	"math"
	"os"
	"path"
	"strconv"
	"strings"

	"ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/geom"
	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/libs/proj"
)

type MapKind string

type Node struct {
	UID, ForwardItemUID, BackwardItemUID uint64
	X, Y, Rotation                       float64
}

type Road struct {
	UID, StartNodeUID, EndNodeUID uint64
	X, Y                          float64
	Hidden                        bool
	Secret                        bool
	RoadLookToken                 string
	Offset                        float64
	MaybeDivided                  bool
	DlcGuard                      int
}

type RoadLook struct {
	Token                 string
	LanesLeft, LanesRight []string
	Offset                float64
	LaneOffset            float64
	ShoulderSpaceLeft     float64
	ShoulderSpaceRight    float64
}

type Prefab struct {
	UID             uint64
	NodeUIDs        []uint64
	Token           string
	OriginNodeIndex int
	X, Y            float64
	Hidden          bool
	Secret          bool
	// ShowSemaphores mirrors the P1 prefab flag (sector item flags bit
	// 0x00080000): the prefab's semaphores are shown in-game, so its nav
	// branches carry real traffic lights (REQ-NAV-022).
	ShowSemaphores bool
	FerryLinkUID   *uint64
	DlcGuard       int
}

type Company struct {
	UID, PrefabUID, NodeUID uint64
	X, Y                    float64
	Token                   string
}

type FerryConnection struct {
	Token              string
	NodeUID            uint64
	X, Y               float64
	Distance           float64
	IntermediatePoints []geom.Position
}

type Ferry struct {
	Token       string
	UID         uint64
	NodeUID     uint64
	X, Y        float64
	Connections []FerryConnection
}

type City struct {
	Token, Name, CountryToken string
	X, Y                      float64
}

type Country struct {
	Token, Code, Name string
	X, Y              float64
}

type Poi struct {
	Type         string
	Icon         string
	X, Y         float64
	NodeUID      uint64
	ItemNodeUIDs []uint64
	Label        string
	PrefabPath   string
	PrefabUID    uint64
	DlcGuard     int
}

type DescNode struct {
	X, Y, Z, Rotation float64
	InputLanes        []int
	OutputLanes       []int
}

type MapPoint struct {
	X, Y                  float64
	Neighbors             []int
	Type                  string
	LanesLeft, LanesRight any
	Offset                float64
	Color                 int
	RoadOver              int
	IsStart               bool
}

type NavCurve struct {
	StartX, StartY, StartRot float64
	EndX, EndY, EndRot       float64
	PrevLines, NextLines     []int
	SemaphoreID              *int
	TrafficRule              *string
}

// DescSign is one sign placed inside a prefab (.ppd signs array). Model is the
// sign model token; the stop-sign model used by P1 is "107" (REQ-NAV-022).
type DescSign struct {
	X, Y, Z  float64
	Rotation float64
	Model    string
	Part     string
}

// DescSemaphore is one traffic signal placed inside a prefab (.ppd semaphores
// array). Type is the game semaphore type: 0/1 are normal signals, 2/9 are the
// signal variants that the P1 traffic-icon logic treats as traffic lights
// (REQ-NAV-022).
type DescSemaphore struct {
	X, Y, Z   float64
	Rotation  float64
	Type      int
	Intervals [4]float64
	Cycle     float64
	Profile   string
}

type PrefabDescription struct {
	Token      string
	Path       string
	Nodes      []DescNode
	MapPoints  []MapPoint
	NavCurves  []NavCurve
	Signs      []DescSign
	Semaphores []DescSemaphore
}

type MappedData struct {
	Map                string
	Nodes              map[uint64]*Node
	Roads              map[uint64]*Road
	Prefabs            map[uint64]*Prefab
	Companies          map[uint64]*Company
	Ferries            map[string]*Ferry
	RoadLooks          map[string]*RoadLook
	PrefabDescriptions map[string]*PrefabDescription
	Cities             map[string]*City
	Countries          map[string]*Country
	Pois               []*Poi
	Elevation          [][3]float64
	Raw                map[string][]any
	Loaded             map[string]bool
}

type FocusOptions struct {
	Type         string // "city" | "coords"
	City         string
	Coords       [2]float64
	RadiusMeters float64
}

type Override struct {
	Type              string
	Comment           string
	RoadAndPrefabUIDs []uint64
}

type Options struct {
	Keys                         []string
	IncludeHiddenRoadsAndPrefabs bool
	Focus                        *FocusOptions
	DataOverridesJSONPath        *string
	Logger                       ioutil.Logger
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case nil:
		return 0
	default:
		return math.NaN()
	}
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func boolean(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func asList(v any) []any {
	if l, ok := v.([]any); ok {
		return l
	}
	return nil
}

func uid(v any) uint64 {
	s := str(v)
	if s == "" {
		return 0
	}
	v64, err := jsonx.UIDFromHex(strings.TrimPrefix(s, "0x"))
	if err != nil {
		panic(err)
	}
	return v64
}

func uids(v any) []uint64 {
	out := []uint64{}
	for _, item := range asList(v) {
		out = append(out, uid(item))
	}
	return out
}

func readArray(src ioutil.FileSource, name string) ([]any, error) {
	if !src.Has(name) {
		return nil, &base.LibError{Code: base.CodeMissingFile, Message: "missing file " + name + " in " + src.Describe()}
	}
	text, err := src.ReadUTF8(name)
	if err != nil {
		return nil, err
	}
	dec, err := jsonx.DecodeAny(text)
	if err != nil {
		return nil, &base.LibError{Code: base.CodeInvalidJSON, Message: err.Error()}
	}
	if list, ok := dec.([]any); ok {
		return list, nil
	}
	return nil, &base.LibError{Code: base.CodeInvalidJSON, Message: ""}
}

func parseNode(v any) *Node {
	m := asMap(v)
	n := &Node{UID: uid(m["uid"]), ForwardItemUID: uid(m["forwardItemUid"]), BackwardItemUID: uid(m["backwardItemUid"]), X: num(m["x"]), Y: num(m["y"]), Rotation: num(m["rotation"])}
	return n
}

func parseRoad(v any) *Road {
	m := asMap(v)
	return &Road{
		UID: uid(m["uid"]), StartNodeUID: uid(m["startNodeUid"]), EndNodeUID: uid(m["endNodeUid"]),
		X: num(m["x"]), Y: num(m["y"]), Hidden: boolean(m["hidden"]), Secret: boolean(m["secret"]),
		RoadLookToken: str(m["roadLookToken"]), Offset: num(m["offset"]), MaybeDivided: boolean(m["maybeDivided"]),
		DlcGuard: int(num(m["dlcGuard"])),
	}
}

func parsePrefab(v any) *Prefab {
	m := asMap(v)
	return &Prefab{UID: uid(m["uid"]), Token: str(m["token"]), NodeUIDs: uids(m["nodeUids"]), OriginNodeIndex: int(num(m["originNodeIndex"])), X: num(m["x"]), Y: num(m["y"]), Hidden: boolean(m["hidden"])}
}

func parsePrefabFull(v any) *Prefab {
	m := asMap(v)
	p := parsePrefab(v)
	p.ShowSemaphores = boolean(m["showSemaphores"])
	if fl, ok := m["ferryLinkUid"]; ok && str(fl) != "" {
		u := uid(fl)
		p.FerryLinkUID = &u
	}
	return p
}

func parseCompany(v any) *Company {
	m := asMap(v)
	return &Company{UID: uid(m["uid"]), PrefabUID: uid(m["prefabUid"]), NodeUID: uid(m["nodeUid"]), X: num(m["x"]), Y: num(m["y"]), Token: str(m["token"])}
}

func parseRoadLook(v any) *RoadLook {
	m := asMap(v)
	return &RoadLook{Token: str(m["token"]), LanesLeft: strList(m["lanesLeft"]), LanesRight: strList(m["lanesRight"]), Offset: num(m["offset"]), LaneOffset: num(m["laneOffset"]), ShoulderSpaceLeft: num(m["shoulderSpaceLeft"]), ShoulderSpaceRight: num(m["shoulderSpaceRight"])}
}

func strList(v any) []string {
	out := []string{}
	for _, item := range asList(v) {
		out = append(out, str(item))
	}
	return out
}

func parseFerry(v any) *Ferry {
	m := asMap(v)
	f := &Ferry{Token: str(m["token"]), UID: uid(m["uid"]), NodeUID: uid(m["nodeUid"]), X: num(m["x"]), Y: num(m["y"])}
	for _, cRaw := range asList(m["connections"]) {
		c := asMap(cRaw)
		conn := FerryConnection{Token: str(c["token"]), NodeUID: uid(c["nodeUid"]), X: num(c["x"]), Y: num(c["y"]), Distance: num(c["distance"])}
		for _, pt := range asList(c["intermediatePoints"]) {
			conn.IntermediatePoints = append(conn.IntermediatePoints, geom.Position{num(asList(pt)[0]), num(asList(pt)[1])})
		}
		f.Connections = append(f.Connections, conn)
	}
	return f
}

func parseCity(v any) *City {
	m := asMap(v)
	return &City{Token: str(m["token"]), Name: str(m["name"]), CountryToken: str(m["countryToken"]), X: num(m["x"]), Y: num(m["y"])}
}

func parseCountry(v any) *Country {
	m := asMap(v)
	return &Country{Token: str(m["token"]), Code: str(m["code"]), Name: str(m["name"]), X: num(m["x"]), Y: num(m["y"])}
}

func parsePoi(v any) *Poi {
	m := asMap(v)
	p := &Poi{Type: str(m["type"]), Icon: str(m["icon"]), X: num(m["x"]), Y: num(m["y"]), NodeUID: uid(m["nodeUid"]), Label: str(m["label"]), PrefabPath: str(m["prefabPath"]), PrefabUID: uid(m["prefabUid"]), DlcGuard: int(num(m["dlcGuard"]))}
	p.ItemNodeUIDs = uids(m["itemNodeUids"])
	return p
}

func parsePrefabDescription(token string, v any) *PrefabDescription {
	m := asMap(v)
	d := &PrefabDescription{Token: token, Path: str(m["path"])}
	for _, nRaw := range asList(m["nodes"]) {
		n := asMap(nRaw)
		dn := DescNode{X: num(n["x"]), Y: num(n["y"]), Z: num(n["z"]), Rotation: num(n["rotation"])}
		for _, lane := range asList(n["inputLanes"]) {
			dn.InputLanes = append(dn.InputLanes, int(num(lane)))
		}
		for _, lane := range asList(n["outputLanes"]) {
			dn.OutputLanes = append(dn.OutputLanes, int(num(lane)))
		}
		d.Nodes = append(d.Nodes, dn)
	}
	for _, pRaw := range asList(m["mapPoints"]) {
		p := asMap(pRaw)
		mp := MapPoint{X: num(p["x"]), Y: num(p["y"]), Type: str(p["type"]), LanesLeft: p["lanesLeft"], LanesRight: p["lanesRight"], Offset: num(p["offset"]), Color: int(num(p["color"])), RoadOver: int(num(p["roadOver"])), IsStart: boolean(asMap(p["navFlags"])["isStart"])}
		for _, nb := range asList(p["neighbors"]) {
			mp.Neighbors = append(mp.Neighbors, int(num(nb)))
		}
		d.MapPoints = append(d.MapPoints, mp)
	}
	for _, sRaw := range asList(m["signs"]) {
		s := asMap(sRaw)
		d.Signs = append(d.Signs, DescSign{
			X: num(s["x"]), Y: num(s["y"]), Z: num(s["z"]),
			Rotation: num(s["rotation"]), Model: str(s["model"]), Part: str(s["part"]),
		})
	}
	for _, sRaw := range asList(m["semaphores"]) {
		s := asMap(sRaw)
		sem := DescSemaphore{
			X: num(s["x"]), Y: num(s["y"]), Z: num(s["z"]),
			Rotation: num(s["rotation"]), Type: int(num(s["type"])),
			Cycle: num(s["cycle"]), Profile: str(s["profile"]),
		}
		for i, v := range asList(s["intervals"]) {
			if i >= len(sem.Intervals) {
				break
			}
			sem.Intervals[i] = num(v)
		}
		d.Semaphores = append(d.Semaphores, sem)
	}
	for _, cRaw := range asList(m["navCurves"]) {
		c := asMap(cRaw)
		nc := NavCurve{}
		start, end := asMap(c["start"]), asMap(c["end"])
		nc.StartX, nc.StartY, nc.StartRot = num(start["x"]), num(start["y"]), num(start["rotation"])
		nc.EndX, nc.EndY, nc.EndRot = num(end["x"]), num(end["y"]), num(end["rotation"])
		for _, l := range asList(c["prevLines"]) {
			nc.PrevLines = append(nc.PrevLines, int(num(l)))
		}
		for _, l := range asList(c["nextLines"]) {
			nc.NextLines = append(nc.NextLines, int(num(l)))
		}
		if s, ok := c["semaphoreId"]; ok {
			id := int(num(s))
			nc.SemaphoreID = &id
		}
		if r, ok := c["trafficRule"]; ok {
			rule := str(r)
			nc.TrafficRule = &rule
		}
		d.NavCurves = append(d.NavCurves, nc)
	}
	return d
}

func dist2(x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	return math.Sqrt(dx*dx + dy*dy)
}

// ReadMapData loads the requested parser JSON keys (REQ-LIB-052..065).
func ReadMapData(src ioutil.FileSource, mapKind string, opts Options) (*MappedData, error) {
	if len(opts.Keys) == 0 {
		return nil, &base.LibError{Code: base.CodePreconditionFailed, Message: "mapDataKeys must be non-empty"}
	}
	m := &MappedData{Map: mapKind, Nodes: map[uint64]*Node{}, Roads: map[uint64]*Road{}, Prefabs: map[uint64]*Prefab{}, Companies: map[uint64]*Company{}, Ferries: map[string]*Ferry{}, RoadLooks: map[string]*RoadLook{}, PrefabDescriptions: map[string]*PrefabDescription{}, Cities: map[string]*City{}, Countries: map[string]*Country{}, Raw: map[string][]any{}, Loaded: map[string]bool{}}

	allCities := []*City{}
	if list, err := readArray(src, mapKind+"-cities.json"); err == nil {
		for _, raw := range list {
			allCities = append(allCities, parseCity(raw))
		}
	} else {
		return nil, err
	}
	allCompanies := []*Company{}
	if list, err := readArray(src, mapKind+"-companies.json"); err == nil {
		for _, raw := range list {
			allCompanies = append(allCompanies, parseCompany(raw))
		}
	} else {
		return nil, err
	}
	companyPrefabs := map[uint64]bool{}
	for _, c := range allCompanies {
		companyPrefabs[c.PrefabUID] = true
	}

	forceSecret := map[uint64]bool{}
	if opts.DataOverridesJSONPath != nil {
		raw, err := os.ReadFile(*opts.DataOverridesJSONPath)
		if err != nil {
			return nil, err
		}
		if s, ok := jsonx.DecodeAny(string(raw)); ok == nil {
			for _, oRaw := range asList(s) {
				o := asMap(oRaw)
				if str(o["type"]) != "forceSecret" {
					return nil, &base.LibError{Code: base.CodeUnsupportedKey, Message: "unsupported override type"}
				}
				for _, u := range uids(o["roadAndPrefabUids"]) {
					forceSecret[u] = true
				}
			}
		}
	}

	focusCoords := [2]float64{}
	hasFocus := false
	if opts.Focus != nil {
		switch opts.Focus.Type {
		case "city":
			want := strings.ToLower(opts.Focus.City)
			var found *City
			for _, c := range allCities {
				if strings.ToLower(c.Name) == want || strings.HasPrefix(strings.ToLower(c.Token), want) {
					found = c
					break
				}
			}
			if found == nil {
				return nil, &base.LibError{Code: base.CodeUnknownFocusCity, Message: "unknown focus city " + opts.Focus.City}
			}
			focusCoords = [2]float64{found.X, found.Y}
			hasFocus = true
		case "coords":
			focusCoords = opts.Focus.Coords
			hasFocus = true
		default:
			return nil, &base.LibError{Code: base.CodeUnsupportedKey, Message: "unsupported focus type"}
		}
	}
	inFocus := func(x, y float64, pad float64) bool {
		if !hasFocus {
			return true
		}
		return dist2(x, y, focusCoords[0], focusCoords[1]) <= opts.Focus.RadiusMeters+pad
	}

	referenced := map[uint64]bool{}
	addRef := func(u uint64) {
		if u != 0 {
			referenced[u] = true
		}
	}

	requested := map[string]bool{}
	for _, k := range opts.Keys {
		requested[k] = true
	}
	readList := func(key string) ([]any, error) {
		list, err := readArray(src, mapKind+"-"+key+".json")
		if err != nil {
			return nil, err
		}
		m.Loaded[key] = true
		return list, nil
	}

	for _, key := range opts.Keys {
		switch key {
		case "nodes":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				n := parseNode(raw)
				if inFocus(n.X, n.Y, 1000) {
					m.Nodes[n.UID] = n
				}
			}
		case "roads":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				r := parseRoad(raw)
				if forceSecret[r.UID] {
					r.Hidden = false
					r.Secret = true
				}
				if !opts.IncludeHiddenRoadsAndPrefabs && r.Hidden {
					continue
				}
				if !inFocus(r.X, r.Y, 0) {
					continue
				}
				m.Roads[r.UID] = r
				addRef(r.StartNodeUID)
				addRef(r.EndNodeUID)
			}
		case "prefabs":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				p := parsePrefabFull(raw)
				if forceSecret[p.UID] {
					p.Hidden = false
					p.Secret = true
				}
				if !opts.IncludeHiddenRoadsAndPrefabs && p.Hidden && !companyPrefabs[p.UID] {
					continue
				}
				if !inFocus(p.X, p.Y, 0) {
					continue
				}
				m.Prefabs[p.UID] = p
				for _, nu := range p.NodeUIDs {
					addRef(nu)
				}
			}
		case "ferries":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				f := parseFerry(raw)
				if inFocus(f.X, f.Y, 0) {
					m.Ferries[f.Token] = f
					addRef(f.NodeUID)
					for _, c := range f.Connections {
						addRef(c.NodeUID)
					}
				}
			}
		case "companies":
			m.Companies = map[uint64]*Company{}
			for _, c := range allCompanies {
				if inFocus(c.X, c.Y, 0) {
					m.Companies[c.UID] = c
					addRef(c.NodeUID)
				}
			}
			m.Loaded["companies"] = true
		case "cities":
			for _, c := range allCities {
				if inFocus(c.X, c.Y, 0) {
					m.Cities[c.Token] = c
				}
			}
			m.Loaded["cities"] = true
		case "countries":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			cityTokens := map[string]bool{}
			for _, c := range m.Cities {
				cityTokens[c.CountryToken] = true
			}
			for _, raw := range list {
				c := parseCountry(raw)
				if len(cityTokens) == 0 || cityTokens[c.Token] {
					m.Countries[c.Token] = c
				}
			}
		case "mapAreas":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				for _, nu := range uids(asMap(raw)["nodeUids"]) {
					addRef(nu)
				}
			}
			m.Raw[key] = list
		case "pois":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				p := parsePoi(raw)
				if !inFocus(p.X, p.Y, 0) {
					continue
				}
				m.Pois = append(m.Pois, p)
				if p.NodeUID != 0 {
					addRef(p.NodeUID)
				}
				for _, u := range p.ItemNodeUIDs {
					addRef(u)
				}
			}
		case "elevation":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				triple := asList(raw)
				if len(triple) == 3 && inFocus(num(triple[0]), num(triple[1]), 0) {
					m.Elevation = append(m.Elevation, [3]float64{num(triple[0]), num(triple[1]), num(triple[2])})
				}
			}
		case "roadLooks":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				l := parseRoadLook(raw)
				m.RoadLooks[l.Token] = l
			}
		case "prefabDescriptions":
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			for _, raw := range list {
				token := str(asMap(raw)["token"])
				m.PrefabDescriptions[token] = parsePrefabDescription(token, raw)
			}
		default:
			list, err := readList(key)
			if err != nil {
				return nil, err
			}
			m.Raw[key] = list
		}
	}

	// companies consistent with loaded prefabs.
	if m.Loaded["companies"] && (m.Loaded["prefabs"] || m.Loaded["nodes"]) {
		for _, c := range m.Companies {
			if _, ok := m.Prefabs[c.PrefabUID]; !ok {
				delete(m.Companies, c.UID)
				delete(m.Nodes, c.NodeUID)
			}
		}
	}
	// nodes reference trimming.
	if m.Loaded["nodes"] && len(referenced) > 0 {
		for u := range m.Nodes {
			if !referenced[u] {
				delete(m.Nodes, u)
			}
		}
	}
	if opts.Logger != nil {
		opts.Logger.Info("read map data", mapKind, len(m.Nodes), "nodes", len(m.Roads), "roads")
	}
	return m, nil
}

// ---- graph data ----

type Neighbor struct {
	NodeUID            uint64
	Distance, Duration float64
	Direction          string
	DlcGuard           int
	IsOneLaneRoad      bool
	IsFerry            bool
}

type Neighbors struct {
	Forward, Backward []*Neighbor
}

type GraphNode struct {
	UID       uint64
	Neighbors Neighbors
}

type ServiceArea struct {
	ItemUID     uint64
	ItemType    int
	Description string
	Facilities  []string
}

type ServiceAreaEntry struct {
	UID  uint64
	Area ServiceArea
}

type GraphData struct {
	Nodes        []GraphNode
	ServiceAreas []ServiceAreaEntry
}

func (g *GraphData) Lookup() map[uint64]*GraphNode {
	out := make(map[uint64]*GraphNode, len(g.Nodes))
	for i := range g.Nodes {
		out[g.Nodes[i].UID] = &g.Nodes[i]
	}
	return out
}

func ReadGraphData(src ioutil.FileSource, mapKind string) (*GraphData, error) {
	text, err := src.ReadUTF8(mapKind + "-graph.json")
	if err != nil {
		return nil, err
	}
	return ReadGraphDataJSON(text)
}

// ReadRoundaboutsData reads <map>-roundabouts.json through a FileSource.
func ReadRoundaboutsData(src ioutil.FileSource, mapKind string) (*RoundaboutsData, error) {
	text, err := src.ReadUTF8(mapKind + "-roundabouts.json")
	if err != nil {
		return nil, err
	}
	return ReadRoundaboutsDataJSON(text)
}

func ReadGraphDataJSON(text string) (*GraphData, error) {
	root, err := jsonx.DecodeAny(text)
	if err != nil {
		return nil, err
	}
	obj := asMap(root)
	g := &GraphData{}
	for _, entryRaw := range asList(obj["graph"]) {
		entry := asList(entryRaw)
		if len(entry) != 2 {
			continue
		}
		node := GraphNode{UID: uid(entry[0])}
		neighbors := asMap(entry[1])
		for _, nRaw := range asList(neighbors["forward"]) {
			node.Neighbors.Forward = append(node.Neighbors.Forward, parseNeighbor(nRaw))
		}
		for _, nRaw := range asList(neighbors["backward"]) {
			node.Neighbors.Backward = append(node.Neighbors.Backward, parseNeighbor(nRaw))
		}
		g.Nodes = append(g.Nodes, node)
	}
	for _, entryRaw := range asList(obj["serviceAreas"]) {
		entry := asList(entryRaw)
		if len(entry) != 2 {
			continue
		}
		area := asMap(entry[1])
		sa := ServiceArea{ItemUID: uid(area["itemUid"]), ItemType: int(num(area["itemType"])), Description: str(area["description"])}
		for _, f := range asList(area["facilities"]) {
			sa.Facilities = append(sa.Facilities, str(f))
		}
		g.ServiceAreas = append(g.ServiceAreas, ServiceAreaEntry{UID: uid(entry[0]), Area: sa})
	}
	return g, nil
}

func parseNeighbor(v any) *Neighbor {
	m := asMap(v)
	n := &Neighbor{
		NodeUID: uid(m["nodeUid"]), Distance: num(m["distance"]), Duration: num(m["duration"]),
		Direction: str(m["direction"]), DlcGuard: int(num(m["dlcGuard"])),
		IsOneLaneRoad: boolean(m["isOneLaneRoad"]), IsFerry: boolean(m["isFerry"]),
	}
	return n
}

// ---- roundabouts data ----

type RoundaboutExit struct {
	ExitIndex, RotateStartIndex, NumInnerNodes int
	Angle                                      float64
}

type RoundaboutExitEntry struct {
	UID  uint64
	Exit RoundaboutExit
}

type RoundaboutPath struct {
	EntryUID uint64
	Exits    []RoundaboutExitEntry
}

type RoundaboutDesc struct {
	CycleNodeUIDs []uint64
	Paths         []RoundaboutPath
}

type RoundaboutsData struct {
	PrefabTokens []string
	Descs        []RoundaboutDesc
	DescsIndex   map[uint64]int
}

func ReadRoundaboutsDataJSON(text string) (*RoundaboutsData, error) {
	root, err := jsonx.DecodeAny(text)
	if err != nil {
		return nil, err
	}
	obj := asMap(root)
	r := &RoundaboutsData{DescsIndex: map[uint64]int{}}
	for _, t := range asList(obj["prefabTokens"]) {
		r.PrefabTokens = append(r.PrefabTokens, str(t))
	}
	for _, dRaw := range asList(obj["descs"]) {
		dMap := asMap(dRaw)
		d := RoundaboutDesc{CycleNodeUIDs: uids(dMap["cycleNodeUids"])}
		for _, pRaw := range asList(dMap["paths"]) {
			entry := asList(pRaw)
			if len(entry) != 2 {
				continue
			}
			p := RoundaboutPath{EntryUID: uid(entry[0])}
			for _, eRaw := range asList(entry[1]) {
				exitEntry := asList(eRaw)
				if len(exitEntry) != 2 {
					continue
				}
				eMap := asMap(exitEntry[1])
				p.Exits = append(p.Exits, RoundaboutExitEntry{UID: uid(exitEntry[0]), Exit: RoundaboutExit{
					ExitIndex: int(num(eMap["exitIndex"])), RotateStartIndex: int(num(eMap["rotateStartIndex"])),
					NumInnerNodes: int(num(eMap["numInnerNodes"])), Angle: num(eMap["angle"]),
				}})
			}
			d.Paths = append(d.Paths, p)
		}
		r.Descs = append(r.Descs, d)
	}
	for i, d := range r.Descs {
		for _, p := range d.Paths {
			r.DescsIndex[p.EntryUID] = i
		}
	}
	return r, nil
}

// ---- writers ----

// indentJSON renders the 2-space JSON contract. jsonx.MarshalIndent has no
// error path (the ordered renderer always returns bytes), so the writer below
// has no unreachable error branch.
func indentJSON(v any) []byte {
	enc := jsonx.NewEncoderNoHTML()
	b, _ := enc.MarshalIndent(v, "", "  ")
	return b
}

func WriteArrayFile(path string, value any) error {
	return os.WriteFile(path, indentJSON(value), 0o644)
}

func WriteGraphFile(path string, g *GraphData) error {
	graphEntries := []any{}
	for _, n := range g.Nodes {
		neighbors := jsonx.KVList{
			{Key: "forward", Value: neighborJSON(n.Neighbors.Forward)},
			{Key: "backward", Value: neighborJSON(n.Neighbors.Backward)},
		}
		graphEntries = append(graphEntries, []any{jsonx.UIDToHex(n.UID), neighbors})
	}
	areaEntries := []any{}
	for _, sa := range g.ServiceAreas {
		facilities := []any{}
		for _, f := range sa.Area.Facilities {
			facilities = append(facilities, f)
		}
		areaEntries = append(areaEntries, []any{jsonx.UIDToHex(sa.UID), jsonx.KVList{
			{Key: "facilities", Value: facilities},
			{Key: "itemUid", Value: jsonx.UIDToHex(sa.Area.ItemUID)},
			{Key: "itemType", Value: sa.Area.ItemType},
			{Key: "description", Value: sa.Area.Description},
		}})
	}
	doc := jsonx.KVList{
		{Key: "graph", Value: graphEntries},
		{Key: "serviceAreas", Value: areaEntries},
	}
	return WriteArrayFile(path, doc)
}

func neighborJSON(list []*Neighbor) []any {
	out := []any{}
	for _, n := range list {
		entry := jsonx.KVList{
			{Key: "nodeUid", Value: jsonx.UIDToHex(n.NodeUID)},
			{Key: "distance", Value: rounded2(n.Distance)},
			{Key: "duration", Value: n.Duration},
		}
		if n.IsOneLaneRoad {
			entry = append(entry, jsonx.KV{Key: "isOneLaneRoad", Value: true})
		}
		if n.IsFerry {
			entry = append(entry, jsonx.KV{Key: "isFerry", Value: true})
		}
		entry = append(entry, jsonx.KV{Key: "direction", Value: n.Direction}, jsonx.KV{Key: "dlcGuard", Value: n.DlcGuard})
		out = append(out, entry)
	}
	return out
}

func rounded2(v float64) float64 {
	f, _ := strconv.ParseFloat(jsonx.ToFixed(v, 2), 64)
	return f
}

func WriteRoundaboutsFile(path string, prefabTokens []string, descs []RoundaboutDesc) error {
	tokens := []any{}
	for _, t := range prefabTokens {
		tokens = append(tokens, t)
	}
	descList := []any{}
	for _, d := range descs {
		paths := []any{}
		for _, p := range d.Paths {
			exits := []any{}
			for _, e := range p.Exits {
				exits = append(exits, []any{jsonx.UIDToHex(e.UID), jsonx.KVList{
					{Key: "exitIndex", Value: e.Exit.ExitIndex},
					{Key: "rotateStartIndex", Value: e.Exit.RotateStartIndex},
					{Key: "numInnerNodes", Value: e.Exit.NumInnerNodes},
					{Key: "angle", Value: e.Exit.Angle},
				}})
			}
			paths = append(paths, []any{jsonx.UIDToHex(p.EntryUID), exits})
		}
		descList = append(descList, jsonx.KVList{
			{Key: "cycleNodeUids", Value: uidsJSON(d.CycleNodeUIDs)},
			{Key: "paths", Value: paths},
		})
	}
	doc := jsonx.KVList{{Key: "prefabTokens", Value: tokens}, {Key: "descs", Value: descList}}
	return WriteArrayFile(path, doc)
}

func uidsJSON(list []uint64) []any {
	out := []any{}
	for _, u := range list {
		out = append(out, jsonx.UIDToHex(u))
	}
	return out
}

func WriteGeojsonFile(path string, features []any) error {
	var b strings.Builder
	b.WriteString("{\n")
	b.WriteString("\"type\": \"FeatureCollection\",\n")
	b.WriteString("\"features\":[\n")
	for i, f := range features {
		encoded := jsonx.MarshalCompact(f)
		if i != len(features)-1 {
			b.WriteString(encoded + ",\n")
		} else {
			b.WriteString(encoded + "\n")
		}
	}
	b.WriteString("]\n")
	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

var _ = path.Base
var _ = proj.LengthOfDegree
