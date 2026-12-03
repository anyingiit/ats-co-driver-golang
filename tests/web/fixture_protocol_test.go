//go:build fixture

package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadWS(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "web", "ws", name))
	if err != nil {
		t.Fatalf("read ws/%s: %v", name, err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("parse ws/%s: %v", name, err)
	}
	return m
}

// REQ: REQ-WEB-091,REQ-UIAPI-102
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Hello(t *testing.T) {
	m := loadWS(t, "hello.json")
	for _, k := range []string{"type", "settings", "route", "suggestion"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("hello missing %s", k)
		}
	}
	if m["type"] != "hello" {
		t.Fatalf("type=%v", m["type"])
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-103
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_State(t *testing.T) {
	m := loadWS(t, "state.json")
	for _, k := range []string{"type", "connected", "paused", "ch", "truck", "events", "nav"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("state missing %s", k)
		}
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-104
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Pos(t *testing.T) {
	m := loadWS(t, "pos.json")
	for _, k := range []string{"type", "p", "b", "h", "v"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("pos missing %s", k)
		}
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-105
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Route(t *testing.T) {
	m := loadWS(t, "route.json")
	if m["type"] != "route" {
		t.Fatalf("type=%v", m["type"])
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-106
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Suggestion(t *testing.T) {
	m := loadWS(t, "suggestion.json")
	for _, k := range []string{"type", "suggestion"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("suggestion missing %s", k)
		}
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-107
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Settings(t *testing.T) {
	m := loadWS(t, "settings.json")
	if m["type"] != "settings" {
		t.Fatalf("type=%v", m["type"])
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-108
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Events(t *testing.T) {
	m := loadWS(t, "events.json")
	if _, ok := m["type"]; !ok {
		t.Fatal("events fixture missing type")
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-117
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_UnknownType(t *testing.T) {
	m := loadWS(t, "unknown.json")
	if m["type"] != "future_unknown_type" {
		t.Fatalf("unexpected fixture type %v", m["type"])
	}
}

// REQ: REQ-WEB-092,REQ-UIAPI-113
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_ClientPress(t *testing.T) {
	m := loadWS(t, "client.json")
	if _, ok := m["press"]; !ok {
		t.Fatal("client fixture missing press")
	}
}

// REQ: REQ-WEB-092,REQ-UIAPI-114
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_ClientAction(t *testing.T) {
	m := loadWS(t, "client.json")
	if _, ok := m["action"]; !ok {
		t.Fatal("client fixture missing action")
	}
}

// REQ: REQ-WEB-091,REQ-UIAPI-132
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_FrameEncoding(t *testing.T) {
	m := loadWS(t, "state.json")
	b, _ := json.Marshal(m)
	if !json.Valid(b) || strings.Contains(string(b), "\u003c") {
		t.Fatal("frame encoding contract violated")
	}
}

// REQ: ADR-017,REQ-UIAPI-133
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_Units(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "web", "units.json"))
	if err != nil {
		t.Fatalf("read units: %v", err)
	}
	var u map[string]string
	if err := json.Unmarshal(b, &u); err != nil {
		t.Fatalf("parse units: %v", err)
	}
	for _, k := range []string{"route.distance", "routeStep.distance", "game.time", "suggestion.detour"} {
		if _, ok := u[k]; !ok {
			t.Fatalf("units missing %s", k)
		}
	}
}

// REQ: REQ-UIAPI-014,REQ-UIAPI-027
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBProtocol_ErrorBody(t *testing.T) {
	m := readJSON(t, filepath.Join(repoRoot(t), "tests", "fixtures", "web", "http", "error.json"))
	if _, ok := m["error"]; !ok {
		t.Fatal("error body missing error field")
	}
}
