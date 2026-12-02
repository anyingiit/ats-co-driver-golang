// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-018..REQ-GEN-018 (1 REQ: REQ-GEN-018)
// IFACE: docs/05-interfaces/generator.ts#GraphCommandArgs, docs/05-interfaces/generator.ts#GraphBuilder, docs/05-interfaces/generator.ts#GraphCheckService
// TBD: TBD-GEN-018a, TBD-IF-GEN-018 (owner=generator, phase=P3)
// GOLDEN: GG-01 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-018 — graph 命令与 demo/debug 输出 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#GraphCommandArgs
// TBD: TBD-GEN-018a; TBD-IF-GEN-018
// GOLDEN: GG-01
func TestGen_018(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-018", "TBD-GEN-018a", "TBD-IF-GEN-018", []string{"GG-01"}, []string{
		"builder_defaults_and_validation",
		"graph_and_debug_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
