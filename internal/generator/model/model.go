// Package model defines the generator-side map data view consumed by the pipeline.
// Field types follow 05-interfaces/map-data.ts; all UIDs are uint64 (JSON: hex).
package model

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// HexUID is a uint64 encoded in parser JSON as lowercase hex without 0x.
type HexUID uint64

func (u *HexUID) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" {
		return nil
	}
	if len(s) >= 2 && s[0] == '"' {
		s = s[1 : len(s)-1]
	}
	if s == "" {
		return nil
	}
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return fmt.Errorf("invalid hex uid %q: %w", s, err)
	}
	*u = HexUID(v)
	return nil
}

// UID returns the numeric uid.
func (u HexUID) UID() uint64 { return uint64(u) }

type Node struct {
	UID             HexUID  `json:"uid"`
	ForwardItemUID  HexUID  `json:"forwardItemUid"`
	BackwardItemUID HexUID  `json:"backwardItemUid"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	Rotation        float64 `json:"rotation"`
	ForwardCountry  int     `json:"forwardCountryId"`
	BackwardCountry int     `json:"backwardCountryId"`
}

type Road struct {
	UID          HexUID  `json:"uid"`
	StartNodeUID HexUID  `json:"startNodeUid"`
	EndNodeUID   HexUID  `json:"endNodeUid"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
	Hidden       bool    `json:"hidden"`
	Secret       bool    `json:"secret"`
	DlcGuard     int     `json:"dlcGuard"`
	RoadLook     string  `json:"roadLookToken"`
	Length       float64 `json:"length"`
}

type Prefab struct {
	UID          HexUID   `json:"uid"`
	NodeUids     []HexUID `json:"nodeUids"`
	X            float64  `json:"x"`
	Y            float64  `json:"y"`
	Hidden       bool     `json:"hidden"`
	Secret       bool     `json:"secret"`
	Token        string   `json:"token"`
	DlcGuard     int      `json:"dlcGuard"`
	FerryLinkUID HexUID   `json:"ferryLinkUid"`
}

type Company struct {
	UID       HexUID  `json:"uid"`
	PrefabUID HexUID  `json:"prefabUid"`
	NodeUID   HexUID  `json:"nodeUid"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Token     string  `json:"token"`
	City      string  `json:"cityToken"`
}

type City struct {
	Token        string  `json:"token"`
	Name         string  `json:"name"`
	CountryToken string  `json:"countryToken"`
	X            float64 `json:"x"`
	Y            float64 `json:"y"`
}

type Country struct {
	Token string `json:"token"`
	Name  string `json:"name"`
	Code  string `json:"code"`
	ID    int    `json:"id"`
}

type FerryConn struct {
	Token         string  `json:"token"`
	NodeUID       HexUID  `json:"nodeUid"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	DlcGuard      int     `json:"dlcGuard"`
	Distance      float64 `json:"distance"`
}
type Ferry struct {
	UID         HexUID     `json:"uid"`
	Token       string     `json:"token"`
	NodeUID     HexUID     `json:"nodeUid"`
	X           float64    `json:"x"`
	Y           float64    `json:"y"`
	Train       bool       `json:"train"`
	Connections []FerryConn `json:"connections"`
}

type MapArea struct {
	UID      HexUID   `json:"uid"`
	NodeUids []HexUID `json:"nodeUids"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	Color    int      `json:"color"`
}

type Poi struct {
	Type         string   `json:"type"`
	Icon         string   `json:"icon"`
	NodeUID      HexUID   `json:"nodeUid"`
	ItemNodeUids []HexUID `json:"itemNodeUids"`
	X            float64  `json:"x"`
	Y            float64  `json:"y"`
	Label        string   `json:"label"`
	CityToken    string   `json:"cityToken"`
}

type Sign struct {
	UID     HexUID  `json:"uid"`
	NodeUID HexUID  `json:"nodeUid"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
}

type Model struct {
	UID     HexUID  `json:"uid"`
	NodeUID HexUID  `json:"nodeUid"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
}

type ModelDescription struct {
	Token  string  `json:"token"`
	Center [2]float64 `json:"center"`
	Start  [2]float64 `json:"start"`
	End    [2]float64 `json:"end"`
	Height float64 `json:"height"`
}

type Achievement struct{ Token string `json:"token"` }
type Cargo struct{ Token string `json:"token"` }
type CompanyDef struct {
	Token      string   `json:"token"`
	CityTokens []string `json:"cityTokens"`
}
type MileageTarget struct {
	Token    string `json:"token"`
	NodeUID  HexUID `json:"nodeUid"`
}
type ElevationPoint [3]float64

// MappedData is the in-memory view used by graph/geojson/commands.
type MappedData struct {
	Map                 string
	Nodes               map[uint64]*Node
	Roads               map[uint64]*Road
	Prefabs             map[uint64]*Prefab
	Companies           map[uint64]*Company
	CompanyDefs         []CompanyDef
	Cities              map[string]*City
	Countries           map[string]*Country
	Ferries             map[string]*Ferry
	MapAreas            map[uint64]*MapArea
	Pois                []Poi
	Signs               map[uint64]*Sign
	Models              map[uint64]*Model
	ModelDescriptions   map[string]*ModelDescription
	Achievements        []Achievement
	Cargoes             []Cargo
	MileageTargets      []MileageTarget
	Elevation           []ElevationPoint
	Raw                 map[string]json.RawMessage
}

func New() *MappedData {
	return &MappedData{
		Nodes: map[uint64]*Node{}, Roads: map[uint64]*Road{}, Prefabs: map[uint64]*Prefab{},
		Companies: map[uint64]*Company{}, Cities: map[string]*City{}, Countries: map[string]*Country{},
		Ferries: map[string]*Ferry{}, MapAreas: map[uint64]*MapArea{}, Signs: map[uint64]*Sign{},
		Models: map[uint64]*Model{}, ModelDescriptions: map[string]*ModelDescription{}, Raw: map[string]json.RawMessage{},
	}
}
