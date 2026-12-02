// Package launcher_test - P4-WP5 launcher Go test skeleton (clean-room, P4-WP5 implemented).
// REQ: REQ-LAUNCH-SETUP-001, REQ-LAUNCH-SETUP-002, REQ-LAUNCH-SETUP-003, REQ-LAUNCH-SETUP-004, REQ-LAUNCH-SETUP-005, REQ-LAUNCH-SETUP-006, REQ-LAUNCH-SETUP-007
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-001, TBD-LAUNCH-SETUP-002, TBD-LAUNCH-SETUP-003, TBD-LAUNCH-SETUP-004, TBD-LAUNCH-SETUP-005, TBD-LAUNCH-SETUP-006, TBD-LAUNCH-SETUP-007
package launcher_test

import (
	"testing"
)

// REQ: REQ-LAUNCH-SETUP-001
// IFACE: TBD-LAUNCH-SETUP-001
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_001(t *testing.T) {
	for _, tc := range []string{"bind_loopback_only", "listen_error_propagates"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-001", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-002
// IFACE: TBD-LAUNCH-SETUP-002
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_002(t *testing.T) {
	for _, tc := range []string{"route_table", "status_headers", "fallthrough_html"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-002", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-003
// IFACE: TBD-LAUNCH-SETUP-003
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_003(t *testing.T) {
	for _, tc := range []string{"valid_dir_200", "invalid_dir_400", "empty_body_400", "quoted_dir_200", "invalid_json_400", "oversize_64kib_413", "internal_500", "error_after_usable"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-003", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-004
// IFACE: TBD-LAUNCH-SETUP-004
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_004(t *testing.T) {
	for _, tc := range []string{"retry_wakes_waiter", "retry_noop_200"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-004", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-005
// IFACE: TBD-LAUNCH-SETUP-005
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_005(t *testing.T) {
	for _, tc := range []string{"open_logs_called"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-005", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-006
// IFACE: TBD-LAUNCH-SETUP-006
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_006(t *testing.T) {
	for _, tc := range []string{"missing_url_fallback", "exact_path_match"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-006", tc) })
	}
}

// REQ: REQ-LAUNCH-SETUP-007
// IFACE: TBD-LAUNCH-SETUP-007
// TBD: docs/05-interfaces/launcher.ts#SetupHandlers
func TestGoTestLAUNCH_SETUP_007(t *testing.T) {
	for _, tc := range []string{"no_auth_local_only"} {
		t.Run(tc, func(t *testing.T) { launcherCase(t, "REQ-LAUNCH-SETUP-007", tc) })
	}
}
