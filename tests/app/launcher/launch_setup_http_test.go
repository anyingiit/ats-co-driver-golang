// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-SETUP-001, REQ-LAUNCH-SETUP-002, REQ-LAUNCH-SETUP-003, REQ-LAUNCH-SETUP-004, REQ-LAUNCH-SETUP-005, REQ-LAUNCH-SETUP-006, REQ-LAUNCH-SETUP-007
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-001, TBD-LAUNCH-SETUP-002, TBD-LAUNCH-SETUP-003, TBD-LAUNCH-SETUP-004, TBD-LAUNCH-SETUP-005, TBD-LAUNCH-SETUP-006, TBD-LAUNCH-SETUP-007
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-SETUP-001
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-001
func TestGoTestLAUNCH_SETUP_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-001", "TBD-LAUNCH-SETUP-001", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"bind_loopback_only", "listen_error_propagates"})
}

// REQ: REQ-LAUNCH-SETUP-002
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-002
func TestGoTestLAUNCH_SETUP_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-002", "TBD-LAUNCH-SETUP-002", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"route_table", "status_headers", "fallthrough_html"})
}

// REQ: REQ-LAUNCH-SETUP-003
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-003
func TestGoTestLAUNCH_SETUP_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-003", "TBD-LAUNCH-SETUP-003", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"valid_dir_200", "invalid_dir_400", "empty_body_400", "quoted_dir_200", "invalid_json_400", "oversize_64kib_413", "internal_500", "error_after_usable"})
}

// REQ: REQ-LAUNCH-SETUP-004
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-004
func TestGoTestLAUNCH_SETUP_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-004", "TBD-LAUNCH-SETUP-004", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"retry_wakes_waiter", "retry_noop_200"})
}

// REQ: REQ-LAUNCH-SETUP-005
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-005
func TestGoTestLAUNCH_SETUP_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-005", "TBD-LAUNCH-SETUP-005", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"open_logs_called"})
}

// REQ: REQ-LAUNCH-SETUP-006
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-006
func TestGoTestLAUNCH_SETUP_006(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-006", "TBD-LAUNCH-SETUP-006", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"missing_url_fallback", "exact_path_match"})
}

// REQ: REQ-LAUNCH-SETUP-007
// IFACE: docs/05-interfaces/launcher.ts#SetupHandlers
// TBD: TBD-LAUNCH-SETUP-007
func TestGoTestLAUNCH_SETUP_007(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-SETUP-007", "TBD-LAUNCH-SETUP-007", "docs/05-interfaces/launcher.ts#SetupHandlers", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"no_auth_local_only"})
}
