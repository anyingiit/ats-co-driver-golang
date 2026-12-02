package base

import (
	"math"
	"testing"

	. "ats-co-driver/internal/libs/base"
	"ats-co-driver/internal/libs/geom"
)

// TestGoTestLibs_Base_Coverage_PositionAndCollections exercises the small
// collections/error-model surface that the P4-W1 tests did not touch yet
// (Position accessors, zero-value OrderedMap, Set mutators, LibError.Unwrap,
// Unreachable marshal-error fallback).
func TestGoTestLibs_Base_Coverage_PositionAndCollections(t *testing.T) {
	p := NewPos(3.5, -2)
	if p.X() != 3.5 || p.Y() != -2 {
		t.Fatalf("position accessors = %v,%v want 3.5,-2", p.X(), p.Y())
	}
	var zeroPos Position
	if zeroPos.X() != 0 || zeroPos.Y() != 0 {
		t.Fatalf("zero position accessors = %v,%v", zeroPos.X(), zeroPos.Y())
	}

	var om OrderedMap[string, int]
	om.Set("a", 1) // nil values map must be initialised lazily
	om.Set("b", 2)
	om.Set("a", 3)
	if om.Len() != 2 {
		t.Fatalf("zero-value ordered map len = %d want 2", om.Len())
	}
	if v, ok := om.Get("a"); !ok || v != 3 {
		t.Fatalf("get a = %v,%v want 3,true", v, ok)
	}
	if !om.Has("b") || om.Has("zz") {
		t.Fatalf("has b=%v has zz=%v", om.Has("b"), om.Has("zz"))
	}
	if keys := om.Keys(); len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Fatalf("keys = %v", keys)
	}
	if vals := om.Values(); len(vals) != 2 || vals[0] != 3 || vals[1] != 2 {
		t.Fatalf("values = %v", vals)
	}
	om.Delete("zz") // absent key is a no-op
	om.Delete("a")
	if om.Len() != 1 || om.Keys()[0] != "b" {
		t.Fatalf("after delete len=%d keys=%v", om.Len(), om.Keys())
	}
	var zeroOM OrderedMap[int, int]
	if zeroOM.Len() != 0 || len(zeroOM.Keys()) != 0 || len(zeroOM.Values()) != 0 {
		t.Fatalf("zero ordered map should be empty")
	}

	s := NewSet[int]()
	s.Add(1)
	s.Add(1)
	if !s.Has(1) || s.Has(2) || s.Len() != 1 {
		t.Fatalf("set add/has/len = %v,%v,%d", s.Has(1), s.Has(2), s.Len())
	}

	le := &LibError{Code: CodeAssertionFailed, Message: "boom"}
	if le.Error() != "boom" {
		t.Fatalf("lib error message = %q", le.Error())
	}
	if le.Unwrap() != nil {
		t.Fatalf("lib error unwrap = %v want nil", le.Unwrap())
	}
	mustPanicContains(t, "<marshal-error>", func() { Unreachable(make(chan int)) })
}

// TestGoTestLibs_Base_Coverage_GeomLineOffset covers the turf lineOffset
// branches: short inputs, two-point lines, collinear (parallel) segments and
// intersections between consecutive offset segments.
func TestGoTestLibs_Base_Coverage_GeomLineOffset(t *testing.T) {
	if got := geom.LineOffsetDegrees(nil, 1); len(got) != 0 {
		t.Fatalf("nil line offset = %v", got)
	}
	if got := geom.LineOffsetDegrees([]geom.Position{{1, 2}}, 1); len(got) != 1 || got[0] != (geom.Position{1, 2}) {
		t.Fatalf("single point offset = %v", got)
	}
	two := geom.LineOffsetDegrees([]geom.Position{{0, 0}, {2, 0}}, 1)
	if len(two) != 2 || two[0] != (geom.Position{0, -1}) || two[1] != (geom.Position{2, -1}) {
		t.Fatalf("two point offset = %v", two)
	}
	// Collinear input: consecutive offset segments are parallel (cross==0).
	collinear := geom.LineOffsetDegrees([]geom.Position{{0, 0}, {1, 1}, {2, 2}}, 1)
	if len(collinear) != 3 {
		t.Fatalf("collinear offset len = %d want 3 (%v)", len(collinear), collinear)
	}
	// Bent three-point line: the two offset segments intersect.
	bent3 := geom.LineOffsetDegrees([]geom.Position{{0, 0}, {1, 0}, {1, 1}}, 1)
	if len(bent3) != 3 {
		t.Fatalf("bent3 offset len = %d want 3 (%v)", len(bent3), bent3)
	}
	// Four-point line exercises the non-final inner vertex bookkeeping.
	bent4 := geom.LineOffsetDegrees([]geom.Position{{0, 0}, {1, 0}, {1, 1}, {2, 1}}, 1)
	if len(bent4) != 4 {
		t.Fatalf("bent4 offset len = %d want 4 (%v)", len(bent4), bent4)
	}
}

