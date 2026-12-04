package ci

import (
	"errors"
	"strings"
	"testing"
)

// TestMergeCoverProfilesBranches hits every malformed-line branch directly.
func TestMergeCoverProfilesBranches(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.MkdirAll("/repo/parts", 0o755)
	_ = fs.WriteFile("/repo/parts/skip.txt", []byte("x"), 0o644)
	_ = fs.WriteFile("/repo/parts/a.out", []byte("mode: set\n"+
		"\n"+
		"mode: atomic\n"+
		"nocounts\n"+
		"internal/a.go:1.1,2.2 1\n"+
		"internal/a.go:1.1,2.2 z 1\n"+
		"internal/a.go:1.1,2.2 1 z\n"+
		"internal/a.go:1.1,2.2 1 1\n"+
		"internal/a.go:1.1,2.2 1 9\n"+
		"internal/b.go:1.1,2.2 3 0\n"), 0o644)
	blocks := mergeCoverProfiles(NewCmd(d), "/repo/parts")
	if len(blocks) != 2 {
		t.Fatalf("blocks = %v", blocks)
	}
	if blocks["internal/a.go:1.1,2.2"][1] != 9 {
		t.Fatalf("max merge: %v", blocks)
	}
	// unreadable profile is skipped
	fs.failOp("read", "/repo/parts/bad.out", errors.New("read boom"))
	_ = fs.WriteFile("/repo/parts/bad.out", []byte("x"), 0o644)
	if got := mergeCoverProfiles(NewCmd(d), "/repo/parts"); len(got) != 2 {
		t.Fatalf("unreadable = %v", got)
	}
}

// TestUnregisteredIsNonZeroVariants covers every type arm.
func TestUnregisteredIsNonZeroVariants(t *testing.T) {
	if !unregisteredIsNonZero(nil) {
		t.Fatal("nil")
	}
	if unregisteredIsNonZero(int64(0)) || !unregisteredIsNonZero(int64(1)) {
		t.Fatal("int64")
	}
	if unregisteredIsNonZero(float64(0)) || !unregisteredIsNonZero(float64(2)) {
		t.Fatal("float64")
	}
	if unregisteredIsNonZero(0) || !unregisteredIsNonZero(3) {
		t.Fatal("int")
	}
	if !unregisteredIsNonZero("text") {
		t.Fatal("string")
	}
}

// TestCheckP5LedgerNumericUnregistered covers the numeric-zero path.
func TestCheckP5LedgerNumericUnregistered(t *testing.T) {
	d, fs, _ := testDeps(t)
	ledger := `{"unregistered":0,"entries":[` +
		`{"id":"g1","category":"GAP-CLOSED"},{"id":"g2","category":"GAP-CLOSED"},` +
		`{"id":"g3","category":"GAP-CLOSED"},{"id":"g4","category":"GAP-CLOSED"},` +
		`{"id":"g5","category":"GAP-CLOSED"},{"id":"g6","category":"GAP-CLOSED"},` +
		`{"id":"g7","category":"GAP-CLOSED"},` +
		`{"id":"f1","category":"FINAL-VERIFY","status":"pass"}]}`
	_ = fs.WriteFile("/repo/led.json", []byte(ledger), 0o644)
	if code, out, _ := runCmd(t, d, "check-p5-ledger", "--ledger", "/repo/led.json", "--json", "/repo/o.json"); code != ExitOK {
		t.Fatalf("numeric zero: %d %s", code, out)
	}
}

// TestAuditArchitectureDirEntrySkipped covers a directory ending in .go.
func TestAuditArchitectureDirEntrySkipped(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/a/plain.go", []byte("package a\n"), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitOK || !strings.Contains(out, "\"files\": 1") {
		t.Fatalf("audit: %d %s", code, out)
	}
}

// TestAuditViolationsUnder10 covers the no-truncation branch.
func TestAuditViolationsUnder10(t *testing.T) {
	d, fs, _ := testDeps(t)
	_ = fs.WriteFile("/repo/internal/libs/x.go", []byte("package libs\n\nimport \"ats-co-driver/internal/server\"\n"), 0o644)
	code, out, _ := runCmd(t, d, "audit-architecture", "--json", "/repo/arch.json")
	if code != ExitFail || !strings.Contains(out, "\"violations\": 1") {
		t.Fatalf("audit: %d %s", code, out)
	}
}
