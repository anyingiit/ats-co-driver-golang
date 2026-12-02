package base

import (
	. "ats-co-driver/internal/libs/base"
	"math"
	"strings"
	"testing"
)

func approx(t *testing.T, got, want, tol float64, label string) {
	t.Helper()
	if math.IsNaN(want) {
		if !math.IsNaN(got) {
			t.Fatalf("%s: got %v want NaN", label, got)
		}
		return
	}
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.17g want %.17g (diff %g > %g)", label, got, want, math.Abs(got-want), tol)
	}
}

func posEqual(t *testing.T, got, want Position, tol float64, label string) {
	t.Helper()
	approx(t, got[0], want[0], tol, label+".x")
	approx(t, got[1], want[1], tol, label+".y")
}

func mustPanicContains(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q, got none", want)
		}
		if !strings.Contains(panicMessage(r), want) {
			t.Fatalf("panic %q does not contain %q", panicMessage(r), want)
		}
	}()
	fn()
}

func panicMessage(r any) string {
	switch v := r.(type) {
	case error:
		return v.Error()
	case string:
		return v
	default:
		return ""
	}
}
