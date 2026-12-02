// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-021..REQ-GEN-021 (1 REQ: REQ-GEN-021)
// IFACE: docs/05-interfaces/generator.ts#ExtraLabelsCommandArgs, docs/05-interfaces/generator.ts#ExtraLabelsEngine
// TBD: TBD-GEN-021a, TBD-IF-GEN-021 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-021 — extra-labels 命令（地图标签） (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#ExtraLabelsCommandArgs
// TBD: TBD-GEN-021a; TBD-IF-GEN-021
// GOLDEN: GG-08
func TestGen_021(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-021", "TBD-GEN-021a", "TBD-IF-GEN-021", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"label_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
