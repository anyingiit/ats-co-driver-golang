package adr007

import (
	"testing"

	"ats-co-driver/tests/navigation/internal/navtest"
)

// P3-WP3 navigation skeleton: ADR-007 serial route queue (REQ-NAV-003/040)
// REQ: docs/04-requirements/REQ-NAV.md
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md
//
// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-003
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#NavigationSession
// TBD: TBD-NAV-003d
// GOLDEN: controllable sync fake (ADR-007; serial queue)
func TestGoTestNAV_003d(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-003d")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-040
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#NavigationSession
// TBD: TBD-NAV-040d
// GOLDEN: controllable sync fake (ADR-007; no stale/empty route on 200)
func TestGoTestNAV_040d(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-040d")
}

// REQ: docs/04-requirements/REQ-NAV.md#REQ-NAV-040
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#NavigationSession
// TBD: TBD-NAV-040e
// GOLDEN: controllable sync fake (ADR-007; replan queued semantics)
func TestGoTestNAV_040e(t *testing.T) {
	navtest.RequireImpl(t, "TBD-NAV-040e")
}

// REQ: docs/04-requirements/REQ-UIAPI.md#REQ-UIAPI-028
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#NavigationSession
// TBD: TBD-UIAPI-028a
// GOLDEN: controllable sync fake (ADR-007; serialized concurrent requests)
func TestGoTestNAV_UIAPI_028a(t *testing.T) {
	navtest.RequireImpl(t, "TBD-UIAPI-028a")
}

// REQ: docs/04-requirements/REQ-UIAPI.md#REQ-UIAPI-028
// IFACE: docs/05-interfaces/INTERFACE-MAP-NAV.md#NavigationSession
// TBD: TBD-UIAPI-028b
// GOLDEN: controllable sync fake (ADR-007; latest-state recompute)
func TestGoTestNAV_UIAPI_028b(t *testing.T) {
	navtest.RequireImpl(t, "TBD-UIAPI-028b")
}
