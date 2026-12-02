package def

import (
	"ats-co-driver/internal/libs/jsonx"
)

// Application is the game application selector (REQ-PARSER-DEF-003/032).
type Application string

const (
	// ATS selects the American Truck Simulator DLC guard table.
	ATS Application = "ats"
	// ETS2 selects the Euro Truck Simulator 2 DLC guard table.
	ETS2 Application = "eut2"
)

// Ordered is an insertion-ordered map keyed by string. It preserves the def
// pipeline result order (file traversal order, REQ-PARSER-DEF-030) while
// providing O(1) token lookup for consumers.
type Ordered[T any] struct {
	values map[string]T
	order  []string
}

// NewOrdered returns an empty insertion-ordered map.
func NewOrdered[T any]() *Ordered[T] {
	return &Ordered[T]{values: map[string]T{}}
}

// Set inserts or replaces a value; replacing keeps the original position.
func (o *Ordered[T]) Set(key string, value T) {
	if o.values == nil {
		o.values = map[string]T{}
	}
	if _, ok := o.values[key]; !ok {
		o.order = append(o.order, key)
	}
	o.values[key] = value
}

// Get returns the value for key.
func (o *Ordered[T]) Get(key string) (T, bool) {
	v, ok := o.values[key]
	return v, ok
}

// Has reports whether key exists.
func (o *Ordered[T]) Has(key string) bool {
	_, ok := o.values[key]
	return ok
}

// Len is the number of entries.
func (o *Ordered[T]) Len() int { return len(o.order) }

// Keys returns the insertion-ordered keys.
func (o *Ordered[T]) Keys() []string { return append([]string(nil), o.order...) }

// Values returns the insertion-ordered values.
func (o *Ordered[T]) Values() []T {
	out := make([]T, 0, len(o.order))
	for _, k := range o.order {
		out = append(out, o.values[k])
	}
	return out
}

// Range visits entries in insertion order until fn returns false.
func (o *Ordered[T]) Range(fn func(key string, value T) bool) {
	for _, k := range o.order {
		if !fn(k, o.values[k]) {
			return
		}
	}
}

// AsMap returns a plain map view (insertion order is lost).
func (o *Ordered[T]) AsMap() map[string]T {
	out := make(map[string]T, len(o.order))
	for k, v := range o.values {
		out[k] = v
	}
	return out
}

// TokenSet is an insertion-ordered set of tokens (e.g. vegetation models).
type TokenSet struct {
	set   map[string]bool
	order []string
}

// NewTokenSet returns an empty token set.
func NewTokenSet() *TokenSet { return &TokenSet{set: map[string]bool{}} }

// Add inserts token (idempotent; duplicates keep the first position).
func (s *TokenSet) Add(token string) {
	if s.set[token] {
		return
	}
	s.set[token] = true
	s.order = append(s.order, token)
}

// Has reports membership.
func (s *TokenSet) Has(token string) bool { return s.set[token] }

// Len is the number of tokens.
func (s *TokenSet) Len() int { return len(s.order) }

// Tokens returns the insertion-ordered tokens.
func (s *TokenSet) Tokens() []string { return append([]string(nil), s.order...) }

// UIDNames maps uint64 ids (photo album object uids) to locale tokens while
// preserving insertion order (REQ-PARSER-DEF-030 viewpoints).
type UIDNames struct {
	values map[uint64]string
	order  []uint64
}

// NewUIDNames returns an empty uid map.
func NewUIDNames() *UIDNames { return &UIDNames{values: map[uint64]string{}} }

// Set inserts or replaces a value.
func (m *UIDNames) Set(uid uint64, name string) {
	if _, ok := m.values[uid]; !ok {
		m.order = append(m.order, uid)
	}
	m.values[uid] = name
}

// Get returns the name for uid.
func (m *UIDNames) Get(uid uint64) (string, bool) {
	v, ok := m.values[uid]
	return v, ok
}

// Len is the number of entries.
func (m *UIDNames) Len() int { return len(m.order) }

// UIDs returns the insertion-ordered uids.
func (m *UIDNames) UIDs() []uint64 { return append([]uint64(nil), m.order...) }

// City is a parsed def city record (REQ-PARSER-DEF-006).
type City struct {
	Token         string
	Name          string
	NameLocalized string
	CountryToken  string
	Population    float64
	DLCGuard      int
}

// SecondaryTimeZone is one alternate time zone extent (REQ-PARSER-DEF-007).
type SecondaryTimeZone struct {
	Extent   [4]float64 // minX, minY, maxX, maxY
	TimeZone float64
}

// SpeedLimitEntry is one truck speed limit tuple (REQ-PARSER-DEF-008).
type SpeedLimitEntry struct {
	Limit      float64
	MaxLimit   float64
	UrbanLimit float64
}

