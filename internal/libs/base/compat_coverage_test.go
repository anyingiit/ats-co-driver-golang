package base

import (
	"testing"
	"time"
)

func TestCompatibilityCoverageBranches(t *testing.T) {
	var p Preconditions
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("CheckArgument(false) must panic")
			}
		}()
		p.CheckArgument(false, "must fail")
	}()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("CheckState(false) must panic")
			}
		}()
		p.CheckState(false, "must fail")
	}()
	// Debounce twice quickly covers the timer.Stop branch; last call fires.
	done := make(chan struct{}, 1)
	deb := Debounce(1, func() { done <- struct{}{} })
	deb()
	deb()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("debounce did not fire")
	}
}
