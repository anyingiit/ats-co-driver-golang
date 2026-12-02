// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-014..REQ-GEN-016 (3 REQ: REQ-GEN-014, REQ-GEN-015, REQ-GEN-016)
// IFACE: docs/05-interfaces/generator.ts#OutputWriter, docs/05-interfaces/generator.ts#SerializationPolicy
// TBD: TBD-GEN-014a, TBD-IF-GEN-014, TBD-GEN-015a, TBD-IF-GEN-015, TBD-GEN-016a, TBD-IF-GEN-016 (owner=generator, phase=P3)
// GOLDEN: GG-05 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-014 — GeoJSON 文件写出格式 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#OutputWriter
// TBD: TBD-GEN-014a; TBD-IF-GEN-014
// GOLDEN: GG-05
func TestGen_014(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-014", "TBD-GEN-014a", "TBD-IF-GEN-014", []string{"GG-05"}, []string{
		"geojson_line_writer",
		"graph_roundabouts_json",
		"normalize_lnglat_precision",
		"distance_two_decimals",
		"bigint_hex_and_set_map",
		"deterministic_output_order",
	})
}

// REQ-GEN-015 — graph/roundabouts/array 文件序列化 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#OutputWriter
// TBD: TBD-GEN-015a; TBD-IF-GEN-015
// GOLDEN: GG-05
func TestGen_015(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-015", "TBD-GEN-015a", "TBD-IF-GEN-015", []string{"GG-05"}, []string{
		"geojson_line_writer",
		"graph_roundabouts_json",
		"normalize_lnglat_precision",
		"distance_two_decimals",
		"bigint_hex_and_set_map",
		"deterministic_output_order",
	})
}

// REQ-GEN-016 — 坐标 normalize（WGS84 投影与精度） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#OutputWriter
// TBD: TBD-GEN-016a; TBD-IF-GEN-016
// GOLDEN: GG-05
func TestGen_016(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-016", "TBD-GEN-016a", "TBD-IF-GEN-016", []string{"GG-05"}, []string{
		"geojson_line_writer",
		"graph_roundabouts_json",
		"normalize_lnglat_precision",
		"distance_two_decimals",
		"bigint_hex_and_set_map",
		"deterministic_output_order",
	})
}
