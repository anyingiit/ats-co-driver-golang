// Package platform_test - P4-WP5 platform Go test skeleton (clean-room, P4-W5 implemented).
// REQ: REQ-PLAT-DIR-001, REQ-PLAT-DIR-002, REQ-PLAT-DIR-003, REQ-PLAT-DIR-004
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-001, TBD-PLAT-DIR-002, TBD-PLAT-DIR-003, TBD-PLAT-DIR-004
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-DIR-001
// IFACE: TBD-PLAT-DIR-001
// TBD: docs/05-interfaces/platform.ts#PlatformPaths
func TestGoTestPLAT_DIR_001(t *testing.T) {
	for _, tc := range []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-DIR-001", tc) })
	}
}

// REQ: REQ-PLAT-DIR-002
// IFACE: TBD-PLAT-DIR-002
// TBD: docs/05-interfaces/platform.ts#PlatformPaths
func TestGoTestPLAT_DIR_002(t *testing.T) {
	for _, tc := range []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-DIR-002", tc) })
	}
}

// REQ: REQ-PLAT-DIR-003
// IFACE: TBD-PLAT-DIR-003
// TBD: docs/05-interfaces/platform.ts#PlatformPaths
func TestGoTestPLAT_DIR_003(t *testing.T) {
	for _, tc := range []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-DIR-003", tc) })
	}
}

// REQ: REQ-PLAT-DIR-004
// IFACE: TBD-PLAT-DIR-004
// TBD: docs/05-interfaces/platform.ts#PlatformPaths
func TestGoTestPLAT_DIR_004(t *testing.T) {
	for _, tc := range []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"} {
		t.Run(tc, func(t *testing.T) { platformCase(t, "REQ-PLAT-DIR-004", tc) })
	}
}
