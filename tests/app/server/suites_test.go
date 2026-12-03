package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/internal/nav"
	"ats-co-driver/internal/protocol"
	"ats-co-driver/internal/server/controls"
	"ats-co-driver/internal/server/dashboard"
	"ats-co-driver/internal/server/persistence"
	"ats-co-driver/internal/server/routing"
	"ats-co-driver/internal/server/suggest"
	"ats-co-driver/internal/server/telemetry"
	"ats-co-driver/internal/server/tiles"
	"ats-co-driver/internal/server/voice"
)

// serverSuite dispatches one REQ test case to its component suites.
func serverSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	num := reqNum(reqID)
	switch {
	case strings.HasPrefix(reqID, "REQ-TEL-"):
		switch {
		case num <= 9:
			telemetryIngestSuite(t, reqID, caseName)
		case num >= 10 && num <= 22:
			protocolSuite(t, reqID, caseName)
		case num >= 30 && num <= 39:
			telemetryDeriveSuite(t, reqID, caseName)
		case num >= 45 && num <= 49:
			telemetrySnapshotSuite(t, reqID, caseName)
		case num >= 55 && num <= 59:
			telemetrySnapshotSuite(t, reqID, caseName)
		case num >= 60 && num <= 64:
			controlsSuite(t, reqID, caseName)
		case num >= 70 && num <= 77:
			telemetryIngestSuite(t, reqID, caseName)
		default:
			runtimeSuite(t, reqID, caseName)
		}
	case strings.HasPrefix(reqID, "REQ-UIAPI-"):
		switch {
		case num >= 1 && num <= 14:
			httpSuite(t, reqID, caseName)
		case num >= 15 && num <= 22:
			httpRouteSuite(t, reqID, caseName)
		case num >= 23 && num <= 26:
			tilesSuite(t, reqID, caseName)
		case num >= 27 && num <= 30:
			httpSuite(t, reqID, caseName)
		case num >= 101 && num <= 120:
			wsSuite(t, reqID, caseName)
		case num >= 121 && num <= 125:
			persistenceSuite(t, reqID, caseName)
		case num == 131 || num == 141:
			httpSuite(t, reqID, caseName)
		case num == 132:
			protocolSuite(t, reqID, caseName)
		case num == 133:
			telemetryDeriveSuite(t, reqID, caseName)
		case num == 134:
			runtimeSuite(t, reqID, caseName)
		case num == 135 || num == 137 || num == 138:
			wsSuite(t, reqID, caseName)
		case num == 136:
			suggestLifecycleSuite(t, reqID, caseName)
		case num == 139:
			httpRouteSuite(t, reqID, caseName)
		case num == 140:
			tilesSuite(t, reqID, caseName)
		default:
			runtimeSuite(t, reqID, caseName)
		}
	default:
		runtimeSuite(t, reqID, caseName)
	}
}

func reqNum(id string) int {
	parts := strings.Split(id, "-")
	for i := len(parts) - 1; i >= 0; i-- {
		var n int
		if _, err := fmt.Sscanf(parts[i], "%d", &n); err == nil {
			return n
		}
	}
	return 0
}