// TestGoTestLibs_Base_Coverage_GeomSimplify covers radial-distance pruning and
// the Douglas-Peucker recursion/non-split branches.
func TestGoTestLibs_Base_Coverage_GeomSimplify(t *testing.T) {
	if got := geom.Simplify(nil, 1); len(got) != 0 {
		t.Fatalf("nil simplify = %v", got)
	}
	if got := geom.Simplify([]geom.Position{{0, 0}, {1, 1}}, 0.5); len(got) != 2 {
		t.Fatalf("two point simplify = %v", got)
	}
	// Interior point within tolerance: Douglas-Peucker must not split.
	if got := geom.Simplify([]geom.Position{{0, 0}, {1, 0.001}, {2, 0}}, 0.1); len(got) != 2 {
		t.Fatalf("within-tolerance simplify len = %d want 2 (%v)", len(got), got)
	}
	// Tolerance 0 keeps every point and exercises both recursive sides.
	all := geom.Simplify([]geom.Position{{0, 0}, {1, 0}, {2, 0.1}, {3, 0}, {4, 0}}, 0)
	if len(all) != 5 {
		t.Fatalf("tolerance-0 simplify len = %d want 5 (%v)", len(all), all)
	}
	// Radial-distance pass drops the middle point before Douglas-Peucker runs.
	if got := geom.Simplify([]geom.Position{{0, 0}, {10, 0.01}, {20, 0}}, 1); len(got) != 2 {
		t.Fatalf("radial-pruned simplify len = %d want 2 (%v)", len(got), got)
	}
	// Interior point projecting past the last point (sqSegDist t > 1).
	if got := geom.Simplify([]geom.Position{{0, 0}, {10, 0}, {5, 0}}, 0); len(got) != 3 {
		t.Fatalf("beyond-end simplify len = %d want 3 (%v)", len(got), got)
	}
}

// TestGoTestLibs_Base_Coverage_GeomBearingHaversineBBox covers the remaining
// turf-equivalent helpers.
func TestGoTestLibs_Base_Coverage_GeomBearingHaversineBBox(t *testing.T) {
	if got := geom.Bearing(geom.Position{0, 0}, geom.Position{1, 0}); math.Abs(got-90) > 1e-9 {
		t.Fatalf("bearing east = %v want 90", got)
	}
	if got := geom.Bearing(geom.Position{0, 0}, geom.Position{0, 1}); math.Abs(got) > 1e-9 {
		t.Fatalf("bearing north = %v want 0", got)
	}
	if got := geom.HaversineKm(geom.Position{0, 0}, geom.Position{1, 0}); math.Abs(got-111.1950802335329) > 1e-9 {
		t.Fatalf("haversine 1 degree = %v", got)
	}
	if got := geom.HaversineKm(geom.Position{10, 20}, geom.Position{10, 20}); got != 0 {
		t.Fatalf("haversine same point = %v", got)
	}
	if e := geom.BBox(nil); !math.IsInf(e[0], 1) || !math.IsInf(e[1], 1) || !math.IsInf(e[2], -1) || !math.IsInf(e[3], -1) {
		t.Fatalf("empty bbox = %v", e)
	}
	if e := geom.BBox([]geom.Position{{1, 2}, {-3, 4}, {0, -5}}); e != [4]float64{-3, -5, 1, 4} {
		t.Fatalf("bbox = %v", e)
	}
}

// TestGoTestLibs_Base_Coverage_GeomSplineSteps covers the explicit-step spline
// branch and the negative-steps panic.
func TestGoTestLibs_Base_Coverage_GeomSplineSteps(t *testing.T) {
	start := geom.SplinePoint{Position: geom.Position{0, 0}, Rotation: 0}
	end := geom.SplinePoint{Position: geom.Position{10, 0}, Rotation: 0}
	got := geom.ToSplinePoints(start, end, 2)
	if len(got) != 3 {
		t.Fatalf("explicit steps spline len = %d want 3", len(got))
	}
	if got[0] != (geom.Position{0, 0}) || got[2] != (geom.Position{10, 0}) {
		t.Fatalf("explicit steps spline endpoints = %v", got)
	}
	mustPanicContains(t, "steps must be > 0", func() { geom.ToSplinePoints(start, end, -1) })
}
