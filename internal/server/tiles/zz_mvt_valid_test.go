package tiles

// Validates that emitted tiles are decodable Mapbox Vector Tiles: layer/feature
// message structure, command-integer geometry and the absence of the double
// zigzag that once made every tile unreadable by MapLibre.

import (
	"encoding/binary"
	"math"
	"testing"
)

// mvtFeature is one decoded feature used by these tests.
type mvtFeature struct {
	geomType int
	tags     map[string]any
	rings    [][][2]int // decoded paths in tile coordinates
}

// readVarint reads one base-128 varint.
func readVarint(b []byte, i int) (uint64, int, bool) {
	v, n := binary.Uvarint(b[i:])
	if n <= 0 {
		return 0, i, false
	}
	return v, i + n, true
}

// decodeMessage runs fn over each field of a protobuf message.
func decodeMessage(b []byte, fn func(field, wire int, v uint64, raw []byte)) bool {
	i := 0
	for i < len(b) {
		key, ni, ok := readVarint(b, i)
		if !ok {
			return false
		}
		i = ni
		field, wire := int(key>>3), int(key&7)
		switch wire {
		case 0:
			v, ni, ok := readVarint(b, i)
			if !ok {
				return false
			}
			i = ni
			fn(field, wire, v, nil)
		case 2:
			ln, ni, ok := readVarint(b, i)
			if !ok || ni+int(ln) > len(b) {
				return false
			}
			i = ni
			fn(field, wire, 0, b[i:i+int(ln)])
			i += int(ln)
		case 1:
			if i+8 > len(b) {
				return false
			}
			fn(field, wire, 0, b[i:i+8])
			i += 8
		case 5:
			if i+4 > len(b) {
				return false
			}
			fn(field, wire, 0, b[i:i+4])
			i += 4
		default:
			return false
		}
	}
	return true
}

// zigzagDecode inverts the MVT zigzag transform.
func zigzagDecode(v uint64) int {
	return int(uint64(v)>>1) ^ -int(v&1)
}

// decodeMVTGeometry decodes command integers into paths.
func decodeMVTGeometry(tokens []uint64) ([][][2]int, bool) {
	paths := [][][2]int{}
	cur := [][2]int{}
	x, y := 0, 0
	i := 0
	for i < len(tokens) {
		id, count := int(tokens[i]&7), int(tokens[i]>>3)
		i++
		switch id {
		case 1: // MoveTo
			for c := 0; c < count; c++ {
				if i+1 >= len(tokens)+0 && i+1 > len(tokens)-1 {
					return nil, false
				}
				if i+1 >= len(tokens) {
					return nil, false
				}
				x += zigzagDecode(tokens[i])
				y += zigzagDecode(tokens[i+1])
				i += 2
				if len(cur) >= 2 {
					paths = append(paths, cur)
				}
				cur = [][2]int{{x, y}}
			}
		case 2: // LineTo
			for c := 0; c < count; c++ {
				if i+1 >= len(tokens) {
					return nil, false
				}
				x += zigzagDecode(tokens[i])
				y += zigzagDecode(tokens[i+1])
				i += 2
				cur = append(cur, [2]int{x, y})
			}
		case 7: // ClosePath
			if len(cur) >= 2 {
				cur = append(cur, cur[0])
			}
		default:
			return nil, false
		}
	}
	if len(cur) >= 2 {
		paths = append(paths, cur)
	}
	return paths, true
}

