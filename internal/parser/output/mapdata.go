package output

import (
	"fmt"
	"os"
	"path/filepath"

	"ats-co-driver/internal/mapdata"
)

// DatasetFromMap converts a parser assembly result (the legacy map[string]any
// document) to the formal mapdata carrier. Only the raw per-key arrays are
// carried; parsed typed indexes are built by mapdata.LoadAll/ReadMapData.
// REQ-PARSER-ASM-001/OUT-001/002; REQ-LIB-046..073.
func DatasetFromMap(m map[string]any) (*mapdata.MappedData, error) {
	if m == nil {
		return nil, fmt.Errorf("nil map data")
	}
	out := &mapdata.MappedData{
		Raw:    make(map[string][]any, len(MapDataKeys)),
		Loaded: map[string]bool{},
	}
	for _, key := range append(append([]string{}, MapDataKeys...), DefDataKeys...) {
		v, ok := m[key]
		if !ok || v == nil {
			continue
		}
		list, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("mapdata key %q: want []any, got %T", key, v)
		}
		out.Raw[key] = list
	}
	return out, nil
}

// WriteMapDataFiles writes the 25 MapData JSON files through the formal
// mapdata writer (byte contract: jsonx/indentJSON).
func WriteMapDataFiles(dir, mapName string, md *mapdata.MappedData) error {
	return writeKeys(dir, mapName, md, MapDataKeys)
}

// WriteDefDataFiles writes the 10 DefData JSON files through mapdata.
func WriteDefDataFiles(dir, mapName string, md *mapdata.MappedData) error {
	return writeKeys(dir, mapName, md, DefDataKeys)
}

// WriteTypedFiles writes the 25 MapData + 10 DefData files. Missing raw keys are
// skipped (mapdata.LoadAll tolerates absent optional keys, REQ-MAP-023).
func WriteTypedFiles(dir, mapName string, md *mapdata.MappedData) error {
	if err := WriteMapDataFiles(dir, mapName, md); err != nil {
		return err
	}
	return WriteDefDataFiles(dir, mapName, md)
}

func writeKeys(dir, mapName string, md *mapdata.MappedData, keys []string) error {
	if md == nil {
		return fmt.Errorf("nil mapdata")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, key := range keys {
		list, ok := md.Raw[key]
		if !ok || list == nil {
			continue
		}
		path := filepath.Join(dir, mapName+"-"+key+".json")
		if err := mapdata.WriteArrayFile(path, list); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return nil
}
