package web

import (
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_IndexHead(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPage_IndexHead")
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_IndexStructure(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPage_IndexStructure")
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_ScriptOrder(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPage_ScriptOrder")
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_DemoHook(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPage_DemoHook")
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_Language(t *testing.T) {
	requireImpl(t, "P3-WEB-GoTestWEBPage_Language")
}
