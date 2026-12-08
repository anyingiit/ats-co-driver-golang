// Package geom implements the turf-equivalent helpers needed by the libs map
// code (offset/simplify/bearing/haversine/bbox). Clean-room from REQ/desig.
package geom

import "math"

type Position [2]float64

func distance(a, b Position) float64 { return math.Hypot(b[0]-a[0], b[1]-a[1]) }

// LineOffsetDegrees offsets a polyline by offset coordinate units (turf
// lineOffset with units:"degrees" semantics: offset is not scaled).
func LineOffsetDegrees(line []Position, offset float64) []Position {
	if len(line) < 2 {
		return append([]Position(nil), line...)
	}
	type segment [2]Position
	processSegment := func(p1, p2 Position, off float64) segment {
		l := math.Sqrt((p1[0]-p2[0])*(p1[0]-p2[0]) + (p1[1]-p2[1])*(p1[1]-p2[1]))
		if l == 0 {
			return segment{p1, p2}
		}
		return segment{
			{p1[0] + off*(p2[1]-p1[1])/l, p1[1] + off*(p1[0]-p2[0])/l},
			{p2[0] + off*(p2[1]-p1[1])/l, p2[1] + off*(p1[0]-p2[0])/l},
		}
	}
	intersect := func(a, b segment) (Position, bool) {
		r := Position{a[1][0] - a[0][0], a[1][1] - a[0][1]}
		s := Position{b[1][0] - b[0][0], b[1][1] - b[0][1]}
		cross := r[0]*s[1] - s[0]*r[1]
		if cross == 0 {
			return Position{}, false
		}
		qp := Position{b[0][0] - a[0][0], b[0][1] - a[0][1]}
		t := (qp[0]*s[1] - s[0]*qp[1]) / cross
		return Position{a[0][0] + t*r[0], a[0][1] + t*r[1]}, true
	}
	segments := make([]segment, 0, len(line)-1)
	final := make([]Position, 0, len(line)+1)
	for i := 0; i < len(line)-1; i++ {
		seg := processSegment(line[i], line[i+1], offset)
		segments = append(segments, seg)
		if i > 0 {
			seg2 := segments[i-1]
			if p, ok := intersect(seg, seg2); ok {
				seg2[1] = p
				seg[0] = p
			}
			final = append(final, seg2[0])
			if i == len(line)-2 {
				final = append(final, seg[0], seg[1])
			}
		}
		if len(line) == 2 {
			final = append(final, seg[0], seg[1])
		}
	}
	return final
}

// Simplify implements the simplify-js radial+Douglas-Peucker algorithm.
func Simplify(points []Position, tolerance float64) []Position {
	if len(points) <= 2 {
		return append([]Position(nil), points...)
	}
	sq := tolerance * tolerance
	pts := radialDist(points, sq)
	return douglasPeucker(pts, sq)
}

func radialDist(points []Position, sq float64) []Position {
	prev := points[0]
	out := []Position{prev}
	for _, p := range points[1:] {
		if sqDist(p, prev) > sq {
			out = append(out, p)
			prev = p
		}
	}
	return out
}

func sqDist(a, b Position) float64 {
	dx, dy := a[0]-b[0], a[1]-b[1]
	return dx*dx + dy*dy
}

func sqSegDist(p, p1, p2 Position) float64 {
	x, y := p1[0], p1[1]
	dx, dy := p2[0]-x, p2[1]-y
	if dx != 0 || dy != 0 {
		t := ((p[0]-x)*dx + (p[1]-y)*dy) / (dx*dx + dy*dy)
		if t > 1 {
			x, y = p2[0], p2[1]
		} else if t > 0 {
			x += dx * t
			y += dy * t
		}
	}
	dx, dy = p[0]-x, p[1]-y
	return dx*dx + dy*dy
}

func douglasPeucker(points []Position, sq float64) []Position {
	last := len(points) - 1
	out := []Position{points[0]}
	simplifyStep(points, 0, last, sq, &out)
	out = append(out, points[last])
	return out
}

func simplifyStep(points []Position, first, last int, sq float64, out *[]Position) {
	maxDist, index := sq, -1
	for i := first + 1; i < last; i++ {
		d := sqSegDist(points[i], points[first], points[last])
		if d > maxDist {
			index, maxDist = i, d
		}
	}
	if maxDist > sq {
		if index-first > 1 {
			simplifyStep(points, first, index, sq, out)
		}
		*out = append(*out, points[index])
		if last-index > 1 {
			simplifyStep(points, index, last, sq, out)
		}
	}
}

// Bearing returns the initial bearing in degrees between two lngLat points.
func Bearing(from, to Position) float64 {
	lon1, lon2 := from[0]*math.Pi/180, to[0]*math.Pi/180
	lat1, lat2 := from[1]*math.Pi/180, to[1]*math.Pi/180
	a := math.Sin(lon2-lon1) * math.Cos(lat2)
	b := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(lon2-lon1)
	return math.Atan2(a, b) * 180 / math.Pi
}

// HaversineKm implements turf distance (kilometres, R=6371008.8 m).
func HaversineKm(a, b Position) float64 {
	const r = 6371008.8
	dLat := (b[1] - a[1]) * math.Pi / 180
	dLon := (b[0] - a[0]) * math.Pi / 180
	lat1 := a[1] * math.Pi / 180
	lat2 := b[1] * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * (r / 1000) * math.Asin(math.Sqrt(h))
}

// BBox returns [minX, minY, maxX, maxY].
func BBox(points []Position) [4]float64 {
	e := [4]float64{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range points {
		e[0] = math.Min(e[0], p[0])
		e[1] = math.Min(e[1], p[1])
		e[2] = math.Max(e[2], p[0])
		e[3] = math.Max(e[3], p[1])
	}
	return e
}

// Spline is the Hermite spline from REQ-LIB-018.
type SplinePoint struct {
	Position Position
	Rotation float64
}

func ToSplinePoints(start, end SplinePoint, steps int) []Position {
	if steps == 0 {
		steps = int(math.Min(8, math.Floor(math.Abs(math.Tan(start.Rotation-end.Rotation))*20)+1))
	}
	if steps <= 0 {
		panic("steps must be > 0")
	}
	dist := distance(start.Position, end.Position)
	m0 := Position{math.Cos(start.Rotation) * dist, math.Sin(start.Rotation) * dist}
	m1 := Position{math.Cos(end.Rotation) * dist, math.Sin(end.Rotation) * dist}
	out := make([]Position, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		t2, t3 := t*t, t*t*t
		out = append(out, Position{
			(2*t3-3*t2+1)*start.Position[0] + (t3-2*t2+t)*m0[0] + (-2*t3+3*t2)*end.Position[0] + (t3-t2)*m1[0],
			(2*t3-3*t2+1)*start.Position[1] + (t3-2*t2+t)*m0[1] + (-2*t3+3*t2)*end.Position[1] + (t3-t2)*m1[1],
		})
	}
	return out
}
