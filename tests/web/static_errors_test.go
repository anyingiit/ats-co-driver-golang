package web

import (
	"testing"
)

// REQ: REQ-UIAPI-026,REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Unknown404(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Unknown404")
}

// REQ: REQ-UIAPI-026,REQ-UIAPI-131
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Traversal403(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Traversal403")
}
