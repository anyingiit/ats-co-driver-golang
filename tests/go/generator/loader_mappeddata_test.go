// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-008..REQ-GEN-013 (6 REQ: REQ-GEN-008, REQ-GEN-009, REQ-GEN-010, REQ-GEN-011, REQ-GEN-012, REQ-GEN-013)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader, docs/05-interfaces/generator.ts#MappedData, docs/05-interfaces/map-data.ts
// TBD: TBD-GEN-008a, TBD-IF-GEN-008, TBD-GEN-009a, TBD-IF-GEN-009, TBD-GEN-010a, TBD-IF-GEN-010, TBD-GEN-011a, TBD-IF-GEN-011, TBD-GEN-012a, TBD-IF-GEN-012, TBD-GEN-013a, TBD-IF-GEN-013 (owner=generator, phase=P3)
// GOLDEN: GG-06 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-008 — 输入目录与文件命名 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-008a; TBD-IF-GEN-008
// GOLDEN: GG-06
func TestGen_008(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-008", "TBD-GEN-008a", "TBD-IF-GEN-008", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}

// REQ-GEN-009 — JSON 值格式与 bigint 转换 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-009a; TBD-IF-GEN-009
// GOLDEN: GG-06
func TestGen_009(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-009", "TBD-GEN-009a", "TBD-IF-GEN-009", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}

// REQ-GEN-010 — focus 过滤：解析与逐 key 半径 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-010a; TBD-IF-GEN-010
// GOLDEN: GG-06
func TestGen_010(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-010", "TBD-GEN-010a", "TBD-IF-GEN-010", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}

// REQ-GEN-011 — focus 派生过滤与引用裁剪 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-011a; TBD-IF-GEN-011
// GOLDEN: GG-06
func TestGen_011(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-011", "TBD-GEN-011a", "TBD-IF-GEN-011", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}

// REQ-GEN-012 — dataOverrides（forceSecret） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-012a; TBD-IF-GEN-012
// GOLDEN: GG-06
func TestGen_012(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-012", "TBD-GEN-012a", "TBD-IF-GEN-012", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}

// REQ-GEN-013 — MappedData 形状与消费者契约 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#MappedDataLoader
// TBD: TBD-GEN-013a; TBD-IF-GEN-013
// GOLDEN: GG-06
func TestGen_013(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-013", "TBD-GEN-013a", "TBD-IF-GEN-013", []string{"GG-06"}, []string{
		"directory_and_filename_contract",
		"json_value_bigint_hex",
		"focus_radius_filter",
		"derived_filter_reference_pruning",
		"force_secret_override",
		"mappeddata_shape_consumers",
	})
}