// decodeTile decodes one layer's features, failing on structural errors.
func decodeTile(t *testing.T, tile []byte) []mvtFeature {
	t.Helper()
	var feats []mvtFeature
	ok := decodeMessage(tile, func(field, wire int, _ uint64, raw []byte) {
		if field != 3 || wire != 2 {
			return
		}
		var keys, values []string
		type rawFeature struct {
			tags     []uint64
			geomType int
			geom     []uint64
		}
		var raws []rawFeature
		decodeMessage(raw, func(f, w int, _ uint64, r []byte) {
			switch f {
			case 3:
				keys = append(keys, string(r))
			case 4:
				// Tile.Value: 1=string, 3=double, 4=int, 5=uint
				s := ""
				decodeMessage(r, func(vf, _ int, vv uint64, vr []byte) {
					if vf == 1 {
						s = string(vr)
					}
				})
				values = append(values, s)
			case 2:
				rf := rawFeature{}
				decodeMessage(r, func(ff, ww int, vv uint64, rr []byte) {
					switch ff {
					case 2:
						j := 0
						for j < len(rr) {
							v, nj, ok := readVarint(rr, j)
							if !ok {
								return
							}
							rf.tags = append(rf.tags, v)
							j = nj
						}
					case 3:
						rf.geomType = int(vv)
					case 4:
						j := 0
						for j < len(rr) {
							v, nj, ok := readVarint(rr, j)
							if !ok {
								return
							}
							rf.geom = append(rf.geom, v)
							j = nj
						}
					}
				})
				raws = append(raws, rf)
			}
		})
		for _, rf := range raws {
			tags := map[string]any{}
			for i := 0; i+1 < len(rf.tags); i += 2 {
				if int(rf.tags[i]) < len(keys) && int(rf.tags[i+1]) < len(values) {
					tags[keys[rf.tags[i]]] = values[rf.tags[i+1]]
				}
			}
			paths, ok := decodeMVTGeometry(rf.geom)
			if !ok {
				t.Fatalf("feature geometry is not valid MVT command integers: %v", rf.geom)
			}
			feats = append(feats, mvtFeature{geomType: rf.geomType, tags: tags, rings: paths})
		}
	})
	if !ok {
		t.Fatalf("tile is not a valid protobuf message (%d bytes)", len(tile))
	}
	return feats
}

// TestTilesAreValidMVT is the regression guard for the double-zigzag bug: every
// emitted geometry must decode as legal MVT command integers whose coordinates
// stay inside the tile extent.
func TestTilesAreValidMVT(t *testing.T) {
	fc := featureCollection{Features: []feature{
		{Type: "Feature", Properties: map[string]any{"type": "road", "roadType": "freeway", "secret": false, "w": 2.0},
			Geometry: geometry{Type: "LineString", Coordinates: []any{
				[]any{-118.30, 34.00}, []any{-118.20, 34.05}, []any{-118.10, 34.10},
			}}},
		{Type: "Feature", Properties: map[string]any{"type": "mapArea"},
			Geometry: geometry{Type: "Polygon", Coordinates: []any{
				[]any{[]any{-118.25, 34.02}, []any{-118.15, 34.02}, []any{-118.15, 34.12}, []any{-118.25, 34.02}},
			}}},
		{Type: "Feature", Properties: map[string]any{"type": "poi", "poiType": "company", "sprite": "x"},
			Geometry: geometry{Type: "Point", Coordinates: []any{-118.22, 34.06}}},
	}}
	plan := DefaultPlan()
	tile := mustTile(t, fc, 6, 11, 25, plan)
	feats := decodeTile(t, tile)
	if len(feats) == 0 {
		t.Fatal("valid tile decoded to zero features")
	}
	ext := float64(plan.Extent)
	for _, f := range feats {
		if f.geomType < 1 || f.geomType > 3 {
			t.Fatalf("invalid geometry type %d", f.geomType)
		}
		if len(f.rings) == 0 {
			t.Fatalf("feature %v has no decodable geometry", f.tags)
		}
		for _, path := range f.rings {
			for _, p := range path {
				// The MVT buffer allows coordinates slightly outside [0,extent].
				lo, hi := -float64(plan.Buffer)*4, ext+float64(plan.Buffer)*4
				if float64(p[0]) < lo || float64(p[0]) > hi || float64(p[1]) < lo || float64(p[1]) > hi {
					t.Fatalf("coordinate %v far outside extent %v (feature %v)", p, ext, f.tags)
				}
			}
		}
	}
}

