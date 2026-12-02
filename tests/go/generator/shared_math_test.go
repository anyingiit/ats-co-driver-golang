// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-099..REQ-GEN-102 (4 REQ: REQ-GEN-099, REQ-GEN-100, REQ-GEN-101, REQ-GEN-102)
// IFACE: docs/05-interfaces/generator.ts#SharedMapLibrary, docs/05-interfaces/libs.ts, docs/05-interfaces/navigation.ts#Neighbor
// TBD: TBD-GEN-099a, TBD-IF-GEN-099, TBD-GEN-100a, TBD-IF-GEN-100, TBD-GEN-101a, TBD-IF-GEN-101, TBD-GEN-102a, TBD-IF-GEN-102 (owner=generator, phase=P3)
// GOLDEN: G-01/G-02/G-09 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-099 — toMapPosition（prefab 局部坐标 → 游戏坐标） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SharedMapLibrary
// TBD: TBD-GEN-099a; TBD-IF-GEN-099
// GOLDEN: G-01/G-02/G-09
func TestGen_099(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-099", "TBD-GEN-099a", "TBD-IF-GEN-099", []string{"G-01", "G-02", "G-09"}, []string{
		"vector_math_golden_reuse",
		"prefab_transform_contract",
		"ordering_determinism",
		"missing_dependency_marker",
	})
}

// REQ-GEN-100 — calculateLaneInfo / calculateNodeConnections (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SharedMapLibrary
// TBD: TBD-GEN-100a; TBD-IF-GEN-100
// GOLDEN: G-01/G-02/G-09
func TestGen_100(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-100", "TBD-GEN-100a", "TBD-IF-GEN-100", []string{"G-01", "G-02", "G-09"}, []string{
		"vector_math_golden_reuse",
		"prefab_transform_contract",
		"ordering_determinism",
		"missing_dependency_marker",
	})
}

// REQ-GEN-101 — toRoadStringsAndPolygons（prefab → 道路串/多边形） (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SharedMapLibrary
// TBD: TBD-GEN-101a; TBD-IF-GEN-101
// GOLDEN: G-01/G-02/G-09
func TestGen_101(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-101", "TBD-GEN-101a", "TBD-IF-GEN-101", []string{"G-01", "G-02", "G-09"}, []string{
		"vector_math_golden_reuse",
		"prefab_transform_contract",
		"ordering_determinism",
		"missing_dependency_marker",
	})
}

// REQ-GEN-102 — graph/roundabouts 输入读取契约 (unit+golden)
// IFACE: docs/05-interfaces/generator.ts#SharedMapLibrary
// TBD: TBD-GEN-102a; TBD-IF-GEN-102
// GOLDEN: G-01/G-02/G-09
func TestGen_102(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-102", "TBD-GEN-102a", "TBD-IF-GEN-102", []string{"G-01", "G-02", "G-09"}, []string{
		"vector_math_golden_reuse",
		"prefab_transform_contract",
		"ordering_determinism",
		"missing_dependency_marker",
	})
}
