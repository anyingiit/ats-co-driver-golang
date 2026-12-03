package base

import (
	. "ats-co-driver/internal/libs/base"
	"math"
	"testing"
)

// REQ: REQ-LIB-018
// IFACE: docs/05-interfaces/libs.ts#toSplinePoints
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_ToSplinePoints(t *testing.T) {
	// Straight line, explicit steps: equally spaced points.
	line := ToSplinePoints(SplinePoint{Position: Position{0, 0}, Rotation: 0}, SplinePoint{Position: Position{4, 0}, Rotation: 0}, 4)
	if len(line) != 5 {
		t.Fatalf("steps=4 must yield 5 points, got %d", len(line))
	}
	for i, p := range line {
		posEqual(t, p, Position{float64(i), 0}, 1e-12, "straight spline")
	}
	// Zero rotation difference uses the default step formula (min 8 cap): 2 points.
	def := ToSplinePoints(SplinePoint{Position: Position{0, 0}, Rotation: 0}, SplinePoint{Position: Position{10, 0}, Rotation: 0}, 0)
	if len(def) != 2 {
		t.Fatalf("default steps for equal rotations: got %d points, want 2", len(def))
	}
	// Rotated start: default steps capped at 8 -> 9 points.
	rot := ToSplinePoints(SplinePoint{Position: Position{0, 0}, Rotation: 0}, SplinePoint{Position: Position{10, 0}, Rotation: math.Pi / 2}, 0)
	if len(rot) != 9 {
		t.Fatalf("default steps for pi/2 rotation: got %d, want 9", len(rot))
	}
	// Endpoints are preserved.
	posEqual(t, rot[0], Position{0, 0}, 1e-12, "spline start")
	posEqual(t, rot[len(rot)-1], Position{10, 0}, 1e-12, "spline end")
	mustPanicContains(t, "steps", func() {
		ToSplinePoints(SplinePoint{}, SplinePoint{}, -1)
	})
}

// REQ: REQ-LIB-019
// IFACE: docs/05-interfaces/libs.ts#getExtent
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_GetExtent(t *testing.T) {
	cases := []struct {
		name string
		in   []Position
		want Extent
	}{
		{"spec-example", []Position{{0, 0}, {1, 2}, {3, 4}}, Extent{0, 0, 3, 4}},
		{"positive-values", []Position{{2, 2}, {5, 5}}, Extent{2, 2, 5, 5}},
		{"negative-values", []Position{{-3, -2}, {1, -5}}, Extent{-3, -5, 1, -2}},
		{"zero", []Position{{0, 0}}, Extent{0, 0, 0, 0}},
		{"empty-input", nil, Extent{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.in) == 0 {
				mustPanicContains(t, "non-empty", func() { GetExtent(tc.in) })
				return
			}
			got := GetExtent(tc.in)
			if got != tc.want {
				t.Fatalf("extent: got %v want %v", got, tc.want)
			}
		})
	}
}

// REQ: REQ-LIB-020
// IFACE: docs/05-interfaces/libs.ts#contains, docs/05-interfaces/libs.ts#grow
// TBD: TBD-LIB-010
func TestGoTestLibs_Base_Geom_ContainsGrow(t *testing.T) {
	e := Extent{0, 0, 10, 10}
	cases := []struct {
		name string
		p    Position
		want bool
	}{
		{"spec-example", Position{5, 5}, true},
		{"positive-values", Position{10, 10}, true}, // boundary is inclusive
		{"negative-values", Position{-1, 5}, false},
		{"zero", Position{0, 0}, true},
		{"empty-input", Position{0, 0}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Contains(e, tc.p); got != tc.want {
				t.Fatalf("contains(%v)=%v want %v", tc.p, got, tc.want)
			}
		})
	}
	if Grow(e, 2) != (Extent{-2, -2, 12, 12}) {
		t.Fatalf("grow: got %v", Grow(e, 2))
	}
	mustPanicContains(t, "delta", func() { Grow(e, -1) })
}
