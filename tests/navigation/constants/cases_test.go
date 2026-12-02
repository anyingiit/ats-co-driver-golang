package constants

import (
	"testing"

	"ats-co-driver/internal/nav"
)

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-052a":
		if nav.MAP_SCALE != 20 || nav.BASE_TZ_MIN != -420 || nav.OFF_ROUTE_M != 40 || nav.ARRIVAL_RADIUS_M != 40 {
			t.Fatalf("constant mismatch: %v %v %v %v", nav.MAP_SCALE, nav.BASE_TZ_MIN, nav.OFF_ROUTE_M, nav.ARRIVAL_RADIUS_M)
		}
		if nav.SCORE_LINE_DECAY_M != 20 || nav.STALE_BINDING_TIMEOUT_MS != 10000 || nav.PAIRING_CODE_TTL_MS != 600000 {
			t.Fatalf("scoring/timeout constants mismatch")
		}
		if nav.VOICE_DEFAULT_EARLY_M != 2000 || nav.VOICE_HIGHWAY_SPEED_MPS != 18 || nav.VOICE_CHAINED_DISTANCE_M != 300 {
			t.Fatalf("voice constants mismatch")
		}
	case "TBD-NAV-053a":
		if nav.MAP_MILE_M != 1609.344 || nav.ARRIVAL_SETTLE_MS != 8000 || nav.VOICE_MIN_EARLY_GAP_MS != 5000 {
			t.Fatalf("mile/timing constants mismatch")
		}
		if nav.Forward.Valid() != true || nav.Backward.Valid() != true || nav.Mode("bogus").Valid() {
			t.Fatalf("direction validity mismatch")
		}
		if nav.MapUSA.Valid() != true || nav.MapEurope.Valid() != true || nav.MapKind("mars").Valid() {
			t.Fatalf("map validity mismatch")
		}
		if nav.TurnLeft == nav.TurnRight || nav.RoundBR == nav.TurnLeft {
			t.Fatalf("branch types must be distinct")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
