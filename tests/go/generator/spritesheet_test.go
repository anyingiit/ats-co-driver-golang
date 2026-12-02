// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-097..REQ-GEN-098 (2 REQ: REQ-GEN-097, REQ-GEN-098)
// IFACE: docs/05-interfaces/generator.ts#SpriteSheetPacker, docs/05-interfaces/generator.ts#SpriteSheetResult
// TBD: TBD-GEN-097a, TBD-IF-GEN-097, TBD-GEN-098a, TBD-IF-GEN-098 (owner=generator, phase=P3)
// GOLDEN: GG-03 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-097 — 图标预处理（缩小/白底描边/自动裁剪） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SpriteSheetPacker
// TBD: TBD-GEN-097a; TBD-IF-GEN-097
// GOLDEN: GG-03
func TestGen_097(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-097", "TBD-GEN-097a", "TBD-IF-GEN-097", []string{"GG-03"}, []string{
		"preprocess_rules",
		"pack_coordinates",
		"boundary_tiny_or_empty",
		"pixel_tolerance_policy",
		"ordering_determinism",
	})
}

// REQ-GEN-098 — 打包、坐标表与输出 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SpriteSheetPacker
// TBD: TBD-GEN-098a; TBD-IF-GEN-098
// GOLDEN: GG-03
func TestGen_098(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-098", "TBD-GEN-098a", "TBD-IF-GEN-098", []string{"GG-03"}, []string{
		"preprocess_rules",
		"pack_coordinates",
		"boundary_tiny_or_empty",
		"pixel_tolerance_policy",
		"ordering_determinism",
	})
}
