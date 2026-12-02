package web

import (
	"testing"
)

// REQ: REQ-WEB-004,REQ-WEB-001,REQ-WEB-002
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Root(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Root")
}
