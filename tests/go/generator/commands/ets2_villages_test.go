// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-027..REQ-GEN-027 (1 REQ: REQ-GEN-027)
// IFACE: docs/05-interfaces/generator.ts#Ets2VillagesCommandArgs, docs/05-interfaces/generator.ts#Ets2VillagesConverter
// TBD: TBD-GEN-027a, TBD-IF-GEN-027 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-027 — ets2-villages 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#Ets2VillagesCommandArgs
// TBD: TBD-GEN-027a; TBD-IF-GEN-027
// GOLDEN: GG-08
func TestGen_027(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-027", "TBD-GEN-027a", "TBD-IF-GEN-027", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"village_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
