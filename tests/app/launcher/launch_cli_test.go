// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-CLI-001, REQ-LAUNCH-CLI-002, REQ-LAUNCH-CLI-003, REQ-LAUNCH-CLI-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-001a, TBD-LAUNCH-CLI-002a, TBD-LAUNCH-CLI-003a, TBD-LAUNCH-CLI-004a
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-CLI-001
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-001a
func TestGoTestLAUNCH_CLI_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-CLI-001", "TBD-LAUNCH-CLI-001a", "docs/05-interfaces/launcher.ts#LauncherCLI", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"})
}

// REQ: REQ-LAUNCH-CLI-002
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-002a
func TestGoTestLAUNCH_CLI_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-CLI-002", "TBD-LAUNCH-CLI-002a", "docs/05-interfaces/launcher.ts#LauncherCLI", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"})
}

// REQ: REQ-LAUNCH-CLI-003
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-003a
func TestGoTestLAUNCH_CLI_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-CLI-003", "TBD-LAUNCH-CLI-003a", "docs/05-interfaces/launcher.ts#LauncherCLI", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"})
}

// REQ: REQ-LAUNCH-CLI-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-004a
func TestGoTestLAUNCH_CLI_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-CLI-004", "TBD-LAUNCH-CLI-004a", "docs/05-interfaces/launcher.ts#LauncherCLI", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"})
}
