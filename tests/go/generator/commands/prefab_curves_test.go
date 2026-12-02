// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-028..REQ-GEN-028 (1 REQ: REQ-GEN-028)
// IFACE: docs/05-interfaces/generator.ts#PrefabCurvesCommandArgs, docs/05-interfaces/generator.ts#PrefabCurvesConverter
// TBD: TBD-GEN-028a, TBD-IF-GEN-028 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-028 — prefab-curves 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#PrefabCurvesCommandArgs
// TBD: TBD-GEN-028a; TBD-IF-GEN-028
// GOLDEN: GG-08
func TestGen_028(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-028", "TBD-GEN-028a", "TBD-IF-GEN-028", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"curve_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
