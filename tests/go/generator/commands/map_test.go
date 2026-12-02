// Package gen_commands_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-017..REQ-GEN-017 (1 REQ: REQ-GEN-017)
// IFACE: docs/05-interfaces/generator.ts#MapCommandArgs, docs/05-interfaces/generator.ts#MapGeoJsonConverter
// TBD: TBD-GEN-017a, TBD-IF-GEN-017 (owner=generator, phase=P3)
// GOLDEN: GG-02 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_commands_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-017 — map 命令（地图 GeoJSON/瓦片） (integration+golden)
// IFACE: docs/05-interfaces/generator.ts#MapCommandArgs
// TBD: TBD-GEN-017a; TBD-IF-GEN-017
// GOLDEN: GG-02
func TestGen_017(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-017", "TBD-GEN-017a", "TBD-IF-GEN-017", []string{"GG-02"}, []string{
		"builder_defaults_and_validation",
		"geojson_outputs",
		"dryrun_semantics",
		"output_file_layout",
		"error_exit_path",
	})
}
