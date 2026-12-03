package io

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"ats-co-driver/internal/mapdata"
)

// REQ: REQ-LIB-066
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_ArrayPretty(t *testing.T) {
	path := writeTempFile(t, "array.json", nil)
	value := []any{map[string]any{"token": "a"}, []any{1, 2}}
	if err := mapdata.WriteArrayFile(path, value); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	if !json.Valid(body) {
		t.Fatalf("output must be valid JSON: %s", body)
	}
	if !bytes.Contains(body, []byte("\n  ")) {
		t.Fatalf("output must be 2-space pretty printed: %s", body)
	}
	if bytes.HasSuffix(body, []byte("\n")) {
		t.Fatalf("array JSON must not have a trailing newline")
	}
}

// REQ: REQ-LIB-067
// IFACE: docs/05-interfaces/libs.ts#writeGraphFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_GraphSetMapDistance(t *testing.T) {
	g := &mapdata.GraphData{
		Nodes: []mapdata.GraphNode{{UID: 1, Neighbors: mapdata.Neighbors{
			Forward: []*mapdata.Neighbor{{NodeUID: 5, Distance: 10.5, Duration: 1.2, Direction: "forward", DlcGuard: 3, IsOneLaneRoad: true}},
		}}},
		ServiceAreas: []mapdata.ServiceAreaEntry{{UID: 2, Area: mapdata.ServiceArea{
			ItemUID: 3, ItemType: 4, Description: "area", Facilities: []string{"gas_ico", "parking_ico"},
		}}},
	}
	path := writeTempFile(t, "graph.json", nil)
	if err := mapdata.WriteGraphFile(path, g); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	var doc struct {
		Graph        [][2]any `json:"graph"`
		ServiceAreas [][2]any `json:"serviceAreas"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse: %v (%s)", err, body)
	}
	if len(doc.Graph) != 1 || len(doc.ServiceAreas) != 1 {
		t.Fatalf("graph/serviceAreas entries = %d/%d", len(doc.Graph), len(doc.ServiceAreas))
	}
	entry := doc.Graph[0]
	if entry[0] != "1" {
		t.Fatalf("map<bigint> -> hex key, got %v", entry[0])
	}
	neighbors := entry[1].(map[string]any)
	fwd := neighbors["forward"].([]any)
	nb := fwd[0].(map[string]any)
	if nb["nodeUid"] != "5" || nb["distance"] != 10.5 || nb["isOneLaneRoad"] != true {
		t.Fatalf("neighbor json mismatch: %v", nb)
	}
	area := doc.ServiceAreas[0][1].(map[string]any)
	facilities := area["facilities"].([]any)
	if len(facilities) != 2 || facilities[0] != "gas_ico" || area["itemUid"] != "3" {
		t.Fatalf("serviceArea json mismatch: %v", area)
	}
}

// REQ: REQ-LIB-068
// IFACE: docs/05-interfaces/libs.ts#writeRoundaboutsFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_Roundabouts(t *testing.T) {
	descs := []mapdata.RoundaboutDesc{{
		CycleNodeUIDs: []uint64{1, 2},
		Paths: []mapdata.RoundaboutPath{{
			EntryUID: 0xa,
			Exits: []mapdata.RoundaboutExitEntry{{UID: 0xb, Exit: mapdata.RoundaboutExit{
				ExitIndex: 1, RotateStartIndex: 2, NumInnerNodes: 3, Angle: 0.5,
			}}},
		}},
	}}
	path := writeTempFile(t, "roundabouts.json", nil)
	if err := mapdata.WriteRoundaboutsFile(path, []string{"rb_a"}, descs); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	var doc struct {
		PrefabTokens []string `json:"prefabTokens"`
		Descs        []struct {
			CycleNodeUids []string `json:"cycleNodeUids"`
			Paths         []any    `json:"paths"`
		} `json:"descs"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(doc.PrefabTokens) != 1 || doc.PrefabTokens[0] != "rb_a" {
		t.Fatalf("prefabTokens = %v", doc.PrefabTokens)
	}
	if len(doc.Descs) != 1 || len(doc.Descs[0].CycleNodeUids) != 2 || doc.Descs[0].CycleNodeUids[0] != "1" {
		t.Fatalf("cycleNodeUids must be hex strings: %s", body)
	}
	if !bytes.Contains(body, []byte("\"a\"")) || !bytes.Contains(body, []byte("\"b\"")) {
		t.Fatalf("paths must serialize entrance/exit uids as hex: %s", body)
	}
}

// REQ: REQ-LIB-069
// IFACE: docs/05-interfaces/libs.ts#writeGeojsonFile
// TBD: TBD-LIB-023
func TestGoTestLibs_IO_Write_GeojsonLines(t *testing.T) {
	f1 := map[string]any{"type": "Feature", "properties": map[string]any{"id": 1}, "geometry": nil}
	f2 := map[string]any{"type": "Feature", "properties": map[string]any{"id": 2}, "geometry": nil}
	path := writeTempFile(t, "features.geojson", nil)
	if err := mapdata.WriteGeojsonFile(path, []any{f1, f2}); err != nil {
		t.Fatalf("write: %v", err)
	}
	body, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	if len(lines) != 7 {
		t.Fatalf("geojson line count = %d, want 7: %q", len(lines), body)
	}
	if lines[0] != "{" || lines[1] != "\"type\": \"FeatureCollection\"," || lines[2] != "\"features\":[" {
		t.Fatalf("geojson header lines mismatched: %q", lines[:3])
	}
	if !strings.HasSuffix(lines[3], ",") {
		t.Fatalf("non-last feature line must end with a comma: %q", lines[3])
	}
	if lines[5] != "]" || lines[6] != "}" {
		t.Fatalf("geojson tail mismatch: %q", lines[5:])
	}
	if !bytes.HasSuffix(body, []byte("}\n")) {
		t.Fatalf("geojson file must end with \"}\" + LF")
	}
	if bytes.Contains(body, []byte("\r")) {
		t.Fatalf("geojson must use LF only")
	}
	_ = f1
	_ = f2
}

// REQ: REQ-LIB-072
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-025
func TestGoTestLibs_IO_Write_DeterminismOverwrite(t *testing.T) {
	path := writeTempFile(t, "det.json", nil)
	value := []any{map[string]any{"b": 2, "a": 1}}
	if err := mapdata.WriteArrayFile(path, value); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(path)
	if err := mapdata.WriteArrayFile(path, value); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(path)
	if !bytes.Equal(first, second) {
		t.Fatalf("writing the same value twice must be byte-identical")
	}
	if err := mapdata.WriteArrayFile(path, []any{map[string]any{"a": 9}}); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(path)
	if bytes.Contains(body, []byte("\"b\"")) {
		t.Fatalf("overwrite must truncate the previous file")
	}
}

// REQ: REQ-LIB-073
// IFACE: docs/05-interfaces/libs.ts#writeArrayFile
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Write_EncodingNewlines(t *testing.T) {
	path := writeTempFile(t, "encoding.json", nil)
	if err := mapdata.WriteArrayFile(path, []any{map[string]any{"s": "h\u00e9llo"}}); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(path)
	if bytes.HasPrefix(body, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("output must be UTF-8 without BOM")
	}
	if bytes.Contains(body, []byte("\r")) {
		t.Fatalf("output must use LF only")
	}
	if !bytes.Contains(body, []byte("h\u00e9llo")) {
		t.Fatalf("UTF-8 content must be preserved: %s", body)
	}
}
