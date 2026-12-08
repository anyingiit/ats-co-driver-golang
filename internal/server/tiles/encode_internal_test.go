package tiles

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func fc(features ...feature) featureCollection {
	return featureCollection{Type: "FeatureCollection", Features: features}
}

func TestEncodeTileLayersAndGeometry(t *testing.T) {
	collection := fc(
		feature{Type: "Feature", Properties: map[string]any{"type": "road", "name": "I-5", "lanes": 4, "toll": false, "lanesF": 4.0}, Geometry: geometry{Type: "LineString", Coordinates: []any{[]any{-119.0, 35.0}, []any{-118.0, 35.5}}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "ferry"}, Geometry: geometry{Type: "MultiLineString", Coordinates: []any{[]any{[]any{-119.0, 35.0}, []any{-118.0, 35.0}}}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "mapArea", "color": 1}, Geometry: geometry{Type: "Polygon", Coordinates: []any{[]any{[]any{-119.1, 34.9}, []any{-118.9, 34.9}, []any{-118.9, 35.1}, []any{-119.1, 35.1}, []any{-119.1, 34.9}}}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "prefab"}, Geometry: geometry{Type: "MultiPolygon", Coordinates: []any{[]any{[]any{[]any{-119.0, 35.0}, []any{-118.9, 35.0}, []any{-118.9, 35.1}}}}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "poi", "poiType": "fuel"}, Geometry: geometry{Type: "Point", Coordinates: []any{-118.5, 35.2}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "traffic"}, Geometry: geometry{Type: "MultiPoint", Coordinates: []any{[]any{-118.4, 35.2}, []any{-118.3, 35.3}, []any{-100.0, 30.0}}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "exit"}, Geometry: geometry{Type: "Point", Coordinates: []any{-118.2, 35.1}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "country"}, Geometry: geometry{Type: "Point", Coordinates: []any{-118.1, 35.1}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "city"}, Geometry: geometry{Type: "Point", Coordinates: []any{-118.0, 35.0}}},
		feature{Type: "Feature", Properties: nil, Geometry: geometry{Type: "Point", Coordinates: []any{-118.0, 35.0}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "unknown"}, Geometry: geometry{Type: "Point", Coordinates: []any{-118.0, 35.0}}},
		feature{Type: "Feature", Properties: map[string]any{"type": "poi"}, Geometry: geometry{Type: "Point", Coordinates: []any{-100.0, 30.0}}},
	)
	tile, err := EncodeTile(collection, 6, 10, 25, DefaultPlan())
	if err != nil {
		t.Fatal(err)
	}
	if names := LayerNames(tile); len(names) != 3 || names[0] != "areas" {
		t.Fatalf("layers = %v", names)
	}
	if LayerName(tile) != "areas" || LayerExtent(tile) != 4096 {
		t.Fatalf("layer = %q extent = %d", LayerName(tile), LayerExtent(tile))
	}
	if CountFeatures(tile) == 0 {
		t.Fatal("no features encoded")
	}
	empty, err := EncodeTile(fc(), 6, 10, 25, Plan{Extent: 0})
	if err != nil {
		t.Fatal(err)
	}
	if LayerNames(empty)[0] != "roads" || CountFeatures(empty) != 0 {
		t.Fatalf("empty tile layers = %v", LayerNames(empty))
	}
	if _, err := EncodeTile(fc(feature{Properties: map[string]any{"type": "road"}, Geometry: geometry{Type: "CircularString", Coordinates: []any{-119.0, 35.0}}}), 6, 10, 25, DefaultPlan()); err == nil {
		t.Fatal("unsupported geometry accepted")
	}
	if LayerName(nil) != "" || LayerExtent(nil) != 0 || LayerNames(nil) == nil {
		t.Fatal("empty tile helpers")
	}
}

