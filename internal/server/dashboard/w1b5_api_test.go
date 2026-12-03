package dashboard

// P6-W1b-5 white-box coverage tests for api.go handlers (added tests only;
// existing cases untouched — task-206).

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/sys"
)

func w1b5Serve(t *testing.T, s *Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestW1b5LANURLs(t *testing.T) {
	s, _ := w1b5Server(t)
	s.SetPluginConnected(true)
	if !s.PluginConnected() {
		t.Fatal("plugin not connected")
	}
	s.SetPort(8080)
	if got := s.portValue(); got != 8080 {
		t.Fatalf("port = %d", got)
	}
	s.cfg.LAN = fakeLAN{addrs: []sys.InterfaceIPv4{
		{Name: "eth0", Addr: "192.168.1.5"},
		{Name: "vEthernet (WSL)", Addr: "10.0.0.2"},
		{Name: "eth1", Addr: "172.16.0.1"},
		{Name: "lo0", Addr: "127.0.0.1"},
		{Name: "eth2", Addr: "8.8.8.8"},
	}}
	urls := s.lanURLs()
	want := []string{"http://192.168.1.5:8080", "http://172.16.0.1:8080", "http://10.0.0.2:8080"}
	if strings.Join(urls, ",") != strings.Join(want, ",") {
		t.Fatalf("lan urls = %v want %v", urls, want)
	}
	s.cfg.LAN = fakeLAN{err: errors.New("no interfaces")}
	if urls := s.lanURLs(); len(urls) != 0 {
		t.Fatalf("error lan urls = %v", urls)
	}
	// GET /api/connect exposes lan urls + plugin state.
	s.cfg.LAN = fakeLAN{addrs: []sys.InterfaceIPv4{{Name: "eth0", Addr: "192.168.0.2"}}}
	rec := w1b5Serve(t, s, http.MethodGet, "/api/connect", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "192.168.0.2") {
		t.Fatalf("connect = %d %s", rec.Code, rec.Body.String())
	}
}

func TestW1b5IPv4Helpers(t *testing.T) {
	valid := []string{"0.0.0.0", "10.1.2.3", "192.168.1.1", "172.16.0.1", "172.31.255.255", "255.255.255.255"}
	for _, addr := range valid {
		if _, ok := parseIPv4(addr); !ok {
			t.Fatalf("parseIPv4(%q) failed", addr)
		}
	}
	invalid := []string{"", "1", "1.2", "1.2.3", "1.2.3.4.5", "01.2.3.4", "1.2.3.", "1.2.3.x", "1.2.3.256", "1.2.3.-1", "::1", "1.2.3.1000"}
	for _, addr := range invalid {
		if _, ok := parseIPv4(addr); ok {
			t.Fatalf("parseIPv4(%q) accepted", addr)
		}
	}
	private := map[string]bool{
		"10.0.0.1": true, "192.168.5.5": true, "172.16.0.1": true, "172.31.0.1": true,
		"172.15.0.1": false, "172.32.0.1": false, "8.8.8.8": false, "bad": false,
	}
	for addr, want := range private {
		if got := isPrivateIPv4(addr); got != want {
			t.Fatalf("isPrivateIPv4(%q) = %v want %v", addr, got, want)
		}
	}
}

func TestW1b5MetaBounds(t *testing.T) {
	s, _ := w1b5Server(t)
	s.world.hasBounds = true
	s.world.bounds = [4]float64{-1, -2, 3, 4}
	rec := w1b5Serve(t, s, http.MethodGet, "/api/meta", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "-1") {
		t.Fatalf("meta = %d %s", rec.Code, rec.Body.String())
	}
	// /api/cities nil slice arm.
	s.world.cities = nil
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/cities", ""); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("cities = %d %s", rec.Code, rec.Body.String())
	}
}

func TestW1b5ClientMessages(t *testing.T) {
	s, _ := w1b5Server(t)
	var calls []string
	oldEngine, oldRefuel, oldSink := EngineAction, RefuelAction, PluginSink
	defer func() { EngineAction, RefuelAction, PluginSink = oldEngine, oldRefuel, oldSink }()

	EngineAction = func() { calls = append(calls, "engine") }
	RefuelAction = func() { calls = append(calls, "refuel") }
	PluginSink = func(key string, hold int) { calls = append(calls, key+":"+strconv.Itoa(hold)) }

	s.handleClientMessage(map[string]any{"action": "engine"})
	s.handleClientMessage(map[string]any{"action": "refuel"})
	s.handleClientMessage(map[string]any{"press": "enter", "hold": 100.0})
	s.handleClientMessage(map[string]any{"press": "escape"})
	s.handleClientMessage(map[string]any{"type": "press", "key": "space", "hold": 50.0})
	s.handleClientMessage(map[string]any{"type": "press"})
	s.handleClientMessage(map[string]any{"type": "action:engine"})
	s.handleClientMessage(map[string]any{"type": "action:refuel"})
	s.handleClientMessage(map[string]any{})
	if strings.Join(calls, ",") != "engine,refuel,enter:100,escape:0,space:50,:0,engine,refuel" {
		t.Fatalf("calls = %v", calls)
	}

	// Refuel fallback path (no injected action) starts the legacy timer.
	EngineAction, RefuelAction, PluginSink = nil, nil, nil
	oldDelay := refuelDelay
	refuelDelay = time.Millisecond
	defer func() { refuelDelay = oldDelay }()
	s.handleClientMessage(map[string]any{"action": "refuel"})
	s.handleClientMessage(map[string]any{"type": "action:refuel"})
	time.Sleep(10 * time.Millisecond)
}

