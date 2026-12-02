package web

import (
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPWA_Manifest(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPWA_Manifest")
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPWA_Icon(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPWA_Icon")
}