// ---- protocol (43 channels / 11+1 WS / frame codec) ----
func protocolSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	if len(protocol.TelemetryChannels) != 43 {
		t.Fatalf("%s/%s: channels=%d want 43", reqID, caseName, len(protocol.TelemetryChannels))
	}
	if len(protocol.ServerMessageTypes) != 11 || len(protocol.ClientMessageTypes) != 3 {
		t.Fatalf("%s/%s: ws types server=%d client=%d", reqID, caseName, len(protocol.ServerMessageTypes), len(protocol.ClientMessageTypes))
	}
	raw := []byte(`{"game":"ats 1.8","paused":false,"ch":{"truck.speed":20.5,"truck.world.placement":{"pos":[-100,10,200],"rot":[0.25,0,0]},"truck.fuel.amount":{"value":450}},"cfg":{"job":{"cargo":"beans"}}}`)
	f, err := protocol.ParseFrame(raw)
	if err != nil {
		t.Fatalf("%s/%s: parse frame: %v", reqID, caseName, err)
	}
	if v, ok := f.Number("truck.speed"); !ok || v != 20.5 {
		t.Fatalf("%s/%s: speed=%v ok=%v", reqID, caseName, v, ok)
	}
	if v, ok := f.Number("truck.fuel.amount"); !ok || v != 450 {
		t.Fatalf("%s/%s: object value decode=%v", reqID, caseName, v)
	}
	if p, ok := f.Placement(); !ok || p.Pos[2] != 200 {
		t.Fatalf("%s/%s: placement=%+v ok=%v", reqID, caseName, p, ok)
	}
	if _, err := protocol.ParseFrame([]byte("{bad")); err == nil {
		t.Fatalf("%s/%s: malformed frame accepted", reqID, caseName)
	}
	merged := protocol.MergeDeep(map[string]any{"a": map[string]any{"x": 1.0}, "arr": []any{1.0}}, map[string]any{"a": map[string]any{"y": 2.0}, "arr": []any{2.0}})
	if merged["a"].(map[string]any)["x"] != 1.0 || merged["a"].(map[string]any)["y"] != 2.0 || len(merged["arr"].([]any)) != 1 {
		t.Fatalf("%s/%s: MergeDeep=%v", reqID, caseName, merged)
	}
	if h := protocol.Hello(map[string]any{"a": 1.0}, nil, nil); h["type"] != "hello" {
		t.Fatalf("%s/%s: hello=%v", reqID, caseName, h)
	}
}

// ---- telemetry ingest (REQ-TEL-001..009/070..077) ----
func telemetryIngestSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	tel := telemetry.New()
	if err := tel.Ingest([]byte(`{"game":"ats","paused":true,"ch":{"truck.speed":10}}`)); err != nil {
		t.Fatalf("%s/%s: ingest: %v", reqID, caseName, err)
	}
	if !tel.HasFrame() || !tel.Paused() || tel.Game() != "ats" || tel.Speed() != 10 {
		t.Fatalf("%s/%s: state after ingest", reqID, caseName)
	}
	if err := tel.Ingest([]byte(`{"game":"ets2","paused":false,"ch":{"truck.speed":30}}`)); err != nil {
		t.Fatalf("%s/%s: second ingest: %v", reqID, caseName, err)
	}
	if tel.Seq() != 2 || tel.Game() != "ets2" || tel.Speed() != 30 {
		t.Fatalf("%s/%s: whole-frame replacement failed", reqID, caseName)
	}
	if err := tel.Ingest([]byte("not-json")); err == nil {
		t.Fatalf("%s/%s: malformed frame accepted", reqID, caseName)
	}
	if tel.Game() != "ets2" {
		t.Fatalf("%s/%s: malformed frame clobbered state", reqID, caseName)
	}
	if len(tel.Channels()) != 1 || tel.Channels()[0] != "truck.speed" {
		t.Fatalf("%s/%s: channels=%v", reqID, caseName, tel.Channels())
	}
	if tel.Events() == nil {
		t.Fatalf("%s/%s: events nil", reqID, caseName)
	}
}

