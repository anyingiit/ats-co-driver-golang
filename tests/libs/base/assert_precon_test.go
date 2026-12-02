package base

import (
	. "ats-co-driver/internal/libs/base"
	"strings"
	"testing"
)

// REQ: REQ-LIB-030
// IFACE: docs/05-interfaces/libs.ts#assert
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Assert_Assert(t *testing.T) {
	Assert(true)
	Assert(true, "must not panic")
	mustPanicContains(t, "assertion failed: undefined", func() { Assert(false) })
	mustPanicContains(t, "assertion failed: boom", func() { Assert(false, "boom") })
	mustPanicContains(t, "assertion failed: ", func() { Assert(false, "") })
}

// REQ: REQ-LIB-029
// IFACE: docs/05-interfaces/libs.ts#assertExists
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Assert_AssertExists(t *testing.T) {
	v := 7
	if got := AssertExists(&v); got != 7 {
		t.Fatalf("assertExists non-nil: got %d", got)
	}
	mustPanicContains(t, "", func() { AssertExists[int](nil) })
	mustPanicContains(t, "node must exist", func() { AssertExists[int](nil, "node must exist") })
}

// REQ: REQ-LIB-031, REQ-LIB-032
// IFACE: docs/05-interfaces/libs.ts#Preconditions
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Precon_CheckArgumentCheckState(t *testing.T) {
	CheckArgument(true)
	CheckState(true)
	mustPanicContains(t, "", func() { CheckArgument(false) })
	mustPanicContains(t, "bad argument", func() { CheckArgument(false, "bad argument") })
	mustPanicContains(t, "bad state", func() { CheckState(false, "bad state") })
}

// REQ: REQ-LIB-033
// IFACE: docs/05-interfaces/libs.ts#Preconditions
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Precon_CheckExists(t *testing.T) {
	v := 3
	if got := CheckExists(&v); got != 3 {
		t.Fatalf("checkExists: got %d", got)
	}
	mustPanicContains(t, "missing", func() { CheckExists[int](nil, "missing") })
}

// REQ: REQ-LIB-034
// IFACE: docs/05-interfaces/libs.ts#ERROR_MESSAGES
// TBD: TBD-LIB-012
func TestGoTestLibs_Base_Errors_MessageGold(t *testing.T) {
	if got := AssertFailedMessage("", false); got != "assertion failed: undefined" {
		t.Fatalf("assert no msg: %q", got)
	}
	if got := AssertFailedMessage("x", true); got != "assertion failed: x" {
		t.Fatalf("assert msg: %q", got)
	}
	if got := PreconditionFailedMessage("nope"); got != "nope" {
		t.Fatalf("precondition msg: %q", got)
	}
	if got := ERROR_MESSAGES.AssertFailed("", false); got != "assertion failed: undefined" {
		t.Fatalf("ERROR_MESSAGES.assertFailed: %q", got)
	}
	if got := ERROR_MESSAGES.PreconditionFailed("", false); got != "" {
		t.Fatalf("precondition no msg: %q", got)
	}
	if got := ERROR_MESSAGES.Unreachable("x"); !strings.Contains(got, "\"x\"") {
		t.Fatalf("unreachable string must be JSON-quoted: %q", got)
	}
	if got := ERROR_MESSAGES.Unreachable(42); got != "unreachable value 42" {
		t.Fatalf("unreachable number: %q", got)
	}
	if got := ERROR_MESSAGES.MissingZipEntry("a.zip", "x.json"); got != "zip a.zip has no entry named x.json" {
		t.Fatalf("missing zip entry: %q", got)
	}
	if got := ERROR_MESSAGES.EmptyMessage(); got != "" {
		t.Fatalf("empty message: %q", got)
	}
	mustPanicContains(t, "unreachable value", func() { Unreachable(map[string]any{"a": 1}) })
}

// REQ: REQ-LIB-035, REQ-LIB-078
// IFACE: docs/05-interfaces/libs.ts#LibErrorCode, docs/05-interfaces/libs.ts#MapDataExitCode
// TBD: TBD-LIB-013
func TestGoTestLibs_Base_Errors_ExitCodeClassification(t *testing.T) {
	if ExitCode(nil) != 0 {
		t.Fatal("nil error must map to exit 0")
	}
	if ExitCode(ErrMissingFile) != 1 {
		t.Fatal("missing-file must map to exit 1")
	}
	if ExitCode(ErrUnknownFocusCity) != 2 {
		t.Fatal("unknown-focus-city must map to exit 2")
	}
	if ExitCode(&LibError{Code: CodeAssertionFailed, Message: "x"}) != 1 {
		t.Fatal("assertion error must map to exit 1")
	}
	if CodeAssertionFailed != "assertion-failed" || CodeUnknownFocusCity != "unknown-focus-city" {
		t.Fatal("LibErrorCode values must match the IFACE table")
	}
}