// Country is a parsed def country/state record (REQ-PARSER-DEF-007/008).
type Country struct {
	Token              string
	Name               string
	NameLocalized      string
	ID                 float64
	X                  float64
	Y                  float64
	Code               string
	FuelPrice          float64
	TimeZone           float64
	TimeZoneName       string
	SecondaryTimeZones []SecondaryTimeZone
	TruckSpeedLimits   *Ordered[SpeedLimitEntry]
}

// Company is a parsed company definition (REQ-PARSER-DEF-009/010).
type Company struct {
	Token          string
	Name           string
	CityTokens     []string
	CargoInTokens  []string
	CargoOutTokens []string
	DLCGuard       int
}

// Cargo is a parsed cargo definition (REQ-PARSER-DEF-011). Raw keeps the
// schema-validated SII property order so the output object can reproduce the
// P1 spread semantics ({...rawCargo, token, ...overrides}).
type Cargo struct {
	Token           string
	Name            string
	NameLocalized   string
	Fragility       float64
	Volume          float64
	Mass            float64
	UnitRewardPerKm float64
	UnitLoadTime    float64
	BodyTypes       []string
	Overweight      bool
	Valuable        bool
	Group           []string
	DLCGuard        int
	Raw             jsonx.KVList
}

// FerryConnectionPoint is one interpolated ferry connection point.
type FerryConnectionPoint struct {
	X        float64
	Y        float64
	Rotation float64
}

// FerryConnection is a matched ferry connection (REQ-PARSER-DEF-012).
type FerryConnection struct {
	Token              string
	Price              float64
	Time               float64
	Distance           float64
	IntermediatePoints []FerryConnectionPoint
	DLCGuard           int
}

// Ferry is a parsed ferry/train terminal (REQ-PARSER-DEF-012).
type Ferry struct {
	Token         string
	Name          string
	NameLocalized string
	Connections   []FerryConnection
	DLCGuard      int
}

// PrefabNode is one prefab description node (REQ-PARSER-BIN-009).
type PrefabNode struct {
	X, Y, Z     float64
	Rotation    float64
	RotationDir [3]float64
	InputLanes  []int
	OutputLanes []int
}

// SpawnPoint is one prefab spawn point (REQ-PARSER-BIN-010).
type SpawnPoint struct {
	Type float64
	X    float64
	Y    float64
}

// TriggerPoint is one prefab trigger point (REQ-PARSER-BIN-010).
type TriggerPoint struct {
	X      float64
	Y      float64
	Action string
}

// MapPoint is a polygon or road map point (REQ-PARSER-BIN-011/012).
type MapPoint struct {
	Type      string // "road" | "polygon"
	X, Y, Z   float64
	Neighbors []int
	// polygon fields
	Color    float64
	RoadOver bool
	// road fields
	NavFlags   NavFlags
	NavNode    NavNodes
	LanesLeft  any
	LanesRight any
	Offset     float64
}

// NavFlags is the road map point control bit set.
type NavFlags struct {
	IsStart bool
	IsBase  bool
	IsExit  bool
}

// NavNodes is the road map point nav node bit set.
type NavNodes struct {
	Node0, Node1, Node2, Node3, Node4, Node5, Node6, NodeCustom bool
}

// XYZRotation is one positioned quaternion rotation.
type XYZRotation struct {
	X, Y, Z      float64
	Rotation     float64
	RotationQuat [4]float64
}

// NavCurve is one prefab navigation curve (REQ-PARSER-BIN-014).
type NavCurve struct {
	NavNodeIndex float64
	Start        XYZRotation
	End          XYZRotation
	NextLines    []int
	PrevLines    []int
	SemaphoreID  *float64
	TrafficRule  *string
}

// NavConnection is one prefab nav node connection (REQ-PARSER-BIN-015).
type NavConnection struct {
	TargetNavNodeIndex float64
	CurveIndices       []int
}

// PrefabNavNode is one prefab navigation node (REQ-PARSER-BIN-015).
type PrefabNavNode struct {
	Type        string
	EndIndex    float64
	Connections []NavConnection
}

// SignNode is one prefab sign node (REQ-PARSER-BIN-016).
type SignNode struct {
	X, Y, Z      float64
	Rotation     float64
	RotationQuat [4]float64
	Model        string
	Part         string
}

// SemaphoreNode is one prefab semaphore (REQ-PARSER-BIN-016).
type SemaphoreNode struct {
	X, Y, Z      float64
	Rotation     float64
	RotationQuat [4]float64
	Type         float64
	Intervals    [4]float64
	Cycle        float64
	Profile      string
}

// PrefabDescription is a parsed prefab (.ppd) description (REQ-PARSER-OUT-020).
type PrefabDescription struct {
	Token         string
	Path          string
	Nodes         []PrefabNode
	SpawnPoints   []SpawnPoint
	MapPoints     []MapPoint
	TriggerPoints []TriggerPoint
	NavCurves     []NavCurve
	NavNodes      []PrefabNavNode
	Signs         []SignNode
	Semaphores    []SemaphoreNode
}