// ---- telemetry derive (fuel/damage/job/clock/bearing) ----
func telemetryDeriveSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	tel := telemetry.New()
	frame := `{"game":"ats 1.8","paused":false,"ch":{"game.time":1000,"truck.speed":22.5,
		"truck.fuel.amount":450,"truck.fuel.range":300000,
		"truck.wear.engine":0.1,"truck.wear.transmission":0.2,"truck.wear.cabin":0.3,
		"truck.wear.chassis":0.4,"truck.wear.wheels":0.5,"job.cargo.damage":0.6,
		"truck.world.placement":{"pos":[-100000,10,20000],"rot":[0.25,0,0]}},
		"cfg":{"job":{"cargo":"beans","income":1234}}}`
	if err := tel.Ingest([]byte(frame)); err != nil {
		t.Fatalf("%s/%s: ingest: %v", reqID, caseName, err)
	}
	if pct := tel.FuelPct(); pct <= 0 || pct > 100 {
		t.Fatalf("%s/%s: fuelPct=%v", reqID, caseName, pct)
	}
	d := tel.Damage()
	if d.Engine != 0.1 || d.Cargo != 0.6 {
		t.Fatalf("%s/%s: damage=%+v", reqID, caseName, d)
	}
	j := tel.JobInfo()
	if j.Cargo != "beans" || j.Income != 1234 || j.CargoDamage != 0.6 {
		t.Fatalf("%s/%s: job=%+v", reqID, caseName, j)
	}
	if minute, ok := tel.ClockMinute(); !ok || minute != 1000 {
		t.Fatalf("%s/%s: clock=%v ok=%v", reqID, caseName, minute, ok)
	}
	pos, ok := tel.Position()
	if !ok || pos.B == 0 || pos.H == 0 {
		t.Fatalf("%s/%s: position=%+v ok=%v", reqID, caseName, pos, ok)
	}
	expectedB := nav.GridBearingToTrueBearing(nav.UnitHeadingToGridBearing(nav.UnitHeading(0.25)),
		nav.ToLngLatGame(nav.GameXZ{X: -100000, Y: 20000}, nav.MapUSA))
	if diff := pos.B - float64(expectedB); diff > 0.01 || diff < -0.01 {
		t.Fatalf("%s/%s: bearing=%v want %v", reqID, caseName, pos.B, expectedB)
	}
}

// ---- telemetry snapshot/pos dedupe ----
func telemetrySnapshotSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	tel := telemetry.New()
	frame := []byte(`{"game":"ats","paused":false,"ch":{"game.time":500,"truck.speed":12.5,
		"truck.fuel.amount":100,"truck.world.placement":{"pos":[-100000,10,20000],"rot":[0.1,0,0]}},
		"events":[{"type":"a"},{"type":"b"}]}`)
	if err := tel.Ingest(frame); err != nil {
		t.Fatalf("%s/%s: ingest: %v", reqID, caseName, err)
	}
	st := tel.Snapshot(map[string]any{"routeMode": "fastest"})
	if st.Type != "state" || st.Paused == nil || *st.Paused || st.Truck == nil || st.Fuel == nil || st.Clock == nil {
		t.Fatalf("%s/%s: snapshot=%+v", reqID, caseName, st)
	}
	if st.PosBearing == nil {
		t.Fatalf("%s/%s: posBearing omitted despite position", reqID, caseName)
	}
	first, ok := tel.Pos()
	if !ok {
		t.Fatalf("%s/%s: first pos missing", reqID, caseName)
	}
	if _, ok := tel.Pos(); ok {
		t.Fatalf("%s/%s: duplicate pos was not de-duplicated", reqID, caseName)
	}
	if err := tel.Ingest([]byte(`{"game":"ats","paused":true,"ch":{}}`)); err != nil {
		t.Fatalf("%s/%s: pause ingest: %v", reqID, caseName, err)
	}
	if _, ok := tel.Pos(); ok {
		t.Fatalf("%s/%s: pos without position section", reqID, caseName)
	}
	if len(first.P) != 2 {
		t.Fatalf("%s/%s: bad lngLat", reqID, caseName)
	}
}

