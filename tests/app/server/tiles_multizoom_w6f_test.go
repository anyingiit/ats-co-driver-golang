package server_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"ats-co-driver/internal/server/tiles"
)

func TestTilesMultiZoomZ0ToZ6(t *testing.T) {
	geojson := "../../../assets/golden/fixtures/mini-map/gen/usa-map.geojson"
	raw, err := os.ReadFile(geojson)
	if err != nil {
		t.Fatalf("read geojson: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse geojson: %v", err)
	}
	minLon, minLat, maxLon, maxLat := 180.0, 90.0, -180.0, -90.0
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			if len(x) == 2 {
				if lon, ok := x[0].(float64); ok {
					if lat, ok2 := x[1].(float64); ok2 {
						minLon = math.Min(minLon, lon)
						minLat = math.Min(minLat, lat)
						maxLon = math.Max(maxLon, lon)
						maxLat = math.Max(maxLat, lat)
					}
				}
			}
			for _, e := range x {
				walk(e)
			}
		case map[string]any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(doc)
	lon := (minLon + maxLon) / 2
	lat := (minLat + maxLat) / 2
	g := tiles.NewGenerator(geojson, tiles.DefaultPlan())
	for z := 0; z <= 6; z++ {
		n := 1 << z
		x := int((lon + 180) / 360 * float64(n))
		latRad := lat * math.Pi / 180
		y := int((1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2 * float64(n))
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		if x >= n {
			x = n - 1
		}
		if y >= n {
			y = n - 1
		}
		t1, err := g.Generate(z, x, y)
		if err != nil {
			t.Fatalf("z%d: %v", z, err)
		}
		t2, err := g.Generate(z, x, y)
		if err != nil || string(t1) != string(t2) {
			t.Fatalf("z%d not deterministic: %v", z, err)
		}
		// Every tile must be a valid MVT with the roads layer present (it is
		// emitted even when empty so the handler can tell "empty tile" from "no
		// data"); slices above z0 also carry areas/pois.
		names := tiles.LayerNames(t1)
		hasRoads := false
		for _, n := range names {
			if n == "roads" {
				hasRoads = true
				break
			}
		}
		if len(t1) == 0 || !hasRoads || tiles.LayerExtent(t1) != 4096 {
			t.Fatalf("z%d invalid tile layers=%v extent=%d", z, names, tiles.LayerExtent(t1))
		}
		if got := tiles.CountFeatures(t1); got <= 0 {
			t.Fatalf("z%d feature count=%d", z, got)
		}
	}
	gb, err := os.ReadFile("../../../assets/golden/G-05/vt-layers.json")
	if err != nil {
		t.Fatalf("read vt-layers: %v", err)
	}
	var golden map[string]any
	if err := json.Unmarshal(gb, &golden); err != nil {
		t.Fatalf("parse vt-layers: %v", err)
	}
	goldenTiles, _ := golden["tiles"].(map[string]any)
	for _, tc := range []struct {
		key     string
		z, x, y int
	}{{"0/0/0", 0, 0, 0}, {"4/3/6", 4, 3, 6}} {
		tile, err := g.Generate(tc.z, tc.x, tc.y)
		if err != nil {
			t.Fatalf("%s: %v", tc.key, err)
		}
		if gm, ok := goldenTiles[tc.key].(map[string]any); ok {
			if wantF, ok := gm["numFeatures"].(float64); ok {
				if got := tiles.CountFeatures(tile); got != int(wantF) {
					t.Fatalf("%s features=%d want %d", tc.key, got, int(wantF))
				}
			}
		}
	}
}

func TestTilesHandlerETag304And204(t *testing.T) {
	dir := "../../../assets/golden/G-05/tiles"
	h := tiles.NewCache(4).Handler(dir)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tiles/0/0/0.pbf", nil))
	if rec.Code != 200 || rec.Header().Get("ETag") == "" {
		t.Fatalf("z0 status=%d etag=%q", rec.Code, rec.Header().Get("ETag"))
	}
	etag := rec.Header().Get("ETag")
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tiles/0/0/0.pbf", nil)
	req.Header.Set("If-None-Match", etag)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("304: got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tiles/6/0/0.pbf", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("204: got %d", rec.Code)
	}
}
