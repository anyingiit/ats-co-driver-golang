package nav

import "math"

type NodeUid uint64

type XZ struct{ X, Y float64 }
type LngLat struct{ Lng, Lat float64 }
type GamePosition3 struct{ X, Y, Z float64 }
type UnitHeading float64
type Degrees float64
type Radians float64
type GameMeters float64
type MapMeters float64
type PhysicalMeters float64
type RealSeconds float64
type GameMinutes float64
type BearingDegrees float64

type Direction string

const (
	Forward  Direction = "forward"
	Backward Direction = "backward"
)

type Mode string

const (
	Fastest    Mode = "fastest"
	Shortest   Mode = "shortest"
	SmallRoads Mode = "smallRoads"
)

type MapKind string

const (
	MapUSA    MapKind = "usa"
	MapEurope MapKind = "europe"
)

type BranchType int

const (
	BranchNone BranchType = iota
	Depart
	Arrive
	TurnLeft
	TurnRight
	TurnSlightLeft
	TurnSlightRight
	TurnSharpLeft
	TurnSharpRight
	TurnStraight
	Merge
	ForkLeft
	ForkRight
	RoundBR
	RoundR
	RoundTR
	RoundT
	RoundTL
	RoundL
	RoundBL
	RoundB
)

const (
	MAP_SCALE                     = 20.0
	MAP_MILE_M                    = 1609.344
	BASE_TZ_MIN                   = -420
	OFF_ROUTE_M                   = 40.0
	ARRIVAL_RADIUS_M              = 40.0
	ARRIVAL_SETTLE_MS             = 8000
	STALE_BINDING_TIMEOUT_MS      = 10000
	PAIRING_CODE_TTL_MS           = 600000
	SCORE_LINE_DECAY_M            = 20.0
	VOICE_DEFAULT_EARLY_M         = 2000.0
	VOICE_HIGHWAY_SPEED_MPS       = 18.0
	VOICE_FINAL_HIGHWAY_MIN_M     = 120.0
	VOICE_FINAL_HIGHWAY_SPEED_SEC = 6.0
	VOICE_FINAL_TOWN_MIN_M        = 50.0
	VOICE_FINAL_TOWN_SPEED_SEC    = 8.0
	VOICE_CHAINED_DISTANCE_M      = 300.0
	VOICE_MIN_EARLY_GAP_MS        = 5000
)

type Neighbor struct {
	NodeUID       NodeUid
	Distance      float64
	Duration      float64
	Direction     Direction
	DlcGuard      int
	IsOneLaneRoad bool
	IsFerry       bool
}

type Neighbors struct {
	Forward  []Neighbor
	Backward []Neighbor
}

type GraphData map[NodeUid]Neighbors

type RouteKey struct {
	Start, End NodeUid
	Direction  Direction
	Mode       Mode
	Map        MapKind
}

type ParsedRouteKey = RouteKey

type RouteNode struct {
	NodeUID   NodeUid
	X, Z      float64
	Distance  float64
	Duration  float64
	Direction Direction
	DlcGuard  int
}

type RawRoute struct {
	Success  bool
	Key      RouteKey
	Mode     Mode
	Route    []Neighbor
	Distance float64
	Duration float64
	Score    float64
	NumIters int
}

type RouteStep struct {
	Direction BranchType
	Banner    string
	Exit      int
	Distance  float64
	Duration  float64
	LonLat    LngLat
	Then      BranchType
	// Lanes carries the lane guidance for this step when the junction offers a
	// choice of input lanes (JunctionPanel inputs, REQ-NAV-020/023).
	Lanes *LaneHint
}

func NormalizeDeg(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}

func NormalizeBearing(d float64) float64 {
	d = math.Mod(d+180, 360)
	if d < 0 {
		d += 360
	}
	return d - 180
}

func (u NodeUid) Hex() string {
	if u == 0 {
		return "0"
	}
	digits := "0123456789abcdef"
	var b [16]byte
	i := len(b)
	v := uint64(u)
	for v > 0 {
		i--
		b[i] = digits[v&0xf]
		v >>= 4
	}
	return string(b[i:])
}

func (d Direction) Valid() bool { return d == Forward || d == Backward }
func (m Mode) Valid() bool      { return m == Fastest || m == Shortest || m == SmallRoads }
func (m MapKind) Valid() bool   { return m == MapUSA || m == MapEurope }

func ApproxFloat(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}
