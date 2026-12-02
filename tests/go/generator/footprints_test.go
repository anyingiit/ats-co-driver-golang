// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-087..REQ-GEN-087 (1 REQ: REQ-GEN-087)
// IFACE: docs/05-interfaces/generator.ts#FootprintsConverter, docs/05-interfaces/generator.ts#FootprintFeatureProperties
// TBD: TBD-GEN-087a, TBD-IF-GEN-087 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-087 — footprints feature (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#FootprintsConverter
// TBD: TBD-GEN-087a; TBD-IF-GEN-087
// GOLDEN: GG-09
func TestGen_087(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-087", "TBD-GEN-087a", "TBD-IF-GEN-087", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
