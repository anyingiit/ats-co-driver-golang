// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-FACTORY-001, REQ-PLAT-FACTORY-002
// IFACE: docs/05-interfaces/platform.ts#PlatformFactory
// TBD: TBD-PLAT-FACTORY-001, TBD-PLAT-FACTORY-002
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-FACTORY-001
// IFACE: TBD-PLAT-FACTORY-001
// TBD: docs/05-interfaces/platform.ts#PlatformFactory
func TestGoTestPLAT_FACTORY_001(t *testing.T) {
	for _, tc := range []string{"create_defaults", "temp_dir_created", "platform_selection"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-FACTORY-001", tc) })
	}
}

// REQ: REQ-PLAT-FACTORY-002
// IFACE: TBD-PLAT-FACTORY-002
// TBD: docs/05-interfaces/platform.ts#PlatformFactory
func TestGoTestPLAT_FACTORY_002(t *testing.T) {
	for _, tc := range []string{"create_defaults", "temp_dir_created", "platform_selection"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-FACTORY-002", tc) })
	}
}
