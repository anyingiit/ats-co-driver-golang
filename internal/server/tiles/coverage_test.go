package tiles

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeHelpers(t *testing.T) {
	if CountFeatures(nil) != 0 {
		t.Fatal("empty tile feature count")
	}
	if LayerName(nil) != "" || LayerExtent(nil) != 0 {
		t.Fatal("empty tile layer helpers")
	}
	layer := appendString(nil, 1, "roads")
	tile := appendMessage(nil, 3, layer)
	if LayerName(tile) != "roads" {
		t.Fatalf("layer name = %q", LayerName(tile))
	}
	if LayerExtent(tile) != 0 {
		t.Fatalf("layer extent = %d", LayerExtent(tile))
	}
	if CountFeatures(tile) != 0 {
		t.Fatalf("feature count = %d", CountFeatures(tile))
	}
	withExtent := appendString(nil, 1, "roads")
	withExtent = appendVarintField(withExtent, 5, 4096)
	if got := LayerExtent(appendMessage(nil, 3, withExtent)); got != 4096 {
		t.Fatalf("extent = %d", got)
	}
	// A layer without the name field exercises the post-loop return.
	if got := LayerName(appendMessage(nil, 3, appendVarintField(nil, 5, 4096))); got != "" {
		t.Fatalf("nameless layer = %q", got)
	}
	withFeature := appendString(nil, 1, "roads")
	withFeature = appendMessage(withFeature, 2, []byte{0x08, 0x01})
	if got := CountFeatures(appendMessage(nil, 3, withFeature)); got != 1 {
		t.Fatalf("feature count = %d", got)
	}
}

func TestDecodeFieldsWithKeyBranches(t *testing.T) {
	cases := []struct {
		name string
		msg  []byte
		n    int
	}{
		{"truncated-tag", []byte{0x80}, 0},
		{"varint-field", []byte{0x08, 0x05}, 1},
		{"truncated-varint-field", []byte{0x08, 0x80}, 0},
		{"length-field", []byte{0x12, 0x02, 'a', 'b'}, 1},
		{"truncated-length", []byte{0x12, 0x80}, 0},
		{"length-overflow", []byte{0x12, 0x05, 'a'}, 0},
		{"fixed64-field", []byte{0x09, 1, 2, 3, 4, 5, 6, 7, 8}, 0},
		{"short-fixed64", []byte{0x09, 1, 2}, 0},
		{"fixed32-field", []byte{0x0D, 1, 2, 3, 4}, 0},
		{"short-fixed32", []byte{0x0D, 1}, 0},
		{"unknown-wire-type", []byte{0x1E}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(decodeFieldsWithKey(tc.msg)); got != tc.n {
				t.Fatalf("fields = %d, want %d", got, tc.n)
			}
		})
	}
	// Fixed64 fields are skipped but later fields still decode.
	msg := append([]byte{0x09, 1, 2, 3, 4, 5, 6, 7, 8}, 0x08, 0x07)
	if got := len(decodeFieldsWithKey(msg)); got != 1 {
		t.Fatalf("fields after fixed64 = %d", got)
	}
}