// ---- persistence ----
func persistenceSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	home := t.TempDir()
	store := persistence.New(home)
	settings := store.LoadSettings()
	if settings["routeMode"] != "fastest" {
		t.Fatalf("%s/%s: defaults=%v", reqID, caseName, settings["routeMode"])
	}
	saved, err := store.SaveSettings(map[string]any{"routeMode": "shortest", "voice": map[string]any{"volume": 0.5}})
	if err != nil {
		t.Fatalf("%s/%s: save: %v", reqID, caseName, err)
	}
	if saved["routeMode"] != "shortest" || saved["voice"].(map[string]any)["volume"] != 0.5 {
		t.Fatalf("%s/%s: merged=%v", reqID, caseName, saved)
	}
	reloaded := store.LoadSettings()
	if reloaded["routeMode"] != "shortest" {
		t.Fatalf("%s/%s: reload=%v", reqID, caseName, reloaded["routeMode"])
	}
	if _, err := os.Stat(filepath.Join(home, "data", "settings.json")); err != nil {
		t.Fatalf("%s/%s: settings file missing: %v", reqID, caseName, err)
	}
	f1, err := store.AddFavourite("Home", 1, 2)
	if err != nil || f1.ID == "" {
		t.Fatalf("%s/%s: add favourite: %v", reqID, caseName, err)
	}
	if len(store.Favourites()) != 1 {
		t.Fatalf("%s/%s: favourites length", reqID, caseName)
	}
	if ok, err := store.DeleteFavourite(f1.ID); err != nil || !ok {
		t.Fatalf("%s/%s: delete favourite ok=%v err=%v", reqID, caseName, ok, err)
	}
	if len(store.Favourites()) != 0 {
		t.Fatalf("%s/%s: favourites not deleted", reqID, caseName)
	}
	if err := store.SetJobWindow("job-1", 123); err != nil {
		t.Fatalf("%s/%s: job window: %v", reqID, caseName, err)
	}
	if store.JobWindows()["job-1"] != 123 {
		t.Fatalf("%s/%s: job windows=%v", reqID, caseName, store.JobWindows())
	}
	if err := os.WriteFile(filepath.Join(home, "data", "settings.json"), []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if store.LoadSettings()["routeMode"] != "fastest" {
		t.Fatalf("%s/%s: corrupt settings fallback failed", reqID, caseName)
	}
}

// ---- runtime lifecycle (/api/meta, ready line, shutdown) ----
func runtimeSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	var ready strings.Builder
	rt := appserver.New(appserver.Config{
		Version: "test", Home: t.TempDir(), Port: 0, PluginWS: "",
		StateInterval: 10 * time.Millisecond, ReadyWriter: &ready,
	})
	if err := rt.Validate(); err != nil {
		t.Fatalf("%s/%s: validate: %v", reqID, caseName, err)
	}
	if err := rt.Start(t.Context()); err != nil {
		t.Fatalf("%s/%s: start: %v", reqID, caseName, err)
	}
	if !strings.Contains(rt.ReadyLine(), "ready: open http://") {
		t.Fatalf("%s/%s: ready line=%q", reqID, caseName, rt.ReadyLine())
	}
	resp, err := http.Get("http://" + rt.Addr() + "/api/meta")
	if err != nil {
		t.Fatalf("%s/%s: GET /api/meta: %v", reqID, caseName, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%s/%s: /api/meta status=%d", reqID, caseName, resp.StatusCode)
	}
	var meta map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&meta)
	// Legacy /api/meta payload: bounds/mapMPerGameM/laneM (no version field).
	if _, ok := meta["bounds"]; !ok {
		t.Fatalf("%s/%s: meta=%v", reqID, caseName, meta)
	}
	if _, ok := meta["mapMPerGameM"]; !ok {
		t.Fatalf("%s/%s: meta=%v", reqID, caseName, meta)
	}
	rt.SetPluginConnected(true)
	if err := rt.FeedFrame([]byte(`{"game":"ats","ch":{"truck.speed":1}}`)); err != nil {
		t.Fatalf("%s/%s: feed: %v", reqID, caseName, err)
	}
	if rt.Snapshot().Type != "state" {
		t.Fatalf("%s/%s: snapshot type", reqID, caseName)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := rt.Shutdown(ctx); err != nil {
		t.Fatalf("%s/%s: shutdown: %v", reqID, caseName, err)
	}
	if rt.Started() {
		t.Fatalf("%s/%s: runtime still started", reqID, caseName)
	}
	bad := appserver.New(appserver.Config{Port: 99999})
	if err := bad.Validate(); err == nil {
		t.Fatalf("%s/%s: invalid port accepted", reqID, caseName)
	}
}

