// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-020..REQ-GEN-020 (1 REQ: REQ-GEN-020)
// IFACE: docs/05-interfaces/generator.ts#RoundaboutsCommandArgs, docs/05-interfaces/generator.ts#RoundaboutAnalyzer
// TBD: TBD-GEN-020a, TBD-IF-GEN-020 (owner=generator, phase=P3)
// GOLDEN: GG-04 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-020 — roundabouts 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#RoundaboutsCommandArgs
// TBD: TBD-GEN-020a; TBD-IF-GEN-020
// GOLDEN: GG-04
func TestGen_020(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-020", "TBD-GEN-020a", "TBD-IF-GEN-020", []string{"GG-04"}, []string{
		"builder_defaults_and_validation",
		"roundabouts_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