func TestCacheAndHandler(t *testing.T) {
	c := NewCache(0)
	if c.Len() != 0 {
		t.Fatalf("initial len = %d", c.Len())
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "0-0-0.pbf"), []byte("tile"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := c.Handler(dir)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/tiles/0/0/0.pbf", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST tile = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/not-a-tile", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("bad path = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tiles/0/0/0.pbf", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "tile" {
		t.Fatalf("tile = %d %q", rec.Code, rec.Body.String())
	}
	entry, ok := c.Get("0/0/0")
	if !ok || entry.ETag == "" {
		t.Fatalf("cached entry = %+v/%v", entry, ok)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, "/tiles/0/0/0.pbf", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD tile = %d", rec.Code)
	}
	// Eviction of the oldest entry when max is reached.
	small := NewCache(1)
	small.Put("a", []byte("1"))
	small.Put("b", []byte("2"))
	if small.Len() != 1 {
		t.Fatalf("evicted len = %d", small.Len())
	}
	if _, ok := small.Get("a"); ok {
		t.Fatal("oldest entry not evicted")
	}
}

func TestGeneratorBranches(t *testing.T) {
	g := NewGenerator("", Plan{})
	epoch, rebuilds := g.Stats()
	if epoch != 0 || rebuilds != 0 {
		t.Fatalf("stats = %d/%d", epoch, rebuilds)
	}
	g.Rebuild()
	if epoch, rebuilds = g.Stats(); epoch != 1 || rebuilds != 1 {
		t.Fatalf("stats after rebuild = %d/%d", epoch, rebuilds)
	}
	if _, err := g.Generate(0, 0, 0); err == nil {
		t.Fatal("missing geojson accepted")
	}
	badPath := filepath.Join(t.TempDir(), "bad.geojson")
	if err := os.WriteFile(badPath, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewGenerator(badPath, DefaultPlan()).Generate(0, 0, 0); err == nil {
		t.Fatal("invalid geojson accepted")
	}
}

func TestEncodeTileGeometryBranches(t *testing.T) {
	point := featureCollection{Features: []feature{{
		Type:       "Feature",
		Properties: map[string]any{"name": "p", "flag": true, "off": false, "num": 1.5, "nil": nil, "obj": map[string]any{"a": 1}},
		Geometry:   geometry{Type: "Point", Coordinates: []any{0.0, 0.0}},
	}}}
	if _, err := EncodeTile(point, 0, 0, 0, Plan{}); err != nil {
		t.Fatalf("point tile: %v", err)
	}
	line := featureCollection{Features: []feature{{
		Type:     "Feature",
		Geometry: geometry{Type: "LineString", Coordinates: []any{[]any{0.0, 0.0}, []any{1.0, 1.0}}},
	}}}
	if _, err := EncodeTile(line, 0, 0, 0, DefaultPlan()); err != nil {
		t.Fatalf("line tile: %v", err)
	}
	polygon := featureCollection{Features: []feature{{
		Type: "Feature",
		Geometry: geometry{Type: "Polygon", Coordinates: []any{
			[]any{[]any{0.0, 0.0}, []any{1.0, 0.0}, []any{1.0, 1.0}, []any{0.0, 0.0}},
			[]any{[]any{0.0, 0.0}, []any{0.0, 1.0}},
		}},
	}}}
	if _, err := EncodeTile(polygon, 0, 0, 0, DefaultPlan()); err != nil {
		t.Fatalf("polygon tile: %v", err)
	}
	unsupported := featureCollection{Features: []feature{{
		Type:     "Feature",
		Geometry: geometry{Type: "Weird", Coordinates: []any{0.0, 0.0}},
	}}}
	if _, err := EncodeTile(unsupported, 0, 0, 0, DefaultPlan()); err == nil {
		t.Fatal("unsupported geometry accepted")
	}
	if got := geomTypeCode("Point"); got != 1 {
		t.Fatalf("point code = %d", got)
	}
	if got := geomTypeCode("MultiLineString"); got != 2 {
		t.Fatalf("line code = %d", got)
	}
	if got := geomTypeCode("MultiPolygon"); got != 3 {
		t.Fatalf("polygon code = %d", got)
	}
	if got := geomTypeCode("other"); got != 0 {
		t.Fatalf("unknown code = %d", got)
	}
}

func TestMergeRoadPiecesBranches(t *testing.T) {
	chains := MergeRoadPieces([][2]uint64{{1, 2}, {2, 3}, {3, 4}})
	if len(chains) != 1 || len(chains[0]) != 4 {
		t.Fatalf("forward chain = %v", chains)
	}
	chains = MergeRoadPieces([][2]uint64{{1, 2}, {3, 2}})
	if len(chains) != 1 || len(chains[0]) != 3 {
		t.Fatalf("b==last chain = %v", chains)
	}
	chains = MergeRoadPieces([][2]uint64{{2, 3}, {1, 2}})
	if len(chains) != 1 || chains[0][0] != 1 || chains[0][2] != 3 {
		t.Fatalf("b==first chain = %v", chains)
	}
	chains = MergeRoadPieces([][2]uint64{{1, 2}, {5, 6}})
	if len(chains) != 2 {
		t.Fatalf("disconnected chains = %v", chains)
	}
	if got := MergeRoadPieces(nil); len(got) != 0 {
		t.Fatalf("empty merge = %v", got)
	}
}

func TestAppendValueBranches(t *testing.T) {
	var buf []byte
	if got := appendValue(buf, 1, true); len(got) == 0 {
		t.Fatal("bool true value")
	}
	if got := appendValue(buf, 1, false); len(got) == 0 {
		t.Fatal("bool false value")
	}
	if got := appendValue(buf, 1, nil); len(got) == 0 {
		t.Fatal("default value")
	}
	if got := appendValue(buf, 1, map[string]any{"a": 1}); len(got) == 0 {
		t.Fatal("object value")
	}
	if _, err := EncodeTile(featureCollection{}, 0, 0, 0, Plan{}); err != nil {
		t.Fatalf("empty plan tile: %v", err)
	}
}

func TestProjectAndZigzag(t *testing.T) {
	x, y := project(0, 0, 0, 0, 0, 4096)
	if x != 2048 || y != 2048 {
		t.Fatalf("project = %v/%v", x, y)
	}
	if zigzag(0) != 0 || zigzag(-1) != 1 {
		t.Fatalf("zigzag = %d/%d", zigzag(0), zigzag(-1))
	}
	buf := appendVarint(nil, 300)
	if _, n := binary.Uvarint(buf); n <= 0 {
		t.Fatalf("varint decode n=%d", n)
	}
}