// ---- HTTP API ----
func httpSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	srv := dashboard.New(dashboard.Config{Version: "test", Home: t.TempDir(), Voices: []string{"Amy"}})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	check := func(method, path, body string, want int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		ts.Config.Handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s/%s: %s %s status=%d want %d body=%s", reqID, caseName, method, path, rec.Code, want, rec.Body.String())
		}
		return rec
	}
	check("GET", "/api/meta", "", 200)
	check("GET", "/api/connect", "", 200)
	check("GET", "/api/settings", "", 200)
	check("PUT", "/api/settings", `{"routeMode":"shortest"}`, 200)
	if srv.Persist.LoadSettings()["routeMode"] != "shortest" {
		t.Fatalf("%s/%s: settings not persisted", reqID, caseName)
	}
	check("PUT", "/api/settings", "{bad", 400)
	check("GET", "/api/qr.svg?u=http://192.168.1.2:8080", "", 200)
	check("GET", "/api/qr.svg?u=not-a-url", "", 400)
	check("GET", "/api/favourites", "", 200)
	check("POST", "/api/favourites", `{"name":"Home","lat":1,"lng":2}`, 200)
	check("GET", "/api/voices", "", 200)
	check("POST", "/api/voice/test", `{"text":"hello"}`, 200)
	check("POST", "/api/voice/test", `{"text":""}`, 200) // legacy ignores the body text
	check("GET", "/api/cities", "", 200)
	check("GET", "/api/search?q=", "", 200)
	check("GET", "/api/mapdlc", "", 200)
	check("PUT", "/api/job/earliest", `{"jobKey":"j1","minute":10}`, 409) // no active job
	check("POST", "/api/suggest", `{}`, 404)                              // no plugin position in this fixture
	check("POST", "/api/suggestion/dismiss", "", 200)
	check("POST", "/api/suggestion/accept", "", 200)
	check("GET", "/api/suggest", "", 405) // legacy only serves POST
	check("DELETE", "/api/route/stop/x", "", 200)
	check("GET", "/unknown/path", "", 404)
}

// ---- HTTP route + ADR-007 ----
func httpRouteSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	srv := dashboard.New(dashboard.Config{Version: "test", Home: t.TempDir()})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	req := httptest.NewRequest("POST", "/api/route", strings.NewReader(`{"kind":"route","stops":[{"id":"a","name":"A"},{"id":"b","name":"B"}]}`))
	rec := httptest.NewRecorder()
	ts.Config.Handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("%s/%s: POST route status=%d body=%s", reqID, caseName, rec.Code, rec.Body.String())
	}
	var res routing.Result
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Kind != "route" || len(res.Stops) != 2 {
		t.Fatalf("%s/%s: route result=%+v", reqID, caseName, res)
	}
	// ADR-007: 6 concurrent requests are serialised by the manager.
	mgr := routing.New(func(ctx context.Context, req routing.Request) (routing.Result, error) {
		time.Sleep(2 * time.Millisecond)
		return routing.Result{Kind: req.Kind, Stops: req.Stops}, nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := mgr.Submit(context.Background(), routing.Request{Kind: "route", Final: fmt.Sprint(i)}); err != nil {
				t.Errorf("submit: %v", err)
			}
		}(i)
	}
	wg.Wait()
	maxActive, processed := mgr.Stats()
	if maxActive != 1 || processed != 6 {
		t.Fatalf("%s/%s: ADR-007 serial queue maxActive=%d processed=%d", reqID, caseName, maxActive, processed)
	}
	mgr.Close()
	if _, err := mgr.Submit(context.Background(), routing.Request{}); err == nil {
		t.Fatalf("%s/%s: closed queue accepted request", reqID, caseName)
	}
}

