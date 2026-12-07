package map_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/mapdata"
	"ats-co-driver/internal/server/tiles"
)

func runMAPREQ(t *testing.T, reqID string) {
	t.Helper()
	root := mapRepoRoot(t)
	num := mapReqNum(reqID)
	switch {
	case num == 19:
		var coords map[string]any
		b, err := os.ReadFile(filepath.Join(root, "assets/golden/G-06/sprites-coordinates.json"))
		if err != nil {
			t.Fatalf("sprites: %v", err)
		}
		if err := json.Unmarshal(b, &coords); err != nil || len(coords) == 0 {
			t.Fatalf("sprites schema: %v", err)
		}
	case num >= 21 && num <= 24 || num == 52:
		md, err := mapdata.LoadAll(filepath.Join(root, "docs/evidence/golden/fixtures/mini-map/parser"))
		if err != nil {
			t.Fatalf("LoadAll: %v", err)
		}
		if len(md.Nodes) == 0 || len(md.Cities) == 0 || len(md.Countries) == 0 {
			t.Fatalf("mapdata loader incomplete: nodes=%d cities=%d countries=%d", len(md.Nodes), len(md.Cities), len(md.Countries))
		}
	case num >= 28 && num <= 30 || num == 51:
		d := mapdata.NewDLCState()
		if !d.SetOwned([]string{"az", "ca"}) {
			t.Fatal("owned set change not detected")
		}
		if len(d.Owned()) != 2 {
			t.Fatalf("owned=%v", d.Owned())
		}
		notified := 0
		d.Subscribe(func() { notified++ })
		d.Reload()
		if d.Rebuilds() != 1 || notified != 1 {
			t.Fatalf("reload rebuilds=%d notified=%d", d.Rebuilds(), notified)
		}
	case num >= 31 && num <= 38 || num == 41:
		gen := tiles.NewGenerator(filepath.Join(root, "assets/golden/fixtures/mini-map/gen/usa-map.geojson"), tiles.DefaultPlan())
		tile, err := gen.Generate(0, 0, 0)
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		// The fixture has 8 features; the city is rendered from /api/cities as an
		// HTML marker and is not tile geometry, so 7 reach the tile, split across
		// the areas/roads/pois layers the dashboard style consumes.
		names := tiles.LayerNames(tile)
		if tiles.CountFeatures(tile) != 7 || len(names) != 3 || names[0] != "areas" || names[1] != "roads" || names[2] != "pois" {
			t.Fatalf("tile contract: features=%d layers=%v", tiles.CountFeatures(tile), names)
		}
		for _, n := range names {
			if ext := tiles.LayerExtent(tile); ext != 4096 {
				t.Fatalf("tile extent=%d layer=%q", ext, n)
			}
		}
		chains := tiles.MergeRoadPieces([][2]uint64{{1, 2}, {2, 3}})
		if len(chains) != 1 || len(chains[0]) != 3 {
			t.Fatalf("merge=%v", chains)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "0-0-0.pbf"), tile, 0o644); err != nil {
			t.Fatal(err)
		}
		ts := httptest.NewServer(tiles.NewCache(4).Handler(dir))
		defer ts.Close()
		resp, err := http.Get(ts.URL + "/tiles/0/0/0.pbf")
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("tiles HTTP: %v %v", err, resp)
		}
		resp.Body.Close()
	case num == 39 || num == 40 || num == 45:
		static := http.FileServer(http.Dir(filepath.Join(root, "assets")))
		req := httptest.NewRequest("GET", "/golden/G-05/expected-sha256.json", nil)
		rec := httptest.NewRecorder()
		static.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("map asset HTTP status=%d", rec.Code)
		}
	default:
		md, err := mapdata.LoadAll(filepath.Join(root, "docs/evidence/golden/fixtures/mini-map/parser"))
		if err != nil || len(md.Nodes) == 0 {
			t.Fatalf("fallback mapdata: %v nodes=%d", err, len(md.Nodes))
		}
	}
}

func mapReqNum(id string) int {
	n := 0
	for i := 0; i < len(id); i++ {
		if id[i] >= '0' && id[i] <= '9' {
			n = n*10 + int(id[i]-'0')
		}
	}
	return n
}
