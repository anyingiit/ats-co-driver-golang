// Package platform_test - P3-WP6a platform Go test skeleton (clean-room, RED-first).
// REQ: REQ-PLAT-DIR-001, REQ-PLAT-DIR-002, REQ-PLAT-DIR-003, REQ-PLAT-DIR-004
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-001, TBD-PLAT-DIR-002, TBD-PLAT-DIR-003, TBD-PLAT-DIR-004
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-DIR-001
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-001
func TestGoTestPLAT_DIR_001(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-DIR-001", "TBD-PLAT-DIR-001", "docs/05-interfaces/platform.ts#PlatformPaths", []string{"APP-01"}, []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"})
}

// REQ: REQ-PLAT-DIR-002
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-002
func TestGoTestPLAT_DIR_002(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-DIR-002", "TBD-PLAT-DIR-002", "docs/05-interfaces/platform.ts#PlatformPaths", []string{"APP-01"}, []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"})
}

// REQ: REQ-PLAT-DIR-003
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-003
func TestGoTestPLAT_DIR_003(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-DIR-003", "TBD-PLAT-DIR-003", "docs/05-interfaces/platform.ts#PlatformPaths", []string{"APP-01"}, []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"})
}

// REQ: REQ-PLAT-DIR-004
// IFACE: docs/05-interfaces/platform.ts#PlatformPaths
// TBD: TBD-PLAT-DIR-004
func TestGoTestPLAT_DIR_004(t *testing.T) {
	apptest.RunAppSkeleton(t, "REQ-PLAT-DIR-004", "TBD-PLAT-DIR-004", "docs/05-interfaces/platform.ts#PlatformPaths", []string{"APP-01"}, []string{"home_env_override", "darwin_default", "windows_localappdata", "documents_registry_expand", "documents_fallback"})
}
