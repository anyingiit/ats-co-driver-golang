package routing

import (
	"testing"

	"ats-co-driver/tests/navigation/internal/navtest"
)

// P3-WP3 navigation skeleton: Route search + cost model (REQ-NAV-002/003, ADR-007 queue)
// REQ: docs/04-requirements/REQ-NAV.md
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md
//
// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-002
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-002a
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_002a(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-002a")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-002
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-002b
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_002b(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-002b")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-002
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-002c
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_002c(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-002c")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-002
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-002d
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_002d(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-002d")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-003
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-003
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_003(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-003")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-003
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#RouteSearchService
// TBD: TBD-NAV-003c
// GOLDEN: assets/golden/G-03/routing-vectors.json (A* synthetic graph; distance/duration/score 1e-9)
func TestGoTestNAV_003c(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-003c")
}
