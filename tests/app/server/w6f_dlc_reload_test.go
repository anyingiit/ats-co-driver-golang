package server_test

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	appserver "ats-co-driver/internal/app/server"
	"ats-co-driver/internal/mapdata"
)

func TestW6f_DLCFullMapDataReload(t *testing.T) {
	root := "../../../"
	logPath := filepath.Join(t.TempDir(), "game.log.txt")
	if err := os.WriteFile(logPath, []byte("mounted: base.scs"+string(rune(10))), 0o644); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	portStr := ln.Addr().String()
	_ = ln.Close()
	_, portS, _ := net.SplitHostPort(portStr)
	port, _ := strconv.Atoi(portS)
	rt := appserver.New(appserver.Config{
		Version: "test", Home: t.TempDir(), Port: port, StateInterval: 10 * time.Millisecond,
		GameLogPath: logPath, DLCInterval: 10 * time.Millisecond,
		ParserDir:   filepath.Join(root, "assets/golden/fixtures/mini-map/parser"),
		GeoJSONPath: filepath.Join(root, "assets/golden/fixtures/mini-map/gen/usa-map.geojson"),
	})
	if err := rt.Start(t.Context()); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer rt.Shutdown(t.Context())
	before := rt.MapData()
	if before == nil || len(before.Loaded) == 0 {
		t.Fatalf("initial MapData not loaded: %+v", before)
	}
	// Let the watcher record its initial file stat before changing the log so
	// the mutation is always observed (the goroutine starts asynchronously).
	time.Sleep(100 * time.Millisecond)
	if err := os.WriteFile(logPath, []byte("mounted: base.scs, dlc_arizona.scs"+string(rune(10))), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && rt.DLCRebuilds() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if rt.DLCRebuilds() == 0 {
		t.Fatal("no DLC rebuild")
	}
	// The rebuild counter is bumped before the (slower) full mapdata reload, so
	// wait for the swapped pointer instead of racing the watcher goroutine.
	var after *mapdata.MappedData
	for time.Now().Before(deadline) {
		after = rt.MapData()
		if after != nil && after != before {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if after == nil || len(after.Loaded) == 0 {
		t.Fatal("MapData not reloaded after DLC change")
	}
	if after == before {
		t.Fatal("MapData pointer not swapped on DLC reload")
	}
}
