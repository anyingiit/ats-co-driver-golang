// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-086..REQ-GEN-086 (1 REQ: REQ-GEN-086)
// IFACE: docs/05-interfaces/generator.ts#PrefabCurvesConverter, docs/05-interfaces/generator.ts#PrefabCurveFeatureProperties
// TBD: TBD-GEN-086a, TBD-IF-GEN-086 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-086 — prefab-curves feature (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#PrefabCurvesConverter
// TBD: TBD-GEN-086a; TBD-IF-GEN-086
// GOLDEN: GG-09
func TestGen_086(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-086", "TBD-GEN-086a", "TBD-IF-GEN-086", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
