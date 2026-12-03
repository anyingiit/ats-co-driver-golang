package scoreline

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

func line(lng1, lat1, lng2, lat2 float64) []nav.LngLat {
	return []nav.LngLat{{Lng: lng1, Lat: lat1}, {Lng: lng2, Lat: lat2}}
}

func runCase(t *testing.T, id string) {
	east := line(-96, 39, -95.9, 39)
	mid := nav.LngLat{Lng: -95.95, Lat: 39}
	switch id {
	case "TBD-NAV-012a":
		score := nav.ScoreLine(east, mid, 90)
		if !navtest.Approx(score, 1, 1e-6) {
			t.Fatalf("forward score %v", score)
		}
	case "TBD-NAV-012b":
		score := nav.ScoreLine(east, mid, 270)
		if !navtest.Approx(score, -1, 1e-6) {
			t.Fatalf("reverse score %v", score)
		}
	case "TBD-NAV-012c":
		south := nav.LngLat{Lng: -95.95, Lat: 39 - 5/111194.9}
		score := nav.ScoreLine(east, south, 90)
		if !navtest.Approx(score, math.Exp(-0.25), 5e-3) {
			t.Fatalf("offset score %v want %v", score, math.Exp(-0.25))
		}
	case "TBD-NAV-012d":
		l := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.95, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if score := nav.ScoreLine(l, nav.LngLat{Lng: -95.97, Lat: 39}, 90); score < 0.99 {
			t.Fatalf("first/mid segment score %v", score)
		}
	case "TBD-NAV-012e":
		l := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.95, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if score := nav.ScoreLine(l, nav.LngLat{Lng: -95.93, Lat: 39}, 90); score < 0.99 {
			t.Fatalf("last segment score %v", score)
		}
	case "TBD-NAV-012f":
		if got := nav.ScoreLine([]nav.LngLat{{Lng: -96, Lat: 39}}, mid, 90); got != 0 {
			t.Fatalf("single point score %v", got)
		}
		if got := nav.ScoreLine(line(-96, 39, -96, 39), nav.LngLat{Lng: -96, Lat: 39}, 90); got != 0 {
			t.Fatalf("zero-length score %v", got)
		}
	case "TBD-NAV-012g":
		far := nav.LngLat{Lng: -95.0, Lat: 39}
		score := nav.ScoreLine(east, far, 90)
		if score < 0 || score > 0.01 {
			t.Fatalf("far score %v", score)
		}
		if score < -1 || score > 1 {
			t.Fatalf("score out of range %v", score)
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
