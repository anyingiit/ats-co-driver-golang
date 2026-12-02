// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-019..REQ-GEN-019 (1 REQ: REQ-GEN-019)
// IFACE: docs/05-interfaces/generator.ts#SpritesheetCommandArgs, docs/05-interfaces/generator.ts#SpriteSheetPacker
// TBD: TBD-GEN-019a, TBD-IF-GEN-019 (owner=generator, phase=P3)
// GOLDEN: GG-03 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-019 — spritesheet 命令 (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#SpritesheetCommandArgs
// TBD: TBD-GEN-019a; TBD-IF-GEN-019
// GOLDEN: GG-03
func TestGen_019(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-019", "TBD-GEN-019a", "TBD-IF-GEN-019", []string{"GG-03"}, []string{
		"builder_defaults_and_validation",
		"sprite_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
