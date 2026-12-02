package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/internal/server/dashboard"
)

func TestW6e_DLCWatcherEndToEnd(t *testing.T) {
	root := "../../../"
	logPath := filepath.Join(t.TempDir(), "game.log.txt")
	if err := os.WriteFile(logPath, []byte("mounted: base.scs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var ready strings.Builder
	rt := appserver.New(appserver.Config{
		Version: "test", Home: t.TempDir(), Port: 0, StateInterval: 10 * time.Millisecond,
		ReadyWriter: &ready, GameLogPath: logPath, DLCInterval: 10 * time.Millisecond,
		GeoJSONPath: filepath.Join(root, "assets/golden/fixtures/mini-map/gen/usa-map.geojson"),
		ParserDir:   filepath.Join(root, "assets/golden/fixtures/mini-map/parser"),
	})
	if err := rt.Start(t.Context()); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer rt.Shutdown(t.Context())
	if err := os.WriteFile(logPath, []byte("mounted: base.scs, dlc_arizona.scs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && rt.DLCRebuilds() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if rt.DLCRebuilds() == 0 {
		t.Fatal("DLC watcher did not rebuild")
	}
	resp, err := http.Get("http://" + rt.Addr() + "/tiles/0/0/0.pbf")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("generated tiles HTTP err=%v status=%v", err, resp)
	}
	resp.Body.Close()
}

func TestW6e_DashboardLoadAllKeys(t *testing.T) {
	srv := dashboard.New(dashboard.Config{
		Version: "test", Home: t.TempDir(),
		ParserDir: "../../../assets/golden/fixtures/mini-map/parser",
	})
	if len(srv.Cities()) == 0 {
		t.Fatal("dashboard LoadAll loaded no cities")
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/cities")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("cities HTTP err=%v status=%v", err, resp)
	}
	resp.Body.Close()
}
