// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-FACTORY-001, REQ-PLAT-FACTORY-002
// IFACE: docs/05-interfaces/platform.ts#PlatformFactory
// TBD: TBD-PLAT-FACTORY-001, TBD-PLAT-FACTORY-002
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-FACTORY-001
// IFACE: docs/05-interfaces/platform.ts#PlatformFactory
// TBD: TBD-PLAT-FACTORY-001
func TestGoTestPLAT_FACTORY_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-FACTORY-001", "TBD-PLAT-FACTORY-001", "docs/05-interfaces/platform.ts#PlatformFactory", []string{"APP-01"}, []string{"create_defaults", "temp_dir_created", "platform_selection"})
}

// REQ: REQ-PLAT-FACTORY-002
// IFACE: docs/05-interfaces/platform.ts#PlatformFactory
// TBD: TBD-PLAT-FACTORY-002
func TestGoTestPLAT_FACTORY_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-FACTORY-002", "TBD-PLAT-FACTORY-002", "docs/05-interfaces/platform.ts#PlatformFactory", []string{"APP-01"}, []string{"create_defaults", "temp_dir_created", "platform_selection"})
}
