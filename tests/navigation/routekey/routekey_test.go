package routekey

import (
	"testing"

	"ats-co-driver/tests/navigation/internal/navtest"
)

// P3-WP3 navigation skeleton: Route key codec (REQ-NAV-001)
// REQ: docs/04-requirements/REQ-NAV.md
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md
//
// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-001
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteKeyCodec
// TBD: TBD-NAV-001a
// GOLDEN: assets/golden/G-01/uid-vectors.json + assets/golden/G-05/graph-small.json (route key codec) + assets/golden/G-03/routing-vectors.json
func TestGoTestNAV_001a(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-001a")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-001
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteKeyCodec
// TBD: TBD-NAV-001b
// GOLDEN: assets/golden/G-01/uid-vectors.json + assets/golden/G-05/graph-small.json (route key codec) + assets/golden/G-03/routing-vectors.json
func TestGoTestNAV_001b(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-001b")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-001
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteKeyCodec
// TBD: TBD-NAV-001c
// GOLDEN: assets/golden/G-01/uid-vectors.json + assets/golden/G-05/graph-small.json (route key codec) + assets/golden/G-03/routing-vectors.json
func TestGoTestNAV_001c(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-001c")
}
