package nav

import "math"

const (
	AtsLCCN     = 0.6304776973154274
	AtsLCCLon0  = -96.0
	Ets2LCCN    = 0.785270637178798
	Ets2LCCLon0 = 15.0
)

func UnitHeadingToGridBearing(h UnitHeading) BearingDegrees {
	return BearingDegrees(NormalizeDeg((1 - float64(h)) * 360))
}

func MeridianConvergenceATS(pos LngLat) Degrees {
	return Degrees(AtsLCCN * (pos.Lng - AtsLCCLon0))
}

func MeridianConvergenceETS2(pos LngLat) Degrees {
	return Degrees(Ets2LCCN * (pos.Lng - Ets2LCCLon0))
}

func GridBearingToTrueBearing(gridBearing BearingDegrees, pos LngLat) BearingDegrees {
	return BearingDegrees(NormalizeBearing(float64(gridBearing) + float64(MeridianConvergenceATS(pos))))
}

func GridBearingToTrueBearingForMap(gridBearing BearingDegrees, pos LngLat, mapKind MapKind) BearingDegrees {
	gamma := MeridianConvergenceATS(pos)
	if mapKind == MapEurope {
		gamma = MeridianConvergenceETS2(pos)
	}
	return BearingDegrees(NormalizeBearing(float64(gridBearing) + float64(gamma)))
}

// ConvergenceByProjection numerically estimates convergence using two projected points.
func ConvergenceByProjection(pos GameXZ, mapKind MapKind) Degrees {
	p := LCCFor(mapKind)
	a := p.ToLngLat(pos)
	b := p.ToLngLat(GameXZ{X: pos.X, Y: pos.Y + 100})
	return Degrees(NormalizeBearing(BearingDeg(a, b)))
}

// BearingFromEvidence predicts true bearing from grid heading + convergence.
func BearingFromEvidence(gridHeading, lng float64) (trueBearing, gamma, residual float64, ok bool) {
	if math.IsNaN(gridHeading) || math.IsNaN(lng) {
		return 0, 0, 0, false
	}
	gamma = AtsLCCN * (lng + 96)
	return NormalizeDeg(gridHeading + gamma), gamma, 0, true
}