func TestW1b5SettingsHandlers(t *testing.T) {
	s, _ := w1b5Server(t)
	// data dir is a regular file -> SaveSettings fails with 500.
	home := t.TempDir()
	broken := New(Config{Version: "w1b5", Home: home})
	broken.world, broken.legacy.world = w1b5World(), w1b5World()
	if err := os.WriteFile(filepath.Join(home, "data"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec := w1b5Serve(t, broken, http.MethodPut, "/api/settings", `{"units":"metric"}`); rec.Code != 500 {
		t.Fatalf("settings write error = %d", rec.Code)
	}

	// Same mapDlc mode: no replan branch.
	if rec := w1b5Serve(t, s, http.MethodPut, "/api/settings", `{"mapDlc":"owned"}`); rec.Code != 200 {
		t.Fatalf("settings = %d", rec.Code)
	}
	// mapDlc change with a replan error other than "No position": job too far.
	w1b5SetFrame(t, s.legacy, `{"game":"ats","ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0,0,0]}}}`)
	s.legacy.waypoints = []*destination{{ID: "9", Kind: "point", NodeUID: 99, Name: "Nowhere"}}
	s.legacy.jobRouteOff = false
	rec := w1b5Serve(t, s, http.MethodPut, "/api/settings", `{"mapDlc":"all","autoRouteJob":true}`)
	if rec.Code != 200 {
		t.Fatalf("mapDlc replan settings = %d %s", rec.Code, rec.Body.String())
	}
	// GET /api/mapdlc reflects the saved mode.
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/mapdlc", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "all") {
		t.Fatalf("mapdlc = %d %s", rec.Code, rec.Body.String())
	}
	// Empty mapDlc falls back to "owned".
	if rec := w1b5Serve(t, s, http.MethodPut, "/api/settings", `{"mapDlc":""}`); rec.Code != 200 {
		t.Fatalf("clear mapdlc = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/mapdlc", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "owned") {
		t.Fatalf("default mapdlc = %d %s", rec.Code, rec.Body.String())
	}
}

func TestW1b5JobEarliest(t *testing.T) {
	s, l := w1b5Server(t)
	w1b5SetFrame(t, l, `{"game":"ats","ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0,0,0]}},"cfg":{"job":{"destination.city.id":"city_a","destination.company.id":"co_a","delivery.time":100}}}`)
	if rec := w1b5Serve(t, s, http.MethodPut, "/api/job/earliest", "{bad"); rec.Code != 400 {
		t.Fatalf("invalid job earliest = %d", rec.Code)
	}
	rec := w1b5Serve(t, s, http.MethodPut, "/api/job/earliest", `{"earliest":12.6}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "13") {
		t.Fatalf("set earliest = %d %s", rec.Code, rec.Body.String())
	}
	rec = w1b5Serve(t, s, http.MethodPut, "/api/job/earliest", `{}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "null") {
		t.Fatalf("clear earliest = %d %s", rec.Code, rec.Body.String())
	}
}

func TestW1b5SearchHandlers(t *testing.T) {
	s, _ := w1b5Server(t)
	// cityOrder empty -> searchCity fallback + sort comparator.
	s.world.cityOrder = nil
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/search?q=alp", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Alpha") {
		t.Fatalf("city search = %d %s", rec.Code, rec.Body.String())
	}
	// Company name/city match, unusable-node skip, city-token detail fallback.
	s.world.companyRows = []companyRow{
		{Token: "co_a", CityToken: "city_a", NodeUID: 2, X: 1, Y: 1}, // usableNodes[2] true
		{Token: "co_b", CityToken: "unknown", NodeUID: 2, X: 2, Y: 2},
		{Token: "co_skip", CityToken: "city_a", NodeUID: 9, X: 3, Y: 3}, // unusable -> skip
	}
	s.world.usableNodes[9] = false
	s.world.companyName["co_b"] = "Company B"
	rec := w1b5Serve(t, s, http.MethodGet, "/api/search?q=company", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Company A") || !strings.Contains(rec.Body.String(), "unknown") {
		t.Fatalf("company search = %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "co_skip") {
		t.Fatalf("unusable company leaked: %s", rec.Body.String())
	}
	// Companies fallback when companyRows is empty.
	s.world.companyRows = nil
	s.world.companies = []*mapdata.Company{{Token: "rawco", X: 1, Y: 2}}
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/search?q=comp", ""); rec.Code != 200 {
		t.Fatalf("fallback search = %d", rec.Code)
	}
	// Favourites are unshifted and >40 results truncate.
	for i := 0; i < 45; i++ {
		s.world.searchCity["city_"+strconv.Itoa(i)] = &searchCity{Token: "city_" + strconv.Itoa(i), Name: "Match " + strconv.Itoa(i)}
	}
	if _, err := s.Persist.AddFavourite("Match favourite"); err != nil {
		t.Fatal(err)
	}
	rec = w1b5Serve(t, s, http.MethodGet, "/api/search?q=match", "")
	if rec.Code != 200 || !strings.HasPrefix(strings.TrimSpace(rec.Body.String()), "[{\"detail\":\"Favourite\"") {
		t.Fatalf("favourite search = %d %s", rec.Code, rec.Body.String()[:120])
	}
	if strings.Count(rec.Body.String(), "\"kind\"") != 40 {
		t.Fatalf("truncation = %d", strings.Count(rec.Body.String(), "\"kind\""))
	}
	// >60 company results break out of the loop.
	s2, _ := w1b5Server(t)
	s2.world.cityOrder = []*searchCity{{Token: "x", Name: "zzz"}}
	s2.world.companyRows = nil
	for i := 0; i < 70; i++ {
		tok := "bulk_" + strconv.Itoa(i)
		s2.world.companyName[tok] = "Bulk " + strconv.Itoa(i)
		s2.world.companyRows = append(s2.world.companyRows, companyRow{Token: tok, CityToken: "city_a", NodeUID: 2})
	}
	rec = w1b5Serve(t, s2, http.MethodGet, "/api/search?q=bulk", "")
	if rec.Code != 200 || strings.Count(rec.Body.String(), "\"kind\"") != 40 {
		t.Fatalf("bulk search = %d %d", rec.Code, strings.Count(rec.Body.String(), "\"kind\""))
	}
	if got := cityTokenOf(s.world, nil); got != "" {
		t.Fatalf("cityTokenOf = %q", got)
	}
}

func TestW1b5RouteHandlers(t *testing.T) {
	s, l := w1b5Server(t)
	// GET route without a route.
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/route", ""); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Fatalf("get route = %d %s", rec.Code, rec.Body.String())
	}
	// Routing-manager request paths with the default executor.
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", `{"stops":[{"name":"x"}]}`); rec.Code != 200 {
		t.Fatalf("manager route = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", `{"final":"job"}`); rec.Code != 200 {
		t.Fatalf("manager final route = %d", rec.Code)
	}
	// Manager errors -> 500.
	s.Routes = routing.New(func(context.Context, routing.Request) (routing.Result, error) {
		return routing.Result{}, errors.New("boom")
	})
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", `{"stops":[{"name":"x"}]}`); rec.Code != 500 {
		t.Fatalf("manager error = %d", rec.Code)
	}
	s.world.graph = nil
	if rec := w1b5Serve(t, s, http.MethodDelete, "/api/route/stop/x", ""); rec.Code != 500 {
		t.Fatalf("sub manager error = %d", rec.Code)
	}
	s.world.graph = w1b5World().graph
	// Invalid destination body.
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", `{"lngLat":[1]}`); rec.Code != 400 {
		t.Fatalf("bad lngLat = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", `{"lngLat":[0,0]}`); rec.Code != 400 {
		t.Fatalf("no-road destination = %d", rec.Code)
	}
	// Valid destination without a frame -> replan conflict.
	destLL := toLngLat(100, 0)
	body := `{"lngLat":[` + jsonNum(destLL[0]) + `,` + jsonNum(destLL[1]) + `],"name":"` + strings.Repeat("n", 90) + `","kind":"point"}`
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", body); rec.Code != 409 {
		t.Fatalf("replan conflict = %d %s", rec.Code, rec.Body.String())
	}
	// With a truck position the destination route succeeds.
	w1b5SetFrame(t, l, `{"game":"ats","ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0,0,0]}}}`)
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route", body); rec.Code != 200 {
		t.Fatalf("route ok = %d %s", rec.Code, rec.Body.String())
	}
	// DELETE clears the driver route (graph present) and the manager path
	// (graph absent).
	s.Routes = routing.New(defaultExecutor)
	if rec := w1b5Serve(t, s, http.MethodDelete, "/api/route", ""); rec.Code != 200 {
		t.Fatalf("delete route = %d", rec.Code)
	}
	s.world.graph = nil
	if rec := w1b5Serve(t, s, http.MethodDelete, "/api/route", ""); rec.Code != 200 {
		t.Fatalf("delete manager route = %d", rec.Code)
	}
	s.world.graph = w1b5World().graph
	// DELETE /api/route/stop/x with the graph present just returns the route.
	if rec := w1b5Serve(t, s, http.MethodDelete, "/api/route/stop/x", ""); rec.Code != 200 {
		t.Fatalf("sub delete = %d", rec.Code)
	}
}

