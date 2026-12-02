// Package launcher_test - P3-WP6b launcher Go test skeleton (clean-room, RED-first).
// REQ: REQ-LAUNCH-PAGE-001, REQ-LAUNCH-PAGE-002, REQ-LAUNCH-PAGE-003, REQ-LAUNCH-PAGE-004, REQ-LAUNCH-PAGE-005
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-001, TBD-LAUNCH-PAGE-002, TBD-LAUNCH-PAGE-003, TBD-LAUNCH-PAGE-004, TBD-LAUNCH-PAGE-005
package launcher_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-LAUNCH-PAGE-001
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-001
func TestGoTestLAUNCH_PAGE_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-PAGE-001", "TBD-LAUNCH-PAGE-001", "docs/05-interfaces/launcher.ts#SetupPageProtocol", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"poll_800ms", "render_states", "buttons_requests", "handoff_connect", "report_link_fallback"})
}

// REQ: REQ-LAUNCH-PAGE-002
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-002
func TestGoTestLAUNCH_PAGE_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-PAGE-002", "TBD-LAUNCH-PAGE-002", "docs/05-interfaces/launcher.ts#SetupPageProtocol", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"poll_800ms", "render_states", "buttons_requests", "handoff_connect", "report_link_fallback"})
}

// REQ: REQ-LAUNCH-PAGE-003
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-003
func TestGoTestLAUNCH_PAGE_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-PAGE-003", "TBD-LAUNCH-PAGE-003", "docs/05-interfaces/launcher.ts#SetupPageProtocol", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"poll_800ms", "render_states", "buttons_requests", "handoff_connect", "report_link_fallback"})
}

// REQ: REQ-LAUNCH-PAGE-004
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-004
func TestGoTestLAUNCH_PAGE_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-PAGE-004", "TBD-LAUNCH-PAGE-004", "docs/05-interfaces/launcher.ts#SetupPageProtocol", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"poll_800ms", "render_states", "buttons_requests", "handoff_connect", "report_link_fallback"})
}

// REQ: REQ-LAUNCH-PAGE-005
// IFACE: docs/05-interfaces/launcher.ts#SetupPageProtocol
// TBD: TBD-LAUNCH-PAGE-005
func TestGoTestLAUNCH_PAGE_005(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-LAUNCH-PAGE-005", "TBD-LAUNCH-PAGE-005", "docs/05-interfaces/launcher.ts#SetupPageProtocol", []string{"APP-06", "APP-07", "APP-08", "APP-09", "APP-10"}, []string{"poll_800ms", "render_states", "buttons_requests", "handoff_connect", "report_link_fallback"})
}
