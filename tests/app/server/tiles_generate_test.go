package server_test

import (
	"os"
	"testing"

	"ats-co-driver/internal/server/tiles"
)

func TestTilesGenerator_G05Semantics(t *testing.T) {
	path := "../../../assets/golden/fixtures/mini-map/gen/usa-map.geojson"
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read geojson: %v", err)
	}
	_ = b
	g := tiles.NewGenerator(path, tiles.DefaultPlan())
	tile, err := g.Generate(0, 0, 0)
	if err != nil {
		t.Fatalf("generate z0: %v", err)
	}
	if len(tile) == 0 {
		t.Fatal("empty tile")
	}
	// The mini-map fixture has 8 features: 2 roads, 1 ferry, 1 prefab, 1 mapArea,
	// 1 poi, 1 traffic and 1 city. Cities are rendered as HTML markers from
	// /api/cities, so they are deliberately NOT tile geometry: 7 features reach
	// the tile, split across the areas/roads/pois layers.
	if got := tiles.CountFeatures(tile); got != 7 {
		t.Fatalf("MVT feature count=%d want 7 (8 fixture features minus the city marker)", got)
	}
	names := tiles.LayerNames(tile)
	if len(names) != 3 || names[0] != "areas" || names[1] != "roads" || names[2] != "pois" {
		t.Fatalf("layers=%v want [areas roads pois]", names)
	}
	if ext := tiles.LayerExtent(tile); ext != 4096 {
		t.Fatalf("extent=%d want 4096", ext)
	}
	epoch0, rebuilds0 := g.Stats()
	g.Rebuild()
	epoch1, rebuilds1 := g.Stats()
	if epoch1 <= epoch0 || rebuilds1 != rebuilds0+1 {
		t.Fatalf("rebuild stats epoch=%d->%d rebuilds=%d->%d", epoch0, epoch1, rebuilds0, rebuilds1)
	}
}

func TestTilesMergeRoadPieces(t *testing.T) {
	chains := tiles.MergeRoadPieces([][2]uint64{{1, 2}, {2, 3}, {10, 11}, {3, 4}})
	if len(chains) != 2 {
		t.Fatalf("chains=%v want 2", chains)
	}
	if len(chains[0]) != 4 {
		t.Fatalf("first chain=%v", chains[0])
	}
}
