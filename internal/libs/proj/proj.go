// Package proj implements the LCC projection/unit-chain contract (REQ-MAP-046/050, ADR-017).
package proj

import (
	"math"
	"strconv"
)

const (
	EarthRadiusMeters = 6370997.0
	LengthOfDegree    = EarthRadiusMeters * math.Pi / 180
)

// ATS/ETS2 definition values (def/climate.sii via REQ-MAP §2).
var (
	AtsFactor = [2]float64{-0.00017706234, 0.000176689948}
	EtsFactor = [2]float64{-0.000171570875, 0.0001729241463}
	EtsOffset = [2]float64{16660, 4150}
	Calais    = [2]float64{-31100, -5500}
)

// LCC holds the spherical Lambert conformal conic constants.
type LCC struct {
	N    float64
	C    float64
	Rho0 float64
	Lon0 float64
}

func msfnz(phi float64) float64 { return math.Cos(phi) }
func tsfnz(phi float64) float64 { return math.Tan(math.Pi/4 - phi/2) }

func NewLCC(lat1, lat2, lat0, lon0 float64) LCC {
	d := math.Pi / 180
	p1, p2, p0 := lat1*d, lat2*d, lat0*d
	n := math.Log(msfnz(p1)/msfnz(p2)) / math.Log(tsfnz(p1)/tsfnz(p2))
	c := msfnz(p1) / (n * math.Pow(tsfnz(p1), n))
	rho0 := EarthRadiusMeters * c * math.Pow(tsfnz(p0), n)
	return LCC{N: n, C: c, Rho0: rho0, Lon0: lon0 * d}
}

func (p LCC) Forward(lon, lat float64) (float64, float64) {
	d := math.Pi / 180
	rho := EarthRadiusMeters * p.C * math.Pow(tsfnz(lat*d), p.N)
	theta := p.N * (lon*d - p.Lon0)
	return rho * math.Sin(theta), p.Rho0 - rho*math.Cos(theta)
}

func (p LCC) Inverse(x, y float64) (float64, float64) {
	rho := math.Copysign(1, p.N) * math.Sqrt(x*x+(p.Rho0-y)*(p.Rho0-y))
	theta := math.Atan2(x, p.Rho0-y)
	t := math.Pow(rho/(EarthRadiusMeters*p.C), 1/p.N)
	return (theta/p.N + p.Lon0) * 180 / math.Pi, (math.Pi/2 - 2*math.Atan(t)) * 180 / math.Pi
}

var (
	AtsLCC = NewLCC(33, 45, 39, -96)
	EtsLCC = NewLCC(37, 65, 50, 15)
)

// Round10 emulates Number(v.toFixed(10)).
func Round10(v float64) float64 {
	f, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', 10, 64), 64)
	if err != nil {
		panic(err)
	}
	return f
}

func FromAtsCoordsToWgs84(x, y float64) [2]float64 {
	return lccToLngLat(AtsLCC, x, y, AtsFactor)
}

func FromWgs84ToAtsCoords(lon, lat float64) [2]float64 {
	return lngLatToGame(AtsLCC, lon, lat, AtsFactor, [2]float64{0, 0}, false)
}

func FromEts2CoordsToWgs84(x, y float64) [2]float64 {
	sx := math.Floor(x / 4000)
	sy := math.Floor(y / 4000)
	gx := x - EtsOffset[0]
	gy := y - EtsOffset[1]
	if sx <= -8 && sy <= -2 && !(sx == -8 && sy == -2) {
		gx = (gx + Calais[0]/2) * 0.75
		gy = (gy + Calais[1]/2) * 0.75
	}
	return lccToLngLat(EtsLCC, gx, gy, EtsFactor)
}

func FromWgs84ToEts2Coords(lon, lat float64) [2]float64 {
	x, y := EtsLCC.Forward(lon, lat)
	x = x / EtsFactor[1] / LengthOfDegree
	y = y / EtsFactor[0] / LengthOfDegree
	xIfUk := x/0.75 - Calais[0]/2 + EtsOffset[0]
	yIfUk := y/0.75 - Calais[1]/2 + EtsOffset[1]
	sx := math.Floor(xIfUk / 4000)
	sy := math.Floor(yIfUk / 4000)
	if sx <= -8 && sy <= -2 && !(sx == -8 && sy == -2) {
		x = x/0.75 - Calais[0]/2
		y = y/0.75 - Calais[1]/2
	}
	return [2]float64{Round10(x + EtsOffset[0]), Round10(y + EtsOffset[1])}
}

func lccToLngLat(p LCC, x, y float64, factor [2]float64) [2]float64 {
	lccX := x * factor[1] * LengthOfDegree
	lccY := y * factor[0] * LengthOfDegree
	lon, lat := p.Inverse(lccX, lccY)
	return [2]float64{lon, lat}
}

func lngLatToGame(p LCC, lon, lat float64, factor [2]float64, offset [2]float64, unused bool) [2]float64 {
	x, y := p.Forward(lon, lat)
	return [2]float64{
		Round10(x/factor[1]/LengthOfDegree) + offset[0],
		Round10(y/factor[0]/LengthOfDegree) + offset[1],
	}
}

// IsEts2UK reports whether a ETS2 game coordinate falls in the UK sector hack.
func IsEts2UK(x, y float64) bool {
	sx := math.Floor(x / 4000)
	sy := math.Floor(y / 4000)
	return sx <= -8 && sy <= -2 && !(sx == -8 && sy == -2)
}
