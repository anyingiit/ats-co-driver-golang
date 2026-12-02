// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-085..REQ-GEN-085 (1 REQ: REQ-GEN-085)
// IFACE: docs/05-interfaces/generator.ts#ContoursConverter, docs/05-interfaces/generator.ts#ContourFeatureProperties
// TBD: TBD-GEN-085a, TBD-IF-GEN-085 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-085 — contours feature（等高线）+ 已知边界 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#ContoursConverter
// TBD: TBD-GEN-085a; TBD-IF-GEN-085
// GOLDEN: GG-09
func TestGen_085(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-085", "TBD-GEN-085a", "TBD-IF-GEN-085", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
