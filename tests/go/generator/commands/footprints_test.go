// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-022..REQ-GEN-022 (1 REQ: REQ-GEN-022)
// IFACE: docs/05-interfaces/generator.ts#FootprintsCommandArgs, docs/05-interfaces/generator.ts#FootprintsConverter
// TBD: TBD-GEN-022a, TBD-IF-GEN-022 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-022 — footprints 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#FootprintsCommandArgs
// TBD: TBD-GEN-022a; TBD-IF-GEN-022
// GOLDEN: GG-08
func TestGen_022(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-022", "TBD-GEN-022a", "TBD-IF-GEN-022", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"footprint_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
