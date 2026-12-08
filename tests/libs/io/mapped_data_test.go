package io

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/mapdata"
)

var allMapKeys = []string{
	"achievements", "cities", "companies", "companyDefs", "countries", "cutscenes", "dividers",
	"elevation", "ferries", "mapAreas", "mileageTargets", "modelDescriptions", "cargoes", "models",
	"nodes", "pois", "prefabDescriptions", "prefabs", "roadLooks", "roads", "routes",
	"trajectories", "triggers", "signDescriptions", "signs",
}

// REQ: REQ-LIB-052
// IFACE: docs/05-interfaces/libs.ts#MapDataKey
// TBD: TBD-LIB-017
func TestGoTestLibs_IO_MapData_AllKeysShape(t *testing.T) {
	data, err := mapdata.ReadMapData(ioutil.FromDir(fixtureDir(t)), "usa", mapdata.Options{Keys: allMapKeys})
	if err != nil {
		t.Fatalf("read all keys: %v", err)
	}
	if len(data.Loaded) != len(allMapKeys) {
		t.Fatalf("loaded keys = %d, want %d: %v", len(data.Loaded), len(allMapKeys), data.Loaded)
	}
	if len(data.Nodes) != 4 || len(data.Roads) != 2 || len(data.Prefabs) != 2 {
		t.Fatalf("nodes/roads/prefabs = %d/%d/%d, want 4/2/2", len(data.Nodes), len(data.Roads), len(data.Prefabs))
	}
	for _, uid := range []uint64{0x01, 0x04, 0x05} {
		if data.Nodes[uid] == nil {
			t.Fatalf("referenced node %x must be kept", uid)
		}
	}
	if len(data.Companies) != 1 || data.Companies[0xaa] == nil {
		t.Fatalf("dangling company must be pruned, companies=%d", len(data.Companies))
	}
	if len(data.Ferries) != 1 || data.Ferries["ferry_a"] == nil {
		t.Fatalf("ferries token map missing ferry_a")
	}
	if len(data.RoadLooks) != 1 || len(data.PrefabDescriptions) != 1 {
		t.Fatalf("roadLooks/prefabDescriptions maps missing")
	}
	if len(data.Cities) != 2 || len(data.Countries) != 2 {
		t.Fatalf("cities/countries = %d/%d (countries are filtered by loaded city tokens)", len(data.Cities), len(data.Countries))
	}
	if len(data.Pois) != 14 || len(data.Elevation) != 2 {
		t.Fatalf("pois/elevation arrays = %d/%d", len(data.Pois), len(data.Elevation))
	}
	// 14 def keys are kept as raw arrays (achievements/cargoes/companyDefs/.../triggers).
	if len(data.Raw) != 14 {
		t.Fatalf("raw def-key arrays = %d, want 14", len(data.Raw))
	}
	if len(data.Raw["achievements"]) != 1 {
		t.Fatalf("raw achievements = %v", data.Raw["achievements"])
	}
}

// REQ: REQ-LIB-053
// IFACE: docs/05-interfaces/libs.ts#ReadMapDataOptions
// TBD: TBD-LIB-017
func TestGoTestLibs_IO_MapData_AlwaysReadAndRequestedValidation(t *testing.T) {
	// cities + companies are always read even when only cities is requested.
	data, err := mapdata.ReadMapData(ioutil.FromDir(fixtureDir(t)), "usa", mapdata.Options{Keys: []string{"cities"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(data.Cities) != 2 {
		t.Fatalf("cities = %d, want 2", len(data.Cities))
	}
	if len(data.Companies) != 0 {
		t.Fatalf("companies not requested should not be returned")
	}
	// A directory without companies fails: companies is always read.
	dir := t.TempDir()
	body, _ := os.ReadFile(filepath.Join(fixtureDir(t), "usa-cities.json"))
	if err := os.WriteFile(filepath.Join(dir, "usa-cities.json"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mapdata.ReadMapData(ioutil.FromDir(dir), "usa", mapdata.Options{Keys: []string{"cities"}}); err == nil {
		t.Fatalf("missing always-read companies file must error")
	}
}

// REQ: REQ-LIB-054
// IFACE: docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-009
func TestGoTestLibs_IO_MapData_MissingFilesExit(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"usa-cities.json", "usa-companies.json"} {
		body, _ := os.ReadFile(filepath.Join(fixtureDir(t), name))
		_ = os.WriteFile(filepath.Join(dir, name), body, 0o644)
	}
	_, err := mapdata.ReadMapData(ioutil.FromDir(dir), "usa", mapdata.Options{Keys: []string{"nodes"}})
	if err == nil {
		t.Fatalf("missing requested nodes file must error")
	}
}

// REQ: REQ-LIB-062
// IFACE: docs/05-interfaces/libs.ts#MappedData
// TBD: TBD-LIB-021
func TestGoTestLibs_IO_MapData_ShapeAndOrder(t *testing.T) {
	data, err := mapdata.ReadMapData(ioutil.FromDir(fixtureDir(t)), "usa", mapdata.Options{Keys: []string{"nodes"}})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if data.Map != "usa" {
		t.Fatalf("mapped map kind = %q", data.Map)
	}
	if len(data.Nodes) != 5 {
		t.Fatalf("nodes-only read must not trim (no references), size=%d", len(data.Nodes))
	}
	if data.Nodes[0x03].X != 140 {
		t.Fatalf("node fields must decode")
	}
	if data.Pois != nil || data.Elevation != nil {
		t.Fatalf("unrequested arrays must stay nil")
	}
}

// REQ: REQ-LIB-064
// IFACE: docs/05-interfaces/libs.ts#readMapData
// TBD: TBD-LIB-022
func TestGoTestLibs_IO_MapData_SourceAndEurope(t *testing.T) {
	src, err := ioutil.FromZip(zipDir(t, fixtureDir(t)))
	if err != nil {
		t.Fatalf("fromZip: %v", err)
	}
	data, err := mapdata.ReadMapData(src, "usa", mapdata.Options{Keys: []string{"cities", "companies"}})
	if err != nil {
		t.Fatalf("read from zip: %v", err)
	}
	if len(data.Cities) != 2 {
		t.Fatalf("zip read cities = %d", len(data.Cities))
	}
	europeDir := copyFixtureDir(t, func(name string) string {
		return "europe-" + name[len("usa-"):]
	})
	eu, err := mapdata.ReadMapData(ioutil.FromDir(europeDir), "europe", mapdata.Options{Keys: []string{"cities"}})
	if err != nil {
		t.Fatalf("read europe: %v", err)
	}
	if eu.Map != "europe" || len(eu.Cities) != 2 {
		t.Fatalf("europe read map=%q cities=%d", eu.Map, len(eu.Cities))
	}
}

// REQ: REQ-LIB-065
// IFACE: docs/05-interfaces/libs.ts#Logger
// TBD: TBD-LIB-014
func TestGoTestLibs_IO_MapData_LogContract(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := ioutil.NewLineLogger(buf)
	_, err := mapdata.ReadMapData(ioutil.FromDir(fixtureDir(t)), "usa", mapdata.Options{
		Keys:   []string{"cities"},
		Logger: logger,
	})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	out := buf.String()
	if !bytes.Contains([]byte(out), []byte("read map data")) {
		t.Fatalf("loader must log a summary line, got %q", out)
	}
	if !bytes.Contains([]byte(out), []byte("nodes")) || !bytes.Contains([]byte(out), []byte("roads")) {
		t.Fatalf("summary line must include node/road counts, got %q", out)
	}
}
