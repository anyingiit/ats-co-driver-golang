package nav

import "math"

var (
	earthRadiusMeters = 6370997.0
	// lengthOfDegree matches the TS expression (R * Math.PI) / 180 evaluated
	// with identical IEEE operation order.
	lengthOfDegree = (earthRadiusMeters * math.Pi) / 180
)

// proj4 constants (proj4js lib/constants/values.js): D2R/R2D are decimal
// literals, not Math.PI/180, and must be used verbatim for bit parity.
const (
	projD2R    = 0.01745329251994329577
	projR2D    = 57.29577951308232088
	projHalfPi = math.Pi / 2
	projSPI    = 3.14159265359
	projEPSLN  = 1.0e-10
)

// LccParams: standard parallels, origin latitude, central meridian, unit factors.
type LccParams struct {
	Lat1, Lat2, Lat0, Lon0  float64
	FactorNorth, FactorEast float64
	OffsetX, OffsetY        float64
	Radius                  float64
	UkScale                 float64
	CalaisX, CalaisY        float64
	SectorSize              float64
}

var (
	AtsLCC  = LccParams{Lat1: 33, Lat2: 45, Lat0: 39, Lon0: -96, FactorNorth: -0.00017706234, FactorEast: 0.000176689948, Radius: earthRadiusMeters}
	Ets2LCC = LccParams{Lat1: 37, Lat2: 65, Lat0: 50, Lon0: 15, FactorNorth: -0.000171570875, FactorEast: 0.0001729241463, OffsetX: 16660, OffsetY: 4150, Radius: earthRadiusMeters, UkScale: 0.75, CalaisX: -31100, CalaisY: -5500, SectorSize: 4000}
)

// projInit reproduces proj4js lcc init for a sphere (e = 0): msfnz => cos(phi),
// tsfnz => tan(0.5*(HALF_PI - phi)); ns/f0/rh follow the proj4 operation order.
func (p LccParams) projInit() (ns, f0, rh float64) {
	lat1 := p.Lat1 * projD2R
	lat2 := p.Lat2 * projD2R
	lat0 := p.Lat0 * projD2R
	ms1 := math.Cos(lat1)
	ms2 := math.Cos(lat2)
	ts1 := math.Tan(0.5 * (projHalfPi - lat1))
	ts2 := math.Tan(0.5 * (projHalfPi - lat2))
	ts0 := math.Tan(0.5 * (projHalfPi - lat0))
	if math.Abs(p.Lat1-p.Lat2) > projEPSLN {
		ns = math.Log(ms1/ms2) / math.Log(ts1/ts2)
	} else {
		ns = math.Sin(lat1)
	}
	if math.IsNaN(ns) {
		ns = math.Sin(lat1)
	}
	f0 = ms1 / (ns * math.Pow(ts1, ns))
	rh = p.Radius * f0 * math.Pow(ts0, ns)
	return
}

// adjustLon mirrors proj4js common/adjust_lon.js.
func adjustLon(x float64) float64 {
	if math.Abs(x) <= projSPI {
		return x
	}
	sign := 1.0
	if x < 0 {
		sign = -1
	}
	return x - sign*(math.Pi*2)
}

// ToLngLat mirrors fromAtsCoordsToWgs84/fromEts2CoordsToWgs84 (proj4 lcc inverse).
func (p LccParams) ToLngLat(g GameXZ) LngLat {
	x := g.X
	y := g.Y
	if p.OffsetX != 0 || p.OffsetY != 0 {
		x -= p.OffsetX
		y -= p.OffsetY
	}
	if p.UkScale > 0 {
		sx := math.Floor(g.X / p.SectorSize)
		sy := math.Floor(g.Y / p.SectorSize)
		if sx <= -8 && sy <= -2 && !(sx == -8 && sy == -2) {
			x = (x + p.CalaisX/2) * p.UkScale
			y = (y + p.CalaisY/2) * p.UkScale
		}
	}
	x = x * p.FactorEast * lengthOfDegree
	y = y * p.FactorNorth * lengthOfDegree
	ns, f0, rh := p.projInit()
	xx := x
	yy := rh - y
	rh1 := math.Sqrt(xx*xx + yy*yy)
	theta := math.Atan2(xx, yy)
	ts := math.Pow(rh1/(p.Radius*f0), 1/ns)
	phi := projHalfPi - 2*math.Atan(ts)
	lon := adjustLon(theta/ns + p.Lon0*projD2R)
	return LngLat{Lng: lon * projR2D, Lat: phi * projR2D}
}

// roundToFixed10 mirrors Number(v.toFixed(10)) in the TS coordinate helpers.
func roundToFixed10(v float64) float64 { return math.Round(v*1e10) / 1e10 }

