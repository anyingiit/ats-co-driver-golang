package panicbound

import "testing"

func TestRecover(t *testing.T) {
	called := false
	func() { defer Recover(func(v any) { called = true })(); panic("boom") }()
	if !called {
		t.Fatal("recover not called")
	}
	func() { defer Recover(func(v any) { t.Fatal("unexpected") })() }()
}
