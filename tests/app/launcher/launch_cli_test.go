// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-CLI-001, REQ-LAUNCH-CLI-002, REQ-LAUNCH-CLI-003, REQ-LAUNCH-CLI-004
// IFACE: docs/05-interfaces/launcher.ts#LauncherCLI
// TBD: TBD-LAUNCH-CLI-001a, TBD-LAUNCH-CLI-002a, TBD-LAUNCH-CLI-003a, TBD-LAUNCH-CLI-004a
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-CLI-001
// IFACE: TBD-LAUNCH-CLI-001a
// TBD: docs/05-interfaces/launcher.ts#LauncherCLI
func TestGoTestLAUNCH_CLI_001(t *testing.T) {
	for _, tc := range []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-CLI-001", tc) })
	}
}

// REQ: REQ-LAUNCH-CLI-002
// IFACE: TBD-LAUNCH-CLI-002a
// TBD: docs/05-interfaces/launcher.ts#LauncherCLI
func TestGoTestLAUNCH_CLI_002(t *testing.T) {
	for _, tc := range []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-CLI-002", tc) })
	}
}

// REQ: REQ-LAUNCH-CLI-003
// IFACE: TBD-LAUNCH-CLI-003a
// TBD: docs/05-interfaces/launcher.ts#LauncherCLI
func TestGoTestLAUNCH_CLI_003(t *testing.T) {
	for _, tc := range []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-CLI-003", tc) })
	}
}

// REQ: REQ-LAUNCH-CLI-004
// IFACE: TBD-LAUNCH-CLI-004a
// TBD: docs/05-interfaces/launcher.ts#LauncherCLI
func TestGoTestLAUNCH_CLI_004(t *testing.T) {
	for _, tc := range []string{"no_args_launcher", "help_version_exit0", "unknown_subcommand_exit1", "output_streams"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-CLI-004", tc) })
	}
}