func TestTileHelpers(t *testing.T) {
	if tileLayerFor(map[string]any{"type": "road"}) != "roads" || tileLayerFor(map[string]any{"type": "prefab"}) != "areas" || tileLayerFor(map[string]any{"type": "poi"}) != "pois" || tileLayerFor(map[string]any{"type": "city"}) != "" || tileLayerFor(nil) != "" {
		t.Fatal("tileLayerFor")
	}
	b := tileBounds(0, 0, 0, 4096, 64)
	if b[0] >= b[2] || b[1] >= b[3] {
		t.Fatalf("bounds = %v", b)
	}
	boxes := featureBoxes(fc(feature{Geometry: geometry{Type: "Point", Coordinates: []any{1.0, 2.0}}}))
	if boxes[0][0] != 1 || boxes[0][3] != 2 {
		t.Fatalf("boxes = %v", boxes)
	}
	line := clipLineString([][]float64{{-200, 0}, {200, 0}}, [4]float64{-1, -1, 1, 1})
	if len(line) != 1 {
		t.Fatalf("line clip = %v", line)
	}
	if got := clipLineString([][]float64{{0, 0}}, [4]float64{-1, -1, 1, 1}); got != nil {
		t.Fatal("short line clipped")
	}
	if got := clipPolygonParts(nil, [4]float64{-1, -1, 1, 1}); got != nil {
		t.Fatal("empty polygon")
	}
	if got := clipPolygonParts([][][]float64{{{0, 0}, {1, 0}, {1, 1}}}, [4]float64{10, 10, 20, 20}); got != nil {
		t.Fatal("far polygon")
	}
	if got := clipPolygonParts([][][]float64{{{0, 0}, {1, 0}, {1, 1}}, {{0, 0}, {0.5, 0}, {0.5, 0.5}}}, [4]float64{-1, -1, 1, 1}); len(got) != 1 || len(got[0].Coordinates.([]any)) != 2 {
		t.Fatalf("polygon parts = %v", got)
	}
	if ringIntersects([][]float64{{0, 0}, {1, 1}}, [4]float64{2, 2, 3, 3}) {
		t.Fatal("ring intersects")
	}
	if got := clipGeometry(geometry{Type: "Point", Coordinates: []any{5.0, 5.0}}, [4]float64{-1, -1, 1, 1}); got != nil {
		t.Fatal("point outside")
	}
	if got := clipGeometry(geometry{Type: "Polygon", Coordinates: []any{}}, [4]float64{-1, -1, 1, 1}); got != nil {
		t.Fatal("empty polygon clip")
	}
}

func TestDecodeFieldsMalformed(t *testing.T) {
	for _, msg := range [][]byte{
		{0x80},
		{0x08},
		{0x12, 0x05, 0x01},
		{0x09, 0x01},
		{0x0d, 0x01},
		{0x0b},
	} {
		if got := decodeFieldsWithKey(msg); got == nil {
			t.Errorf("decodeFieldsWithKey(%v) = nil", msg)
		}
	}
	var tile []byte
	tile = appendMessage(tile, 3, appendString(nil, 1, "roads"))
	if CountFeatures(tile) != 0 || LayerName(tile) != "roads" {
		t.Fatal("manual layer decode")
	}
	layer := appendVarintField(nil, 5, 4096)
	tile = appendMessage(tile, 3, layer)
	if decodeFields(tile, 3) == nil {
		t.Fatal("decode fields")
	}
	if got := decodeFieldsWithKey(tile); len(got) != 2 || got[0].key != 3 {
		t.Fatalf("fields = %+v", got)
	}
}

func TestGeneratorAndCacheHandler(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "map.geojson")
	if err := os.WriteFile(path, []byte(`{"type":"FeatureCollection","features":[{"type":"Feature","properties":{"type":"road"},"geometry":{"type":"LineString","coordinates":[[-119,35],[-118,35]]}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	g := NewGenerator(path, Plan{})
	if _, err := g.Generate(6, 10, 25); err != nil {
		t.Fatal(err)
	}
	g.Rebuild()
	if epoch, rebuilds := g.Stats(); epoch != 1 || rebuilds != 1 {
		t.Fatalf("stats = %d %d", epoch, rebuilds)
	}
	if _, err := NewGenerator(filepath.Join(dir, "missing"), DefaultPlan()).Generate(1, 1, 1); err == nil {
		t.Fatal("missing map error = nil")
	}
	bad := filepath.Join(dir, "bad.geojson")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGenerator(bad, DefaultPlan()).Generate(1, 1, 1); err == nil {
		t.Fatal("bad map error = nil")
	}
	tileDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tileDir, "1-2-3.pbf"), []byte("tile"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := NewCache(1)
	h := cache.Handler(tileDir)
	req := httptest.NewRequest(http.MethodGet, "/tiles/1/2/3.pbf", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") == "" {
		t.Fatalf("tile response = %d %q", rec.Code, rec.Header().Get("ETag"))
	}
	req = httptest.NewRequest(http.MethodGet, "/tiles/1/2/3.pbf", nil)
	req.Header.Set("If-None-Match", rec.Header().Get("ETag"))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Fatalf("304 = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/tiles/1/2/3.pbf", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("405 = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tiles/9/9/9.pbf", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("204 = %d", rec.Code)
	}
	if NewCache(0).max != 4000 {
		t.Fatal("default cache size")
	}
	if e := cache.Put("a", []byte("1")); e.ETag == "" {
		t.Fatal("etag")
	}
	cache.Put("b", []byte("2"))
	if cache.Len() != 1 {
		t.Fatalf("cache len = %d", cache.Len())
	}
	if _, ok := cache.Get("a"); ok {
		t.Fatal("oldest entry not evicted")
	}
}

func TestAppendValueKinds(t *testing.T) {
	for _, v := range []any{nil, "s", true, int64(-1), uint64(2), 1.5, int(-2), uint(3), float32(0.5)} {
		if len(appendValue(nil, 4, v)) == 0 {
			t.Errorf("appendValue(%v) empty", v)
		}
	}
	var buf []byte
	buf = appendVarintField(buf, 1, 7)
	if tag, n := binary.Uvarint(buf); n <= 0 || tag != 1<<3 {
		t.Fatal("varint field")
	}
}
