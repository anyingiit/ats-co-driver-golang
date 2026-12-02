// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-024..REQ-GEN-024 (1 REQ: REQ-GEN-024)
// IFACE: docs/05-interfaces/generator.ts#AchievementsCommandArgs, docs/05-interfaces/generator.ts#AchievementsConverter
// TBD: TBD-GEN-024a, TBD-IF-GEN-024 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-024 — achievements 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#AchievementsCommandArgs
// TBD: TBD-GEN-024a; TBD-IF-GEN-024
// GOLDEN: GG-08
func TestGen_024(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-024", "TBD-GEN-024a", "TBD-IF-GEN-024", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"achievement_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
