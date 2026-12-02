// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-026..REQ-GEN-026 (1 REQ: REQ-GEN-026)
// IFACE: docs/05-interfaces/generator.ts#DataSubsetCommandArgs, docs/05-interfaces/generator.ts#DataSubsetWriter
// TBD: TBD-GEN-026a, TBD-IF-GEN-026 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-026 — data-subset 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#DataSubsetCommandArgs
// TBD: TBD-GEN-026a; TBD-IF-GEN-026
// GOLDEN: GG-08
func TestGen_026(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-026", "TBD-GEN-026a", "TBD-IF-GEN-026", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"subset_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
