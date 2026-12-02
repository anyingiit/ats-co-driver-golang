package nav

import "math"

// PointToSegmentMeters returns the planar distance (approximately metres) from p
// to segment ab on a lngLat plane, plus the segment index and its heading.
func PointToSegmentMeters(p, a, b LngLat) (dist float64, index int, lineHeading float64) {
	cosLat := math.Cos((a.Lat + b.Lat) / 2 * math.Pi / 180)
	ax := a.Lng * 111194.9 * cosLat
	ay := a.Lat * 111194.9
	bx := b.Lng * 111194.9 * cosLat
	by := b.Lat * 111194.9
	px := p.Lng * 111194.9 * cosLat
	py := p.Lat * 111194.9
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	var t float64
	if l2 > 0 {
		t = ((px-ax)*dx + (py-ay)*dy) / l2
		t = math.Max(0, math.Min(1, t))
	}
	qx, qy := ax+t*dx, ay+t*dy
	dist = math.Hypot(px-qx, py-qy)
	lineHeading = BearingDeg(a, b)
	return
}

// ScoreLine scores a candidate line against the truck pose: alignment * exp(-distance/20).
func ScoreLine(line []LngLat, truck LngLat, truckHeadingDeg float64) float64 {
	if len(line) < 2 {
		return 0
	}
	allSame := true
	for i := 1; i < len(line); i++ {
		if line[i] != line[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return 0
	}
	best := math.Inf(1)
	bestHeading := 0.0
	for i := 0; i+1 < len(line); i++ {
		d, _, h := PointToSegmentMeters(truck, line[i], line[i+1])
		if d < best {
			best = d
			bestHeading = h
		}
	}
	if math.IsInf(best, 1) {
		return 0
	}
	weight := math.Exp(-best / SCORE_LINE_DECAY_M)
	alignment := math.Cos(NormalizeRadians((truckHeadingDeg - bestHeading) * math.Pi / 180))
	score := alignment * weight
	if score > 1 {
		score = 1
	}
	if score < -1 {
		score = -1
	}
	return score
}

func ScoreLineForTruck(line []LngLat, truck TruckPose, mapKind MapKind) float64 {
	pos, bearing := ToPosAndBearing(truck, mapKind)
	return ScoreLine(line, pos, float64(bearing))
}
