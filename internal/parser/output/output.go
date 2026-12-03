package output

import (
	"encoding/json"
	"fmt"
	"sort"
)

// MapDataKeys is the REQ-PARSER-OUT-001 MapData file list (25 keys).
var MapDataKeys = []string{
	"nodes", "elevation", "roads", "ferries", "prefabs", "companies", "models",
	"mapAreas", "pois", "dividers", "trajectories", "triggers", "signs",
	"cutscenes", "cities", "countries", "companyDefs", "roadLooks",
	"prefabDescriptions", "modelDescriptions", "signDescriptions",
	"achievements", "routes", "mileageTargets", "cargoes",
}

// DefDataKeys is the REQ-PARSER-OUT-002 DefData file list (10 keys).
var DefDataKeys = []string{
	"countries", "companyDefs", "roadLooks", "prefabDescriptions",
	"modelDescriptions", "signDescriptions", "achievements", "routes",
	"mileageTargets", "cargoes",
}

// FileNames returns the output basenames for a mode and map name.
func FileNames(mode, mapName string) []string {
	keys := MapDataKeys
	if mode == "defs" {
		keys = DefDataKeys
	}
	out := make([]string, 0, len(keys)+2)
	for _, k := range keys {
		out = append(out, mapName+"-"+k+".json")
	}
	out = append(out, mapName+"-icons.png", mapName+"-version.txt")
	return out
}

// MarshalJSON serializes a MapData value deterministically (compact JSON is
// sufficient for the P3 contract tests; P4 output uses jsonx for byte parity).
func MarshalJSON(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// MarshalIndentedJSON serializes with the REQ-PARSER-OUT-003 indentation rules.
func MarshalIndentedJSON(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return b, nil
}

// SortedKeys returns map keys sorted for deterministic output tests.
func SortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// VersionFile returns the version file name for a map (REQ-PARSER-OUT-025).
func VersionFile(mapName string) string { return mapName + "-version.txt" }

// NormalizeMileageTarget returns the target coordinates unchanged; it is the
// P2-CLEANUP-002 regression helper (zero coordinates must be preserved).
func NormalizeMileageTarget(x, y float64) (float64, float64) {
	return x, y
}

// ValidateFileNames checks that the expected 25/10 keys are present.
func ValidateFileNames(mode string, got []string) error {
	want := FileNames(mode, "usa")
	have := map[string]bool{}
	for _, f := range got {
		have[f] = true
	}
	for _, w := range want {
		if !have[w] {
			return fmt.Errorf("missing output file %s", w)
		}
	}
	return nil
}
