package web

import (
	"testing"
)

// REQ: REQ-WEB-004,REQ-WEB-100
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Connect(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Connect")
}

// REQ: REQ-WEB-004,REQ-WEB-101
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBStatic_Setup(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBStatic_Setup")
}
