// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-025..REQ-GEN-025 (1 REQ: REQ-GEN-025)
// IFACE: docs/05-interfaces/generator.ts#SearchCommandArgs, docs/05-interfaces/generator.ts#SearchGeoJsonConverter
// TBD: TBD-GEN-025a, TBD-IF-GEN-025 (owner=generator, phase=P3)
// GOLDEN: GG-08 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-025 — search 命令（搜索数据 GeoJSON） (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#SearchCommandArgs
// TBD: TBD-GEN-025a; TBD-IF-GEN-025
// GOLDEN: GG-08
func TestGen_025(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-025", "TBD-GEN-025a", "TBD-IF-GEN-025", []string{"GG-08"}, []string{
		"builder_defaults_and_validation",
		"search_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
