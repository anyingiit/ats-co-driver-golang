package mapconsume

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

type projVec struct {
	Game   [2]float64
	LngLat [2]float64
}

func loadProjection(t *testing.T) (ats, ets []projVec) {
	t.Helper()
	var d struct {
		ATS  []projVec
		ETS2 []projVec
	}
	if err := navtest.LoadJSON(navtest.Golden("G-02/projection-vectors.json"), &d); err != nil {
		t.Fatal(err)
	}
	return d.ATS, d.ETS2
}

func runCase(t *testing.T, id string) {
	ats, ets := loadProjection(t)
	switch id {
	case "TBD-MAP-022a":
		v := ats[0]
		ll := nav.AtsLCC.ToLngLat(nav.GameXZ{X: v.Game[0], Y: v.Game[1]})
		if !navtest.Approx(ll.Lng, v.LngLat[0], 1e-9) || !navtest.Approx(ll.Lat, v.LngLat[1], 1e-9) {
			t.Fatalf("ATS forward got %v want %v", ll, v.LngLat)
		}
	case "TBD-MAP-023a":
		v := ats[len(ats)-1]
		g := nav.AtsLCC.ToGameXZ(nav.LngLat{Lng: v.LngLat[0], Lat: v.LngLat[1]})
		if math.Abs(g.X-v.Game[0]) > 1e-6 || math.Abs(g.Y-v.Game[1]) > 1e-6 {
			t.Fatalf("ATS inverse got %v want %v", g, v.Game)
		}
	case "TBD-MAP-026a":
		v := ets[0]
		ll := nav.Ets2LCC.ToLngLat(nav.GameXZ{X: v.Game[0], Y: v.Game[1]})
		if !navtest.Approx(ll.Lng, v.LngLat[0], 1e-9) || !navtest.Approx(ll.Lat, v.LngLat[1], 1e-9) {
			t.Fatalf("ETS2 UK forward got %v want %v", ll, v.LngLat)
		}
	case "TBD-MAP-027a":
		v := ets[len(ets)-1]
		g := nav.Ets2LCC.ToGameXZ(nav.LngLat{Lng: v.LngLat[0], Lat: v.LngLat[1]})
		if math.Abs(g.X-v.Game[0]) > 1e-6 || math.Abs(g.Y-v.Game[1]) > 1e-6 {
			t.Fatalf("ETS2 inverse got %v want %v", g, v.Game)
		}
	case "TBD-MAP-046a":
		east := nav.AtsLCC.FactorEast * 111194.87428468118
		north := nav.AtsLCC.FactorNorth * 111194.87428468118
		if !navtest.Approx(east, 19.6470, 1e-3) || !navtest.Approx(-north, 19.6884, 1e-3) {
			t.Fatalf("axis metres east=%v north=%v", east, -north)
		}
	case "TBD-MAP-047a":
		if !navtest.Approx(nav.MapMetersPerGameUnit(), 19.75531804889954, 1e-9) {
			t.Fatalf("legacy mapMPerGameM mismatch")
		}
	case "TBD-MAP-048a":
		if nav.PhysicalToGame(1000) != 20000 || !navtest.Approx(nav.PhysicalMetersToDisplayMiles(1000), 12.4274, 1e-3) {
			t.Fatalf("MAP_SCALE display conversion mismatch")
		}
		if nav.GameToPhysical(20000) != 1000 || !navtest.Approx(nav.GameMetersToMiles(1609.344), 1, 1e-9) {
			t.Fatalf("physical/mile conversion mismatch")
		}
	case "TBD-MAP-049a":
		d := nav.DistanceMeters(nav.LngLat{Lng: -96, Lat: 39}, nav.LngLat{Lng: -96, Lat: 40})
		if !navtest.Approx(d, 111194.9, 1) {
			t.Fatalf("haversine metre %v", d)
		}
	case "TBD-MAP-050a":
		a := nav.AtsLCC.ToLngLat(nav.GameXZ{X: 0, Y: 0})
		b := nav.AtsLCC.ToLngLat(nav.GameXZ{X: 1000, Y: 0})
		c := nav.AtsLCC.ToLngLat(nav.GameXZ{X: 0, Y: 1000})
		de := nav.DistanceMeters(a, b)
		dn := nav.DistanceMeters(a, c)
		if !navtest.Approx(de, 19755.31, 2) || !navtest.Approx(dn, 19796.87, 2) {
			t.Fatalf("1000 units east=%v north=%v", de, dn)
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
