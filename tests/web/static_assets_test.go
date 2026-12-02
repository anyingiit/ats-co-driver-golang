package web

import (
	"testing"
)

// REQ: REQ-WEB-004,REQ-WEB-002,REQ-WEB-005,REQ-WEB-008
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Assets(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Assets")
}

// REQ: REQ-WEB-008,REQ-WEB-014
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Maplibre(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Maplibre")
}

// REQ: REQ-UIAPI-024,REQ-WEB-013
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Sprites(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Sprites")
}
