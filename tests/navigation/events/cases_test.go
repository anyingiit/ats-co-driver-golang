package events

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
)

func line(a, b, c nav.LngLat) []nav.LngLat { return []nav.LngLat{a, b, c} }

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-043a":
		e := nav.NewRouteEventEmitter()
		n := 0
		e.On("update", func(nav.RouteEvent) { n++ })
		e.EmitUpdate()
		if n != 1 {
			t.Fatalf("listener calls %d", n)
		}
	case "TBD-NAV-043b":
		e := nav.NewRouteEventEmitter()
		n := 0
		cancel := e.On("update", func(nav.RouteEvent) { n++ })
		cancel()
		e.EmitUpdate()
		if n != 0 {
			t.Fatalf("cancelled listener called %d", n)
		}
	case "TBD-NAV-043c":
		e := nav.NewRouteEventEmitter()
		n := 0
		e.On("progress", func(nav.RouteEvent) { n++ })
		e.EmitProgress(3)
		if n != 1 {
			t.Fatalf("emit progress n=%d", n)
		}
	case "TBD-NAV-043d":
		e := nav.NewRouteEventEmitter()
		n := 0
		e.On("segmentComplete", func(nav.RouteEvent) { n++ })
		e.EmitSegmentComplete(2)
		if n != 1 {
			t.Fatalf("segment complete n=%d", n)
		}
	case "TBD-NAV-043e":
		e := nav.NewRouteEventEmitter()
		if e.Emit(nav.RouteEvent{Type: "unknown"}) != 0 {
			t.Fatalf("unknown event should have no listeners")
		}
	case "TBD-NAV-044a":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if !nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -95.95, Lat: 39}, Route: route}) {
			t.Fatalf("truck on route not detected")
		}
	case "TBD-NAV-044b":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -95.95, Lat: 39.01}, Route: route}) {
			t.Fatalf("far truck detected as on route")
		}
	case "TBD-NAV-044c":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if !nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -95.95, Lat: 39.001}, Route: route, OffRouteM: 200}) {
			t.Fatalf("custom threshold failed")
		}
	case "TBD-NAV-044d":
		if nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{}, Route: nil}) {
			t.Fatalf("empty route must be off route")
		}
	case "TBD-NAV-044e":
		if nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -96, Lat: 39}, Route: []nav.LngLat{{Lng: -96, Lat: 39}}}) {
			t.Fatalf("single-point route must be off route")
		}
	case "TBD-NAV-044f":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -96, Lat: 39.01}}
		if !nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -96, Lat: 39.005}, Route: route}) {
			t.Fatalf("north-south route detection failed")
		}
	case "TBD-NAV-044g":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if nav.IsTruckOnRoute(nav.TruckOnRouteContext{Truck: nav.LngLat{Lng: -96.5, Lat: 39}, Route: route}) {
			t.Fatalf("off-route distance check failed")
		}
	case "TBD-NAV-045a":
		if got := nav.ArrayIndexToRouteIndex(3, []int{0, 2, 5}); got != 1 {
			t.Fatalf("route index %d", got)
		}
	case "TBD-NAV-045b":
		if got := nav.ArrayIndexToRouteIndex(0, []int{1, 3}); got != 0 {
			t.Fatalf("before first %d", got)
		}
	case "TBD-NAV-045c":
		if got := nav.ArrayIndexToRouteIndex(100, []int{0, 2, 5}); got != 2 {
			t.Fatalf("after last %d", got)
		}
	case "TBD-NAV-045d":
		if got := nav.ArrayIndexToRouteIndex(5, nil); got != 0 {
			t.Fatalf("empty steps %d", got)
		}
	case "TBD-NAV-045e":
		if _, ok := nav.ArrayIndexToRouteIndexSafe(-1, []int{0}); ok {
			t.Fatalf("negative index should be unsafe")
		}
	case "TBD-NAV-045f":
		if got := nav.ArrayIndexToRouteIndex(5, []int{0, 5}); got != 1 {
			t.Fatalf("boundary index %d", got)
		}
	case "TBD-NAV-046a":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}, {Lng: -95.8, Lat: 39}}
		idx, off := nav.CalculateLocation(route, nav.LngLat{Lng: -95.85, Lat: 39})
		if idx != 1 || off > 1e-6 {
			t.Fatalf("location idx=%d off=%v", idx, off)
		}
	case "TBD-NAV-046b":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		idx, off := nav.CalculateLocation(route, nav.LngLat{Lng: -95.95, Lat: 39.01})
		if idx != 0 || math.Abs(off-1111.9) > 5 {
			t.Fatalf("off-route idx=%d off=%v", idx, off)
		}
	case "TBD-NAV-046c":
		if _, off := nav.CalculateLocation(nil, nav.LngLat{}); !math.IsInf(off, 1) {
			t.Fatalf("empty route must be infinite off-route")
		}
	case "TBD-NAV-046d":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if idx, _ := nav.CalculateLocation(route, nav.LngLat{Lng: -95.99, Lat: 39}); idx != 0 {
			t.Fatalf("near start idx=%d", idx)
		}
	case "TBD-NAV-046e":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}}
		if idx, _ := nav.CalculateLocation(route, nav.LngLat{Lng: -95.91, Lat: 39}); idx != 0 {
			t.Fatalf("near end idx=%d", idx)
		}
	case "TBD-NAV-046f":
		route := []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}, {Lng: -95.8, Lat: 39}}
		if idx, _ := nav.CalculateLocation(route, nav.LngLat{Lng: -95.81, Lat: 39}); idx != 1 {
			t.Fatalf("last segment idx=%d", idx)
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
