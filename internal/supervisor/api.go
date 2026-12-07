package supervisor

import (
	"fmt"
	"runtime"
	"time"

	"ats-co-driver/internal/sys"
)

// Health note shown on the control page when a sidecar restart lost state.
const noteSidecarStateLost = "plugin state was lost when the sidecar restarted: reload the game or save for job/route data"

// goosForBinary is a test seam over the host GOOS used for executable names.
var goosForBinary = func() string { return runtime.GOOS }

// defaultSidecarIPC is the platform IPC endpoint of the sidecar.
var defaultSidecarIPC = func(home string) string {
	return sys.DefaultSidecarIPC(sys.HostKind(), home)
}

// PickPortFunc chooses the dashboard port: it returns preferred unchanged when
// it is free, resolves to a free port when it is not, and treats 0 as "pick an
// ephemeral port".
type PickPortFunc func(preferred int) (int, error)

// Chain returns the startup order (shutdown runs in reverse).
func Chain() []string { return append([]string(nil), childOrder...) }

// Validate rejects a configuration that cannot form a chain.
func (c Config) Validate() error {
	if c.Home == "" {
		return fmt.Errorf("supervisor: --home is required")
	}
	ports := []struct {
		name string
		port int
	}{
		{"server", c.ServerPort},
		{"control", c.ControlPort},
		{"sidecar", c.SidecarPort},
	}
	for _, p := range ports {
		if p.port < 0 || p.port > 65535 {
			return fmt.Errorf("supervisor: invalid %s port %d", p.name, p.port)
		}
	}
	return nil
}

// VersionString returns the reported product version.
func (c Config) VersionString() string {
	if c.Version == "" {
		return "dev"
	}
	return c.Version
}

// mergeEnv returns base with the given keys replaced.
func mergeEnv(base []string, pairs map[string]string) []string {
	out := make([]string, 0, len(base)+len(pairs))
	for _, entry := range base {
		key := entry
		if i := indexByte(entry, '='); i >= 0 {
			key = entry[:i]
		}
		if _, ok := pairs[key]; ok {
			continue
		}
		out = append(out, entry)
	}
	for k, v := range pairs {
		out = append(out, k+"="+v)
	}
	return out
}

// indexByte returns the index of b in s, or -1.
func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// ShutdownBudget is the total time a graceful shutdown may take.
func (c Config) ShutdownBudget() time.Duration {
	return shutdownTimeout(c.withDefaults().ShutdownGrace)
}
