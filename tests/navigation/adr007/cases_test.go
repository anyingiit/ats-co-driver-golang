package adr007

import (
	"errors"
	"sync"
	"testing"

	"ats-co-driver/internal/nav"
)

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-003d":
		q := nav.NewSerialQueue()
		var order []int
		var mu sync.Mutex
		for i := 0; i < 5; i++ {
			n := i
			_, err := q.Submit(nav.RouteRequest{Tag: "r", Work: func() (string, error) {
				mu.Lock()
				order = append(order, n)
				mu.Unlock()
				return "", nil
			}})
			if err != nil {
				t.Fatal(err)
			}
		}
		if len(order) != 5 {
			t.Fatalf("order len %d", len(order))
		}
	case "TBD-NAV-040d":
		q := nav.NewSerialQueue()
		active := 0
		overlap := false
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = q.Submit(nav.RouteRequest{Tag: "r", Work: func() (string, error) {
					active++
					if active > 1 {
						overlap = true
					}
					active--
					return "ok", nil
				}})
			}()
		}
		wg.Wait()
		if overlap {
			t.Fatalf("serial queue allowed overlap")
		}
	case "TBD-NAV-040e":
		q := nav.NewSerialQueue()
		if _, err := q.Submit(nav.RouteRequest{Work: func() (string, error) { return "", errors.New("boom") }}); err == nil {
			t.Fatalf("error must propagate")
		}
		if _, err := q.Submit(nav.RouteRequest{Work: func() (string, error) { return "ok", nil }}); err != nil {
			t.Fatalf("queue must stay usable after error: %v", err)
		}
	case "TBD-UIAPI-028a":
		q := nav.NewSerialQueue()
		state := 0
		var last int
		for i := 0; i < 3; i++ {
			i := i
			res, err := q.Submit(nav.RouteRequest{Work: func() (string, error) {
				state = i
				last = state
				return "ok", nil
			}})
			if err != nil || res != "ok" {
				t.Fatalf("submit %d: %v", i, err)
			}
		}
		if last != 2 {
			t.Fatalf("latest state not applied: %d", last)
		}
	case "TBD-UIAPI-028b":
		q := nav.NewSerialQueue()
		for i := 0; i < 4; i++ {
			if _, err := q.Submit(nav.RouteRequest{Tag: "r", Work: func() (string, error) { return "x", nil }}); err != nil {
				t.Fatal(err)
			}
		}
		if q.MaxPending() < 1 {
			t.Fatalf("max pending %d", q.MaxPending())
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
