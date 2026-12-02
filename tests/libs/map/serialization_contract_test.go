package maplibs

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-MAP-003
// IFACE: docs/05-interfaces/map-data.ts#GeoJson
// TBD: TBD-MAP-003a
func TestGoTestLibs_Map_Serialization_GeojsonTopLevel(t *testing.T) {
	path := t.TempDir() + "/features.geojson"
	features := []any{
		map[string]any{"type": "Feature", "properties": map[string]any{"kind": "road"}, "geometry": nil},
	}
	if err := mapdata.WriteGeojsonFile(path, features); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if doc["type"] != "FeatureCollection" {
		t.Fatalf("top-level type = %v", doc["type"])
	}
	if len(doc["features"].([]any)) != 1 {
		t.Fatalf("features length mismatch")
	}
	golden := string(loadGoldenBytes(t, "G-05/geojson-small.geojson"))
	if !strings.Contains(golden, "\"FeatureCollection\"") {
		t.Fatalf("golden geojson lost its FeatureCollection marker")
	}
}

// REQ: REQ-MAP-016, REQ-GEN-015
// IFACE: docs/05-interfaces/map-data.ts#GraphData
// TBD: TBD-MAP-016a
func TestGoTestLibs_Map_Serialization_GraphJson(t *testing.T) {
	g := &mapdata.GraphData{Nodes: []mapdata.GraphNode{
		{UID: 1, Neighbors: mapdata.Neighbors{Forward: []*mapdata.Neighbor{{NodeUID: 5, Distance: 10.5, Duration: 1.2, Direction: "forward"}}}},
	}}
	path := t.TempDir() + "/graph.json"
	if err := mapdata.WriteGraphFile(path, g); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	revived, err := mapdata.ReadGraphDataJSON(string(body))
	if err != nil {
		t.Fatalf("revive: %v", err)
	}
	if len(revived.Nodes) != 1 || revived.Nodes[0].UID != 1 {
		t.Fatalf("roundtrip graph = %+v", revived.Nodes)
	}
	if revived.Nodes[0].Neighbors.Forward[0].NodeUID != 5 || revived.Nodes[0].Neighbors.Forward[0].Distance != 10.5 {
		t.Fatalf("neighbor roundtrip mismatch: %+v", revived.Nodes[0].Neighbors.Forward[0])
	}
	// G-05 golden must revive with the same top-level shape.
	g05, err := mapdata.ReadGraphDataJSON(string(loadGoldenBytes(t, "G-05/graph-small.json")))
	if err != nil || len(g05.Nodes) == 0 {
		t.Fatalf("G-05 revive: %v nodes=%d", err, len(g05.Nodes))
	}
}

// REQ: REQ-GEN-009, REQ-GEN-013
// IFACE: docs/05-interfaces/map-data.ts#MappedData
// TBD: TBD-GEN-009a
func TestGoTestLibs_Map_Serialization_MappedDataConsumerShape(t *testing.T) {
	text := jsonx.MarshalJSONString(jsonx.KVList{
		{Key: "graph", Value: []any{[]any{jsonx.UIDToHex(1), jsonx.KVList{{Key: "forward", Value: []any{}}}}}},
	})
	if !strings.Contains(text, "\"graph\"") || !strings.Contains(text, "\"1\"") {
		t.Fatalf("consumer shape mismatch: %s", text)
	}
	data := &mapdata.MappedData{Map: "usa", Nodes: map[uint64]*mapdata.Node{1: {UID: 1}}, Loaded: map[string]bool{"nodes": true}}
	if data.Map != "usa" || len(data.Nodes) != 1 {
		t.Fatalf("mapped data shape invalid")
	}
}

// REQ: REQ-MAP-003
// IFACE: docs/05-interfaces/map-data.ts#GeoJson
// TBD: TBD-MAP-003a
func TestGoTestLibs_Map_Serialization_GeojsonWriterLines(t *testing.T) {
	path := t.TempDir() + "/lines.geojson"
	if err := mapdata.WriteGeojsonFile(path, []any{map[string]any{"type": "Feature"}}); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	if lines[0] != "{" || lines[1] != "\"type\": \"FeatureCollection\"," || lines[2] != "\"features\":[" {
		t.Fatalf("geojson header mismatch: %q", lines[:3])
	}
	if !strings.HasSuffix(string(body), "}\n") {
		t.Fatalf("geojson must end with }+LF")
	}
}

func loadGoldenBytes(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(libsGolden(rel))
	if err != nil {
		t.Fatalf("read golden %s: %v", rel, err)
	}
	return b
}
