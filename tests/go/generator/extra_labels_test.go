// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-081..REQ-GEN-082 (2 REQ: REQ-GEN-081, REQ-GEN-082)
// IFACE: docs/05-interfaces/generator.ts#ExtraLabelsEngine, docs/05-interfaces/generator.ts#LabelMeta
// TBD: TBD-GEN-081a, TBD-IF-GEN-081, TBD-GEN-082a, TBD-IF-GEN-082 (owner=generator, phase=P3)
// GOLDEN: GG-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-081 — extra-labels：标签分析（国家/城市/文本/排除/access） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#ExtraLabelsEngine
// TBD: TBD-GEN-081a; TBD-IF-GEN-081
// GOLDEN: GG-09
func TestGen_081(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-081", "TBD-GEN-081a", "TBD-IF-GEN-081", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}

// REQ-GEN-082 — extra-labels：metadata 匹配、provider API 与输出排序 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#ExtraLabelsEngine
// TBD: TBD-GEN-082a; TBD-IF-GEN-082
// GOLDEN: GG-09
func TestGen_082(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-082", "TBD-GEN-082a", "TBD-IF-GEN-082", []string{"GG-09"}, []string{
		"synthetic_conversion",
		"boundary_empty_input",
		"ordering_and_properties",
		"error_path",
	})
}
