// Package serialize writes generator outputs with the byte contracts of REQ-GEN-014/015.
package serialize

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"ats-co-driver/internal/libs/jsonx"
)

// WriteArrayFile writes JSON.stringify(value, null, 2) without trailing newline.
func WriteArrayFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

// WriteGeoJSON writes the fixed 5-line GeoJSON skeleton used by P1 (REQ-GEN-014).
func WriteGeoJSON(path string, features []map[string]any) error {
	var buf bytes.Buffer
	buf.WriteString("{\"type\":\"FeatureCollection\",\"features\":[\n")
	for i, f := range features {
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		if i > 0 {
			buf.WriteString(",\n")
		}
		buf.Write(b)
	}
	buf.WriteString("\n]}")
	return writeFile(path, buf.Bytes())
}

// GraphJSON is the on-disk graph shape (uid hex strings; distance 2 decimals).
type GraphJSON struct {
	Graph        [][2]any `json:"graph"`
	ServiceAreas [][2]any `json:"serviceAreas"`
}

func RoundDistance(d float64) float64 { return math.Round(d*100) / 100 }

// WriteGraphFile serialises graph/serviceAreas with uid hex + 2-decimal distance.
func WriteGraphFile(path string, graph map[uint64]map[string]any, serviceAreas map[uint64]map[string]any) error {
	out := GraphJSON{Graph: [][2]any{}, ServiceAreas: [][2]any{}}
	keys := sortedKeys(graph)
	for _, uid := range keys {
		neighbors := graph[uid]
		out.Graph = append(out.Graph, [2]any{jsonx.UIDToHex(uid), roundNeighbors(neighbors)})
	}
	for _, uid := range sortedKeys(serviceAreas) {
		out.ServiceAreas = append(out.ServiceAreas, [2]any{jsonx.UIDToHex(uid), serviceAreas[uid]})
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

// WriteRoundaboutsFile writes the roundabouts JSON (Set->array, Map->entries).
func WriteRoundaboutsFile(path string, prefabTokens []string, descs []map[string]any) error {
	obj := map[string]any{"prefabTokens": prefabTokens, "descs": descs}
	b, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

func roundNeighbors(n map[string]any) map[string]any {
	out := map[string]any{}
	for _, dir := range []string{"forward", "backward"} {
		src, _ := n[dir].([]map[string]any)
		dst := make([]map[string]any, 0, len(src))
		for _, e := range src {
			cp := map[string]any{}
			for k, v := range e {
				if k == "distance" {
					v = RoundDistance(v.(float64))
				}
				cp[k] = v
			}
			dst = append(dst, cp)
		}
		out[dir] = dst
	}
	return out
}

func sortedKeys[T any](m map[uint64]T) []uint64 {
	keys := make([]uint64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	return nil
}
