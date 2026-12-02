// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-103..REQ-GEN-105 (2 REQ: REQ-GEN-103, REQ-GEN-105)
// IFACE: docs/05-interfaces/generator.ts#DeterminismContract, docs/05-interfaces/generator.ts#KnownIssues
// TBD: TBD-GEN-103a, TBD-IF-GEN-103, TBD-GEN-105a, TBD-IF-GEN-105 (owner=generator, phase=P3)
// GOLDEN: GG-10 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-103 — 确定性与幂等性 (property/determinism)
// IFACE: docs/05-interfaces/generator.ts#DeterminismContract
// TBD: TBD-GEN-103a; TBD-IF-GEN-103
// GOLDEN: GG-10
func TestGen_103(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-103", "TBD-GEN-103a", "TBD-IF-GEN-103", []string{"GG-10"}, []string{
		"same_input_twice_sha_equal",
		"gomaxprocs_consistency",
		"failure_degradation_matrix",
		"ordering_determinism",
	})
}

// REQ-GEN-105 — 容错与降级（真实安装数据不一致） (property/determinism)
// IFACE: docs/05-interfaces/generator.ts#DeterminismContract
// TBD: TBD-GEN-105a; TBD-IF-GEN-105
// GOLDEN: GG-10
func TestGen_105(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-105", "TBD-GEN-105a", "TBD-IF-GEN-105", []string{"GG-10"}, []string{
		"same_input_twice_sha_equal",
		"gomaxprocs_consistency",
		"failure_degradation_matrix",
		"ordering_determinism",
	})
}
