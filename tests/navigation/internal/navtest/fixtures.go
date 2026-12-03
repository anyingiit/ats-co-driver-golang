package navtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Root returns the clean-room repository root (walks up until go.mod).
func Root() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found")
		}
		dir = parent
	}
}

// Golden resolves a path under assets/golden (or the repo root for docs/evidence).
func Golden(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(Root(), "assets/golden", rel)
}

// RepoPath resolves any repository-relative path.
func RepoPath(rel string) string { return filepath.Join(Root(), rel) }

// LoadJSON decodes a JSON file into v.
func LoadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Approx reports |a-b| <= tol.
func Approx(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

// Fatalf marks a missing fixture dependency (fails the test with a clear marker).
func Fatalf(t *testing.T, format string, args ...any) {
	t.Helper()
	t.Fatalf(format, args...)
}

// ReadFile reads a fixture file.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }
