package web

import (
	"testing"
)

// REQ: REQ-UIAPI-026,REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_MIME(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_MIME")
}