// ToGameXZ inverse-projects WGS84 to game XZ (proj4 lcc forward + map factor).
func (p LccParams) ToGameXZ(ll LngLat) GameXZ {
	ns, f0, rh := p.projInit()
	lon := ll.Lng * projD2R
	lat := ll.Lat * projD2R
	ts := math.Tan(0.5 * (projHalfPi - lat))
	rh1 := p.Radius * f0 * math.Pow(ts, ns)
	theta := ns * adjustLon(lon-p.Lon0*projD2R)
	x := rh1 * math.Sin(theta)
	y := rh - rh1*math.Cos(theta)
	gx := x / p.FactorEast / lengthOfDegree
	gy := y / p.FactorNorth / lengthOfDegree
	if p.UkScale > 0 {
		xIfUk := gx/p.UkScale - p.CalaisX/2 + p.OffsetX
		yIfUk := gy/p.UkScale - p.CalaisY/2 + p.OffsetY
		sx := math.Floor(xIfUk / p.SectorSize)
		sy := math.Floor(yIfUk / p.SectorSize)
		if sx <= -8 && sy <= -2 && !(sx == -8 && sy == -2) {
			gx = gx/p.UkScale - p.CalaisX/2
			gy = gy/p.UkScale - p.CalaisY/2
		}
	}
	return GameXZ{X: roundToFixed10(gx + p.OffsetX), Y: roundToFixed10(gy + p.OffsetY)}
}

func LCCFor(mapKind MapKind) LccParams {
	if mapKind == MapEurope {
		return Ets2LCC
	}
	return AtsLCC
}

func ToLngLatGame(g GameXZ, mapKind MapKind) LngLat { return LCCFor(mapKind).ToLngLat(g) }

func ToGameXZ(ll LngLat, mapKind MapKind) GameXZ { return LCCFor(mapKind).ToGameXZ(ll) }

// ---- GeoMath ----

func DistanceMeters(a, b LngLat) float64 {
	const R = 6371000.0
	dlat := (b.Lat - a.Lat) * math.Pi / 180
	dlng := (b.Lng - a.Lng) * math.Pi / 180
	h := math.Sin(dlat/2)*math.Sin(dlat/2) + math.Cos(a.Lat*math.Pi/180)*math.Cos(b.Lat*math.Pi/180)*math.Sin(dlng/2)*math.Sin(dlng/2)
	return 2 * R * math.Asin(math.Sqrt(h))
}

func DistanceGame(a, b GameXZ) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

func BearingDeg(from, to LngLat) float64 {
	lat1 := from.Lat * math.Pi / 180
	lat2 := to.Lat * math.Pi / 180
	dl := (to.Lng - from.Lng) * math.Pi / 180
	y := math.Sin(dl) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dl)
	return NormalizeBearing(math.Atan2(y, x) * 180 / math.Pi)
}

func NormalizeRadians(r float64) float64 {
	r = math.Mod(r+math.Pi, 2*math.Pi)
	if r < 0 {
		r += 2 * math.Pi
	}
	return r - math.Pi
}

func ToRadians(d float64) float64 { return NormalizeRadians(d * math.Pi / 180) }
func ToDegrees(r float64) float64 { return NormalizeBearing(r * 180 / math.Pi) }

func MidPoint(a, b GameXZ) GameXZ { return GameXZ{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2} }

func GetExtent(items []GameXZ) [4]float64 {
	if len(items) == 0 {
		return [4]float64{}
	}
	minX, maxX := items[0].X, items[0].X
	minY, maxY := items[0].Y, items[0].Y
	for _, p := range items {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	return [4]float64{minX, minY, maxX, maxY}
}

// ---- MapScale ----

const mapMPerGameM = 19.75531804889954

func PhysicalToGame(m float64) float64               { return m * MAP_SCALE }
func GameToPhysical(m float64) float64               { return m / MAP_SCALE }
func GameMetersToMiles(m float64) float64            { return m / MAP_MILE_M }
func PhysicalMetersToDisplayMiles(m float64) float64 { return m * MAP_SCALE / MAP_MILE_M }
func RealSecondsToGameSeconds(s float64) float64     { return s * MAP_SCALE }
func MapMetersPerGameUnit() float64                  { return mapMPerGameM }

// ---- Truck pose conversion (REQ-NAV-011) ----

type TruckPose struct {
	Position    GamePosition3
	Orientation struct{ Heading UnitHeading }
}

func ToPosAndBearing(t TruckPose, mapKind MapKind) (LngLat, BearingDegrees) {
	p := LCCFor(mapKind)
	pos := p.ToLngLat(GameXZ{X: t.Position.X, Y: t.Position.Z})
	theta := (0.5-float64(t.Orientation.Heading))*2*math.Pi + math.Pi/2
	look := p.ToLngLat(GameXZ{X: t.Position.X + 1000*math.Cos(theta), Y: t.Position.Z + 1000*math.Sin(theta)})
	return pos, BearingDegrees(BearingDegreesBetween(pos, look))
}

func BearingDegreesBetween(from, to LngLat) float64 { return BearingDeg(from, to) }

func FromPosAndBearing(ll LngLat, headingDegrees float64, mapKind MapKind) TruckPose {
	p := LCCFor(mapKind)
	rad := ToRadians(-headingDegrees + 90)
	a := p.ToGameXZ(ll)
	b := p.ToGameXZ(LngLat{Lng: ll.Lng + math.Cos(rad), Lat: ll.Lat + math.Sin(rad)})
	theta := math.Atan2(-(b.Y - a.Y), b.X-a.X)
	shifted := theta - math.Pi/2
	wrapped := math.Mod(shifted, 2*math.Pi)
	if wrapped < 0 {
		wrapped += 2 * math.Pi
	}
	return TruckPose{Position: GamePosition3{X: a.X, Y: 0, Z: a.Y}, Orientation: struct{ Heading UnitHeading }{Heading: UnitHeading(wrapped / (2 * math.Pi))}}
}

// GameXZ is a game-space X/Z pair (game unit).
type GameXZ struct{ X, Y float64 }
