package launcher

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// LockInfo is the single-instance lock file content.
type LockInfo struct {
	PID     int
	Port    int
	Version string
	Started string
}

func (l LockInfo) json() []byte {
	b, _ := json.Marshal(map[string]any{"pid": l.PID, "port": l.Port, "version": l.Version, "started": l.Started})
	return b
}

// LockPath returns the single-instance lock path.
func LockPath(home string) string { return filepath.Join(home, "launcher.lock") }

// ReadLock reads the lock file.
func ReadLock(path string) (LockInfo, error) {
	var raw map[string]any
	b, err := os.ReadFile(path)
	if err != nil {
		return LockInfo{}, err
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return LockInfo{}, err
	}
	info := LockInfo{Version: str(raw, "version"), Started: str(raw, "started")}
	if f, ok := raw["pid"].(float64); ok {
		info.PID = int(f)
	}
	if f, ok := raw["port"].(float64); ok {
		info.Port = int(f)
	}
	return info, nil
}

func str(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

// findProcess is a test seam for the FindProcess error branch.
var findProcess = os.FindProcess

// IsPIDAlive reports whether pid is a live process.
func IsPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := findProcess(pid)
	if err != nil {
		return false
	}
	return p.Signal(syscall.Signal(0)) == nil
}

// AcquireLock writes the lock; if a live lock already exists it returns it.
func AcquireLock(home string, info LockInfo) (bool, LockInfo, error) {
	path := LockPath(home)
	if existing, err := ReadLock(path); err == nil && IsPIDAlive(existing.PID) {
		return false, existing, nil
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		return false, LockInfo{}, err
	}
	return true, LockInfo{}, os.WriteFile(path, info.json(), 0o644)
}

// ConnectProbe probes /api/connect for an already-running instance.
type ConnectProbe struct {
	Client *http.Client
	URL    string
}

// AlreadyRunning validates HTTP 2xx and the response shape urls[] + plugin.
func (p ConnectProbe) AlreadyRunning(ctx context.Context) (bool, error) {
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 1500 * time.Millisecond}
	}
	parsed := false
	_, _ = parsed, ctx
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.URL, nil)
	if err != nil {
		return false, err
	}
	res, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return false, nil
	}
	var payload struct {
		URLs   []string
		Plugin *bool
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return false, nil
	}
	if len(payload.URLs) == 0 || payload.Plugin == nil {
		return false, nil
	}
	return true, nil
}

// FormatLockDebug renders lock info for tests/logs.
func FormatLockDebug(i LockInfo) string {
	return "pid=" + strconv.Itoa(i.PID) + " port=" + strconv.Itoa(i.Port) + " version=" + i.Version
}
