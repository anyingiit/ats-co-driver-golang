package junction

import (
	"testing"

	"ats-co-driver/internal/nav"
)

func runCase(t *testing.T, id string) {
	settings := nav.JunctionSettings{AutoZoom: true, LeadSec: 3, Lanes: true, Vibrate: true}
	switch id {
	case "TBD-NAV-041a":
		v := nav.ComputeJunctionView(nav.JunctionInfo{Busy: true, Chained: false}, settings, 2)
		if !v.Show || !v.AutoZoom || !v.Lanes || !v.Vibrate {
			t.Fatalf("junction view %+v", v)
		}
	case "TBD-NAV-041b":
		if v := nav.ComputeJunctionView(nav.JunctionInfo{}, settings, 1); v.Show {
			t.Fatalf("idle junction must hide")
		}
	case "TBD-NAV-041c":
		v := nav.ComputeJunctionView(nav.JunctionInfo{Busy: true, Chained: true}, settings, 2)
		if v.Vibrate || v.Lanes {
			t.Fatalf("chained junction view %+v", v)
		}
	case "TBD-NAV-041d":
		if !nav.JunctionIsChained([]bool{false, true, true}) || nav.JunctionIsChained([]bool{true, false}) {
			t.Fatalf("junction chained detection")
		}
		v := nav.ComputeJunctionView(nav.JunctionInfo{Busy: true}, settings, 5)
		if v.Show {
			t.Fatalf("beyond lead seconds must hide")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
