// Package gen_test — P3 generator domain test skeletons (clean-room, RED-first).
// REQ: REQ-GEN-001..REQ-GEN-007 (7 REQ: REQ-GEN-001, REQ-GEN-002, REQ-GEN-003, REQ-GEN-004, REQ-GEN-005, REQ-GEN-006, REQ-GEN-007)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli, docs/05-interfaces/generator.ts#Command, docs/05-interfaces/generator.ts#CliContext
// TBD: TBD-GEN-001a, TBD-IF-GEN-001, TBD-GEN-002a, TBD-IF-GEN-002, TBD-GEN-003a, TBD-IF-GEN-003, TBD-GEN-004a, TBD-IF-GEN-004, TBD-GEN-005a, TBD-IF-GEN-005, TBD-GEN-006a, TBD-IF-GEN-006, TBD-GEN-007a, TBD-IF-GEN-007 (owner=generator, phase=P3)
// GOLDEN: GG-07 (status=pending-golden; see tests/testutil/generator.go GenGoldenRefs)
package gen_test

import (
	"testing"

	"ats-co-driver/tests/testutil"
)

// REQ-GEN-001 — CLI 入口与命令注册 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-001a; TBD-IF-GEN-001
// GOLDEN: GG-07
func TestGen_001(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-001", "TBD-GEN-001a", "TBD-IF-GEN-001", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-002 — 子命令通用参数约定 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-002a; TBD-IF-GEN-002
// GOLDEN: GG-07
func TestGen_002(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-002", "TBD-GEN-002a", "TBD-IF-GEN-002", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-003 — focus 选项解析（map/data-subset/prefab-curves） (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-003a; TBD-IF-GEN-003
// GOLDEN: GG-07
func TestGen_003(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-003", "TBD-GEN-003a", "TBD-IF-GEN-003", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-004 — map 选项解析与单值校验 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-004a; TBD-IF-GEN-004
// GOLDEN: GG-07
func TestGen_004(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-004", "TBD-GEN-004a", "TBD-IF-GEN-004", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-005 — dryRun 语义矩阵 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-005a; TBD-IF-GEN-005
// GOLDEN: GG-07
func TestGen_005(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-005", "TBD-GEN-005a", "TBD-IF-GEN-005", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-006 — 退出码与错误传播 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-006a; TBD-IF-GEN-006
// GOLDEN: GG-07
func TestGen_006(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-006", "TBD-GEN-006a", "TBD-IF-GEN-006", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// REQ-GEN-007 — 日志与进度输出 (integration/subprocess)
// IFACE: docs/05-interfaces/generator.ts#GeneratorCli
// TBD: TBD-GEN-007a; TBD-IF-GEN-007
// GOLDEN: GG-07
func TestGen_007(t *testing.T) {
	t.Helper()
	testutil.RunGenSkeleton(t, "REQ-GEN-007", "TBD-GEN-007a", "TBD-IF-GEN-007", []string{"GG-07"}, []string{
		"registrations_and_aliases",
		"required_args_defaults",
		"invalid_choice_conflict",
		"single_command_dispatch",
		"exit_code_help",
		"dryrun_and_logging",
	})
}

// Auxiliary (not a REQ): validate GG-01..GG-10 golden registry and sealed reuse paths.
// GOLDEN: GG-01..GG-10
func TestGenGoldenRegistryDeclared(t *testing.T) {
	t.Helper()
	testutil.RequireGenGoldenRegistry(t)
	testutil.RequireGenImpl(t, "GOLDEN-REGISTRY (TBD-IF-GEN-GOLDEN)")
}