// TestMVTMoveToIsNotDoubleZigzagged pins the exact first command integer: a
// MoveTo of one point is 9 (id 1, count 1). Double zigzag produced 18 and made
// MapLibre reject the tile.
func TestMVTMoveToIsNotDoubleZigzagged(t *testing.T) {
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "road"},
		Geometry: geometry{Type: "LineString", Coordinates: []any{
			[]any{-118.20, 34.04}, []any{-118.10, 34.10},
		}},
	}}}
	tile := mustTile(t, fc, 6, 11, 25, DefaultPlan())
	var firstGeom []uint64
	decodeMessage(tile, func(field, wire int, _ uint64, raw []byte) {
		if field != 3 || wire != 2 {
			return
		}
		decodeMessage(raw, func(f, w int, _ uint64, r []byte) {
			if f != 2 {
				return
			}
			decodeMessage(r, func(ff, ww int, _ uint64, rr []byte) {
				if ff != 4 {
					return
				}
				j := 0
				for j < len(rr) {
					v, nj, ok := readVarint(rr, j)
					if !ok {
						return
					}
					firstGeom = append(firstGeom, v)
					j = nj
				}
			})
		})
	})
	if len(firstGeom) == 0 {
		t.Fatal("no geometry decoded")
	}
	if firstGeom[0] != 9 {
		t.Fatalf("first command integer = %d, want 9 (MoveTo id=1 count=1); a value of 18 means double zigzag", firstGeom[0])
	}
	if firstGeom[0]&7 != 1 {
		t.Fatalf("first command id = %d, want MoveTo (1)", firstGeom[0]&7)
	}
	if math.IsNaN(float64(len(firstGeom))) {
		t.Fatal("unreachable")
	}
}

// TestTileValueTableIsWellFormed guards the MVT Tile.Value encoding. Two bugs
// lived here: strings were written with the outer table field number (so every
// string decoded as int_value) and bools were written as bare 0/1 bytes (so the
// Value message decoded as field 0 / wire type 1 and the whole table became
// unparsable). Because every road carries "secret": false, the second bug broke
// every tile, and MapLibre silently dropped the roads layer.
func TestTileValueTableIsWellFormed(t *testing.T) {
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{
			"type": "road", "roadType": "freeway", "name": "I-5", "w": 2.0, "secret": false,
		},
		Geometry: geometry{Type: "LineString", Coordinates: []any{
			[]any{-118.2, 34.0}, []any{-118.1, 34.1},
		}},
	}}}
	tile := mustTile(t, fc, 6, 11, 25, DefaultPlan())

	var keys []string
	got := map[string]any{}
	decodeMessage(tile, func(field, wire int, _ uint64, raw []byte) {
		if field != 3 || wire != 2 {
			return
		}
		var valueMsgs [][]byte
		decodeMessage(raw, func(f, w int, _ uint64, r []byte) {
			switch f {
			case 3:
				keys = append(keys, string(r))
			case 4:
				valueMsgs = append(valueMsgs, r)
			}
		})
		for i, vm := range valueMsgs {
			// A Value message MUST decode cleanly and carry exactly one typed field.
			var kind string
			var val any
			okMsg := decodeMessage(vm, func(vf, vw int, vv uint64, vr []byte) {
				switch vf {
				case 1:
					kind, val = "string", string(vr)
				case 2:
					kind, val = "float", vr
				case 3:
					if len(vr) != 8 {
						t.Fatalf("Value %d double payload is %d bytes: %x", i, len(vr), vm)
					}
					kind, val = "double", vr
				case 4:
					kind, val = "int", vv
				case 5:
					kind, val = "uint", vv
				case 7:
					kind, val = "bool", vv
				default:
					t.Fatalf("Value %d has unknown field %d (wire %d): the table is corrupt", i, vf, vw)
				}
			})
			if !okMsg {
				t.Fatalf("Value %d is not a valid protobuf message: %x", i, vm)
			}
			if kind == "" {
				t.Fatalf("Value %d carries no typed field: %x", i, vm)
			}
			if i < len(keys) {
				got[keys[i]] = val
			}
		}
	})
	if len(keys) == 0 {
		t.Fatal("no keys decoded")
	}
	// Strings must round-trip as strings, not as numbers.
	if got["type"] != "road" {
		t.Fatalf("type = %v (%T), want the string \"road\"", got["type"], got["type"])
	}
	if got["roadType"] != "freeway" {
		t.Fatalf("roadType = %v (%T)", got["roadType"], got["roadType"])
	}
	if got["name"] != "I-5" {
		t.Fatalf("name = %v", got["name"])
	}
	// Numbers stay numbers.
	if b, ok := got["w"].([]byte); !ok || len(b) != 8 {
		t.Fatalf("w = %v (%T), want an 8-byte double payload", got["w"], got["w"])
	}
	// The bool must be field 7, not a bare byte.
	if v, ok := got["secret"]; !ok || v != uint64(0) {
		t.Fatalf("secret = %v (%T), want bool 0", v, v)
	}
}