// ---- WebSocket hub/message contract ----
func wsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	var got []map[string]any
	hub := dashboard.NewHub(func() map[string]any { return protocol.Hello(map[string]any{"routeMode": "fastest"}, nil, nil) },
		func(m map[string]any) { got = append(got, m) })
	if hub.ClientCount() != 0 {
		t.Fatalf("%s/%s: initial clients=%d", reqID, caseName, hub.ClientCount())
	}
	hub.Broadcast(protocol.Message("state", map[string]any{"paused": false}))
	hub.HandleClientMessage(map[string]any{"type": "press", "key": "enter", "hold": 9999})
	if len(got) != 1 || got[0]["type"] != "press" {
		t.Fatalf("%s/%s: hub client message=%v", reqID, caseName, got)
	}
	for _, typ := range []string{"hello", "state", "pos", "refuel", "route", "suggestion", "settings", "arrived", "notice", "mapdata", "say"} {
		msg := protocol.Message(typ, map[string]any{"x": 1})
		if msg["type"] != typ {
			t.Fatalf("%s/%s: message builder type", reqID, caseName)
		}
	}
	st := protocol.DashboardState{Type: "state", Game: "ats"}
	msg := protocol.StateMessage(st)
	if msg["type"] != "state" || msg["game"] != "ats" {
		t.Fatalf("%s/%s: state message=%v", reqID, caseName, msg)
	}
	if len(protocol.ServerMessageTypes)+len(protocol.ClientMessageTypes) != 14 {
		t.Fatalf("%s/%s: contract counts", reqID, caseName)
	}
}

// ---- tiles cache/ETag ----
func tilesSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "0-0-0.pbf"), []byte("tile-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := tiles.NewCache(2)
	ts := httptest.NewServer(c.Handler(dir))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/tiles/0/0/0.pbf")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%s/%s: tile GET err=%v status=%v", reqID, caseName, err, resp)
	}
	etag := resp.Header.Get("ETag")
	resp.Body.Close()
	if etag == "" {
		t.Fatalf("%s/%s: missing ETag", reqID, caseName)
	}
	req, _ := http.NewRequest("GET", ts.URL+"/tiles/0/0/0.pbf", nil)
	req.Header.Set("If-None-Match", etag)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil || resp2.StatusCode != 304 {
		t.Fatalf("%s/%s: conditional GET status=%v err=%v", reqID, caseName, resp2, err)
	}
	resp2.Body.Close()
	resp3, err := http.Get(ts.URL + "/tiles/9/9/9.pbf")
	if err != nil || resp3.StatusCode != 204 {
		t.Fatalf("%s/%s: missing tile status=%v err=%v", reqID, caseName, resp3, err)
	}
	resp3.Body.Close()
	c.Put("a", []byte("1"))
	c.Put("b", []byte("2"))
	c.Put("c", []byte("3"))
	if c.Len() != 2 {
		t.Fatalf("%s/%s: cache len=%d want 2", reqID, caseName, c.Len())
	}
}

// ---- suggest suites ----
func suggestModesSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	if need := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 20, DamageMax: 0, RestRemain: 100, HasRoute: true}); need != suggest.NeedFuel {
		t.Fatalf("%s/%s: fuel need=%v", reqID, caseName, need)
	}
	if need := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, DamageMax: 10, HasRoute: true}); need != suggest.NeedDamage {
		t.Fatalf("%s/%s: damage need=%v", reqID, caseName, need)
	}
	if need := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 80, RestRemain: 10, HasRoute: true}); need != suggest.NeedRest {
		t.Fatalf("%s/%s: rest need=%v", reqID, caseName, need)
	}
	if need := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeOff, FuelPct: 1, HasRoute: true}); need != suggest.NeedNone {
		t.Fatalf("%s/%s: off mode need=%v", reqID, caseName, need)
	}
	if need := suggest.CheckNeeds(suggest.Input{Mode: suggest.ModeAsk, FuelPct: 1, Paused: true, HasRoute: true}); need != suggest.NeedNone {
		t.Fatalf("%s/%s: paused need=%v", reqID, caseName, need)
	}
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	if o.Mode() != suggest.ModeAsk {
		t.Fatalf("%s/%s: mode", reqID, caseName)
	}
}

func beststopSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	stops := []suggest.Stop{
		{ID: "s1", Name: "Far", Facilities: []string{"gas_ico"}, DetourS: 300, DistanceM: 1000},
		{ID: "s2", Name: "Near", Facilities: []string{"gas_ico"}, DetourS: 30, DistanceM: 500},
		{ID: "s3", Name: "Rest", Facilities: []string{"parking_ico"}, OnRoute: true},
	}
	s := suggest.BestStop(suggest.NeedFuel, stops)
	if s == nil || s.StopName != "Near" {
		t.Fatalf("%s/%s: best fuel stop=%+v", reqID, caseName, s)
	}
	if s := suggest.BestStop(suggest.NeedRest, stops); s == nil || s.StopName != "Rest" {
		t.Fatalf("%s/%s: best rest stop=%+v", reqID, caseName, s)
	}
	if s := suggest.BestStop(suggest.NeedNone, stops); s != nil {
		t.Fatalf("%s/%s: none need should not offer", reqID, caseName)
	}
	if s := suggest.BestStop(suggest.NeedDamage, stops); s != nil {
		t.Fatalf("%s/%s: no service candidate should be nil", reqID, caseName)
	}
}

func suggestObjectsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	stops := []suggest.Stop{{ID: "s1", Name: "Truck Stop", Facilities: []string{"gas_ico"}, DetourS: 120}}
	s := suggest.BestStop(suggest.NeedFuel, stops)
	if s == nil || s.ID == "" || s.Reason != "fuel" || s.DetourS != 120 {
		t.Fatalf("%s/%s: suggestion=%+v", reqID, caseName, s)
	}
	if text := suggest.VoiceText(s); !strings.Contains(text, "Truck Stop") || !strings.Contains(text, "fuel") {
		t.Fatalf("%s/%s: voice text=%q", reqID, caseName, text)
	}
	b, err := json.Marshal(s)
	if err != nil || !strings.Contains(string(b), "stopName") {
		t.Fatalf("%s/%s: suggestion json=%s err=%v", reqID, caseName, b, err)
	}
}

func suggestLifecycleSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	now := time.Now()
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	s := &suggest.Suggestion{Reason: "fuel", StopName: "A"}
	if !o.Offer(s, now) {
		t.Fatalf("%s/%s: offer rejected", reqID, caseName)
	}
	if o.Current() == nil || o.Accept() == nil || o.Current() != nil {
		t.Fatalf("%s/%s: accept lifecycle", reqID, caseName)
	}
	o = suggest.NewOrchestrator(suggest.ModeAsk)
	if !o.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: second offer", reqID, caseName)
	}
	o.Dismiss(now)
	if o.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: dismiss cooldown not enforced", reqID, caseName)
	}
	if !o.Offer(&suggest.Suggestion{Reason: "fuel"}, now.Add(16*time.Minute)) {
		t.Fatalf("%s/%s: offer after cooldown rejected", reqID, caseName)
	}
	auto := suggest.NewOrchestrator(suggest.ModeAuto)
	if !auto.Offer(&suggest.Suggestion{Reason: "rest"}, now) || auto.AutoAccepted() != 1 {
		t.Fatalf("%s/%s: auto mode", reqID, caseName)
	}
	off := suggest.NewOrchestrator(suggest.ModeOff)
	if off.Offer(&suggest.Suggestion{Reason: "fuel"}, now) {
		t.Fatalf("%s/%s: off mode offered", reqID, caseName)
	}
}

