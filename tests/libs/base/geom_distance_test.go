package base

import (
	. "ats-co-driver/internal/libs/base"
	"testing"
)

// REQ: REQ-LIB-013
// IFACE: docs/05-interfaces/libs.ts#distance, docs/05-interfaces/libs.ts#magnitude
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_DistanceMagnitude(t *testing.T) {
	cases := []struct {
		name string
		a, b Position
		want float64
	}{
		{"spec-example", Position{0, 0}, Position{3, 4}, 5},
		{"positive-values", Position{1, 2}, Position{4, 6}, 5},
		{"negative-values", Position{-3, -4}, Position{0, 0}, 5},
		{"zero", Position{2, 2}, Position{2, 2}, 0},
		{"empty-input", Position{}, Position{}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, Distance(tc.a, tc.b), tc.want, 1e-12, "distance")
			approx(t, Distance(tc.b, tc.a), tc.want, 1e-12, "distance symmetry")
		})
	}
	approx(t, Magnitude(Position{3, 4}), 5, 1e-12, "magnitude")
	approx(t, Magnitude(Position{}), 0, 0, "magnitude zero")
}

// REQ: REQ-LIB-014
// IFACE: docs/05-interfaces/libs.ts#midPoint, docs/05-interfaces/libs.ts#center, docs/05-interfaces/libs.ts#dot
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_MidPointCenterDot(t *testing.T) {
	midCases := []struct {
		name       string
		a, b, want Position
	}{
		{"spec-example", Position{0, 0}, Position{2, 4}, Position{1, 2}},
		{"positive-values", Position{1, 1}, Position{3, 5}, Position{2, 3}},
		{"negative-values", Position{-2, -4}, Position{2, 4}, Position{0, 0}},
		{"zero", Position{0, 0}, Position{0, 0}, Position{0, 0}},
		{"empty-input", Position{}, Position{2, 2}, Position{1, 1}},
	}
	for _, tc := range midCases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, MidPoint(tc.a, tc.b), tc.want, 1e-12, "midPoint") })
	}
	posEqual(t, Center(Extent{0, 0, 10, 20}), Position{5, 10}, 1e-12, "center")
	approx(t, Dot(Position{1, 2}, Position{3, 4}), 11, 0, "dot")
	approx(t, Dot(Position{-1, 2}, Position{3, -4}), -11, 0, "dot negative")
}

// REQ: REQ-LIB-015
// IFACE: docs/05-interfaces/libs.ts#centroid
// TBD: TBD-LIB-008
func TestGoTestLibs_Base_Geom_Centroid(t *testing.T) {
	cases := []struct {
		name string
		in   []Position
		want Position
	}{
		{"spec-example", []Position{{0, 0}, {2, 4}}, Position{1, 2}},
		{"positive-values", []Position{{1, 1}, {2, 2}, {3, 3}}, Position{2, 2}},
		{"negative-values", []Position{{-2, -2}, {2, 2}}, Position{0, 0}},
		{"zero", []Position{{0, 0}}, Position{0, 0}},
		{"empty-input", nil, Position{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Centroid(tc.in)
			if len(tc.in) == 0 {
				if !(got[0] != got[0]) { // NaN check
					t.Fatalf("centroid of empty input must be NaN, got %v", got)
				}
				return
			}
			posEqual(t, got, tc.want, 1e-12, "centroid")
		})
	}
}
