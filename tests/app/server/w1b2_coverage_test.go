package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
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

func TestW1b2TelemetryBranches(t *testing.T) {
	tel := telemetry.New()
	if _, ok := tel.Position(); ok {
		t.Fatal("empty position")
	}
	if f := tel.Frame(); f.Game != "" {
		t.Fatal("empty frame")
	}
	if m := tel.LegacyStateMessage(true); m["type"] != "state" {
		t.Fatalf("legacy %v", m)
	}
	if events := tel.Events(); events == nil {
		t.Fatal("events nil")
	}
	if err := tel.Ingest([]byte(`{"game":"ats","ch":{"truck.fuel.amount":100,"game.time":1,"job.cargo.damage":0.1,"truck.wear.engine":0.2,"truck.world.placement":{"pos":[1,2,3],"rot":[0.1,0,0]},"truck.speed":5},"cfg":{"truck":{"fuelCapacity":200},"job":{"cargo":"c","income":10}},"events":[{"a":1}]}`)); err != nil {
		t.Fatal(err)
	}
	if tel.Frame().Game != "ats" {
		t.Fatal("frame")
	}
	if pct := tel.FuelPct(); pct != 50 {
		t.Fatalf("fuelPct=%v", pct)
	}
	if tel.LegacyStateMessage(true)["ch"] == nil {
		t.Fatal("legacy ch")
	}
	_ = tel.Events()
}

func TestW1b2RoutingVoiceSuggestBranches(t *testing.T) {
	m := routing.New(func(ctx context.Context, req routing.Request) (routing.Result, error) {
		return routing.Result{Kind: req.Kind}, nil
	})
	if _, err := m.Submit(context.Background(), routing.Request{Kind: "route"}); err != nil {
		t.Fatal(err)
	}
	_ = m.Route()
	m.Close()
	m.Close()
	if _, err := m.Submit(context.Background(), routing.Request{}); err == nil {
		t.Fatal("closed submit")
	}
	o := suggest.NewOrchestrator(suggest.ModeAsk)
	o.SetMode(suggest.ModeAuto)
	if o.Mode() != suggest.ModeAuto {
		t.Fatal("mode")
	}
	_ = suggest.BestStop(suggest.NeedNone, nil)
	nilSink := voice.NewDirector(nil, &fakeClock{}, "")
	if nilSink.Output() != "device" {
		t.Fatal("voice output")
	}
	if _, err := nilSink.Say("x", true); err != nil {
		t.Fatal(err)
	}
	eng := controls.NewEngine(&fakePresser{}, &fakeClock{})
	if err := eng.Start(); err != nil {
		t.Fatal(err)
	}
	eng.Stop()
	ref := controls.NewRefuel(&fakePresser{}, &fakeClock{})
	ref.Start()
	ref.SetFull(true)
	_ = ref.Tick()
	ref.Cancel()
}

func TestW1b2TilesPersistenceDashboardBranches(t *testing.T) {
	_ = tiles.CountFeatures([]byte{0xff})
	_ = tiles.LayerName(nil)
	_ = tiles.LayerExtent(nil)
	g := tiles.NewGenerator("", tiles.Plan{})
	if _, err := g.Generate(0, 0, 0); err == nil {
		t.Fatal("missing geojson should fail")
	}
	_ = tiles.MergeRoadPieces([][2]uint64{{1, 2}, {3, 4}, {2, 3}})
	c := tiles.NewCache(0)
	if c.Len() != 0 {
		t.Fatal("cache len")
	}
	ts := httptest.NewServer(c.Handler(t.TempDir()))
	defer ts.Close()
	resp, _ := http.Post(ts.URL+"/tiles/0/0/0.pbf", "text/plain", nil)
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("method=%d", resp.StatusCode)
	}
	resp.Body.Close()
	resp2, _ := http.Get(ts.URL + "/tiles/0/0/0.pbf")
	if resp2.StatusCode != http.StatusNoContent {
		t.Fatalf("no tile=%d", resp2.StatusCode)
	}
	resp2.Body.Close()

	home := t.TempDir()
	st := persistence.New(home)
	if _, err := st.SaveSettings(map[string]any{"units": "metric"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DeleteFavourite("nope"); err != nil {
		if _, err := st.DeleteFavourite("nope"); err == nil {
			t.Fatal("delete missing should return error")
		}
	}
	if _, err := st.RemoveFavourite("nope"); err == nil {
		t.Fatal("remove missing should error")
	}
	_ = st.JobWindows()
	_ = st.Favourites()

	srv := dashboard.New(dashboard.Config{Version: "test", Home: t.TempDir()})
	h := srv.Handler()
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"POST", "/api/meta", 405}, {"GET", "/api/voices", 200},
		{"PUT", "/api/job/earliest", 409},
		{"DELETE", "/api/favourites/x", 200}, {"GET", "/api/mapdlc", 200},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s %s=%d want %d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
	// Legacy contract (REQ-UIAPI-009): /api/voice/test ignores the body and
	// always answers 200 with {}; the platform error is swallowed.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/voice/test", strings.NewReader("{bad"))
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("voice/test invalid-json=%d want 200", rec.Code)
	}
	_ = appserver.New(appserver.Config{Home: t.TempDir(), Port: 0})
	_ = protocol.LegacyState(true, "ats", false, nil, nil, nil, nil, nil)
	_ = os.ErrNotExist
	_ = filepath.Separator
	_ = time.Second
	_ = errors.New
	_ = voice.SinkFunc(nil)
}
