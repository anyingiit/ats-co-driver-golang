//go:build windows

// Package platform_test - P4-WP5 Windows-native checks (compiled on Windows CI;
// excluded from the Darwin red/green map but still vet-checked with GOOS=windows).
package platform_test

import (
	"testing"
)

// REQ: REQ-PLAT-PROC-001
func TestGoTestPLAT_WindowsNative_ProcessProbe(t *testing.T) {
	platformCase(t, "REQ-PLAT-PROC-001", "windows_native_tasklist")
}

// REQ: REQ-PLAT-WIN-002
func TestGoTestPLAT_WindowsNative_PowerShellVoice(t *testing.T) {
	platformCase(t, "REQ-PLAT-WIN-002", "windows_native_powershell")
}

// REQ: REQ-PLAT-PLUG-004
func TestGoTestPLAT_WindowsNative_PluginFinalize(t *testing.T) {
	platformCase(t, "REQ-PLAT-PLUG-004", "windows_native_finalize")
}
