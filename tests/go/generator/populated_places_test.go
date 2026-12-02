// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-080..REQ-GEN-080 (1 REQ: REQ-GEN-080)
// IFACE: docs/05-interfaces/generator.ts#DlcGuardIndexBuilder, docs/05-interfaces/generator.ts#ResourceProvider
// TBD: TBD-GEN-080a, TBD-IF-GEN-080 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-080 — populated-places 与 DLC guard 空间索引 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#DlcGuardIndexBuilder
// TBD: TBD-GEN-080a; TBD-IF-GEN-080
// GOLDEN: GG-09
func TestGen_080(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-080", "TBD-GEN-080a", "TBD-IF-GEN-080", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
