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
	if got := tiles.CountFeatures(tile); got != 8 {
		t.Fatalf("MVT feature count=%d want 8 (G-05 vt-layers numFeatures)", got)
	}
	if name := tiles.LayerName(tile); name != "roads" {
		t.Fatalf("layer=%q want roads", name)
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
