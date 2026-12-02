// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-083..REQ-GEN-084 (2 REQ: REQ-GEN-083, REQ-GEN-084)
// IFACE: docs/05-interfaces/generator.ts#SearchGeoJsonConverter, docs/05-interfaces/generator.ts#SearchSpatialIndices
// TBD: TBD-GEN-083a, TBD-IF-GEN-083, TBD-GEN-084a, TBD-IF-GEN-084 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-083 — search：POI 映射与 feature schema (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SearchGeoJsonConverter
// TBD: TBD-GEN-083a; TBD-IF-GEN-083
// GOLDEN: GG-09
func TestGen_083(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-083", "TBD-GEN-083a", "TBD-IF-GEN-083", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}

// REQ-GEN-084 — search：空间索引、scenery、公司去重 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SearchGeoJsonConverter
// TBD: TBD-GEN-084a; TBD-IF-GEN-084
// GOLDEN: GG-09
func TestGen_084(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-084", "TBD-GEN-084a", "TBD-IF-GEN-084", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
