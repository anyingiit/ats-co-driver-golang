package base

import (
	. "ats-co-driver/internal/libs/base"
	"math"
	"testing"
)

// REQ: REQ-LIB-009
// IFACE: docs/05-interfaces/libs.ts#translate
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Translate(t *testing.T) {
	cases := []struct {
		name       string
		p, d, want Position
	}{
		{"spec-example", Position{1, 2}, Position{3, 4}, Position{4, 6}},
		{"positive-values", Position{0.5, 1.5}, Position{2, 2}, Position{2.5, 3.5}},
		{"negative-values", Position{-1, -2}, Position{-3, -4}, Position{-4, -6}},
		{"zero", Position{0, 0}, Position{0, 0}, Position{0, 0}},
		{"empty-input", Position{}, Position{}, Position{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, Translate(tc.p, tc.d), tc.want, 0, "translate") })
	}
}

// REQ: REQ-LIB-009
// IFACE: docs/05-interfaces/libs.ts#add
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Add(t *testing.T) {
	cases := []struct {
		name string
		in   []Position
		want Position
	}{
		{"spec-example", []Position{{1, 2}, {3, 4}}, Position{4, 6}},
		{"positive-values", []Position{{1, 1}, {2, 2}, {3, 3}}, Position{6, 6}},
		{"negative-values", []Position{{-1, -1}, {1, -2}}, Position{0, -3}},
		{"zero", []Position{{0, 0}}, Position{0, 0}},
		{"empty-input", nil, Position{0, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, Add(tc.in...), tc.want, 0, "add") })
	}
}

// REQ: REQ-LIB-010
// IFACE: docs/05-interfaces/libs.ts#subtract
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Subtract(t *testing.T) {
	cases := []struct {
		name       string
		a, b, want Position
	}{
		{"spec-example", Position{4, 6}, Position{3, 4}, Position{1, 2}},
		{"positive-values", Position{1.5, 2.5}, Position{0.5, 0.5}, Position{1, 2}},
		{"negative-values", Position{-1, -2}, Position{1, 2}, Position{-2, -4}},
		{"zero", Position{0, 0}, Position{0, 0}, Position{0, 0}},
		{"empty-input", Position{}, Position{1, 1}, Position{-1, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, Subtract(tc.a, tc.b), tc.want, 0, "subtract") })
	}
}

// REQ: REQ-LIB-011
// IFACE: docs/05-interfaces/libs.ts#scale
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Scale(t *testing.T) {
	o := Position{0, 0}
	cases := []struct {
		name    string
		p       Position
		s       float64
		o, want Position
	}{
		{"spec-example", Position{1, 2}, 2, o, Position{2, 4}},
		{"positive-values", Position{3, 4}, 1.5, Position{1, 1}, Position{4, 5.5}},
		{"negative-values", Position{-1, -2}, -1, o, Position{1, 2}},
		{"zero", Position{2, 3}, 0, o, Position{0, 0}},
		{"empty-input", Position{0, 0}, 7, Position{1, 1}, Position{-6, -6}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, Scale(tc.p, tc.s, tc.o), tc.want, 1e-12, "scale") })
	}
}

// REQ: REQ-LIB-011
// IFACE: docs/05-interfaces/libs.ts#nonUniformScale
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_NonUniformScale(t *testing.T) {
	cases := []struct {
		name          string
		p, s, o, want Position
	}{
		{"spec-example", Position{1, 2}, Position{2, 3}, Position{0, 0}, Position{2, 6}},
		{"positive-values", Position{3, 4}, Position{1, 1}, Position{1, 1}, Position{3, 4}},
		{"negative-values", Position{-1, -2}, Position{-1, 2}, Position{0, 0}, Position{1, -4}},
		{"zero", Position{2, 3}, Position{0, 0}, Position{0, 0}, Position{0, 0}},
		{"empty-input", Position{0, 0}, Position{2, 2}, Position{1, 1}, Position{-1, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, NonUniformScale(tc.p, tc.s, tc.o), tc.want, 1e-12, "nonUniformScale") })
	}
}

// REQ: REQ-LIB-012
// IFACE: docs/05-interfaces/libs.ts#rotate
// TBD: TBD-LIB-007
func TestGoTestLibs_Base_Geom_Rotate(t *testing.T) {
	origin := Position{0, 0}
	cases := []struct {
		name    string
		p       Position
		theta   float64
		o, want Position
	}{
		{"spec-example", Position{1, 0}, math.Pi / 2, origin, Position{0, 1}},
		{"positive-values", Position{1, 0}, math.Pi, origin, Position{-1, 0}},
		{"negative-values", Position{0, 1}, -math.Pi / 2, origin, Position{1, 0}},
		{"zero", Position{1, 2}, 0, origin, Position{1, 2}},
		{"empty-input", Position{2, 2}, math.Pi / 2, Position{1, 1}, Position{0, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { posEqual(t, Rotate(tc.p, tc.theta, tc.o), tc.want, 1e-12, "rotate") })
	}
}