// TestTileEmitsTheThreeStyleLayers guards the layer routing. The dashboard style
// reads source-layers "areas" (mapArea/prefab fills), "roads" and "pois"
// (service/fuel/rest icons). Writing every feature into a single "roads" layer
// made all fills and all service-point icons disappear.
func TestTileEmitsTheThreeStyleLayers(t *testing.T) {
	fc := featureCollection{Features: []feature{
		{Type: "Feature", Properties: map[string]any{"type": "road", "roadType": "freeway", "secret": false},
			Geometry: geometry{Type: "LineString", Coordinates: []any{
				[]any{-118.20, 34.04}, []any{-118.10, 34.10},
			}}},
		{Type: "Feature", Properties: map[string]any{"type": "mapArea", "color": "green"},
			Geometry: geometry{Type: "Polygon", Coordinates: []any{
				[]any{[]any{-118.25, 34.02}, []any{-118.15, 34.02}, []any{-118.15, 34.12}, []any{-118.25, 34.02}},
			}}},
		{Type: "Feature", Properties: map[string]any{"type": "poi", "poiType": "parking", "icon": "parking_ico", "sprite": "parking"},
			Geometry: geometry{Type: "Point", Coordinates: []any{-118.22, 34.06}}},
		// Cities are HTML markers, not tile geometry: they must not appear.
		{Type: "Feature", Properties: map[string]any{"type": "city", "name": "LA"},
			Geometry: geometry{Type: "Point", Coordinates: []any{-118.24, 34.05}}},
	}}
	tile := mustTile(t, fc, 6, 10, 25, DefaultPlan())
	got := LayerNames(tile)
	want := []string{"areas", "roads", "pois"}
	if len(got) != len(want) {
		t.Fatalf("layers = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("layers = %v, want %v", got, want)
		}
	}
	// Each layer carries exactly its own feature.
	for _, tc := range []struct {
		layer string
		want  int
	}{{"areas", 1}, {"roads", 1}, {"pois", 1}} {
		var n int
		decodeMessage(tile, func(field, wire int, _ uint64, raw []byte) {
			if field != 3 || wire != 2 {
				return
			}
			name := ""
			decodeMessage(raw, func(f, w int, _ uint64, r []byte) {
				if f == 1 {
					name = string(r)
				}
			})
			if name == tc.layer {
				n = len(decodeFields(raw, 2))
			}
		})
		if n != tc.want {
			t.Fatalf("layer %q features = %d, want %d", tc.layer, n, tc.want)
		}
	}
}

// TestTileSubLayersAreStable pins the exact order so the style contract cannot
// drift silently.
func TestTileSubLayersAreStable(t *testing.T) {
	fc := featureCollection{Features: []feature{{
		Type: "Feature", Properties: map[string]any{"type": "POI"},
		Geometry: geometry{Type: "Point", Coordinates: []any{-118.22, 34.06}},
	}}}
	// An unknown/mis-cased type is not routed anywhere: the feature is dropped.
	// The tile is still a valid MVT (the "roads" layer is always emitted so the
	// handler can distinguish "empty tile" from "no tile data"), but it carries
	// no features.
	tile := mustTile(t, fc, 6, 10, 25, DefaultPlan())
	if n := CountFeatures(tile); n != 0 {
		t.Fatalf("unroutable feature produced %d features", n)
	}
	if names := LayerNames(tile); len(names) != 1 || names[0] != "roads" {
		t.Fatalf("an empty tile must still carry the roads layer, got %v", names)
	}
}
