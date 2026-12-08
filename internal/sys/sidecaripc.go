package sys

import (
	"os"
	"path/filepath"
)

// windowsSidecarIPC is the plugin shim's Windows default endpoint: the shim
// talks loopback TCP rather than a named pipe.
const windowsSidecarIPC = "tcp:127.0.0.1:25556"

// DefaultSidecarIPC returns the sidecar IPC endpoint for the host kind and the
// user-data home: unix:<home>/run/plugin.sock on darwin/linux and
// tcp:127.0.0.1:25556 on windows (the plugin shim's Windows default).
//
// An empty home (user-data root unknown) falls back to a per-user temporary path
// so the sidecar still has a single well-known endpoint:
// unix:<os.TempDir()>/ats-codriver-plugin.sock.
func DefaultSidecarIPC(kind Kind, home string) string {
	if kind == KindWindows {
		return windowsSidecarIPC
	}
	if home == "" {
		return "unix:" + filepath.Join(os.TempDir(), "ats-codriver-plugin.sock")
	}
	return "unix:" + filepath.Join(home, "run", "plugin.sock")
}
