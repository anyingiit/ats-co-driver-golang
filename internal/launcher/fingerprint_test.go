package launcher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestFingerprintLegacyMtimeMs locks the P1 algorithm: sorted matching files,
// "<name>|<size>|<mtimeMs>\n" where mtimeMs is the JS float (ms + fraction),
// sha256 prefix 16. The expected value was produced by the legacy
// launcher.ts gameFingerprint() on this exact fixture (Node v23 fs.statSync).
func TestFingerprintLegacyMtimeMs(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"base_map.scs": "abc", "def.scs": "de", "dlc_texas.scs": "f", "ignore.txt": "x"}
	mod := time.Unix(1700000000, 123456789)
	for name, data := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Fingerprint(dir)
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	// Node: base_map.scs|3|1700000000123.4568 etc. -> sha256 -> 449c4e184c0597bd.
	if got != "449c4e184c0597bd" {
		t.Fatalf("fingerprint = %q, want legacy vector 449c4e184c0597bd", got)
	}
	// Regression guard: the old UnixNano input must not be restored.
	h := sha256.New()
	for _, name := range []string{"base_map.scs", "def.scs", "dlc_texas.scs"} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s|%d|%d\n", name, st.Size(), st.ModTime().UnixNano())
	}
	if old := hex.EncodeToString(h.Sum(nil))[:16]; old == got {
		t.Fatalf("fingerprint still uses UnixNano (%s)", old)
	}
}

// TestFingerprintRealGameVector pins the P5 reference install vector recorded in
// docs/refactor/evidence/p5/platform-launcher/env.json (gameFingerprintExpected).
// Skipped unless CODRIVER_ATS_DIR points at that install.
func TestFingerprintRealGameVector(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	got, err := Fingerprint(dir)
	if err != nil {
		t.Fatalf("Fingerprint(%s): %v", dir, err)
	}
	if got != "27ca33457c2ac10c" {
		t.Fatalf("fingerprint = %s, want P5 legacy reference 27ca33457c2ac10c", got)
	}
}
