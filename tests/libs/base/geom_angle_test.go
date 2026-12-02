package base

import (
	. "ats-co-driver/internal/libs/base"
	"math"
	"testing"
)

// REQ: REQ-LIB-016
// IFACE: docs/05-interfaces/libs.ts#angleBetweenPoints
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_AngleBetweenPoints(t *testing.T) {
	cases := []struct {
		name string
		a, b Position
		want float64
	}{
		{"spec-example", Position{1, 0}, Position{0, 1}, math.Pi / 2},
		{"positive-values", Position{1, 0}, Position{1, 0}, 0},
		{"negative-values", Position{1, 0}, Position{-1, 0}, math.Pi},
		{"zero", Position{0, 1}, Position{0, 1}, 0},
		{"empty-input", Position{0, 0}, Position{0, 1}, math.NaN()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, AngleBetweenPoints(tc.a, tc.b), tc.want, 1e-12, "angleBetweenPoints")
		})
	}
}

// REQ: REQ-LIB-017
// IFACE: docs/05-interfaces/libs.ts#angleBetweenVectors
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_AngleBetweenVectors(t *testing.T) {
	east := [2]Position{{0, 0}, {1, 0}}
	north := [2]Position{{0, 0}, {0, 1}}
	west := [2]Position{{0, 0}, {-1, 0}}
	cases := []struct {
		name string
		a, b [2]Position
		want float64
	}{
		{"spec-example", east, north, math.Pi / 2},
		{"positive-values", east, east, 0},
		{"negative-values", east, west, math.Pi},
		{"zero", east, [2]Position{{1, 1}, {2, 1}}, 0},
		{"empty-input", [2]Position{{0, 0}, {0, 0}}, north, math.Pi / 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, AngleBetweenVectors(tc.a, tc.b), tc.want, 1e-12, "angleBetweenVectors")
		})
	}
}

// REQ: REQ-LIB-021
// IFACE: docs/05-interfaces/libs.ts#normalizeRadians
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_NormalizeRadians(t *testing.T) {
	cases := []struct {
		name     string
		in, want float64
	}{
		{"spec-example", 0, 0},
		{"positive-values", 3 * math.Pi / 2, -math.Pi / 2},
		{"negative-values", -3 * math.Pi / 2, math.Pi / 2},
		{"zero", 2 * math.Pi, 0},
		{"empty-input", -math.Pi, math.Pi},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, NormalizeRadians(tc.in), tc.want, 1e-12, "normalizeRadians")
		})
	}
}

// REQ: REQ-LIB-022
// IFACE: docs/05-interfaces/libs.ts#toRadians, docs/05-interfaces/libs.ts#toDegrees
// TBD: TBD-LIB-009
func TestGoTestLibs_Base_Geom_ToRadiansToDegrees(t *testing.T) {
	radCases := []struct {
		name      string
		deg, want float64
	}{
		{"spec-example", 180, math.Pi},
		{"positive-values", 90, math.Pi / 2},
		{"negative-values", -90, -math.Pi / 2},
		{"zero", 0, 0},
		{"empty-input", 360, 0},
	}
	for _, tc := range radCases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, float64(ToRadians(tc.deg)), tc.want, 1e-12, "toRadians")
			approx(t, float64(ToDegrees(tc.want)), NormalizeRadians(tc.deg*math.Pi/180)*180/math.Pi, 1e-12, "toDegrees")
		})
	}
}
