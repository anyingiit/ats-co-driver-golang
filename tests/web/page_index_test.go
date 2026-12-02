package web

import (
	"bytes"
	"strings"
	"testing"
)

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_IndexHead(t *testing.T) {
	rr := doStatic(t, "GET", "/")
	body := rr.Body.String()
	wants := []string{
		"<html lang=\"en\" translate=\"no\"",
		"<meta charset=\"utf-8\">",
		"name=\"viewport\"",
		"width=device-width",
		"viewport-fit=cover",
		"user-scalable=no",
		"rel=\"manifest\" href=\"manifest.webmanifest\"",
		"href=\"maplibre/maplibre-gl.css\"",
		"href=\"app.css\"",
		"name=\"theme-color\" content=\"#07090c\"",
		"mobile-web-app-capable",
		"apple-mobile-web-app-capable",
		"<title>ATS Co-Driver</title>",
	}
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Fatalf("index head missing %q", want)
		}
	}
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_IndexStructure(t *testing.T) {
	body := doStatic(t, "GET", "/").Body.String()
	ids := []string{
		"app", "mapWrap", "map", "navBanner", "navArrow", "navDist", "navWhat",
		"navThen", "laneStrip", "navProgress", "searchBox", "searchInput", "searchResults",
		"mapButtons", "btnFold", "btnRecenter", "btnOrient", "btnSearch", "btnTheme",
		"btnEdit", "btnSettings", "actionPrompt", "apGo", "connBadge", "btnPanel",
		"zone-quick", "zone-cluster", "zone-side", "zone-dock", "editBar", "drawer",
	}
	for _, id := range ids {
		if !strings.Contains(body, "id=\""+id+"\"") {
			t.Fatalf("index missing DOM id=%s", id)
		}
	}
	for _, zone := range []string{"quick", "cluster", "side", "dock"} {
		if !strings.Contains(body, "data-zone=\""+zone+"\"") {
			t.Fatalf("index missing data-zone=%s", zone)
		}
	}
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_ScriptOrder(t *testing.T) {
	body := doStatic(t, "GET", "/").Body.String()
	maplibre := strings.Index(body, "maplibre/maplibre-gl.js")
	widgets := strings.Index(body, "widgets.js")
	app := strings.Index(body, "app.js")
	if maplibre < 0 || widgets < 0 || app < 0 {
		t.Fatalf("script tags missing: maplibre=%d widgets=%d app=%d", maplibre, widgets, app)
	}
	if !(maplibre < widgets && widgets < app) {
		t.Fatalf("script order maplibre=%d widgets=%d app=%d", maplibre, widgets, app)
	}
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_DemoHook(t *testing.T) {
	body := doStatic(t, "GET", "/").Body.String()
	if !strings.Contains(body, "demo.js") {
		t.Fatal("index missing demo.js conditional hook")
	}
	rr := doStatic(t, "GET", "/demo.js")
	if rr.Code != 200 {
		t.Fatalf("GET /demo.js status=%d", rr.Code)
	}
	if !bytes.Equal(rr.Body.Bytes(), sealedWebBytes(t, "demo.js")) {
		t.Fatal("GET /demo.js body differs from sealed demo.js")
	}
}

// REQ: REQ-WEB-091,REQ-WEB-092
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_Language(t *testing.T) {
	body := doStatic(t, "GET", "/").Body.String()
	for _, want := range []string{"lang=\"en\"", "translate=\"no\"", "Search city, company, favourite", "ATS Co-Driver"} {
		if !strings.Contains(body, want) {
			t.Fatalf("index language contract missing %q", want)
		}
	}
}
