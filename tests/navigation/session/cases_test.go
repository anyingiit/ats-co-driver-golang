package session

import (
	"math"
	"testing"

	"ats-co-driver/internal/nav"
)

func line() []nav.LngLat {
	return []nav.LngLat{{Lng: -96, Lat: 39}, {Lng: -95.9, Lat: 39}, {Lng: -95.8, Lat: 39}}
}

func stops() []nav.Stop {
	return []nav.Stop{
		{Kind: "fuel", Name: "B", LngLat: nav.LngLat{Lng: -95.85, Lat: 39}},
		{Kind: "rest", Name: "A", LngLat: nav.LngLat{Lng: -95.95, Lat: 39}},
	}
}

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-031a":
		ordered := nav.OrderStops(stops(), line())
		if len(ordered) != 2 || ordered[0].Name != "A" {
			t.Fatalf("stop order %+v", ordered)
		}
	case "TBD-NAV-031b":
		if len(nav.OrderStops(nil, line())) != 0 {
			t.Fatalf("empty stops")
		}
	case "TBD-NAV-031c":
		if len(nav.OrderStops(stops(), line())) != 2 {
			t.Fatalf("stop count")
		}
	case "TBD-NAV-031d":
		ordered := nav.OrderStops(stops(), line())
		if ordered[1].Name != "B" {
			t.Fatalf("stop tail %+v", ordered)
		}
	case "TBD-NAV-032a":
		p := nav.ComputeProgress(line(), nav.LngLat{Lng: -95.95, Lat: 39})
		if p.Remaining <= 0 || p.Progress < 0 || p.Progress > 1 || p.OffRoute {
			t.Fatalf("progress %+v", p)
		}
	case "TBD-NAV-032b":
		if p := nav.ComputeProgress(line(), nav.LngLat{Lng: -95.95, Lat: 39.1}); !p.OffRoute {
			t.Fatalf("off-route not detected %+v", p)
		}
	case "TBD-NAV-032c":
		if p := nav.ComputeProgress(nil, nav.LngLat{}); !p.OffRoute {
			t.Fatalf("empty route must be off-route")
		}
	case "TBD-NAV-032d":
		p := nav.ComputeProgress(line(), nav.LngLat{Lng: -95.81, Lat: 39})
		if p.NextIndex < 1 {
			t.Fatalf("next index %+v", p)
		}
	case "TBD-NAV-033a":
		tp := nav.PlanTrip(stops(), 100, 20, 10)
		if tp.TotalMin != 130 || len(tp.Stops) != 2 {
			t.Fatalf("trip plan %+v", tp)
		}
	case "TBD-NAV-033b":
		if got := nav.CalibrateEta(1, 7200, 100.95); math.Abs(got-1.0189) > 0.01 {
			t.Fatalf("calibrate eta %v", got)
		}
	case "TBD-NAV-033c":
		if got := nav.CalibrateEta(1, 100, 1000); got != 1 {
			t.Fatalf("outlier eta %v", got)
		}
	case "TBD-NAV-033d":
		if got := nav.CalibrateEta(2, 0, 0); got != 2 {
			t.Fatalf("zero eta %v", got)
		}
	case "TBD-NAV-034a":
		tz := nav.ResolveLocalShift(120)
		if tz.Shift != 2 || tz.Abbr != "UTC+2" {
			t.Fatalf("timezone %+v", tz)
		}
	case "TBD-NAV-034b":
		if tz := nav.ResolveLocalShift(0); tz.Shift != 0 {
			t.Fatalf("zero timezone %+v", tz)
		}
	case "TBD-NAV-034c":
		if tz := nav.ResolveLocalShift(-300); tz.Shift != 0 {
			t.Fatalf("negative timezone %+v", tz)
		}
	case "TBD-NAV-034d":
		if tz := nav.LocalShiftFromGameMinutes(1200); tz.Shift == 0 {
			t.Fatalf("local shift from game minutes %+v", tz)
		}
	case "TBD-NAV-035a":
		dt := nav.ComputeDeliveryTiming(100, 90)
		if dt.Status != "late" || dt.DueIn != -10 {
			t.Fatalf("late delivery %+v", dt)
		}
	case "TBD-NAV-035b":
		dt := nav.ComputeDeliveryTiming(100, 115)
		if dt.Status != "soon" {
			t.Fatalf("soon delivery %+v", dt)
		}
	case "TBD-NAV-035c":
		dt := nav.ComputeDeliveryTiming(100, 200)
		if dt.Status != "on-time" || dt.DueIn != 100 {
			t.Fatalf("on-time delivery %+v", dt)
		}
	case "TBD-NAV-035d":
		if dt := nav.ComputeDeliveryTiming(0, 0); dt.DueIn != 0 {
			t.Fatalf("zero delivery %+v", dt)
		}
	case "TBD-NAV-035e":
		if dt := nav.ComputeDeliveryTiming(50, 50); dt.Status != "soon" {
			t.Fatalf("boundary delivery %+v", dt)
		}
	case "TBD-NAV-035f":
		if dt := nav.ComputeDeliveryTiming(1, 1.5); dt.DueIn != 0.5 {
			t.Fatalf("fractional delivery %+v", dt)
		}
	case "TBD-NAV-036a":
		if _, ok := nav.ComputeRestPlan(500, nav.RestSettings{Enabled: false}); ok {
			t.Fatalf("disabled rest plan")
		}
	case "TBD-NAV-036b":
		plan, ok := nav.ComputeRestPlan(60, nav.RestSettings{Enabled: true, ThresholdMin: 120})
		if !ok || plan.Type != "required" {
			t.Fatalf("required rest plan %+v ok=%v", plan, ok)
		}
	case "TBD-NAV-036c":
		plan, ok := nav.ComputeRestPlan(200, nav.RestSettings{Enabled: true, ThresholdMin: 120})
		if !ok || plan.Type != "spare" {
			t.Fatalf("spare rest plan %+v ok=%v", plan, ok)
		}
	case "TBD-NAV-036d":
		if nav.FormatMinutes(1.2) != "1 min" || nav.RealWaitText(5) != "wait 5 min" || nav.RealWaitText(0) != "" {
			t.Fatalf("rest text formatting")
		}
	case "TBD-NAV-040a":
		if nav.IsOffRoute(0) || !nav.IsOffRoute(1) {
			t.Fatalf("off-route threshold")
		}
	case "TBD-NAV-040b":
		s := nav.NewNavigationSession()
		s.SetRoute(nav.RouteKey{Start: 1, End: 2}, line(), []nav.RouteStep{{Direction: nav.Depart}, {Direction: nav.Arrive}})
		p := s.HandleTelemetry(nav.LngLat{Lng: -95.95, Lat: 39})
		if p.OffRoute || p.Remaining <= 0 {
			t.Fatalf("session progress %+v", p)
		}
	case "TBD-NAV-040c":
		s := nav.NewNavigationSession()
		if !s.HandleTelemetry(nav.LngLat{}).OffRoute {
			t.Fatalf("session without route must be off-route")
		}
		if s.HasRoute() {
			t.Fatalf("session should have no route")
		}
	case "TBD-NAV-042a":
		if nav.TripProgress(100, 25) != 0.75 || nav.TripProgress(0, 10) != 1 {
			t.Fatalf("trip progress")
		}
	case "TBD-NAV-042b":
		if nav.JobProgress(100, 25) != 0.75 || nav.JobProgress(100, 200) != 0 {
			t.Fatalf("job progress")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
