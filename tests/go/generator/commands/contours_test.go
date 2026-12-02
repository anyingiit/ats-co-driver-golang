// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-023..REQ-GEN-023 (1 REQ: REQ-GEN-023)
// IFACE: docs/05-interfaces/generator.ts#ContoursCommandArgs, docs/05-interfaces/generator.ts#ContoursConverter
// TBD: TBD-GEN-023a, TBD-IF-GEN-023 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-023 — contours 命令（等高线） (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#ContoursCommandArgs
// TBD: TBD-GEN-023a; TBD-IF-GEN-023
// GOLDEN: GG-08
func TestGen_023(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-023", "TBD-GEN-023a", "TBD-IF-GEN-023", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"contour_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