func TestW1b5RouteJobAndSuggestHandlers(t *testing.T) {
	s, l := w1b5Server(t)
	l.settings["autoRouteJob"] = true
	// POST /api/route/job without an active job -> 404.
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route/job", ""); rec.Code != 404 {
		t.Fatalf("route job missing = %d", rec.Code)
	}
	// Active job with a truck position routes successfully.
	w1b5SetFrame(t, l, `{"game":"ats","ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0,0,0]}}}`)
	l.jobDest = &destination{ID: "5", Kind: "job", Name: "Job", NodeUID: 2, LngLat: toLngLat(100, 0)}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route/job", ""); rec.Code != 200 {
		t.Fatalf("route job = %d %s", rec.Code, rec.Body.String())
	}
	// routeJob only clears jobRouteOff and replans the driver's own stops; the
	// legacy auto-route durable arm was dead code (see replan note) so the
	// endpoint still answers 200 and leaves the route unchanged.
	l.jobDest = &destination{ID: "6", Kind: "job", Name: "Nowhere", NodeUID: 99}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/route/job", ""); rec.Code != 200 {
		t.Fatalf("route job error = %d", rec.Code)
	}
	// PUT /api/suggest: no matching stop -> 404.
	empty, el := w1b5Server(t)
	el.world.stops = nil
	w1b5SetFrame(t, el, `{"game":"ats","ch":{"truck.world.placement":{"pos":[0,0,0],"rot":[0,0,0]}}}`)
	_ = empty
	if rec := w1b5Serve(t, empty, http.MethodPost, "/api/suggest", `{"kind":"fuel"}`); rec.Code != 404 {
		t.Fatalf("suggest none = %d", rec.Code)
	}
	// Manual suggestions for fuel/rest/service/default.
	for _, kind := range []string{"fuel", "rest", "service", ""} {
		if rec := w1b5Serve(t, s, http.MethodPost, "/api/suggest", `{"kind":"`+kind+`"}`); rec.Code != 200 {
			t.Fatalf("suggest %q = %d %s", kind, rec.Code, rec.Body.String())
		}
	}
	// Accept/dismiss endpoints with and without a suggestion.
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/suggestion/accept", ""); rec.Code != 405 {
		t.Fatalf("accept method = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/suggestion/dismiss", ""); rec.Code != 405 {
		t.Fatalf("dismiss method = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodGet, "/api/suggest", ""); rec.Code != 405 {
		t.Fatalf("suggest method = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/suggestion/dismiss", ""); rec.Code != 200 {
		t.Fatalf("dismiss = %d", rec.Code)
	}
	l.mu.Lock()
	l.suggestion = &legacySuggestion{ID: "s1", Kind: "fuel", Reason: "Fuel", NodeUID: 2,
		Stop: map[string]any{"name": "Fuel station · on your route", "lngLat": []float64{1, 2}}}
	l.mu.Unlock()
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/suggestion/accept", ""); rec.Code != 200 {
		t.Fatalf("accept = %d", rec.Code)
	}
	if rec := w1b5Serve(t, s, http.MethodPost, "/api/suggestion/dismiss", ""); rec.Code != 200 {
		t.Fatalf("dismiss empty = %d", rec.Code)
	}
	// IngestLegacy forwards a raw frame (and tolerates garbage).
	s.IngestLegacy([]byte(`{"game":"ats","ch":{"truck.speed":1}}`))
	s.IngestLegacy([]byte("bad"))
	// Favourite write failures surface as 500 on POST /api/favourites.
	home := t.TempDir()
	blocked := New(Config{Version: "w1b5", Home: home})
	blocked.world, blocked.legacy.world = w1b5World(), w1b5World()
	if err := os.MkdirAll(filepath.Join(home, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(home, "data"), 0o555); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(filepath.Join(home, "data"), 0o755) }()
	if rec := w1b5Serve(t, blocked, http.MethodPost, "/api/favourites", `{"name":"x","lngLat":[1,2]}`); rec.Code != 500 {
		t.Fatalf("favourite write error = %d", rec.Code)
	}
}
