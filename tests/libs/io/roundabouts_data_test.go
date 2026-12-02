package io

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

func roundaboutsFixtureJSON(t *testing.T) []byte {
	t.Helper()
	doc := map[string]any{
		"prefabTokens": []string{"rb_a", "rb_b"},
		"descs": []any{
			map[string]any{
				"cycleNodeUids": []string{"1", "2"},
				"paths":         []any{[]any{"a", []any{[]any{"b", map[string]any{"exitIndex": 1, "rotateStartIndex": 2, "numInnerNodes": 3, "angle": 0.5}}}}},
			},
			map[string]any{
				"cycleNodeUids": []string{"3"},
				"paths":         []any{[]any{"c", []any{[]any{"d", map[string]any{"exitIndex": 2, "rotateStartIndex": 1, "numInnerNodes": 0, "angle": -0.25}}}}},
			},
		},
	}
	body, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return body
}

func roundaboutsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "usa-roundabouts.json"), roundaboutsFixtureJSON(t), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return dir
}

// REQ: REQ-LIB-049
// IFACE: docs/05-interfaces/libs.ts#readRoundaboutsData
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_ReadRoundaboutsData(t *testing.T) {
	data, err := mapdata.ReadRoundaboutsData(ioutil.FromDir(roundaboutsDir(t)), "usa")
	if err != nil {
		t.Fatalf("readRoundaboutsData: %v", err)
	}
	if len(data.PrefabTokens) != 2 || data.PrefabTokens[0] != "rb_a" {
		t.Fatalf("prefabTokens = %v", data.PrefabTokens)
	}
	if len(data.Descs) != 2 {
		t.Fatalf("descs = %d, want 2", len(data.Descs))
	}
	if len(data.Descs[0].CycleNodeUIDs) != 2 || data.Descs[0].CycleNodeUIDs[0] != 1 {
		t.Fatalf("cycleNodeUids must be hex->uint64: %+v", data.Descs[0].CycleNodeUIDs)
	}
}

// REQ: REQ-LIB-050
// IFACE: docs/05-interfaces/libs.ts#RoundaboutDataView
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_ReviverAndDescsIndex(t *testing.T) {
	data, err := mapdata.ReadRoundaboutsData(ioutil.FromDir(roundaboutsDir(t)), "usa")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	exits := data.Descs[0].Paths[0].Exits
	if len(exits) != 1 || exits[0].UID != 0xb || exits[0].Exit.ExitIndex != 1 || exits[0].Exit.Angle != 0.5 {
		t.Fatalf("path/exit reviver mismatch: %+v", exits)
	}
	if data.Descs[1].Paths[0].Exits[0].UID != 0xd {
		t.Fatalf("second desc exit uid mismatch")
	}
	if data.DescsIndex[0xa] != 0 || data.DescsIndex[0xc] != 1 {
		t.Fatalf("descsIndex = %v, want a->0 c->1", data.DescsIndex)
	}
}

// REQ: REQ-LIB-051
// IFACE: docs/05-interfaces/libs.ts#readRoundaboutsDataFromZip
// TBD: TBD-LIB-016
func TestGoTestLibs_IO_Roundabouts_FromZip(t *testing.T) {
	zipPath := zipDir(t, roundaboutsDir(t))
	src, err := ioutil.FromZip(zipPath)
	if err != nil {
		t.Fatalf("fromZip: %v", err)
	}
	data, err := mapdata.ReadRoundaboutsData(src, "usa")
	if err != nil {
		t.Fatalf("read from zip: %v", err)
	}
	if len(data.DescsIndex) != 2 {
		t.Fatalf("descsIndex size = %d, want 2", len(data.DescsIndex))
	}
}