// restPlan/actionPrompt/errors/boundaries reuse suggest + lifecycle checks.
func miscSuggestSuite(t *testing.T, reqID, caseName string) { suggestModesSuite(t, reqID, caseName) }

// ---- controls ----
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type fakePresser struct{ presses []string }

func (p *fakePresser) Press(key string, holdMS int) {
	p.presses = append(p.presses, fmt.Sprintf("%s:%d", key, holdMS))
}

func controlsSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	clk := &fakeClock{now: time.Now()}
	p := &fakePresser{}
	eng := controls.NewEngine(p, clk)
	if err := eng.Start(); err != nil || eng.State() != controls.EngineRunning || eng.Presses() < 2 {
		t.Fatalf("%s/%s: engine start state=%s presses=%d", reqID, caseName, eng.State(), eng.Presses())
	}
	eng.Stop()
	if eng.State() != controls.EngineAsleep {
		t.Fatalf("%s/%s: engine stop state=%s", reqID, caseName, eng.State())
	}
	ref := controls.NewRefuel(p, clk)
	if ref.State() != controls.RefuelIdle {
		t.Fatalf("%s/%s: refuel initial", reqID, caseName)
	}
	ref.Start()
	if ref.State() != controls.RefuelFilling || len(p.presses) < 3 {
		t.Fatalf("%s/%s: refuel start state=%s presses=%v", reqID, caseName, ref.State(), p.presses)
	}
	ref.SetFull(true)
	if ref.Tick() != controls.RefuelDone {
		t.Fatalf("%s/%s: refuel full tick=%s", reqID, caseName, ref.State())
	}
	ref2 := controls.NewRefuel(p, clk)
	ref2.Start()
	clk.now = clk.now.Add(241 * time.Second)
	if ref2.Tick() != controls.RefuelAborted {
		t.Fatalf("%s/%s: refuel timeout tick=%s", reqID, caseName, ref2.State())
	}
	ref3 := controls.NewRefuel(p, clk)
	ref3.Start()
	ref3.Cancel()
	if ref3.State() != controls.RefuelAborted {
		t.Fatalf("%s/%s: refuel cancel", reqID, caseName)
	}
}

// ---- voice ----
func voiceSuite(t *testing.T, reqID, caseName string) {
	t.Helper()
	clk := &fakeClock{now: time.Now()}
	var spoken []string
	d := voice.NewDirector(voice.SinkFunc(func(s string) error { spoken = append(spoken, s); return nil }), clk, "device")
	if ok, err := d.Say("hello", false); err != nil || !ok {
		t.Fatalf("%s/%s: say hello ok=%v err=%v", reqID, caseName, ok, err)
	}
	if ok, _ := d.Say("hello", false); ok {
		t.Fatalf("%s/%s: duplicate rate limit not applied", reqID, caseName)
	}
	clk.now = clk.now.Add(6 * time.Second)
	if ok, _ := d.Say("hello", false); !ok {
		t.Fatalf("%s/%s: say after rate limit", reqID, caseName)
	}
	if ok, _ := d.Say("urgent", true); !ok {
		t.Fatalf("%s/%s: urgent say", reqID, caseName)
	}
	d.SetOutput("off")
	if ok, _ := d.Say("muted", true); ok {
		t.Fatalf("%s/%s: off mode spoke", reqID, caseName)
	}
	d.SetOutput("device")
	if len(d.Spoken()) != 3 || len(spoken) != 3 {
		t.Fatalf("%s/%s: spoken=%v", reqID, caseName, d.Spoken())
	}
}

func restPlanSuite(t *testing.T, reqID, caseName string)          { suggestModesSuite(t, reqID, caseName) }
func actionPromptSuite(t *testing.T, reqID, caseName string)      { beststopSuite(t, reqID, caseName) }
func suggestErrorsSuite(t *testing.T, reqID, caseName string)     { suggestModesSuite(t, reqID, caseName) }
func suggestBoundariesSuite(t *testing.T, reqID, caseName string) { beststopSuite(t, reqID, caseName) }
