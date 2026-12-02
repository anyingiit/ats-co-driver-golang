//go:build windows

// Package platform_test - P3-WP6a Windows-native test skeleton (clean-room).
// These tests run only on a Windows runner (P6 CI); they are intentionally
// excluded from the P3 red-baseline test-id map so Darwin/Linux runs stay
// deterministic. They still compile-check under GOOS=windows vet.
package platform_test

import (
	"testing"

	"ats-co-driver/tests/testutil/apptest"
)

// REQ: REQ-PLAT-PROC-001
// IFACE: docs/05-interfaces/platform.ts#GameProcessProbe
// TBD: TBD-PLAT-PROC-001
func TestGoTestPLAT_WindowsNative_ProcessProbe(t *testing.T) {
	apptest.RequireAppImpl(t, "REQ-PLAT-PROC-001#windows_native tasklist (TBD-PLAT-PROC-001)")
}

// REQ: REQ-PLAT-WIN-002
// IFACE: docs/05-interfaces/platform.ts#WindowsVoiceProtocol
// TBD: TBD-PLAT-WIN-002
func TestGoTestPLAT_WindowsNative_PowerShellVoice(t *testing.T) {
	apptest.RequireAppImpl(t, "REQ-PLAT-WIN-002#windows_native powershell (TBD-PLAT-WIN-002)")
}

// REQ: REQ-PLAT-PLUG-004
// IFACE: docs/05-interfaces/platform.ts#PluginInstaller
// TBD: TBD-PLAT-PLUG-004
func TestGoTestPLAT_WindowsNative_PluginFinalize(t *testing.T) {
	apptest.RequireAppImpl(t, "REQ-PLAT-PLUG-004#windows_native no-quarantine (TBD-PLAT-PLUG-004)")
}