// HasPolygon reports whether any map point is a polygon (REQ-PARSER-DEF-014).
func (p *PrefabDescription) HasPolygon() bool {
	for i := range p.MapPoints {
		if p.MapPoints[i].Type == "polygon" {
			return true
		}
	}
	return false
}

// ModelDescription is a parsed building model (.pmg) description
// (REQ-PARSER-OUT-021).
type ModelDescription struct {
	Token  string
	Path   string
	Center [2]float64
	Start  [2]float64
	End    [2]float64
	Height float64
}

// SignDescription is a parsed sign definition (REQ-PARSER-OUT-021).
type SignDescription struct {
	Token     string
	Name      string
	ModelDesc string
	Category  string
	Editable  bool
}

// RoadLook is a parsed road look definition (REQ-PARSER-OUT-019).
type RoadLook struct {
	Token              string
	Name               string
	LanesLeft          []string
	LanesRight         []string
	Offset             *float64
	LaneOffset         *float64
	ShoulderSpaceLeft  *float64
	ShoulderSpaceRight *float64
}

// MileageTarget is a parsed mileage sign target (REQ-PARSER-OUT-012).
type MileageTarget struct {
	Token          string
	EditorName     string
	DefaultName    string
	NameVariants   []string
	DistanceOffset float64
	NodeUID        *uint64
	X              *float64
	Y              *float64
	SearchRadius   *float64
}

// Route is a parsed special transport route (REQ-PARSER-OUT-011).
type Route struct {
	Token       string
	FromCity    string
	ToCity      string
	CargoTokens []string
	// raw keeps the schema-validated SII property order for the {route, cargoTokens}
	// spread semantics of REQ-PARSER-DEF-028 (e.g. escortFrontTags).
	raw jsonx.KVList
}

// DeliveryCompany is one company condition target of a delivery achievement.
type DeliveryCompany struct {
	Company       string
	LocationType  string
	LocationToken string
}

// DeliveryCity is one city condition target of a delivery achievement.
type DeliveryCity struct {
	CityToken string
}

// Delivery is the nested delivery object of a delivery achievement.
type Delivery struct {
	Type      string // "company" | "city" | "specialTransport"
	Companies []DeliveryCompany
	Cities    []DeliveryCity
}

// AchievementLocation is one delivery log location entry.
type AchievementLocation struct {
	Type    string // "city" | "company"
	Company string
	City    string
}

// AchievementCompany is one eachCompanyData / deliverCargoData company entry.
type AchievementCompany struct {
	Company string
	City    string
}

// Achievement is a parsed achievement union (REQ-PARSER-OUT-010).
type Achievement struct {
	Token           string
	Type            string
	Cities          []string
	CountryName     string
	HasCountryName  bool
	Locations       []AchievementLocation
	Cargos          []string
	Delivery        *Delivery
	Param           string
	Count           float64
	Role            string
	Companies       []AchievementCompany
	Sources         []string
	Targets         []string
	FerryType       string
	EndpointA       string
	EndpointB       string
	AchievementName string
}

// Result is the complete def pipeline result (REQ-PARSER-DEF-030).
type Result struct {
	Achievements   *Ordered[*Achievement]
	Routes         *Ordered[*Route]
	Cities         *Ordered[*City]
	Countries      *Ordered[*Country]
	Companies      *Ordered[*Company]
	Cargoes        *Ordered[*Cargo]
	Ferries        *Ordered[*Ferry]
	Prefabs        *Ordered[*PrefabDescription]
	Models         *Ordered[*ModelDescription]
	RoadLooks      *Ordered[*RoadLook]
	Signs          *Ordered[*SignDescription]
	Vegetation     *TokenSet
	MileageTargets *Ordered[*MileageTarget]
	Viewpoints     *UIDNames
}

func newResult() *Result {
	return &Result{
		Achievements:   NewOrdered[*Achievement](),
		Routes:         NewOrdered[*Route](),
		Cities:         NewOrdered[*City](),
		Countries:      NewOrdered[*Country](),
		Companies:      NewOrdered[*Company](),
		Cargoes:        NewOrdered[*Cargo](),
		Ferries:        NewOrdered[*Ferry](),
		Prefabs:        NewOrdered[*PrefabDescription](),
		Models:         NewOrdered[*ModelDescription](),
		RoadLooks:      NewOrdered[*RoadLook](),
		Signs:          NewOrdered[*SignDescription](),
		Vegetation:     NewTokenSet(),
		MileageTargets: NewOrdered[*MileageTarget](),
		Viewpoints:     NewUIDNames(),
	}
}
