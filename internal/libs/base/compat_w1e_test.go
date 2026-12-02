package base

import (
	"testing"
	"time"
)

func TestW1eCompatSymbols(t *testing.T) {
	var p Preconditions
	p.CheckArgument(true, "ok")
	p.CheckState(true, "ok")
	var _ UnreachableError = LibError{Code: CodeUnreachable, Message: "x"}
	done := make(chan struct{}, 1)
	deb := Debounce(1, func() { done <- struct{}{} })
	deb()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("debounce did not fire")
	}
	if FormatLogArg(255) != 255 {
		t.Fatal("FormatLogArg identity mismatch")
	}
}
