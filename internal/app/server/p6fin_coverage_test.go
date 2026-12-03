package server

// P6-FIN white-box coverage tests for the remaining internal/app/server
// composition-root branches (task-216): parser/nav-graph wiring in New,
// Snapshot, SetPluginConnected, DLCRebuilds and the DLC change/rebuild path.
// Added tests only; existing tests are unchanged.

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	// Relative to the package dir (internal/app/server) -> repo root.
	p6finMiniMapParserDir = "../../../assets/golden/fixtures/mini-map/parser"
	p6finMiniMapGenDir    = "../../../assets/golden/fixtures/mini-map/gen"
)

// TestP6FinNewParserWiring covers the successful parser/nav-graph load in New:
// routing.LoadNavGraph, mapdata.LoadAll and the Routes/TileGen wiring.
func TestP6FinNewParserWiring(t *testing.T) {
	rt := New(Config{
		Home:        t.TempDir(),
		ParserDir:   p6finMiniMapParserDir,
		GraphDir:    p6finMiniMapGenDir,
		GeoJSONPath: filepath.Join(p6finMiniMapGenDir, "usa-map.geojson"),
	})
	if rt.mapData == nil || len(rt.mapData.Nodes) == 0 {
		t.Fatalf("parser mapdata not loaded: %+v", rt.mapData)
	}
	if rt.API.TileGen == nil {
		t.Fatal("tile generator not wired for explicit GeoJSON path")
	}
	if rt.API.Routes == nil {
		t.Fatal("routes manager not wired")
	}
	if got := rt.MapData(); got == nil || len(got.Nodes) == 0 {
		t.Fatalf("MapData accessor returned %+v", got)
	}
}

// TestP6FinSnapshotAndPluginConnected covers Runtime.Snapshot and
// Runtime.SetPluginConnected (runtime wrappers over the dashboard API).
func TestP6FinSnapshotAndPluginConnected(t *testing.T) {
	rt := New(Config{Home: t.TempDir(), Version: "p6-fin", Port: 0})
	if got := rt.Snapshot(); got.Type != "state" {
		t.Fatalf("empty snapshot type = %q want state", got.Type)
	}
	valid := []byte("{\"game\":\"ats\",\"ch\":{\"truck.world.placement\":{\"pos\":[1,2,3],\"rot\":[0,0,0]},\"truck.speed\":5}}")
	if err := rt.FeedFrame(valid); err != nil {
		t.Fatalf("feed frame: %v", err)
	}
	st := rt.Snapshot()
	if st.Game != "ats" {
		t.Fatalf("snapshot game = %q want ats", st.Game)
	}
	if st.Truck == nil || st.Truck.SpeedMPS != 5 {
		t.Fatalf("snapshot truck = %+v want speed 5", st.Truck)
	}
	if len(st.Ch) == 0 {
		t.Fatal("snapshot channels empty after a valid frame")
	}
	rt.SetPluginConnected(true)
	if !rt.API.PluginConnected() {
		t.Fatal("plugin connectivity not recorded")
	}
	rt.SetPluginConnected(false)
	if rt.API.PluginConnected() {
		t.Fatal("plugin connectivity not cleared")
	}
}

// TestP6FinDLCRebuildPath covers the watchDLC change path: rebuild counter,
// tile generator rebuild, parser mapdata reload and the mapdata hub broadcast.
func TestP6FinDLCRebuildPath(t *testing.T) {
	home := t.TempDir()
	logPath := filepath.Join(home, "game.log")
	if err := os.WriteFile(logPath, []byte("mounted: base.scs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rt := New(Config{
		Home:        home,
		GameLogPath: logPath,
		DLCInterval: 2 * time.Millisecond,
		ParserDir:   p6finMiniMapParserDir,
		GeoJSONPath: filepath.Join(p6finMiniMapGenDir, "usa-map.geojson"),
	})
	if rt.API.TileGen == nil {
		t.Fatal("tile generator not wired; rebuild branch would be unreachable")
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		rt.watchDLC(ctx, 2*time.Millisecond, ready)
	}()
	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("DLC watcher did not baseline")
	}
	if got := rt.DLCRebuilds(); got != 0 {
		cancel()
		t.Fatalf("initial rebuilds = %d want 0", got)
	}
	if err := os.WriteFile(logPath, []byte("mounted: base.scs, dlc_arizona.scs\n"), 0o644); err != nil {
		cancel()
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for rt.DLCRebuilds() == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	rebuilds := rt.DLCRebuilds()
	cancel()
	<-done
	if rebuilds == 0 {
		t.Fatal("DLC log change did not increment rebuild counter")
	}
	if md := rt.MapData(); md == nil || len(md.Nodes) == 0 {
		t.Fatalf("DLC reload did not refresh parser mapdata: %+v", md)
	}
}
